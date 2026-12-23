package youtube

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/CharlyCeballos/soundsync/internal/apihttp"

	"golang.org/x/oauth2"
)

func serve(t *testing.T, h http.HandlerFunc) *httptest.Server {
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return srv
}

func TestMyChannel(t *testing.T) {
	srv := serve(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.URL.Path != "/channels" || q.Get("mine") != "true" || q.Get("part") != "snippet" {
			http.Error(w, "bad request "+r.URL.String(), http.StatusBadRequest)
			return
		}
		w.Write([]byte(`{"items":[{"id":"UC123","snippet":{"title":"Charly"}}]}`))
	})
	ch, err := NewClient(srv.Client()).WithBaseURL(srv.URL).MyChannel(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if ch.ID != "UC123" || ch.Title != "Charly" {
		t.Errorf("unexpected channel %+v", ch)
	}
}

func TestMyChannelNone(t *testing.T) {
	srv := serve(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"items":[]}`))
	})
	_, err := NewClient(srv.Client()).WithBaseURL(srv.URL).MyChannel(context.Background())
	if !errors.Is(err, ErrNoChannel) {
		t.Fatalf("want ErrNoChannel, got %v", err)
	}
}

func TestAPIErrorReason(t *testing.T) {
	srv := serve(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"error":{"code":403,"message":"YouTube Data API v3 has not been used in project 1 before or it is disabled.","errors":[{"reason":"accessNotConfigured"}]}}`))
	})
	_, err := NewClient(srv.Client()).WithBaseURL(srv.URL).MyChannel(context.Background())
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Status != 403 || apiErr.Reason != "accessNotConfigured" {
		t.Fatalf("want 403 accessNotConfigured, got %v", err)
	}
}

func TestRevokePrefersRefreshToken(t *testing.T) {
	var got string
	srv := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		r.ParseForm()
		got = r.PostForm.Get("token")
	})
	old := RevokeURL
	RevokeURL = srv.URL
	t.Cleanup(func() { RevokeURL = old })

	tok := &oauth2.Token{AccessToken: "access", RefreshToken: "refresh"}
	if err := Revoke(context.Background(), srv.Client(), tok); err != nil {
		t.Fatal(err)
	}
	if got != "refresh" {
		t.Errorf("revoked %q, want refresh token", got)
	}

	if err := Revoke(context.Background(), srv.Client(), &oauth2.Token{AccessToken: "access"}); err != nil {
		t.Fatal(err)
	}
	if got != "access" {
		t.Errorf("revoked %q, want access token when no refresh token", got)
	}
}

func TestRevokeErrorHidesToken(t *testing.T) {
	srv := serve(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":"invalid_token"}`, http.StatusBadRequest)
	})
	old := RevokeURL
	RevokeURL = srv.URL
	t.Cleanup(func() { RevokeURL = old })

	err := Revoke(context.Background(), srv.Client(), &oauth2.Token{AccessToken: "secret-access"})
	if err == nil {
		t.Fatal("want error")
	}
	if got := err.Error(); got != "revoke Google token: HTTP 400" {
		t.Errorf("unexpected error text %q", got)
	}
}

func TestNewFlow(t *testing.T) {
	f := NewFlow("id", "secret", nil)
	if f.ClientSecret != "secret" {
		t.Error("Google flow must send the client secret")
	}
	if len(f.Scopes) != 1 || f.Scopes[0] != "https://www.googleapis.com/auth/youtube.force-ssl" {
		t.Errorf("unexpected scopes %v", f.Scopes)
	}
	if f.AuthParams["prompt"] != "select_account" {
		t.Errorf("want account picker, got %v", f.AuthParams)
	}
}

func init() { apihttp.FirstWait = time.Millisecond }

// Adding a video is only repeated when YouTube says it did nothing: after a
// server error the video may already be in the playlist. A conflict is a
// refusal too: the first video added to a playlist created a moment ago got
// "409 alreadyExists" on real accounts, and the playlist stayed empty.
func TestAddVideoRetriesOnlyRefusals(t *testing.T) {
	for _, c := range []struct {
		reason    string
		status    int
		wantCalls int
		wantUnits int64
	}{
		{"rateLimitExceeded", http.StatusForbidden, 2, 2 * WriteUnits},
		{"alreadyExists", http.StatusConflict, 2, 2 * WriteUnits},
		{"conflict", http.StatusConflict, 2, 2 * WriteUnits},
		{"videoAlreadyInPlaylist", http.StatusConflict, 1, WriteUnits},
		{"quotaExceeded", http.StatusForbidden, 1, UnitsPerDay}, // YouTube says the day is over
		{"backendError", http.StatusServiceUnavailable, 1, WriteUnits},
	} {
		t.Run(c.reason, func(t *testing.T) {
			calls := 0
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if calls++; calls == 1 {
					w.WriteHeader(c.status)
					fmt.Fprintf(w, `{"error":{"code":%d,"message":"no","errors":[{"reason":%q}]}}`, c.status, c.reason)
					return
				}
				w.Write([]byte(`{"id":"item"}`))
			}))
			defer srv.Close()
			yc := NewClient(srv.Client()).WithBaseURL(srv.URL)
			err := yc.AddVideo(t.Context(), "PL1", "v1")
			if calls != c.wantCalls || (err == nil) != (c.wantCalls == 2) || yc.UnitsUsed() != c.wantUnits {
				t.Errorf("calls=%d units=%d err=%v, want %d calls and %d units", calls, yc.UnitsUsed(), err, c.wantCalls, c.wantUnits)
			}
		})
	}
}

package session

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/CharlyCeballos/soundsync/internal/config"
)

// internet stands in for the providers: host+path -> answer. Anything else
// fails, so no login test can leave this computer.
type internet map[string]func(*http.Request) (status int, body string)

func (n internet) RoundTrip(r *http.Request) (*http.Response, error) {
	rec := httptest.NewRecorder()
	if answer, ok := n[r.URL.Host+r.URL.Path]; ok {
		status, body := answer(r)
		rec.Header().Set("Content-Type", "application/json")
		rec.WriteHeader(status)
		io.WriteString(rec, body)
	} else {
		rec.WriteHeader(http.StatusTeapot)
	}
	return rec.Result(), nil
}

// use replaces the default transport and the user's config folder, so these
// tests cannot run in parallel.
func (n internet) use(t *testing.T) {
	original := http.DefaultTransport
	http.DefaultTransport = n
	t.Cleanup(func() { http.DefaultTransport = original })
	home := t.TempDir()
	for _, name := range []string{"XDG_CONFIG_HOME", "AppData", "HOME"} { // Linux, Windows, macOS
		t.Setenv(name, home)
	}
}

func says(status int, body string) func(*http.Request) (int, string) {
	return func(*http.Request) (int, string) { return status, body }
}

// token answers the code exchange, if the request carries what the provider
// asks for.
func token(t *testing.T, want map[string]string) func(*http.Request) (int, string) {
	return func(r *http.Request) (int, string) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		for name, value := range want {
			if got := r.PostForm.Get(name); got != value {
				t.Errorf("exchange %s = %q, want %q", name, got, value)
			}
		}
		if r.PostForm.Get("code_verifier") == "" {
			t.Error("the exchange has no PKCE verifier")
		}
		return http.StatusOK, `{"access_token":"access","token_type":"Bearer","expires_in":3600,"refresh_token":"refresh"}`
	}
}

// browser comes back from the provider with the given answer.
func browser(t *testing.T, authHost string, answer url.Values) UI {
	direct := &http.Client{Transport: &http.Transport{}}
	t.Cleanup(direct.CloseIdleConnections)
	return UI{Open: func(authURL string) error {
		u, err := url.Parse(authURL)
		if err != nil {
			return err
		}
		if u.Host != authHost {
			t.Errorf("login page on %s, want %s", u.Host, authHost)
		}
		answer.Set("state", u.Query().Get("state"))
		resp, err := direct.Get(u.Query().Get("redirect_uri") + "?" + answer.Encode())
		if err != nil {
			return err
		}
		return resp.Body.Close()
	}}
}

func loginConfig() config.Config {
	anyPort := &url.URL{Scheme: "http", Host: "127.0.0.1:0", Path: "/callback"}
	return config.Config{
		SpotifyClientID: "spotify-id", SpotifyRedirectURI: anyPort,
		GoogleClientID: "google-id", GoogleClientSecret: "google-secret", GoogleRedirectURI: anyPort,
	}
}

func TestLoginSpotify(t *testing.T) {
	cases := []struct {
		name   string
		status int
		me     string
		want   string // in the error; "" = logged in
	}{
		{"logged in", http.StatusOK, `{"id":"charly","display_name":"Charly"}`, ""},
		{"account not in the app", http.StatusForbidden, `{"error":{"status":403,"message":"not registered"}}`, "User Management"},
		{"other error", http.StatusNotFound, `{"error":{"status":404,"message":"gone"}}`, "404"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			internet{
				"accounts.spotify.com/api/token": token(t, map[string]string{"client_id": "spotify-id", "client_secret": "", "code": "c"}),
				"api.spotify.com/v1/me": func(r *http.Request) (int, string) {
					if got := r.Header.Get("Authorization"); got != "Bearer access" {
						t.Errorf("Authorization = %q", got)
					}
					return c.status, c.me
				},
			}.use(t)
			s, err := LoginSpotify(t.Context(), t.Context(), loginConfig(), browser(t, "accounts.spotify.com", url.Values{"code": {"c"}}))
			if c.want == "" {
				if err != nil || s.Me.ID != "charly" {
					t.Fatalf("session = %+v, err = %v", s, err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("err = %v, want it to mention %q", err, c.want)
			}
		})
	}
}

func TestAuthorizeYouTube(t *testing.T) {
	internet{
		"oauth2.googleapis.com/token": token(t, map[string]string{"client_id": "google-id", "client_secret": "google-secret", "code": "c"}),
	}.use(t)
	yt, err := AuthorizeYouTube(t.Context(), t.Context(), loginConfig(), browser(t, "accounts.google.com", url.Values{"code": {"c"}}))
	if err != nil {
		t.Fatal(err)
	}
	// The channel is read apart: whoever logs in must be able to revoke this
	// token even if that fails.
	if yt.Token.RefreshToken != "refresh" || yt.Channel.ID != "" {
		t.Errorf("token = %q, channel = %+v", yt.Token.RefreshToken, yt.Channel)
	}
}

// Google counts per day, not per login: the next one starts from what the
// earlier ones spent.
func TestYouTubeLoginsShareTheDaysQuota(t *testing.T) {
	internet{
		"oauth2.googleapis.com/token":            token(t, nil),
		"www.googleapis.com/youtube/v3/channels": says(http.StatusOK, `{"items":[{"id":"UC1","snippet":{"title":"Carlos"}}]}`),
	}.use(t)
	if err := os.MkdirAll(config.Dir(), 0o700); err != nil {
		t.Fatal(err)
	}
	for login := int64(1); login <= 2; login++ {
		yt, err := AuthorizeYouTube(t.Context(), t.Context(), loginConfig(), browser(t, "accounts.google.com", url.Values{"code": {"c"}}))
		if err != nil {
			t.Fatal(err)
		}
		if err := yt.LoadChannel(t.Context()); err != nil {
			t.Fatal(err)
		}
		if got := yt.Client.UnitsUsed(); got != login {
			t.Errorf("login %d: %d units used today, want one per login", login, got)
		}
	}
}

func TestLoginsExplainWhatWentWrong(t *testing.T) {
	denied := url.Values{"error": {"access_denied"}}
	internet{"oauth2.googleapis.com/token": says(http.StatusUnauthorized, `{"error":"invalid_client"}`)}.use(t)

	_, err := LoginSpotify(t.Context(), t.Context(), loginConfig(), browser(t, "accounts.spotify.com", denied))
	if err == nil || !strings.Contains(err.Error(), "Spotify login was cancelled or denied") {
		t.Errorf("denied at Spotify: %v", err)
	}
	_, err = AuthorizeYouTube(t.Context(), t.Context(), loginConfig(), browser(t, "accounts.google.com", url.Values{"error": {"access_denied"}}))
	if err == nil || !strings.Contains(err.Error(), "YouTube login was cancelled or denied") {
		t.Errorf("denied at Google: %v", err)
	}
	_, err = AuthorizeYouTube(t.Context(), t.Context(), loginConfig(), browser(t, "accounts.google.com", url.Values{"code": {"c"}}))
	if err == nil || !strings.Contains(err.Error(), "does not match the OAuth client") {
		t.Errorf("wrong secret: %v", err)
	}
}

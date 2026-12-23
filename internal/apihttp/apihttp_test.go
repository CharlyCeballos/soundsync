package apihttp

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

func init() { FirstWait = time.Millisecond }

func isBusy(a Answer) bool { return a.Status == http.StatusTooManyRequests }

// script answers each request with the next step; the last one repeats.
func script(t *testing.T, steps ...http.HandlerFunc) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		steps[min(int(calls.Add(1)), len(steps))-1](w, r)
	}))
	t.Cleanup(srv.Close)
	return srv, &calls
}

func status(code int) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(code) }
}

func retryAfter(seconds string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After", seconds)
		w.WriteHeader(http.StatusTooManyRequests)
	}
}

func hangUp(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) }

func TestDoRetriesOnlyWhatIsSafe(t *testing.T) {
	ok := status(http.StatusOK)
	cases := []struct {
		name       string
		method     string
		steps      []http.HandlerFunc
		wantStatus int // 0 = an error
		wantTries  int
	}{
		{"server error then fine", http.MethodGet, []http.HandlerFunc{status(503), ok}, 200, 2},
		{"gives up after three", http.MethodGet, []http.HandlerFunc{status(500)}, 500, 3},
		{"broken connection then fine", http.MethodDelete, []http.HandlerFunc{hangUp, ok}, 200, 2},
		{"refused POST is sent again", http.MethodPost, []http.HandlerFunc{status(429), ok}, 200, 2},
		{"POST after a server error is not", http.MethodPost, []http.HandlerFunc{status(503), ok}, 503, 1},
		{"POST after a broken connection is not", http.MethodPost, []http.HandlerFunc{hangUp, ok}, 0, 1},
		{"client error is final", http.MethodGet, []http.HandlerFunc{status(404), ok}, 404, 1},
		{"a long Retry-After is not waited for", http.MethodGet, []http.HandlerFunc{retryAfter("3600"), ok}, 429, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			srv, calls := script(t, c.steps...)
			req, _ := http.NewRequestWithContext(t.Context(), c.method, srv.URL, strings.NewReader("body"))
			a, tries, err := Do(srv.Client(), req, isBusy)
			if a.Status != c.wantStatus || (err != nil) != (c.wantStatus == 0) || tries != c.wantTries || int(calls.Load()) != c.wantTries {
				t.Errorf("status=%d tries=%d calls=%d err=%v, want status %d after %d", a.Status, tries, calls.Load(), err, c.wantStatus, c.wantTries)
			}
		})
	}
}

func TestDoWaitsForRetryAfterAndResendsTheBody(t *testing.T) {
	var bodies []string
	read := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			b, _ := io.ReadAll(r.Body)
			bodies = append(bodies, string(b))
			next(w, r)
		}
	}
	srv, _ := script(t, read(retryAfter("1")), read(status(http.StatusOK)))
	req, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, srv.URL, strings.NewReader("video"))
	start := time.Now()
	a, _, err := Do(srv.Client(), req, isBusy)
	if err != nil || !a.OK() {
		t.Fatalf("answer=%+v err=%v", a, err)
	}
	if waited := time.Since(start); waited < time.Second {
		t.Errorf("waited %s, want the second the API asked for", waited)
	}
	if len(bodies) != 2 || bodies[1] != "video" {
		t.Errorf("bodies = %q, want the same body twice", bodies)
	}
}

func TestDoStopsWaitingWhenCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	srv, calls := script(t, func(w http.ResponseWriter, r *http.Request) {
		time.AfterFunc(50*time.Millisecond, cancel)
		retryAfter("20")(w, r)
	})
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL, nil)
	start := time.Now()
	_, _, err := Do(srv.Client(), req, isBusy)
	if !errors.Is(err, context.Canceled) || calls.Load() != 1 || time.Since(start) > 5*time.Second {
		t.Errorf("err=%v calls=%d after %s, want a prompt context.Canceled", err, calls.Load(), time.Since(start))
	}
}

// Stopping cannot call back a write already sent: YouTube applies it. Its
// answer is waited for, so what gets reported is what happened.
func TestDoWaitsForAWriteAlreadySent(t *testing.T) {
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
		ctx, cancel := context.WithCancel(t.Context())
		srv, calls := script(t, func(w http.ResponseWriter, _ *http.Request) {
			cancel()
			time.Sleep(50 * time.Millisecond)
			w.WriteHeader(http.StatusOK)
		})
		req, _ := http.NewRequestWithContext(ctx, method, srv.URL, nil)
		if a, tries, err := Do(srv.Client(), req, isBusy); err != nil || !a.OK() || tries != 1 {
			t.Errorf("%s stopped on its way: status=%d tries=%d err=%v, want its answer", method, a.Status, tries, err)
		}
		if _, tries, err := Do(srv.Client(), req, isBusy); !errors.Is(err, context.Canceled) || tries != 0 || calls.Load() != 1 {
			t.Errorf("%s after the stop: tries=%d calls=%d err=%v, want nothing sent", method, tries, calls.Load(), err)
		}
	}
}

func TestDoRefusesHugeAnswers(t *testing.T) {
	srv, calls := script(t, func(w http.ResponseWriter, _ *http.Request) { w.Write(make([]byte, maxBody+1)) })
	req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, srv.URL, nil)
	if _, _, err := Do(srv.Client(), req, isBusy); !errors.Is(err, errTooLarge) || calls.Load() != 1 {
		t.Errorf("err=%v calls=%d, want errTooLarge after one", err, calls.Load())
	}
}

type failingTransport struct {
	err   error
	calls int
}

func (f *failingTransport) RoundTrip(*http.Request) (*http.Response, error) {
	f.calls++
	return nil, f.err
}

func TestDoDoesNotRetryAnInvalidLogin(t *testing.T) {
	tr := &failingTransport{err: &oauth2.RetrieveError{ErrorCode: "invalid_grant", Response: &http.Response{Status: "400 Bad Request"}}}
	req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://api.invalid/", nil)
	if _, _, err := Do(&http.Client{Transport: tr}, req, isBusy); err == nil || tr.calls != 1 {
		t.Errorf("err=%v calls=%d, want the login error at once", err, tr.calls)
	}
}

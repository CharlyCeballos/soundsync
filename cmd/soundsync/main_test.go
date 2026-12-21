package main

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/CharlyCeballos/soundsync/internal/fakeapi"
	"github.com/CharlyCeballos/soundsync/internal/session"
	"github.com/CharlyCeballos/soundsync/internal/youtube"

	"golang.org/x/oauth2"
)

// slowRevoker records revoked tokens after a delay, like a real round trip.
func slowRevoker(t *testing.T) func() []string {
	t.Helper()
	var mu sync.Mutex
	var tokens []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		r.ParseForm()
		mu.Lock()
		tokens = append(tokens, r.PostForm.Get("token"))
		mu.Unlock()
	}))
	t.Cleanup(srv.Close)
	old := youtube.RevokeURL
	youtube.RevokeURL = srv.URL
	t.Cleanup(func() { youtube.RevokeURL = old })
	return func() []string {
		mu.Lock()
		defer mu.Unlock()
		return append([]string(nil), tokens...)
	}
}

// A command that ends normally exits 0 once Google access is revoked: ending
// the signal watcher must not pass for a signal (found by the integral test,
// round 2: every run that used YouTube exited 1, its revoke cut short).
func TestRunRevokesAndExitsZero(t *testing.T) {
	revoked := slowRevoker(t)
	a := newTestApp(t, fakeapi.NewChannel())
	var out bytes.Buffer
	var forcedExits atomic.Int32
	code := run(a, []string{"login", "youtube"}, &out, func(int) { forcedExits.Add(1) })

	if code != 0 || forcedExits.Load() != 0 {
		t.Errorf("exit code %d, forced exits %d; want 0 and 0", code, forcedExits.Load())
	}
	if got := revoked(); len(got) != 1 {
		t.Errorf("revoked %v, want one revocation before exiting", got)
	}
	mustContain(t, "stdout", out.String(), "Google access revoked")
}

// SIGTERM while a command waits cancels it, revokes Google access and exits 1
// at once (todo R.9).
func TestRunSignalRevokesAndExitsOne(t *testing.T) {
	revoked := slowRevoker(t)
	var caught chan<- os.Signal
	notifySignals = func(c chan<- os.Signal, _ ...os.Signal) { caught = c }
	t.Cleanup(func() { notifySignals = signal.Notify })

	a := newApp()
	a.yt = &session.YouTube{Token: &oauth2.Token{AccessToken: "a", RefreshToken: "r"}}
	a.newSpotify = func(ctx context.Context, _ io.Writer, _ *app) (*session.Spotify, error) {
		caught <- syscall.SIGTERM // arrives while the login waits for the browser
		<-ctx.Done()
		return nil, ctx.Err()
	}
	exits := make(chan int, 1)
	var out bytes.Buffer
	code := run(a, []string{"spotify", "playlists"}, &out, func(c int) { exits <- c })

	select {
	case c := <-exits:
		if c != 1 {
			t.Errorf("signal exit code %d, want 1", c)
		}
	default:
		t.Error("the signal did not exit")
	}
	if code != 1 {
		t.Errorf("run returned %d, want 1 (the command was cancelled)", code)
	}
	if got := revoked(); len(got) != 1 || got[0] != "r" {
		t.Errorf("revoked %v, want [r]", got)
	}
}

func TestRunFailedCommandExitsOne(t *testing.T) {
	var out bytes.Buffer
	if code := run(newApp(), []string{"youtube", "add"}, &out, func(int) {}); code != 1 {
		t.Errorf("exit code %d, want 1", code)
	}
}

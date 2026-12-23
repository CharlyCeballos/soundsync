package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/CharlyCeballos/soundsync/internal/i18n"
	"github.com/CharlyCeballos/soundsync/internal/session"
	"github.com/CharlyCeballos/soundsync/internal/spotify"
	"github.com/CharlyCeballos/soundsync/internal/youtube"

	"golang.org/x/oauth2"
)

func TestSplitArgs(t *testing.T) {
	cases := []struct {
		line string
		want []string
	}{
		{"", nil},
		{"   ", nil},
		{"spotify playlists", []string{"spotify", "playlists"}},
		{"  spotify   tracks   Tristes  ", []string{"spotify", "tracks", "Tristes"}},
		{`spotify tracks "The Way to My Favorite Part"`, []string{"spotify", "tracks", "The Way to My Favorite Part"}},
		{`spotify tracks 'Para regresar 😈💕💝'`, []string{"spotify", "tracks", "Para regresar 😈💕💝"}},
		{`spotify tracks "Surfin' 🏄"`, []string{"spotify", "tracks", "Surfin' 🏄"}},
		{`config check --env-file "C:\Users\me\my env\.env"`, []string{"config", "check", "--env-file", `C:\Users\me\my env\.env`}},
		{`x ""`, []string{"x", ""}},
	}
	for _, c := range cases {
		got, err := splitArgs(c.line)
		if err != nil {
			t.Errorf("splitArgs(%q): %v", c.line, err)
			continue
		}
		if strings.Join(got, "|") != strings.Join(c.want, "|") || len(got) != len(c.want) {
			t.Errorf("splitArgs(%q) = %q, want %q", c.line, got, c.want)
		}
	}
	if _, err := splitArgs(`spotify tracks "unclosed`); err == nil {
		t.Error("want error for unclosed quote")
	}
}

// fakeSpotifyAPI serves a tiny library: one owned playlist and one followed.
func fakeSpotifyAPI(t *testing.T) *spotify.Client {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/me/playlists":
			w.Write([]byte(`{"items":[
				{"id":"SoundsyncTestSad000004","name":"Tristes 😢😓","owner":{"id":"me"},"items":{"total":1}},
				{"id":"SoundsyncTestFol000003","name":"Someone Else's Mix","owner":{"id":"someone"}}
			],"next":null}`))
		case "/playlists/SoundsyncTestSad000004/items":
			w.Write([]byte(`{"items":[{"item":{"type":"track","id":"t1","name":"Without You","artists":[{"name":"Air Supply"}],"external_ids":{"isrc":"XXTST2600001"}}}],"next":null}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return spotify.NewClient(srv.Client()).WithBaseURL(srv.URL)
}

func TestShellLogsInOncePerService(t *testing.T) {
	var spotifyLogins, youtubeLogins atomic.Int32
	a := newApp()
	a.newSpotify = func(ctx context.Context, out io.Writer, a *app) (*session.Spotify, error) {
		spotifyLogins.Add(1)
		return &session.Spotify{Client: fakeSpotifyAPI(t), Me: spotify.User{ID: "me", DisplayName: "Charly"}}, nil
	}
	a.newYouTube = func(ctx context.Context, out io.Writer, a *app) (*session.YouTube, error) {
		youtubeLogins.Add(1)
		return &session.YouTube{Channel: youtube.Channel{ID: "UC1", Title: "Carlos Ceballos"}, Token: &oauth2.Token{AccessToken: "yt-access"}}, nil
	}

	in := strings.NewReader(strings.Join([]string{
		"login spotify",
		"spotify playlists",
		"spotify tracks Tristes",
		`spotify tracks "Someone Else"`,
		"spotify tracks nothing-like-this",
		"login youtube",
		"login youtube",
		"shell",
		"exit",
		"spotify playlists", // never reached
	}, "\n"))
	var out, errOut bytes.Buffer
	if err := runShell(context.Background(), a, in, &out, &errOut); err != nil {
		t.Fatal(err)
	}

	if n := spotifyLogins.Load(); n != 1 {
		t.Errorf("Spotify logins = %d, want 1", n)
	}
	if n := youtubeLogins.Load(); n != 1 {
		t.Errorf("YouTube logins = %d, want 1", n)
	}
	got := out.String()
	for _, want := range []string{
		"Logged in to Spotify as Charly",
		"Playlists in your Spotify library: 2",
		`Playlist "Tristes 😢😓"`,
		"Air Supply — Without You",
		`channel "Carlos Ceballos"`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("stdout missing %q:\n%s", want, got)
		}
	}
	if strings.Count(got, "Playlists in your Spotify library") != 1 {
		t.Errorf("commands after 'exit' must not run:\n%s", got)
	}
	gotErr := errOut.String()
	for _, want := range []string{
		"belongs to another user",
		`no playlist in your library matches "nothing-like-this"`,
		"already in the shell",
	} {
		if !strings.Contains(gotErr, want) {
			t.Errorf("stderr missing %q:\n%s", want, gotErr)
		}
	}
}

func TestCloseRevokesGoogleOnce(t *testing.T) {
	var revoked []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		revoked = append(revoked, r.PostForm.Get("token"))
	}))
	defer srv.Close()
	old := youtube.RevokeURL
	youtube.RevokeURL = srv.URL
	defer func() { youtube.RevokeURL = old }()

	a := newApp()
	var out bytes.Buffer
	a.close(&out) // no session: nothing to revoke
	if len(revoked) != 0 {
		t.Fatalf("revoked without a session: %v", revoked)
	}

	a.yt = &session.YouTube{Token: &oauth2.Token{AccessToken: "a", RefreshToken: "r"}}
	a.close(&out)
	a.close(&out) // second close is a no-op
	if len(revoked) != 1 || revoked[0] != "r" {
		t.Errorf("revoked = %v, want exactly one refresh-token revocation", revoked)
	}
	if !strings.Contains(out.String(), "Google access revoked") {
		t.Errorf("missing confirmation:\n%s", out.String())
	}
}

func TestShellKeepsCustomEnvFile(t *testing.T) {
	dir := t.TempDir()
	custom := filepath.Join(dir, "custom.env")
	if err := os.WriteFile(custom, []byte("SPOTIFY_CLIENT_ID=0123456789abcdef0123456789abcdef\nGOOGLE_CLIENT_ID=1-x.apps.googleusercontent.com\nGOOGLE_CLIENT_SECRET=test-secret-not-a-real-one\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	clearConfigEnv(t)

	a := newApp()
	a.envFile = custom
	in := strings.NewReader("config check\nconfig check\nexit\n")
	var out, errOut bytes.Buffer
	if err := runShell(context.Background(), a, in, &out, &errOut); err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(out.String(), custom+" (loaded)"); n != 2 {
		t.Errorf("custom env file used %d times, want 2:\n%s\n%s", n, out.String(), errOut.String())
	}
}

func TestApplyLangFlagTranslatesHelp(t *testing.T) {
	t.Cleanup(func() { _ = i18n.Set(i18n.EN) })
	for _, tc := range []struct {
		start string
		args  []string
		want  string
	}{
		{i18n.EN, []string{"--lang", "es", "--help"}, "copia tus playlists de Spotify"},
		{i18n.ES, []string{"--lang=en", "--help"}, "copies your Spotify playlists"},
		// After "--" nothing is a flag: --lang stays unapplied (English) and is an unknown command.
		{i18n.EN, []string{"--", "--lang", "es", "--help"}, `unknown command "--lang"`},
	} {
		_ = i18n.Set(tc.start)
		applyLangFlag(tc.args)
		var out bytes.Buffer
		cmd := newRootCmd(newApp())
		cmd.SetOut(&out)
		cmd.SetErr(&out)
		cmd.SetArgs(tc.args)
		_ = cmd.Execute()
		if !strings.Contains(out.String(), tc.want) {
			t.Errorf("start=%s args=%v missing %q:\n%s", tc.start, tc.args, tc.want, out.String())
		}
	}
}

// A termination signal cancels the shell's context; the shell must end even
// while it waits at the prompt, so the process can revoke and exit.
func TestShellEndsWhenCancelled(t *testing.T) {
	in, w := io.Pipe() // the user types nothing
	t.Cleanup(func() { w.Close() })
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- runShell(ctx, newApp(), in, io.Discard, io.Discard) }()
	time.Sleep(50 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("the shell kept waiting at the prompt after its context was cancelled")
	}
}

// terminal drives a running shell the way a person does: it types, waits for
// what appears on screen and presses Ctrl+C.
type terminal struct {
	t      *testing.T
	keys   *io.PipeWriter
	screen *bufio.Reader
	seen   strings.Builder
}

func openTerminal(t *testing.T, a *app) *terminal {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("Windows cannot send Ctrl+C to a single process")
	}
	// The limit ends a shell that waits for something that never comes, so the
	// test fails with what was on screen instead of hanging.
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	t.Cleanup(cancel)
	in, keys := io.Pipe()
	screen, out := io.Pipe()
	go func() { out.CloseWithError(runShell(ctx, a, in, out, io.Discard)) }()
	return &terminal{t: t, keys: keys, screen: bufio.NewReader(screen)}
}

func (tt *terminal) enter(line string) {
	tt.t.Helper()
	if _, err := io.WriteString(tt.keys, line+"\n"); err != nil {
		tt.t.Fatal(err)
	}
}

func (tt *terminal) waitFor(text string) {
	tt.t.Helper()
	start := tt.seen.Len()
	for !strings.HasSuffix(tt.seen.String()[start:], text) {
		b, err := tt.screen.ReadByte()
		if err != nil {
			tt.t.Fatalf("the shell ended (%v) before showing %q:\n%s", err, text, tt.seen.String())
		}
		tt.seen.WriteByte(b)
	}
}

func (tt *terminal) ctrlC() {
	tt.t.Helper()
	self, err := os.FindProcess(os.Getpid())
	if err == nil {
		err = self.Signal(os.Interrupt)
	}
	if err != nil {
		tt.t.Fatal(err)
	}
}

// exit leaves the shell and returns everything it showed.
func (tt *terminal) exit() string {
	tt.t.Helper()
	tt.enter("exit")
	rest, err := io.ReadAll(tt.screen)
	if err != nil {
		tt.t.Fatal(err)
	}
	return tt.seen.String() + string(rest)
}

func TestCtrlCAtThePromptOnlyRemindsHowToLeave(t *testing.T) {
	term := openTerminal(t, newApp())
	term.waitFor(shellPrompt)
	term.ctrlC()
	term.waitFor("(type 'exit' to quit)\n" + shellPrompt)
	term.exit()
}

// The reminder used to follow a cancelled confirmation now and then, when its
// watcher looked after the command had already ended (todo I.19).
func TestCtrlCInAConfirmationOnlyCancelsTheCommand(t *testing.T) {
	a := newApp()
	a.newSpotify = func(ctx context.Context, out io.Writer, a *app) (*session.Spotify, error) {
		if a.confirm(ctx, out, "Go ahead?") {
			t.Error("Ctrl+C must not count as a yes")
		}
		return nil, errors.New("cancelled")
	}
	for range 50 { // it was a race: once proves nothing
		term := openTerminal(t, a)
		term.waitFor(shellPrompt)
		term.enter("login spotify")
		term.waitFor("[y/N]: ")
		term.ctrlC()
		term.waitFor(shellPrompt)
		if screen := term.exit(); strings.Contains(screen, "(type 'exit' to quit)") {
			t.Fatalf("the reminder followed a cancelled command:\n%s", screen)
		}
	}
}

package desktop

import (
	"context"
	"errors"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/CharlyCeballos/soundsync/internal/apihttp"
	"github.com/CharlyCeballos/soundsync/internal/config"
	"github.com/CharlyCeballos/soundsync/internal/consent"
	"github.com/CharlyCeballos/soundsync/internal/copier"
	"github.com/CharlyCeballos/soundsync/internal/fakeapi"
	"github.com/CharlyCeballos/soundsync/internal/i18n"
	"github.com/CharlyCeballos/soundsync/internal/quota"
	"github.com/CharlyCeballos/soundsync/internal/report"
	"github.com/CharlyCeballos/soundsync/internal/session"
	"github.com/CharlyCeballos/soundsync/internal/spotify"
	"github.com/CharlyCeballos/soundsync/internal/youtube"

	"golang.org/x/oauth2"
)

// host records what the backend asks of the GUI shell.
type host struct {
	mu       sync.Mutex
	events   []string
	payloads []any
	opened   []string
	focused  int
	savePath string // what the save dialog answers
	openPath string // what the open dialog answers
}

func (h *host) Emit(event string, data any) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.events = append(h.events, event)
	h.payloads = append(h.payloads, data)
}

func (h *host) OpenExternal(target string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.opened = append(h.opened, target)
	return nil
}

func (h *host) SaveFile(string, string) (string, error) { return h.savePath, nil }

func (h *host) OpenFile(string, string) (string, error) { return h.openPath, nil }

func (h *host) Focus() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.focused++
}

func (h *host) count(event string) int {
	h.mu.Lock()
	defer h.mu.Unlock()
	n := 0
	for _, e := range h.events {
		if e == event {
			n++
		}
	}
	return n
}

const validEnv = "SPOTIFY_CLIENT_ID=0123456789abcdef0123456789abcdef\n" +
	"GOOGLE_CLIENT_ID=123-abc.apps.googleusercontent.com\n" +
	"GOOGLE_CLIENT_SECRET=test-secret-not-a-real-one\n"

// clearEnv keeps the developer's real environment out of the config checks.
func clearEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{config.EnvSpotifyClientID, config.EnvSpotifyRedirectURI, config.EnvGoogleClientID, config.EnvGoogleClientSecret, config.EnvGoogleRedirectURI} {
		t.Setenv(k, "")
		os.Unsetenv(k)
	}
}

// fixture is a backend whose logins reach fake Spotify and YouTube APIs.
type fixture struct {
	app  *App
	host *host
	ch   *fakeapi.YouTube
	dir  string
}

func newFixture(t *testing.T, ch *fakeapi.YouTube) *fixture {
	t.Helper()
	clearEnv(t)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte(validEnv), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := consent.Remember(dir); err != nil {
		t.Fatal(err)
	}
	spSrv, ytSrv := httptest.NewServer(fakeapi.NewLibrary()), httptest.NewServer(ch)
	t.Cleanup(spSrv.Close)
	t.Cleanup(ytSrv.Close)
	h := &host{savePath: filepath.Join(dir, "report.csv")}
	app := New(h, Options{
		Version:   "dev",
		ConfigDir: dir,
		LoginSpotify: func(ctx, base context.Context, cfg config.Config, ui session.UI) (*session.Spotify, error) {
			if err := ui.Open("https://accounts.spotify.com/authorize?x=1"); err != nil {
				return nil, err
			}
			return &session.Spotify{Client: spotify.NewClient(spSrv.Client()).WithBaseURL(spSrv.URL), Me: spotify.User{ID: fakeapi.UserID, DisplayName: "Charly"}}, nil
		},
		LoginYouTube: func(ctx, base context.Context, cfg config.Config, ui session.UI) (*session.YouTube, error) {
			return &session.YouTube{
				Client:  youtube.NewClient(ytSrv.Client()).WithBaseURL(ytSrv.URL),
				Channel: youtube.Channel{ID: "UC1", Title: "Carlos Ceballos"},
				Token:   &oauth2.Token{AccessToken: "a", RefreshToken: "r"},
			}, nil
		},
		Now: func() time.Time { return time.Date(2026, 11, 2, 15, 30, 0, 0, time.UTC) },
	})
	return &fixture{app: app, host: h, ch: ch, dir: dir}
}

func (f *fixture) connect(t *testing.T) {
	t.Helper()
	if _, err := f.app.Accounts.ConnectSpotify(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := f.app.Accounts.ConnectYouTube(t.Context()); err != nil {
		t.Fatal(err)
	}
}

func TestFirstRunGates(t *testing.T) {
	clearEnv(t)
	dir := filepath.Join(t.TempDir(), "soundsync") // does not exist yet
	h := &host{}
	app := New(h, Options{ConfigDir: dir})

	st := app.Settings.Status()
	if st.PolicyAccepted || st.Config.Found || st.Config.OK || st.Config.File != filepath.Join(dir, ".env") {
		t.Fatalf("first run status = %+v", st)
	}
	if _, err := app.Accounts.ConnectSpotify(t.Context()); !errors.Is(err, ErrPolicyNotAccepted) {
		t.Fatalf("connect before consent: err = %v", err)
	}
	if err := app.Settings.AcceptPolicy(); err != nil || !consent.Accepted(dir) {
		t.Fatalf("accept: err=%v remembered=%v", err, consent.Accepted(dir))
	}
	if _, err := app.Accounts.ConnectSpotify(t.Context()); err == nil || !strings.Contains(err.Error(), "SPOTIFY_CLIENT_ID is required") {
		t.Fatalf("connect without config: err = %v", err)
	}

	if err := app.Settings.OpenConfigFile(); !errors.Is(err, ErrNoConfigFile) {
		t.Errorf("open before create: err = %v, want ErrNoConfigFile", err)
	}
	if err := app.Settings.CreateConfigFile(); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, ".env")); string(b) != config.Example {
		t.Error("the created file must be the example")
	}
	if len(h.opened) != 1 || h.opened[0] != filepath.Join(dir, ".env") {
		t.Errorf("opened %v, want the new .env itself", h.opened)
	}
	if err := app.Settings.OpenConfigFile(); err != nil || h.opened[len(h.opened)-1] != filepath.Join(dir, ".env") {
		t.Errorf("open the file: err=%v opened=%v, want the .env itself", err, h.opened)
	}
	if err := app.Settings.CreateConfigFile(); !errors.Is(err, ErrConfigExists) {
		t.Errorf("second create: err = %v, want ErrConfigExists", err)
	}
	st = app.Settings.Status()
	if !st.Config.Found || st.Config.OK || st.Config.Fields[0].State != "missing" || st.Config.Fields[1].State != "set" {
		t.Errorf("status after creating the file = %+v", st.Config)
	}
	for _, f := range st.Config.Fields {
		if strings.Contains(f.State, "GOCSPX") {
			t.Fatal("secrets never reach the frontend")
		}
	}
}

// A secret pasted short (todo P.4) shows as invalid on the setup screen and
// stops the login before any browser page opens.
func TestMalformedSecretBlocksLogin(t *testing.T) {
	f := newFixture(t, fakeapi.NewChannel())
	env := strings.Replace(validEnv, "test-secret-not-a-real-one", "GOCS", 1)
	if err := os.WriteFile(filepath.Join(f.dir, ".env"), []byte(env), 0o600); err != nil {
		t.Fatal(err)
	}
	st := f.app.Settings.Status().Config
	if st.OK || st.Fields[3].Name != config.EnvGoogleClientSecret || st.Fields[3].State != "invalid" {
		t.Errorf("config view = %+v", st)
	}
	if len(st.Problems) != 1 || !strings.Contains(st.Problems[0], "incomplete") || strings.Contains(st.Problems[0], "GOCS") {
		t.Errorf("problems = %q, want one that explains without echoing the secret", st.Problems)
	}
	if _, err := f.app.Accounts.ConnectSpotify(t.Context()); err == nil || !strings.Contains(err.Error(), "incomplete") {
		t.Errorf("connect with a malformed secret: err = %v", err)
	}
	if n := f.host.count(EventLoginURL); n != 0 {
		t.Errorf("%d login pages opened, want none", n)
	}
}

// A file that does not parse is still there: the app must offer to open it,
// not to create it, and never show what is inside (todo I.17).
func TestUnreadableConfigFileCanBeOpened(t *testing.T) {
	f := newFixture(t, fakeapi.NewChannel())
	path := filepath.Join(f.dir, ".env")
	if err := os.WriteFile(path, []byte("GOOGLE_CLIENT_SECRET=\"GOCSPX-unclosed\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	st := f.app.Settings.Status().Config
	if !st.Found || st.OK || len(st.Problems) != 1 || strings.Contains(st.Problems[0], "GOCSPX") {
		t.Errorf("config view = %+v", st)
	}
	if err := f.app.Settings.OpenConfigFile(); err != nil {
		t.Errorf("open: %v", err)
	}
}

func TestFullCopyFlow(t *testing.T) {
	f := newFixture(t, fakeapi.NewChannel())
	f.connect(t)
	if f.host.count(EventLoginURL) != 1 || f.host.focused != 2 {
		t.Errorf("login url events=%d focus=%d", f.host.count(EventLoginURL), f.host.focused)
	}

	pls, err := f.app.Accounts.Playlists(t.Context(), false)
	if err != nil || len(pls) != 3 || pls[2].Access != "followed" || pls[2].Tracks != -1 {
		t.Fatalf("playlists=%+v err=%v", pls, err)
	}

	dests, err := f.app.Copy.Resolve(t.Context(), []string{fakeapi.WayID, fakeapi.CoversID, fakeapi.WayID})
	if err != nil || len(dests) != 2 || dests[0].Kind != "existing" || dests[0].Target.Title != "The Way to My Favorite Part" {
		t.Fatalf("dests=%+v err=%v", dests, err)
	}

	plan, err := f.app.Copy.Plan(t.Context(), PlanRequest{Privacy: youtube.PrivacyPrivate})
	if err != nil {
		t.Fatal(err)
	}
	if plan.Phase != "planned" || plan.Units != 4*youtube.WriteUnits || plan.Changing != 2 {
		t.Fatalf("plan = %+v", plan)
	}
	if way := plan.Playlists[0]; way.Add != 2 || way.Skipped != 1 || len(way.Rows) != 3 || way.Rows[0].Status != report.ToAdd {
		t.Errorf("way = %+v", way)
	}
	if f.host.count(EventProgress) < 6 {
		t.Errorf("progress events = %d, want lookups and searches", f.host.count(EventProgress))
	}
	if c := f.ch.Counts(); c.ItemInserts != 0 {
		t.Fatal("planning must not write")
	}

	done, err := f.app.Copy.Write(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if done.Phase != "written" || done.Units != 0 || done.Changing != 0 || !done.Playlists[0].InSync || done.Playlists[0].Added != 2 {
		t.Fatalf("written = %+v", done)
	}
	if _, err := f.app.Copy.Write(t.Context()); !errors.Is(err, ErrAlreadyWritten) {
		t.Errorf("second write: err = %v", err)
	}
	if c := f.ch.Counts(); c.ItemInserts != 4 {
		t.Errorf("inserts = %d, want 4", c.ItemInserts)
	}

	path, err := f.app.Copy.SaveReport("CSV")
	if err != nil || path != f.host.savePath {
		t.Fatalf("save: path=%q err=%v", path, err)
	}
	if b, _ := os.ReadFile(path); !strings.Contains(string(b), "added") {
		t.Errorf("report = %s", b)
	}
	// The path reads as the user typed it: %q doubled Windows backslashes.
	if _, err := f.app.Copy.SaveReport("csv"); err == nil || !strings.Contains(err.Error(), `"`+path+`" already exists`) {
		t.Errorf("saving over a file: err = %v", err)
	}
}

func TestAdoptSameTitle(t *testing.T) {
	ch := fakeapi.NewChannel()
	ch.Playlists[1] = fakeapi.UnmarkedPlaylist("PLmine", "Covers", "my covers", 1)
	ch.Seed("PLmine", "otherV", "Some Other Song")
	f := newFixture(t, ch)
	f.connect(t)

	dests, err := f.app.Copy.Resolve(t.Context(), []string{fakeapi.CoversID})
	if err != nil || dests[0].Kind != "choose" || len(dests[0].Candidates) != 1 || dests[0].Candidates[0].Videos != 1 {
		t.Fatalf("dests=%+v err=%v", dests, err)
	}
	if _, err := f.app.Copy.Plan(t.Context(), PlanRequest{Privacy: youtube.PrivacyPrivate}); err == nil || !strings.Contains(err.Error(), "choose whether") {
		t.Fatalf("plan without an answer: err = %v", err)
	}
	if _, err := f.app.Copy.Plan(t.Context(), PlanRequest{Privacy: youtube.PrivacyPrivate, Adopt: map[string]string{fakeapi.CoversID: "PLway"}}); err == nil {
		t.Fatal("adopting a playlist that was not offered must fail")
	}
	plan, err := f.app.Copy.Plan(t.Context(), PlanRequest{Privacy: youtube.PrivacyPrivate, Adopt: map[string]string{fakeapi.CoversID: "PLmine"}})
	if err != nil || plan.Playlists[0].Kind != "adopt" || plan.Playlists[0].Remove != 0 {
		t.Fatalf("plan=%+v err=%v (an adopted playlist keeps its videos this time)", plan, err)
	}
	if _, err := f.app.Copy.Write(t.Context()); err != nil {
		t.Fatal(err)
	}
	if c := f.ch.Counts(); c.Updates != 1 || c.Inserts != 0 {
		t.Errorf("updates=%d inserts=%d, want the description updated and nothing created", c.Updates, c.Inserts)
	}
}

func TestCreateWhenTheUserSaysNew(t *testing.T) {
	ch := fakeapi.NewChannel()
	ch.Playlists[1] = fakeapi.UnmarkedPlaylist("PLmine", "Covers", "", 0)
	f := newFixture(t, ch)
	f.connect(t)
	if _, err := f.app.Copy.Resolve(t.Context(), []string{fakeapi.CoversID}); err != nil {
		t.Fatal(err)
	}
	plan, err := f.app.Copy.Plan(t.Context(), PlanRequest{Privacy: youtube.PrivacyUnlisted, Adopt: map[string]string{fakeapi.CoversID: ""}})
	if err != nil || plan.Playlists[0].Kind != "create" || plan.Playlists[0].Target.Title != "Covers" {
		t.Fatalf("plan=%+v err=%v", plan, err)
	}
	if _, err := f.app.Copy.Write(t.Context()); err != nil {
		t.Fatal(err)
	}
	if c := f.ch.Counts(); c.Inserts != 1 {
		t.Errorf("playlists created = %d, want 1", c.Inserts)
	}
}

// On real accounts the first video added to a playlist created a moment
// earlier got "409 alreadyExists" and the copy stopped with YouTube's raw
// text (todo I.14). A short refusal is retried; a lasting one is explained.
func TestNewPlaylistNotReadyYet(t *testing.T) {
	for _, c := range []struct {
		name      string
		refusals  int
		wantAll   bool // every planned video added
		wantError string
	}{
		{"ready after a moment", 1, true, ""},
		{"still not ready", 100, false, "YouTube was still getting the new playlist ready."},
	} {
		t.Run(c.name, func(t *testing.T) {
			ch := fakeapi.NewChannel()
			ch.Playlists[1] = fakeapi.UnmarkedPlaylist("PLmine", "Covers", "", 0)
			ch.NotReady = c.refusals
			f := newFixture(t, ch)
			f.connect(t)
			if _, err := f.app.Copy.Resolve(t.Context(), []string{fakeapi.CoversID}); err != nil {
				t.Fatal(err)
			}
			if _, err := f.app.Copy.Plan(t.Context(), PlanRequest{Privacy: youtube.PrivacyPrivate, Adopt: map[string]string{fakeapi.CoversID: ""}}); err != nil {
				t.Fatal(err)
			}
			run, err := f.app.Copy.Write(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			p := run.Playlists[0]
			if (p.Add > 0 && p.Added == p.Add) != c.wantAll || !strings.HasPrefix(p.Error, c.wantError) || !p.Ready {
				t.Errorf("added=%d of %d error=%q ready=%v, want all=%v and error %q", p.Added, p.Add, p.Error, p.Ready, c.wantAll, c.wantError)
			}
		})
	}
}

func TestResolveRejects(t *testing.T) {
	f := newFixture(t, fakeapi.NewChannel())
	if _, err := f.app.Copy.Resolve(t.Context(), []string{fakeapi.WayID}); !errors.Is(err, ErrSpotifyFirst) {
		t.Errorf("before connecting: err = %v", err)
	}
	f.connect(t)
	cases := map[string]string{fakeapi.FollowedID: "belongs to another user", "nope": "not in your Spotify library"}
	for id, want := range cases {
		if _, err := f.app.Copy.Resolve(t.Context(), []string{id}); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("Resolve(%s): err = %v, want %q", id, err, want)
		}
	}
	if _, err := f.app.Copy.Resolve(t.Context(), nil); !errors.Is(err, ErrNoSelection) {
		t.Errorf("empty selection: err = %v", err)
	}
	if _, err := f.app.Copy.Plan(t.Context(), PlanRequest{Privacy: "everyone"}); !errors.Is(err, ErrBadPrivacy) {
		t.Errorf("bad privacy: err = %v", err)
	}
	if _, err := f.app.Copy.Write(t.Context()); !errors.Is(err, ErrPlanFirst) {
		t.Errorf("write without a plan: err = %v", err)
	}
	if _, err := f.app.Copy.SaveReport("xml"); !errors.Is(err, ErrBadFormat) {
		t.Errorf("bad format: err = %v", err)
	}
}

func TestOneStepAtATime(t *testing.T) {
	f := newFixture(t, fakeapi.NewChannel())
	entered := make(chan struct{})
	f.app.st.opts.LoginSpotify = func(ctx, base context.Context, cfg config.Config, ui session.UI) (*session.Spotify, error) {
		close(entered)
		<-ctx.Done() // the user never finishes in the browser
		return nil, ctx.Err()
	}
	ctx, cancel := context.WithCancel(t.Context())
	errc := make(chan error, 1)
	go func() {
		_, err := f.app.Accounts.ConnectSpotify(ctx)
		errc <- err
	}()
	<-entered
	if _, err := f.app.Accounts.ConnectYouTube(t.Context()); !errors.Is(err, ErrBusy) {
		t.Errorf("second login while one waits: err = %v", err)
	}
	if err := f.app.Accounts.DisconnectYouTube(); !errors.Is(err, ErrBusy) {
		t.Errorf("disconnect while busy: err = %v", err)
	}
	cancel()
	if err := <-errc; !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled login: err = %v", err)
	}
	if _, err := f.app.Accounts.ConnectYouTube(t.Context()); err != nil {
		t.Errorf("after the cancel the next step runs: %v", err)
	}
}

func TestStopEndsTheRunningStep(t *testing.T) {
	f := newFixture(t, fakeapi.NewChannel())
	entered := make(chan struct{})
	f.app.st.opts.LoginSpotify = func(ctx, base context.Context, cfg config.Config, ui session.UI) (*session.Spotify, error) {
		close(entered)
		<-ctx.Done()
		return nil, ctx.Err()
	}
	errc := make(chan error, 1)
	go func() {
		_, err := f.app.Accounts.ConnectSpotify(t.Context())
		errc <- err
	}()
	<-entered
	f.app.Copy.Stop()
	if err := <-errc; !errors.Is(err, context.Canceled) {
		t.Fatalf("stopped step: err = %v", err)
	}
	f.app.Copy.Stop() // nothing running: a no-op
}

func TestCancelledPlanCannotBeWritten(t *testing.T) {
	f := newFixture(t, fakeapi.NewChannel())
	f.connect(t)
	if _, err := f.app.Copy.Resolve(t.Context(), []string{fakeapi.WayID}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	plan, err := f.app.Copy.Plan(ctx, PlanRequest{Privacy: youtube.PrivacyPrivate})
	if q := f.app.Copy.Quota(); err != nil || !plan.Cancelled || q.Searches != 0 {
		t.Fatalf("plan = %+v quota = %+v err = %v, want it cancelled with no search spent", plan, q, err)
	}
	if _, err := f.app.Copy.Write(t.Context()); err == nil {
		t.Error("an incomplete plan must not be written")
	}
	if plan, err := f.app.Copy.Plan(t.Context(), PlanRequest{Privacy: youtube.PrivacyPrivate}); err != nil || plan.Cancelled {
		t.Fatalf("planning again after a stop: plan=%+v err=%v", plan, err)
	}
	if _, err := f.app.Copy.Write(t.Context()); err != nil {
		t.Errorf("the complete plan writes: %v", err)
	}
	if _, err := f.app.Copy.Plan(t.Context(), PlanRequest{Privacy: youtube.PrivacyPrivate}); !errors.Is(err, ErrResolveFirst) {
		t.Errorf("planning after a write needs a fresh resolve: err = %v", err)
	}
}

// Google gives 100 searches a day, however many times the app is opened or
// the account connected. The count is there from the first screen.
func TestTodaysSearchesOutliveTheSession(t *testing.T) {
	f := newFixture(t, fakeapi.NewChannel())
	wantQuota := func(when string, searches int64, units func(int64) bool) {
		t.Helper()
		q := f.app.Copy.Quota()
		if q.Searches != searches || q.SearchesPerDay != 100 || !units(q.Units) || q.UnitsPerDay != 10000 {
			t.Errorf("%s: quota = %+v, want %d searches", when, q, searches)
		}
	}
	earlier := quota.NewMeter(f.dir) // another session, or the command line
	earlier.Add(500, 98)
	wantQuota("before any login", 98, func(units int64) bool { return units == 500 })
	if in := time.Until(time.UnixMilli(f.app.Copy.Quota().ResetsAt)); in <= 0 || in > 25*time.Hour {
		t.Errorf("the count starts over in %v, want it at the next midnight", in)
	}

	for range 2 { // the second time the searches are gone
		f.connect(t)
		if _, err := f.app.Copy.Resolve(t.Context(), []string{fakeapi.WayID, fakeapi.CoversID}); err != nil {
			t.Fatal(err)
		}
		plan, err := f.app.Copy.Plan(t.Context(), PlanRequest{Privacy: youtube.PrivacyPrivate})
		if err != nil {
			t.Fatal(err)
		}
		if waiting := plan.Playlists[0].Waiting + plan.Playlists[1].Waiting; waiting < 2 || !plan.SearchesExhausted {
			t.Errorf("plan = %+v, want songs waiting for tomorrow", plan)
		}
		wantQuota("after a search", 100, func(units int64) bool { return units > 500 })
	}
	if n := f.ch.Counts().Searches; n != 2 {
		t.Errorf("searches sent = %d, want the 2 the day had left", n)
	}

	earlier.Add(10000, 3) // retries can go past the limit
	wantQuota("past the limit", 100, func(units int64) bool { return units == 10000 })
}

func init() { apihttp.FirstWait = time.Millisecond }

// A search that keeps failing leaves what was found writable, as in the CLI
// and when the searches run out: searching again would spend the searches
// that worked (todo R.24). The rest waits for the next search.
func TestFailedSearchStillWritesWhatWasFound(t *testing.T) {
	ch := fakeapi.NewChannel()
	ch.FailSearch, ch.FailSearchStatus = 2, 500
	f := newFixture(t, ch)
	f.connect(t)
	if _, err := f.app.Copy.Resolve(t.Context(), []string{fakeapi.WayID}); err != nil {
		t.Fatal(err)
	}
	plan, err := f.app.Copy.Plan(t.Context(), PlanRequest{Privacy: youtube.PrivacyPrivate})
	if err != nil {
		t.Fatal(err)
	}
	if !plan.SearchStopped || plan.Error != "" || plan.Playlists[0].Waiting != 1 || plan.Playlists[0].Add != 1 {
		t.Fatalf("plan = %+v, want the search stop noted, one to add and one waiting", plan)
	}
	if _, err := f.app.Copy.Write(t.Context()); err != nil {
		t.Fatalf("writing what was found: %v", err)
	}
	if got := ch.Videos("PLway"); len(got) != 1 {
		t.Errorf("videos = %v, want the one found", got)
	}
}

func TestIncompletePlanErrorKeepsPhaseForRetry(t *testing.T) {
	ch := fakeapi.NewChannel()
	ch.FailItemsList = true // the playlist cannot be read: nothing is safe to write
	f := newFixture(t, ch)
	f.connect(t)
	if _, err := f.app.Copy.Resolve(t.Context(), []string{fakeapi.WayID, fakeapi.CoversID}); err != nil {
		t.Fatal(err)
	}
	plan, err := f.app.Copy.Plan(t.Context(), PlanRequest{Privacy: youtube.PrivacyPrivate})
	if err != nil {
		t.Fatal(err)
	}
	// A server error reads as one, translated, not as YouTube's raw JSON.
	if plan.Error != "YouTube had a problem on its side (error 500). Try again in a few minutes." {
		t.Fatalf("plan error = %q", plan.Error)
	}
	if _, err := f.app.Copy.Write(t.Context()); !errors.Is(err, ErrPlanIncomplete) {
		t.Fatalf("Write on incomplete plan: err = %v, want ErrPlanIncomplete", err)
	}
	// Phase must still allow planning again without forcing Resolve (R.3).
	ch.FailItemsList = false
	plan, err = f.app.Copy.Plan(t.Context(), PlanRequest{Privacy: youtube.PrivacyPrivate})
	if err != nil || plan.Error != "" {
		t.Fatalf("re-plan after ErrPlanIncomplete: plan=%+v err=%v", plan, err)
	}
	if _, err := f.app.Copy.Write(t.Context()); err != nil {
		t.Fatalf("Write after clean re-plan: %v", err)
	}
}

// YouTube's documented refusals read as what to fix, not as API codes.
func TestExplainYouTubeRefusals(t *testing.T) {
	for err, want := range map[error]string{
		&youtube.APIError{Status: 400, Reason: "invalidPlaylistSnippet"}: "names take 1 to 150 characters",
		&youtube.APIError{Status: 503, Reason: "backendError"}:           "(error 503)",
		copier.ErrSiblingQuota: "Another playlist reached YouTube's daily quota",
	} {
		if got := explain(fmt.Errorf("%q: %w", "Covers", err)); !strings.Contains(got, want) {
			t.Errorf("explain(%v) = %q, want %q in it", err, got, want)
		}
	}
}

func TestOpenURLAllowlist(t *testing.T) {
	f := newFixture(t, fakeapi.NewChannel())
	for link, ok := range map[string]bool{
		"https://open.spotify.com/playlist/x":                              true,
		"https://accounts.google.com/o/oauth2/auth?client_id=x":            true,
		"https://music.youtube.com/playlist?list=PL1":                      true,
		"https://github.com/CharlyCeballos/soundsync/blob/main/PRIVACY.md": true,
		"https://developer.spotify.com/dashboard":                          true,
		"https://console.cloud.google.com/auth/clients":                    true,
		"http://open.spotify.com/playlist/x":                               false,
		"https://open.spotify.com.evil.example/":                           false,
		"https://open.spotify.com@evil.example/":                           false,
		"https://github.com/CharlyCeballos/soundsync-evil":                 false,
		"file:///etc/passwd":                                               false,
		"javascript:alert(1)":                                              false,
	} {
		err := f.app.Settings.OpenURL(link)
		if (err == nil) != ok {
			t.Errorf("OpenURL(%q) err = %v, want allowed=%v", link, err, ok)
		}
	}
}

// Not parallel: youtube.RevokeURL is a package variable.
func TestDisconnectAndShutdownRevoke(t *testing.T) {
	rv := &fakeapi.Revoker{}
	srv := httptest.NewServer(rv)
	t.Cleanup(srv.Close)
	old := youtube.RevokeURL
	youtube.RevokeURL = srv.URL
	t.Cleanup(func() { youtube.RevokeURL = old })

	f := newFixture(t, fakeapi.NewChannel())
	f.connect(t)
	if err := f.app.Accounts.DisconnectYouTube(); err != nil {
		t.Fatal(err)
	}
	if f.app.Settings.Status().YouTube != nil || len(rv.Tokens()) != 1 {
		t.Fatalf("after disconnect: revoked %v", rv.Tokens())
	}
	f.connect(t)
	f.app.Shutdown()
	if got := rv.Tokens(); len(got) != 2 || got[1] != "r" {
		t.Errorf("revoked %v, want the second session revoked on shutdown", got)
	}
}

func TestLanguageSwitchDuringARun(t *testing.T) {
	t.Cleanup(func() { i18n.Set(i18n.EN) })
	f := newFixture(t, fakeapi.NewChannel())
	f.connect(t)
	if _, err := f.app.Copy.Resolve(t.Context(), []string{fakeapi.WayID, fakeapi.CoversID}); err != nil {
		t.Fatal(err)
	}
	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; ; i++ {
			select {
			case <-stop:
				return
			default:
				f.app.Settings.SetLanguage([]string{i18n.ES, i18n.EN}[i%2])
			}
		}
	}()
	_, err := f.app.Copy.Plan(t.Context(), PlanRequest{Privacy: youtube.PrivacyPrivate})
	close(stop)
	wg.Wait()
	if err != nil {
		t.Fatal(err)
	}
	if err := f.app.Settings.SetLanguage("fr"); err == nil {
		t.Error("unsupported language must fail")
	}
}

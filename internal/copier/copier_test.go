package copier

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/CharlyCeballos/soundsync/internal/apihttp"
	"github.com/CharlyCeballos/soundsync/internal/fakeapi"
	"github.com/CharlyCeballos/soundsync/internal/session"
	"github.com/CharlyCeballos/soundsync/internal/spotify"
	"github.com/CharlyCeballos/soundsync/internal/youtube"
)

// world is a fake Spotify library and YouTube channel, served for one test.
type world struct {
	sp *spotify.Client
	yt *session.YouTube
	ch *fakeapi.YouTube
}

func newWorld(t *testing.T, ch *fakeapi.YouTube) world {
	t.Helper()
	spSrv := httptest.NewServer(fakeapi.NewLibrary())
	ytSrv := httptest.NewServer(ch)
	t.Cleanup(spSrv.Close)
	t.Cleanup(ytSrv.Close)
	return world{
		sp: spotify.NewClient(spSrv.Client()).WithBaseURL(spSrv.URL),
		yt: &session.YouTube{Client: youtube.NewClient(ytSrv.Client()).WithBaseURL(ytSrv.URL), Channel: youtube.Channel{Title: "Carlos"}},
		ch: ch,
	}
}

// sources returns the library's own playlists, in the given order.
func (w world) sources(t *testing.T, ids ...string) []spotify.Playlist {
	t.Helper()
	all, err := w.sp.MyPlaylists(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var out []spotify.Playlist
	for _, id := range ids {
		for _, p := range all {
			if p.ID == id {
				out = append(out, p)
			}
		}
	}
	return out
}

// plan resolves, prepares, looks up and matches, as both front ends do.
func (w world) plan(t *testing.T, ctx context.Context, opts Options, budget *Budget, obs Observer, ids ...string) []*Job {
	t.Helper()
	pls, err := w.yt.Client.MyPlaylists(ctx)
	if err != nil {
		t.Fatal(err)
	}
	jobs, err := Prepare(ctx, w.sp, Resolve(pls, w.sources(t, ids...)), opts)
	if err != nil {
		t.Fatal(err)
	}
	LookUp(ctx, w.yt, jobs, obs)
	Match(ctx, w.yt, jobs, budget, obs)
	return jobs
}

// recorder collects events from concurrent jobs.
type recorder struct {
	mu     sync.Mutex
	events []Event
}

func (r *recorder) observe(e Event) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, e)
}

func (r *recorder) of(sourceID string) []Event {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []Event
	for _, e := range r.events {
		if e.SourceID == sourceID {
			out = append(out, e)
		}
	}
	return out
}

func TestResolveAndAdopt(t *testing.T) {
	srcs := []spotify.Playlist{{ID: fakeapi.WayID, Name: "The Way"}, {ID: fakeapi.CoversID, Name: "Covers"}, {ID: "new", Name: "Fresh"}}
	pls := []youtube.Playlist{
		{ID: "PLway", Title: "The Way", Description: "soundsync:spotify:" + fakeapi.WayID},
		{ID: "PLdup", Title: "The Way (old)", Description: "soundsync:spotify:" + fakeapi.WayID},
		{ID: "PLmine", Title: "Covers", Description: "my covers"},
	}
	dests := Resolve(pls, srcs)
	if d := dests[0]; d.Kind != Existing || d.Target.ID != "PLway" || len(d.Duplicates) != 1 || len(d.Candidates) != 0 {
		t.Errorf("marked: %+v", d)
	}
	if d := dests[1]; d.Kind != Create || len(d.Candidates) != 1 {
		t.Errorf("same title must wait for the user: %+v", d)
	}
	if d := dests[2]; d.Kind != Create || len(d.Candidates) != 0 {
		t.Errorf("nothing found: %+v", d)
	}

	if err := dests[1].Adopt("PLway"); !errors.Is(err, ErrNotACandidate) || dests[1].Kind != Create {
		t.Errorf("adopting a playlist that was not offered: err=%v kind=%v", err, dests[1].Kind)
	}
	if err := dests[1].Adopt("PLmine"); err != nil || dests[1].Kind != Adopt || dests[1].Target.Description != "my covers" {
		t.Errorf("adopt: err=%v dest=%+v", err, dests[1])
	}
	if dests[0].Cost() != 0 || dests[1].Cost() != youtube.WriteUnits {
		t.Error("only a new or adopted playlist costs a write")
	}
}

// YouTube allows 5,000 characters of description (playlists resource): an
// adoption whose description would pass it is refused before any write,
// never cut short (todo R.19).
func TestAdoptRefusesADescriptionWithNoRoomForTheMarker(t *testing.T) {
	long := strings.Repeat("é", youtube.MaxDescriptionLength-10)
	dests := Resolve([]youtube.Playlist{{ID: "PLmine", Title: "Covers", Description: long}},
		[]spotify.Playlist{{ID: fakeapi.CoversID, Name: "Covers"}})
	err := dests[0].Adopt("PLmine")
	if err == nil || !strings.Contains(err.Error(), "5000 characters") || dests[0].Kind != Create {
		t.Errorf("err = %v, kind = %v, want a refusal that leaves the destination as Create", err, dests[0].Kind)
	}

	fits := Resolve([]youtube.Playlist{{ID: "PLmine", Title: "Covers", Description: long[:len(long)/2]}},
		[]spotify.Playlist{{ID: fakeapi.CoversID, Name: "Covers"}})
	if err := fits[0].Adopt("PLmine"); err != nil {
		t.Errorf("a description with room must adopt: %v", err)
	}
}

func TestPlanWriteAndEvents(t *testing.T) {
	w := newWorld(t, fakeapi.NewChannel())
	rec := &recorder{}
	jobs := w.plan(t, t.Context(), Options{}, NewBudget(100, 0), rec.observe, fakeapi.WayID, fakeapi.CoversID)

	changing, units := Changing(jobs)
	if len(changing) != 2 || units != 4*youtube.WriteUnits {
		t.Fatalf("changing=%d units=%d, want 2 playlists and 4 inserts", len(changing), units)
	}
	Write(t.Context(), w.yt, changing, youtube.PrivacyPrivate, rec.observe)
	if err := FirstErr(jobs); err != nil {
		t.Fatal(err)
	}

	var steps []string
	for _, e := range rec.of(fakeapi.WayID) {
		steps = append(steps, string(e.Step)+":"+e.Title)
	}
	want := []string{"lookup:", "search:", "search:", "add:The Way", "add:Mac Miller - My Favorite Part (feat. Ariana Grande) & more"}
	if !slices.Equal(steps, want) {
		t.Errorf("events of one job, in order:\n got %v\nwant %v", steps, want)
	}
	for _, j := range jobs {
		if !j.InSync() || j.Added != 2 {
			t.Errorf("%s: in sync=%v added=%d", j.Source.Name, j.InSync(), j.Added)
		}
	}

	// A second Write on the same plan resumes after what was done: nothing twice.
	Write(t.Context(), w.yt, changing, youtube.PrivacyPrivate, nil)
	if c := w.ch.Counts(); c.ItemInserts != 4 {
		t.Errorf("item inserts = %d after writing twice, want 4", c.ItemInserts)
	}
}

func TestQuotaStopsTheOtherPlaylist(t *testing.T) {
	ch := fakeapi.NewChannel()
	ch.FailItemAt = 2 // the second insert, whichever playlist sends it, hits the quota
	w := newWorld(t, ch)
	jobs := w.plan(t, t.Context(), Options{}, NewBudget(100, 0), nil, fakeapi.WayID, fakeapi.CoversID)
	changing, _ := Changing(jobs)
	Write(t.Context(), w.yt, changing, youtube.PrivacyPrivate, nil)

	quota, sibling := 0, 0
	for _, j := range jobs {
		switch {
		case IsQuota(j.Err):
			quota++
		case errors.Is(j.Err, ErrSiblingQuota):
			sibling++
		}
	}
	// Both playlists may reach YouTube's refusal before the cancel lands; what
	// matters is that neither keeps writing and none reports a bare cancel.
	if quota < 1 || quota+sibling != 2 {
		t.Fatalf("quota=%d sibling=%d; errors: %v / %v", quota, sibling, jobs[0].Err, jobs[1].Err)
	}
	if err := FirstErr(jobs); !IsQuota(err) {
		t.Errorf("FirstErr = %v, want the quota error (the root cause)", err)
	}
}

func TestBudgetLeavesTracksWaiting(t *testing.T) {
	w := newWorld(t, fakeapi.NewChannel())
	budget := NewBudget(1, 0)
	jobs := w.plan(t, t.Context(), Options{}, budget, nil, fakeapi.CoversID)
	if j := jobs[0]; len(j.Matched) != 1 || j.Waiting != 1 || j.Plan.ExtraKnown {
		t.Errorf("matched=%d waiting=%d extraKnown=%v, want 1, 1 and extras not judged", len(j.Matched), j.Waiting, j.Plan.ExtraKnown)
	}
	if budget.Left() != 0 {
		t.Errorf("Left = %d, must never go below zero", budget.Left())
	}
	if NewBudget(5, 9).Left() != 0 {
		t.Error("more used than allowed still shows zero")
	}
}

func TestSearchQuotaWaitsInsteadOfFailing(t *testing.T) {
	ch := fakeapi.NewChannel()
	ch.FailSearch = 1
	w := newWorld(t, ch)
	budget := NewBudget(100, 0)
	jobs := w.plan(t, t.Context(), Options{}, budget, nil, fakeapi.CoversID)
	if !budget.GoogleSaidNo() || jobs[0].Err != nil || jobs[0].Waiting != 2 {
		t.Errorf("googleSaidNo=%v err=%v waiting=%d", budget.GoogleSaidNo(), jobs[0].Err, jobs[0].Waiting)
	}
}

func TestCancelledRunIsNotASiblingQuota(t *testing.T) {
	w := newWorld(t, fakeapi.NewChannel())
	ctx, cancel := context.WithCancel(t.Context())
	jobs := w.plan(t, ctx, Options{}, NewBudget(100, 0), nil, fakeapi.WayID, fakeapi.CoversID)
	cancel()
	changing, _ := Changing(jobs)
	Write(ctx, w.yt, changing, youtube.PrivacyPrivate, nil)
	for _, j := range jobs {
		if !errors.Is(j.Err, context.Canceled) || errors.Is(j.Err, ErrSiblingQuota) {
			t.Errorf("%s: err = %v, want context.Canceled", j.Source.Name, j.Err)
		}
	}
}

// The video on its way when the user stops reaches YouTube all the same: it
// must count as added, or the report denies a change that was made.
func TestStopCountsTheVideoOnItsWay(t *testing.T) {
	ch := fakeapi.NewChannel()
	w := newWorld(t, ch)
	ctx, stop := context.WithCancel(t.Context())
	jobs := w.plan(t, ctx, Options{}, NewBudget(100, 0), nil, fakeapi.CoversID)
	slow := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == "/playlistItems" {
			stop()
			time.Sleep(50 * time.Millisecond)
		}
		ch.ServeHTTP(rw, r)
	}))
	t.Cleanup(slow.Close)
	w.yt.Client.WithBaseURL(slow.URL)

	Write(ctx, w.yt, jobs, youtube.PrivacyPrivate, nil)
	j := jobs[0]
	if onYouTube := len(ch.Videos(j.Target.ID)); j.Added != 1 || onYouTube != 1 || !errors.Is(j.Err, context.Canceled) {
		t.Errorf("reported %d added, YouTube has %d, err = %v; want 1, 1 and a stop", j.Added, onYouTube, j.Err)
	}
}

func TestMaxItemsCapsTheTracks(t *testing.T) {
	w := newWorld(t, fakeapi.NewChannel())
	jobs := w.plan(t, t.Context(), Options{MaxItems: 1}, NewBudget(100, 0), nil, fakeapi.CoversID)
	if j := jobs[0]; !j.Capped || j.Complete || len(j.Tracks) != 1 || len(j.Plan.ToAdd) != 1 {
		t.Errorf("capped=%v complete=%v tracks=%d toAdd=%d", j.Capped, j.Complete, len(j.Tracks), len(j.Plan.ToAdd))
	}
}

func TestRefusedVideoSkipsAndContinues(t *testing.T) {
	ch := fakeapi.NewChannel()
	ch.RefuseVideo = map[string]bool{"topicV": true} // first track of "The Way"
	w := newWorld(t, ch)
	rec := &recorder{}
	jobs := w.plan(t, t.Context(), Options{}, NewBudget(100, 0), rec.observe, fakeapi.WayID)
	changing, _ := Changing(jobs)
	Write(t.Context(), w.yt, changing, youtube.PrivacyPrivate, rec.observe)

	j := jobs[0]
	if j.Err != nil {
		t.Fatalf("per-video refusal must not stop the playlist: %v", j.Err)
	}
	if j.Added != 1 || len(j.Failed) != 1 || j.InSync() {
		t.Errorf("added=%d failed=%d inSync=%v, want 1, 1 and false", j.Added, len(j.Failed), j.InSync())
	}
	if vids := w.ch.Videos("PLway"); !slices.Equal(vids, []string{"firstV"}) {
		t.Errorf("videos in playlist = %v, want [firstV]", vids)
	}
	var writeSteps []Step
	for _, e := range rec.of(fakeapi.WayID) {
		if e.Step == StepAdd || e.Step == StepAddFailed {
			writeSteps = append(writeSteps, e.Step)
		}
	}
	if !slices.Equal(writeSteps, []Step{StepAddFailed, StepAdd}) {
		t.Errorf("write steps = %v, want [add_failed add]", writeSteps)
	}

	// Re-calling Write on the same job must not retry the refused video or duplicate v2.
	Write(t.Context(), w.yt, changing, youtube.PrivacyPrivate, nil)
	if c := w.ch.Counts(); c.ItemInserts != 2 {
		t.Errorf("item inserts after second Write = %d, want 2", c.ItemInserts)
	}
}

func TestIsVideoRefusedRejectsPlaylistAndAuthErrors(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want bool
	}{
		{&youtube.APIError{Status: 404, Reason: "videoNotFound"}, true},
		{&youtube.APIError{Status: 403, Reason: "videoForbidden"}, true},
		{&youtube.APIError{Status: 404, Reason: "playlistNotFound"}, false},
		{&youtube.APIError{Status: 403, Reason: "quotaExceeded"}, false},
		{&youtube.APIError{Status: 403, Reason: "forbidden"}, false},
		{&youtube.APIError{Status: 403, Reason: "playlistItemsNotAccessible"}, false},
		{errors.New("network"), false},
	} {
		if got := IsVideoRefused(tc.err); got != tc.want {
			t.Errorf("IsVideoRefused(%v) = %v, want %v", tc.err, got, tc.want)
		}
	}
}

func init() { apihttp.FirstWait = time.Millisecond }

// A search that keeps failing leaves the run with what was found before it.
func TestKeepFoundWritesWhatWasMatchedBeforeTheFailure(t *testing.T) {
	ch := fakeapi.NewChannel()
	ch.FailSearch, ch.FailSearchStatus = 2, http.StatusInternalServerError
	w := newWorld(t, ch)
	ch.Seed("PLcov", "old", "Not in Spotify")
	jobs := w.plan(t, t.Context(), Options{}, NewBudget(100, 0), nil, fakeapi.CoversID)
	j := jobs[0]
	if j.Err == nil || len(j.Matched) != 1 {
		t.Fatalf("err=%v matched=%d, want a failed search after one match", j.Err, len(j.Matched))
	}
	if got := w.yt.Client.SearchesUsed(); got != 4 {
		t.Errorf("searches used = %d, want 4: one fine, one sent three times", got)
	}

	if err := KeepFound(jobs); err == nil || j.Err != nil || j.Waiting != 1 {
		t.Fatalf("KeepFound = %v, job err=%v waiting=%d, want the failure and one track waiting", err, j.Err, j.Waiting)
	}
	Write(t.Context(), w.yt, jobs, youtube.PrivacyPrivate, nil)
	if got := ch.Videos("PLcov"); !slices.Equal(got, []string{"old", "hallV"}) || j.InSync() {
		t.Errorf("videos=%v in sync=%v, want the match added and nothing removed", got, j.InSync())
	}
}

// A video that sits twice in a Soundsync playlist loses its later copy, at
// one write each, and the playlist ends in sync (todo R.21).
func TestWriteRemovesRepeatedCopies(t *testing.T) {
	ch := fakeapi.NewChannel()
	w := newWorld(t, ch)
	ch.Seed("PLcov", "hallV", "Hallelujah", "hurtV", "Hurt", "hallV", "Hallelujah")
	jobs := w.plan(t, t.Context(), Options{}, NewBudget(100, 0), nil, fakeapi.CoversID)
	j := jobs[0]
	if len(j.Plan.Duplicates) != 1 || len(j.Plan.ToAdd) != 0 || !j.HasWrites() || j.Cost() != youtube.WriteUnits {
		t.Fatalf("plan = %+v cost = %d, want one repeat to remove", j.Plan, j.Cost())
	}
	Write(t.Context(), w.yt, jobs, youtube.PrivacyPrivate, nil)
	if got := ch.Videos("PLcov"); !slices.Equal(got, []string{"hallV", "hurtV"}) || j.Removed != 1 || !j.InSync() {
		t.Errorf("videos=%v removed=%d in sync=%v, want the first copy kept", got, j.Removed, j.InSync())
	}
}

// Adopting combines (planV1 §5): the user's own playlist keeps its repeats
// this time, like its other videos.
func TestAdoptKeepsTheUsersRepeats(t *testing.T) {
	ch := fakeapi.NewChannel()
	ch.Playlists = []map[string]any{fakeapi.UnmarkedPlaylist("PLmine", "Covers", "my covers", 2)}
	ch.Seed("PLmine", "hallV", "Hallelujah", "hallV", "Hallelujah")
	w := newWorld(t, ch)
	pls, err := w.yt.Client.MyPlaylists(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	dests := Resolve(pls, w.sources(t, fakeapi.CoversID))
	if err := dests[0].Adopt("PLmine"); err != nil {
		t.Fatal(err)
	}
	jobs, err := Prepare(t.Context(), w.sp, dests, Options{})
	if err != nil {
		t.Fatal(err)
	}
	LookUp(t.Context(), w.yt, jobs, nil)
	Match(t.Context(), w.yt, jobs, NewBudget(100, 0), nil)
	if p := jobs[0].Plan; len(p.Duplicates) != 0 || len(p.ToRemove()) != 0 {
		t.Errorf("adopting must not remove anything: %+v", p)
	}
}

// todo R.20: the plan needs the length of a video that only shares the
// track's title, to tell the user's own pick from another song.
func TestPlanTellsTheUsersPickByItsLength(t *testing.T) {
	for length, kept := range map[string]int{"PT3M36S": 1, "PT6M13S": 0} { // Hurt lasts 3:38
		ch := fakeapi.NewChannel()
		ch.Seed("PLcov", "hallV", "Hallelujah", "loose", "Hurt (audio)")
		ch.Lengths["loose"] = length
		p := newWorld(t, ch).plan(t, t.Context(), Options{}, NewBudget(100, 0), nil, fakeapi.CoversID)[0].Plan
		if len(p.Replaced) != kept || len(p.ToAdd) != 1-kept || len(p.Extra) != 1-kept {
			t.Errorf("%s: plan = %+v, want %d kept", length, p, kept)
		}
	}
}

// A video removed by hand between the plan and the write answers 404 on
// delete: same outcome, so the run goes on and ends in sync.
func TestWriteTreatsAnItemAlreadyGoneAsRemoved(t *testing.T) {
	ch := fakeapi.NewChannel()
	w := newWorld(t, ch)
	ch.Seed("PLcov", "hallV", "Hallelujah", "hurtV", "Hurt", "junkV", "Not in Spotify")
	jobs := w.plan(t, t.Context(), Options{}, NewBudget(100, 0), nil, fakeapi.CoversID)
	ch.Items["PLcov"] = ch.Items["PLcov"][:2] // the user deletes junkV on YouTube meanwhile
	Write(t.Context(), w.yt, jobs, youtube.PrivacyPrivate, nil)
	if j := jobs[0]; j.Err != nil || j.Removed != 1 || !j.InSync() {
		t.Errorf("err=%v removed=%d in sync=%v, want the 404 taken as removed", j.Err, j.Removed, j.InSync())
	}
}

// A playlist that cannot be read stops its job before any search or write:
// without its contents, nothing is known to be missing or extra.
func TestLookUpFailureStopsTheJob(t *testing.T) {
	ch := fakeapi.NewChannel()
	ch.FailItemsList = true
	w := newWorld(t, ch)
	jobs := w.plan(t, t.Context(), Options{}, NewBudget(100, 0), nil, fakeapi.CoversID)
	if jobs[0].Err == nil || ch.Counts().Searches != 0 {
		t.Fatalf("err=%v searches=%d, want a stop before searching", jobs[0].Err, ch.Counts().Searches)
	}
	Write(t.Context(), w.yt, jobs, youtube.PrivacyPrivate, nil)
	if c := ch.Counts(); c.ItemInserts != 0 || c.Deletes != 0 {
		t.Errorf("counts = %+v, want no writes", c)
	}
}

func TestKeepFoundLeavesOtherStopsAlone(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	w := newWorld(t, fakeapi.NewChannel())
	pls, err := w.yt.Client.MyPlaylists(ctx)
	if err != nil {
		t.Fatal(err)
	}
	jobs, err := Prepare(ctx, w.sp, Resolve(pls, w.sources(t, fakeapi.CoversID)), Options{})
	if err != nil {
		t.Fatal(err)
	}
	LookUp(ctx, w.yt, jobs, nil)
	cancel()
	Match(ctx, w.yt, jobs, NewBudget(100, 0), nil)
	if err := KeepFound(jobs); err != nil || !errors.Is(jobs[0].Err, context.Canceled) {
		t.Errorf("KeepFound = %v, job err = %v, want the user's stop kept", err, jobs[0].Err)
	}
}

// A playlist Soundsync has to create, and one of the user's it adopts: both
// end up with the marker, and only the new one takes the chosen privacy.
func TestWriteGetsTheDestinationReady(t *testing.T) {
	ch := fakeapi.NewChannel()
	ch.Playlists = []map[string]any{fakeapi.UnmarkedPlaylist("PLmine", "Covers", "my covers", 0)}
	w := newWorld(t, ch)
	pls, err := w.yt.Client.MyPlaylists(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	dests := Resolve(pls, w.sources(t, fakeapi.WayID, fakeapi.CoversID))
	if err := dests[1].Adopt("PLmine"); err != nil {
		t.Fatal(err)
	}
	jobs, err := Prepare(t.Context(), w.sp, dests, Options{})
	if err != nil {
		t.Fatal(err)
	}
	rec := &recorder{}
	LookUp(t.Context(), w.yt, jobs, nil)
	Match(t.Context(), w.yt, jobs, NewBudget(100, 0), nil)
	if title := jobs[0].Title(); title != jobs[0].Source.Name {
		t.Errorf("title before creating it = %q, want the Spotify name", title)
	}
	Write(t.Context(), w.yt, jobs, youtube.PrivacyUnlisted, rec.observe)
	if err := FirstErr(jobs); err != nil {
		t.Fatal(err)
	}
	if created, marked := rec.of(fakeapi.WayID)[0].Step, rec.of(fakeapi.CoversID)[0].Step; created != StepCreate || marked != StepMark {
		t.Errorf("first steps = %s and %s, want create and mark", created, marked)
	}

	pls, err = w.yt.Client.MyPlaylists(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for i, d := range Resolve(pls, w.sources(t, fakeapi.WayID, fakeapi.CoversID)) {
		if d.Kind != Existing || d.Target.ID != jobs[i].Target.ID {
			t.Errorf("%s: the next run does not find its playlist: %+v", d.Source.Name, d)
		}
		if n := len(ch.Videos(d.Target.ID)); n != 2 {
			t.Errorf("%s: %d videos, want 2", d.Source.Name, n)
		}
	}
	if desc := jobs[1].Target.Description; !strings.HasPrefix(desc, "my covers") {
		t.Errorf("adopting changed the user's description: %q", desc)
	}
}

// Todo 2.16: what was found in this session is not searched again, even if
// nothing was written.
func TestASecondRunInTheSessionSearchesNothing(t *testing.T) {
	w := newWorld(t, fakeapi.NewChannel())
	w.plan(t, t.Context(), Options{}, NewBudget(100, 0), nil, fakeapi.CoversID)
	before := w.ch.Counts().Searches

	jobs := w.plan(t, t.Context(), Options{}, NewBudget(100, 0), nil, fakeapi.CoversID)
	if known, searches, running := Searches(jobs); known != 2 || searches != 0 || running != 1 {
		t.Errorf("known=%d searches=%d running=%d, want 2, 0, 1", known, searches, running)
	}
	if n := w.ch.Counts().Searches - before; n != 0 || len(jobs[0].Plan.ToAdd) != 2 {
		t.Errorf("%d searches again, %d to add", n, len(jobs[0].Plan.ToAdd))
	}
	jobs[0].Err = errors.New("stopped")
	if _, _, running := Searches(jobs); running != 0 {
		t.Error("a stopped job does not count as running")
	}
}

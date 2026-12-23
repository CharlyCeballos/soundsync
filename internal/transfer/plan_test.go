package transfer

import (
	"testing"
	"time"

	"github.com/CharlyCeballos/soundsync/internal/spotify"
	"github.com/CharlyCeballos/soundsync/internal/youtube"
)

func m(pos int, videoID string) Matched {
	return named(pos, videoID, "t")
}

func named(pos int, videoID, track string, artists ...string) Matched {
	return Matched{
		Entry: spotify.Entry{Position: pos, Track: spotify.Track{Name: track, Artists: artists}},
		Video: youtube.Video{ID: videoID},
		Found: videoID != "",
	}
}

// in builds playlist items; each item ID is "i" + its video ID and position.
func in(videoIDs ...string) []youtube.Item {
	var out []youtube.Item
	for i, id := range videoIDs {
		out = append(out, youtube.Item{ID: "i" + id + string(rune('0'+i)), VideoID: id, Title: "video " + id})
	}
	return out
}

func ids(ms []Matched) []string {
	var out []string
	for _, x := range ms {
		out = append(out, x.Video.ID)
	}
	return out
}

func videoIDs(items []youtube.Item) []string {
	var out []string
	for _, it := range items {
		out = append(out, it.VideoID)
	}
	return out
}

func eq(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestBuildPlanNewPlaylist(t *testing.T) {
	p := BuildPlan([]Matched{m(1, "A"), m(2, ""), m(3, "B"), m(4, "A")}, nil, nil, true)
	if !eq(ids(p.ToAdd), []string{"A", "B"}) {
		t.Errorf("ToAdd = %v, want [A B] in Spotify order", ids(p.ToAdd))
	}
	if len(p.Unmatched) != 1 || p.Unmatched[0].Entry.Position != 2 {
		t.Errorf("Unmatched = %+v", p.Unmatched)
	}
	if len(p.SameVideo) != 1 || p.SameVideo[0].Entry.Position != 4 {
		t.Errorf("SameVideo = %+v (two tracks matching one video = one item)", p.SameVideo)
	}
	if p.InSync() {
		t.Error("new playlist cannot be in sync")
	}
}

func TestBuildPlanAppendsOnlyMissing(t *testing.T) {
	p := BuildPlan([]Matched{m(1, "A"), m(2, "B"), m(3, "C")}, in("B", "A"), nil, true)
	if !eq(ids(p.ToAdd), []string{"C"}) || !eq(ids(p.Present), []string{"A", "B"}) {
		t.Errorf("ToAdd=%v Present=%v", ids(p.ToAdd), ids(p.Present))
	}
}

func TestBuildPlanSameSetDifferentOrderIsInSync(t *testing.T) {
	p := BuildPlan([]Matched{m(1, "A"), m(2, "B")}, in("B", "A"), nil, true)
	if !p.InSync() {
		t.Errorf("same set in another order must be in sync: %+v", p)
	}
}

func TestBuildPlanExtraOnlyWhenComplete(t *testing.T) {
	existing := in("A", "X", "X")
	p := BuildPlan([]Matched{m(1, "A")}, existing, nil, true)
	// Both copies of X go: each removal is one playlist item.
	if !eq(videoIDs(p.Extra), []string{"X", "X"}) || p.Extra[0].ID == p.Extra[1].ID || p.InSync() {
		t.Errorf("Extra = %+v, InSync = %v", p.Extra, p.InSync())
	}
	partial := BuildPlan([]Matched{m(1, "A")}, existing, nil, false)
	if partial.Extra != nil || partial.ExtraKnown || partial.InSync() {
		t.Errorf("partial run must not judge extras: %+v", partial)
	}
}

// A video that stays but sits in the playlist more than once keeps its first
// copy; the later ones are removed (todo R.21). Repeats are judged by the
// playlist alone, so a partial run removes them too.
func TestBuildPlanRemovesRepeatedCopies(t *testing.T) {
	existing := in("A", "B", "A", "A")
	p := BuildPlan([]Matched{m(1, "A"), m(2, "B")}, existing, nil, true)
	if len(p.Duplicates) != 2 || p.Duplicates[0].ID != existing[2].ID || p.Duplicates[1].ID != existing[3].ID {
		t.Errorf("Duplicates = %+v, want the 2nd and 3rd copies of A", p.Duplicates)
	}
	if len(p.Extra) != 0 || len(p.ToAdd) != 0 || p.InSync() {
		t.Errorf("plan = %+v, InSync = %v", p, p.InSync())
	}
	if got := p.ToRemove(); len(got) != 2 || got[0].ID != existing[2].ID {
		t.Errorf("ToRemove = %+v", got)
	}

	partial := BuildPlan([]Matched{m(1, "A")}, existing, nil, false)
	if len(partial.Duplicates) != 2 || partial.Extra != nil {
		t.Errorf("partial run: Duplicates = %+v, Extra = %+v", partial.Duplicates, partial.Extra)
	}

	// Removing every copy of an extra video is enough: none is also a repeat.
	extra := BuildPlan([]Matched{m(1, "A")}, in("A", "X", "X"), nil, true)
	if len(extra.Duplicates) != 0 || len(extra.ToRemove()) != 2 {
		t.Errorf("extra copies: Duplicates = %+v, ToRemove = %+v", extra.Duplicates, extra.ToRemove())
	}
}

// The user's replacement (2.17) kept twice also keeps one copy only.
func TestBuildPlanRemovesRepeatedReplacement(t *testing.T) {
	existing := []youtube.Item{
		{ID: "i1", VideoID: "topic", Title: "Mentiras", Channel: "Some Singer - Topic"},
		{ID: "i2", VideoID: "topic", Title: "Mentiras", Channel: "Some Singer - Topic"},
	}
	p := BuildPlan([]Matched{named(1, "clip", "Mentiras", "Some Singer")}, existing, nil, true)
	if len(p.Replaced) != 1 || p.Replaced[0].Item.ID != "i1" || len(p.ToAdd) != 0 || len(p.Extra) != 0 {
		t.Errorf("plan = %+v", p)
	}
	if len(p.Duplicates) != 1 || p.Duplicates[0].ID != "i2" {
		t.Errorf("Duplicates = %+v, want the second copy", p.Duplicates)
	}
}

// The author swapped the clip matched for "Mentiras" for its Topic upload by
// hand (todo 2.17): keep the Topic, do not add the clip back, remove nothing.
func TestBuildPlanKeepsManualReplacement(t *testing.T) {
	existing := []youtube.Item{
		{ID: "i1", VideoID: "hall", Title: "Hallelujah"},
		{ID: "i2", VideoID: "topic", Title: "Mentiras", Channel: "Some Singer - Topic"},
		{ID: "i3", VideoID: "junk", Title: "Something else entirely"},
	}
	matched := []Matched{
		named(1, "hall", "Hallelujah"),
		named(2, "clip", "Mentiras (feat. Someone)", "Some Singer"),
	}
	p := BuildPlan(matched, existing, nil, true)
	if len(p.ToAdd) != 0 {
		t.Errorf("ToAdd = %v, the clip must not come back", ids(p.ToAdd))
	}
	if len(p.Replaced) != 1 || p.Replaced[0].Item.VideoID != "topic" || p.Replaced[0].Video.ID != "clip" {
		t.Errorf("Replaced = %+v", p.Replaced)
	}
	if !eq(videoIDs(p.Extra), []string{"junk"}) {
		t.Errorf("Extra = %v, want only the unrelated video", videoIDs(p.Extra))
	}
}

// todo R.20: a title that contains the track's name can be another song. It
// is the user's own pick only if it names an artist or lasts the same.
func TestBuildPlanReplacementNeedsArtistOrLength(t *testing.T) {
	hello := named(1, "clip", "Hello", "Adele", "Someone Else")
	hello.Entry.Track.DurationMS = 295_000
	for _, tc := range []struct {
		name   string
		item   youtube.Item
		length time.Duration
		kept   bool
	}{
		{"another song", youtube.Item{Title: "The Beatles - Hello, Goodbye", Channel: "The Beatles"}, 207 * time.Second, false},
		{"length unknown", youtube.Item{Title: "Hello"}, 0, false},
		{"artist in the title", youtube.Item{Title: "ADELE - Hello (Live)"}, 320 * time.Second, true},
		{"artist in the channel", youtube.Item{Title: "Hello", Channel: "AdeleVEVO"}, 367 * time.Second, true},
		{"second artist", youtube.Item{Title: "Hello", Channel: "Someone Else - Topic"}, 0, true},
		{"same length", youtube.Item{Title: "Hello (audio)", Channel: "Some Uploader"}, 293 * time.Second, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.item.ID, tc.item.VideoID = "i1", "loose"
			p := BuildPlan([]Matched{hello}, []youtube.Item{tc.item}, map[string]time.Duration{"loose": tc.length}, true)
			if tc.kept && (len(p.Replaced) != 1 || len(p.ToAdd) != 0 || len(p.Extra) != 0) {
				t.Errorf("plan = %+v, want the user's video kept", p)
			}
			if !tc.kept && (len(p.Replaced) != 0 || !eq(ids(p.ToAdd), []string{"clip"}) || !eq(videoIDs(p.Extra), []string{"loose"})) {
				t.Errorf("plan = %+v, want the match added and the other song removed", p)
			}
		})
	}
}

func TestBuildPlanReplacementNeedsAMeaningfulName(t *testing.T) {
	existing := []youtube.Item{{ID: "i1", VideoID: "x", Title: "OK Go - Here It Goes Again"}}
	p := BuildPlan([]Matched{named(1, "ok", "Ok", "OK Go")}, existing, nil, true)
	if len(p.Replaced) != 0 || !eq(ids(p.ToAdd), []string{"ok"}) || len(p.Extra) != 1 {
		t.Errorf("a 2-letter name must not claim a video: %+v", p)
	}
}

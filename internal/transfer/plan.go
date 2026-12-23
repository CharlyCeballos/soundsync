package transfer

import (
	"slices"
	"time"

	"github.com/CharlyCeballos/soundsync/internal/match"
	"github.com/CharlyCeballos/soundsync/internal/spotify"
	"github.com/CharlyCeballos/soundsync/internal/youtube"
)

// Matched is one Spotify track with the YouTube video chosen for it.
type Matched struct {
	Entry  spotify.Entry
	Video  youtube.Video
	Reason match.Reason
	Found  bool // false: the search returned nothing usable
}

// Replacement is a video the user put in the playlist in place of the one
// Soundsync matched for a track (todo 2.17): it is kept and the match is
// not added.
type Replacement struct {
	Matched
	Item youtube.Item
}

// Plan is the diff between the matched Spotify tracks (S) and the videos
// already in the YouTube playlist (Y), following planV1 §6.2.
type Plan struct {
	ToAdd      []Matched      // videos in S but not in Y, Spotify order, each once
	Present    []Matched      // already in Y: no write
	Replaced   []Replacement  // the user swapped the match for another video: no write
	SameVideo  []Matched      // matched a video an earlier track already uses
	Unmatched  []Matched      // no search result: skip and report
	Extra      []youtube.Item // in Y, not in S and not a replacement: to remove (todo 2.5)
	ExtraKnown bool           // false when only part of the playlist was matched
	Duplicates []youtube.Item // later copies of a video that stays: to remove (todo R.21)
}

// InSync reports whether S equals Y as sets, so nothing needs writing.
// Order is ignored on purpose (planV1 §4: never reorder an equal set).
func (p Plan) InSync() bool {
	return len(p.ToAdd) == 0 && p.ExtraKnown && len(p.Extra) == 0 && len(p.Duplicates) == 0
}

// ToRemove is every playlist item to delete, in the order they are deleted:
// the extra videos, then the repeated copies.
func (p Plan) ToRemove() []youtube.Item { return slices.Concat(p.Extra, p.Duplicates) }

// BuildPlan computes the diff. lengths has the videos of CandidateVideos.
// complete says whether matched covers the whole Spotify playlist; if not,
// Y's extra videos cannot be judged.
//
// A track whose match is missing from Y, while Y holds an unmatched video
// that standsFor it, is taken as a manual correction by the user: that
// video stays and the match is not added back.
func BuildPlan(matched []Matched, existing []youtube.Item, lengths map[string]time.Duration, complete bool) Plan {
	inY := make(map[string]bool, len(existing))
	for _, it := range existing {
		inY[it.VideoID] = true
	}

	var p Plan
	var missing []Matched
	inS := map[string]bool{}
	for _, m := range matched {
		switch {
		case !m.Found:
			p.Unmatched = append(p.Unmatched, m)
		case inS[m.Video.ID]:
			p.SameVideo = append(p.SameVideo, m)
		case inY[m.Video.ID]:
			inS[m.Video.ID] = true
			p.Present = append(p.Present, m)
		default:
			inS[m.Video.ID] = true
			missing = append(missing, m)
		}
	}

	var loose []youtube.Item // in Y but matched by no track
	for _, it := range existing {
		if !inS[it.VideoID] {
			loose = append(loose, it)
		}
	}
	kept := map[string]bool{} // video IDs kept as the user's replacements
	for _, m := range missing {
		i := slices.IndexFunc(loose, func(it youtube.Item) bool {
			return !kept[it.VideoID] && standsFor(m.Entry.Track, it, lengths[it.VideoID])
		})
		if i < 0 {
			p.ToAdd = append(p.ToAdd, m)
			continue
		}
		kept[loose[i].VideoID] = true
		p.Replaced = append(p.Replaced, Replacement{Matched: m, Item: loose[i]})
	}

	p.ExtraKnown = complete
	if complete {
		for _, it := range loose {
			if !kept[it.VideoID] {
				p.Extra = append(p.Extra, it)
			}
		}
	}
	p.Duplicates = repeats(existing, p.Extra)
	return p
}

// repeats lists the copies after the first of each video in the playlist,
// leaving out the items already removed as extra.
func repeats(existing, extra []youtube.Item) []youtube.Item {
	removed := make(map[string]bool, len(extra))
	for _, it := range extra {
		removed[it.ID] = true
	}
	var out []youtube.Item
	seen := map[string]bool{}
	for _, it := range existing {
		switch {
		case removed[it.ID]:
		case seen[it.VideoID]:
			out = append(out, it)
		default:
			seen[it.VideoID] = true
		}
	}
	return out
}

// standsFor: the video can be the user's own pick for the track. Sharing the
// title is not enough, "Hello Goodbye" contains "Hello" (todo R.20): it must
// also name one of the artists or last as long as the track.
func standsFor(t spotify.Track, it youtube.Item, length time.Duration) bool {
	return sharesTitle(t, it) &&
		(match.SameLength(t.DurationMS, length) || slices.ContainsFunc(t.Artists, func(artist string) bool { return namesArtist(it, artist) }))
}

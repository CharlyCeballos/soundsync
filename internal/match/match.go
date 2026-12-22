package match

import (
	"strings"

	"github.com/CharlyCeballos/soundsync/internal/spotify"
	"github.com/CharlyCeballos/soundsync/internal/youtube"
)

// SearchResults is how many results to request per track: search.list costs
// the same for 1 or 50. The artist's own Topic is looked for in all of them
// (OwnTopics, with a length check); the classic ranking (Pick) only looks
// at the first TopResults, because deeper results are often other songs,
// covers or live versions (todo 2.18, measured on real searches).
const (
	SearchResults = 50
	TopResults    = 5
)

// Reason explains why a video was chosen.
type Reason string

const (
	ReasonTopic Reason = "topic" // auto-generated "Artist - Topic" channel of one of the track's artists
	ReasonAlbum Reason = "album" // a Topic channel of someone else, common in classical music (todo I.16)
	ReasonVEVO  Reason = "vevo"  // official VEVO channel
	ReasonFirst Reason = "first" // no official upload in the results: first result
	// ReasonInPlaylist: already in the destination playlist (same title,
	// artist and length), found without a search (transfer.PreMatch).
	ReasonInPlaylist Reason = "playlist"
)

// Query builds the search text from Spotify's original metadata, untouched
// (planV1 §6.2: no translation, no cleanup).
func Query(t spotify.Track) string {
	if len(t.Artists) == 0 {
		return t.Name
	}
	return t.Artists[0] + " " + t.Name
}

// Pick chooses a video for t from results: the first "Artist - Topic" upload
// anywhere in the results (album audio, faithful to the Spotify track),
// else the first VEVO upload (official, but a music video may add intros or
// edits), else the first result. ok is false when there are no results.
func Pick(t spotify.Track, results []youtube.Video) (v youtube.Video, reason Reason, ok bool) {
	if len(results) == 0 {
		return youtube.Video{}, "", false
	}
	for _, r := range results {
		if isTopic(r.ChannelTitle) {
			return r, topicReason(t, r.ChannelTitle), true
		}
	}
	for _, r := range results {
		if isVEVO(r.ChannelTitle) {
			return r, ReasonVEVO, true
		}
	}
	return results[0], ReasonFirst, true
}

const topicSuffix = " - Topic"

func isTopic(channel string) bool { return strings.HasSuffix(channel, topicSuffix) }

// topicReason promises the artist's own audio only when the channel is
// named after one of the track's artists.
func topicReason(t spotify.Track, channel string) Reason {
	performer := Squash(strings.TrimSuffix(channel, topicSuffix))
	for _, artist := range t.Artists {
		if Squash(artist) == performer {
			return ReasonTopic
		}
	}
	return ReasonAlbum
}

// isVEVO matches "ArianaGrandeVevo", "MacMillerVEVO" and "VEVO".
func isVEVO(channel string) bool { return strings.HasSuffix(strings.ToLower(channel), "vevo") }

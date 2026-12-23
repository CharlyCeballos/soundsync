package desktop

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/CharlyCeballos/soundsync/internal/copier"
	"github.com/CharlyCeballos/soundsync/internal/i18n"
	"github.com/CharlyCeballos/soundsync/internal/youtube"
)

// Errors the frontend shows as they are, in the language chosen.
var (
	ErrBusy              = i18n.Error("Soundsync is still working on the previous step; wait for it to finish or stop it")
	ErrNoConfigDir       = i18n.Error("this system has no folder for app settings, so Soundsync cannot find its configuration file")
	ErrPolicyNotAccepted = i18n.Error("accept the terms of use and the privacy policy to let Soundsync connect to Spotify and YouTube")
	ErrSpotifyFirst      = i18n.Error("connect Spotify first")
	ErrYouTubeFirst      = i18n.Error("connect YouTube first")
	ErrNoSelection       = i18n.Error("choose at least one Spotify playlist")
	ErrResolveFirst      = i18n.Error("choose your playlists again: the previous choice is no longer current")
	ErrPlanFirst         = i18n.Error("look for matches first")
	ErrPlanIncomplete    = i18n.Error("the search stopped before every playlist was checked; look for matches again")
	ErrAlreadyWritten    = i18n.Error("this plan was already written; look for matches again to copy more")
	ErrNoRun             = i18n.Error("there is no copy to report yet")
	ErrURLNotAllowed     = i18n.Error("Soundsync only opens links to Spotify, YouTube, Google and its own page")
	ErrConfigExists      = i18n.Error("the configuration file already exists; open it to edit it")
	ErrNoConfigFile      = i18n.Error("the configuration file does not exist yet; create it first")
	ErrBadPrivacy        = i18n.Error("choose private, unlisted or public for new playlists")
	ErrBadFormat         = i18n.Error("choose CSV or JSON for the report")
)

func errNotInLibrary(id string) error {
	return fmt.Errorf(i18n.T("playlist %s is not in your Spotify library; refresh the list and choose again"), id)
}

func errFollowed(name string) error {
	return fmt.Errorf(i18n.T("%q belongs to another user: Spotify's policy does not let Soundsync copy it"), name)
}

func errChoose(name string) error {
	return fmt.Errorf(i18n.T("%q: choose whether to use your existing playlist or create a new one"), name)
}

func errReportExists(path string) error {
	return fmt.Errorf(i18n.T("\"%s\" already exists; choose another name (Soundsync never overwrites files)"), path)
}

// explain rewords engine errors for the GUI: the CLI's quota hint talks
// about running a command again.
func explain(err error) string {
	var api *youtube.APIError
	switch {
	case err == nil:
		return ""
	case copier.IsQuota(err):
		return i18n.T("YouTube's daily quota is used up; it resets at midnight Pacific time. Copy again then: Soundsync only adds what is missing.")
	case errors.Is(err, copier.ErrSiblingQuota):
		return i18n.T("Another playlist reached YouTube's daily quota, so this one stopped too.")
	case errors.As(err, &api) && api.Reason == "invalidPlaylistSnippet":
		// The limits come from YouTube's playlists resource (todo R.19).
		return i18n.T("YouTube refused the playlist's name or description: names take 1 to 150 characters, descriptions up to 5,000, and neither can contain HTML tags.")
	case errors.As(err, &api) && api.Status == http.StatusConflict && api.Reason != "videoAlreadyInPlaylist":
		// Seen on real accounts right after creating a playlist (todo I.14).
		return i18n.T("YouTube was still getting the new playlist ready. Copy again in a minute: Soundsync only adds what is missing.")
	case errors.As(err, &api) && api.Status >= 500:
		return fmt.Sprintf(i18n.T("YouTube had a problem on its side (error %d). Try again in a few minutes."), api.Status)
	}
	return err.Error()
}

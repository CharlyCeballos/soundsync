//go:build e2e

// The e2e build runs the CLI against fake Spotify and YouTube APIs, so the
// binary can be tested end to end without accounts or quota.
// SOUNDSYNC_E2E_SCENARIO picks the fake world (fakeapi.World). Never shipped.
package main

import (
	"context"
	"net/http/httptest"
	"os"

	"github.com/CharlyCeballos/soundsync/internal/config"
	"github.com/CharlyCeballos/soundsync/internal/fakeapi"
	"github.com/CharlyCeballos/soundsync/internal/session"
	"github.com/CharlyCeballos/soundsync/internal/spotify"
	"github.com/CharlyCeballos/soundsync/internal/youtube"

	"golang.org/x/oauth2"
)

func init() {
	lib, ch := fakeapi.World(os.Getenv("SOUNDSYNC_E2E_SCENARIO"))
	// The servers live as long as the process.
	spSrv, ytSrv, rvSrv := httptest.NewServer(lib), httptest.NewServer(ch), httptest.NewServer(&fakeapi.Revoker{})
	youtube.RevokeURL = rvSrv.URL

	spotifyLogin = func(_, _ context.Context, _ config.Config, ui session.UI) (*session.Spotify, error) {
		ui.Logf("e2e build: fake Spotify, no browser")
		return &session.Spotify{
			Client: spotify.NewClient(spSrv.Client()).WithBaseURL(spSrv.URL),
			Me:     spotify.User{ID: fakeapi.UserID, DisplayName: "Charly"},
		}, nil
	}
	youtubeAuthorize = func(_, _ context.Context, _ config.Config, ui session.UI) (*session.YouTube, error) {
		ui.Logf("e2e build: fake YouTube, no browser")
		return &session.YouTube{
			Client: youtube.NewClient(ytSrv.Client()).WithBaseURL(ytSrv.URL),
			Token:  &oauth2.Token{AccessToken: "e2e", RefreshToken: "e2e-refresh"},
		}, nil
	}
}

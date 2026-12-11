// Command soundsync copies Spotify playlists to YouTube.
package main

import (
	"context"
	"os"
	"os/signal"

	"github.com/CharlyCeballos/soundsync/internal/i18n"
)

// version is set at build time: -ldflags "-X main.version=v0.1.0".
var version = "dev"

func main() {
	_ = i18n.Set(i18n.Default()) // cannot fail: Default only returns es or en
	applyLangFlag(os.Args[1:])
	a := newApp()

	// Revoke Google access even if terminated by SIGTERM/SIGHUP (todo R.9).
	termCtx, stopTerm := signal.NotifyContext(context.Background(), termSignals()...)
	defer stopTerm()
	termDone := make(chan struct{})
	defer close(termDone)
	go func() {
		select {
		case <-termCtx.Done():
			a.close(os.Stdout)
			os.Exit(1)
		case <-termDone:
		}
	}()

	err := newRootCmd(a).ExecuteContext(termCtx)
	stopTerm()
	// Revoke Google access however the command ended (Policies III.D.2).
	a.close(os.Stdout)
	if err != nil {
		os.Exit(1)
	}
}

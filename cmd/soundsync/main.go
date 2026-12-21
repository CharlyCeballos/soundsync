// Command soundsync copies Spotify playlists to YouTube.
package main

import (
	"context"
	"io"
	"os"
	"os/signal"
	"time"

	"github.com/CharlyCeballos/soundsync/internal/i18n"
)

// version is set at build time: -ldflags "-X main.version=v0.1.0".
var version = "dev"

// notifySignals is signal.Notify; tests replace it to send a signal.
var notifySignals = signal.Notify

// shutdownGrace bounds how long a signal waits for the cancelled command, so
// a token that was already being issued is stored and revoked too. It stays
// well under the ~5 s Windows allows after a console close (SIGTERM).
const shutdownGrace = 2 * time.Second

func main() {
	_ = i18n.Set(i18n.Default()) // cannot fail: Default only returns es or en
	applyLangFlag(os.Args[1:])
	os.Exit(run(newApp(), os.Args[1:], os.Stdout, os.Exit))
}

// run executes one command line, then revokes Google access however it
// ended (Policies III.D.2), and returns the exit code. A termination signal
// (SIGTERM/SIGHUP) cancels the command and revokes at once, then waits up to
// shutdownGrace for the command to end, revokes a token issued meanwhile and
// calls exit (todo R.9). The watcher reads a signal channel, not a signal.NotifyContext: that
// context is also cancelled by its own stop, which passed for a signal.
func run(a *app, args []string, out io.Writer, exit func(int)) int {
	sigs := make(chan os.Signal, 1)
	notifySignals(sigs, termSignals()...)
	defer signal.Stop(sigs)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	finished := make(chan struct{})
	watcherDone := make(chan struct{})
	go func() {
		defer close(watcherDone)
		select {
		case <-sigs:
			cancel()
			a.close(out) // first: Windows may end the process before the command does
			select {
			case <-finished:
			case <-time.After(shutdownGrace):
			}
			a.close(out) // a token the cancelled command still stored
			exit(1)
		case <-finished:
		}
	}()

	root := newRootCmd(a)
	root.SetArgs(args)
	err := root.ExecuteContext(ctx)
	close(finished)
	<-watcherDone // a signal caught meanwhile finishes its own revoke and exit
	a.close(out)
	if err != nil {
		return 1
	}
	return 0
}

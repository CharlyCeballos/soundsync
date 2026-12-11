//go:build !windows

package main

import (
	"os"
	"syscall"
)

// termSignals are OS signals that end the process outside Ctrl+C; catching
// them lets main revoke the Google token before exiting (todo R.9).
func termSignals() []os.Signal {
	return []os.Signal{syscall.SIGTERM, syscall.SIGHUP}
}

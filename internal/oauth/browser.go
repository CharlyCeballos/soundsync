package oauth

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// System32 is the full path of a program that comes with Windows, so that
// one with the same name earlier in PATH is never run instead.
func System32(program string) string {
	root := os.Getenv("SystemRoot")
	if root == "" {
		root = `C:\Windows`
	}
	return filepath.Join(root, "System32", program)
}

// OpenBrowser asks the OS to open u in the default browser. Callers should
// also print u so the user can open it by hand if this fails.
func OpenBrowser(u string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		// rundll32 passes the URL untouched; "cmd /c start" would split it at '&'.
		cmd = exec.Command(System32("rundll32.exe"), "url.dll,FileProtocolHandler", u)
	case "darwin":
		cmd = exec.Command("open", u)
	default:
		cmd = exec.Command("xdg-open", u)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start browser: %w", err)
	}
	// Do not wait: some openers block until the browser exits.
	go cmd.Wait()
	return nil
}

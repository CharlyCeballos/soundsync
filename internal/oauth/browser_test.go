package oauth

import (
	"os"
	"runtime"
	"testing"
)

func TestSystem32ProgramsExist(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows only")
	}
	for _, program := range []string{"rundll32.exe", "notepad.exe"} {
		if _, err := os.Stat(System32(program)); err != nil {
			t.Error(err)
		}
	}
}

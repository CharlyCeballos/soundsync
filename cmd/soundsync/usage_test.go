package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/CharlyCeballos/soundsync/internal/i18n"
)

// runRoot runs one command line the way main does, in the given language.
func runRoot(t *testing.T, lang string, args ...string) (string, error) {
	t.Helper()
	t.Cleanup(func() { _ = i18n.Set(i18n.EN) })
	_ = i18n.Set(lang)
	var out bytes.Buffer
	cmd := newRootCmd(newApp())
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), err
}

// Cobra's own argument and flag errors are English only and quote Go
// internals; Soundsync's follow --lang (found by the integral test, round 1).
func TestUsageErrorsFollowTheLanguage(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"youtube", "add"}, "indica al menos una playlist: soundsync youtube add <spotify playlist>..."},
		{[]string{"spotify", "tracks"}, "indica al menos una playlist"},
		{[]string{"version", "extra"}, `"soundsync version" no lleva argumentos (llegó "extra")`},
		{[]string{"frobnicate"}, `comando desconocido "frobnicate"; corre 'soundsync --help'`},
		{[]string{"spotfy"}, `¿quisiste decir "spotify"?`},
		{[]string{"youtube", "add", "X", "--limit", "abc"}, `valor inválido "abc" para --limit`},
		{[]string{"youtube", "add", "X", "--limit"}, "--limit necesita un valor"},
		{[]string{"youtube", "add", "X", "--nope"}, "opción desconocida --nope"},
		{[]string{"youtube", "add", "X", "-z"}, "opción desconocida -z"},
		// Review of round 2: a typo under a command group printed its help and exited 0.
		{[]string{"youtube", "ad", "X"}, `comando desconocido "ad"; corre 'soundsync youtube --help' para ver los comandos (¿quisiste decir "add"?)`},
		{[]string{"spotify", "bogus"}, `comando desconocido "bogus"; corre 'soundsync spotify --help'`},
		{[]string{"---x"}, "sintaxis de opción inválida: ---x"},
	} {
		out, err := runRoot(t, i18n.ES, tc.args...)
		if err == nil {
			t.Errorf("%v: no error", tc.args)
		}
		if !strings.Contains(out, tc.want) {
			t.Errorf("%v: missing %q:\n%s", tc.args, tc.want, out)
		}
		if strings.Contains(out, "strconv.") || strings.Contains(out, "flag needs") {
			t.Errorf("%v: Go internals leak into the message:\n%s", tc.args, out)
		}
	}
}

func TestNoArgumentsStillShowsHelp(t *testing.T) {
	out, err := runRoot(t, i18n.EN)
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, "help", out, "Available Commands:", "youtube")
}

func TestShellUnknownCommandPointsToHelp(t *testing.T) {
	_, errOut := runLines(t, newApp(), "frobnicate", "youtube ad X", "completion powershell", "exit")
	mustContain(t, "stderr", errOut,
		`unknown command "frobnicate"; type 'help'`,
		`unknown command "ad"; type 'help youtube'`,
		`unknown command "completion"`, // shell completion scripts make no sense inside the shell
	)
	if strings.Contains(errOut, "--help") {
		t.Errorf("inside the shell the hint must be 'help', not --help:\n%s", errOut)
	}
}

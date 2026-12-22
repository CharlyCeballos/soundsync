package i18n

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

const goLit = `"(?:[^"\\\n]|\\.)*"`

// Sources of messages that reach i18n.T indirectly, besides i18n.T("...").
var msgPatterns = []*regexp.Regexp{
	regexp.MustCompile(`i18n\.(?:T|Error)\((` + goLit + `)\)`),
	regexp.MustCompile(`command\(a, ` + goLit + `, [^,]+,\s*(` + goLit + `)`), // Short, translated in command()
	regexp.MustCompile(`confirm\((?:[^,]+,\s*)?out, (` + goLit + `)\)`),       // question, translated in confirm()
}

var privacyNoticeRE = regexp.MustCompile("(?s)const privacyNotice = `(.*?)`")

// identical lists messages whose Spanish is the same text.
var identical = map[string]bool{"OK": true, "Error: %v\n": true, "  %d. %q (%s, %d videos) %s\n": true, "%q (%d videos)": true}

// messageSources are the folders whose code shows messages to the user: the
// CLI, every internal package (i18n itself excluded) and the GUI shell.
var messageSources = []string{
	filepath.Join("..", "..", "cmd", "soundsync", "*.go"),
	filepath.Join("..", "*", "*.go"),
	filepath.Join("..", "..", "gui", "*.go"),
}

func sourceMessages(t *testing.T) []string {
	t.Helper()
	var files []string
	for _, pattern := range messageSources {
		matches, err := filepath.Glob(pattern)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, matches...)
	}
	if len(files) == 0 {
		t.Fatal("no sources found")
	}
	var msgs []string
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") || filepath.Base(filepath.Dir(f)) == "i18n" {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, re := range msgPatterns {
			for _, m := range re.FindAllStringSubmatch(string(src), -1) {
				s, err := strconv.Unquote(m[1])
				if err != nil {
					t.Fatalf("%s: %v", f, err)
				}
				msgs = append(msgs, s)
			}
		}
		if m := privacyNoticeRE.FindStringSubmatch(string(src)); m != nil {
			msgs = append(msgs, m[1])
		}
	}
	// match.Reason labels shown in the WHY column, and spotify.SkipReason labels.
	return append(msgs, "first", "album", "playlist", "podcast episode", "unavailable")
}

var verbRE = regexp.MustCompile(`%(?:\[\d+\])?[-+# 0]*\d*(?:\.\d+)?[a-zA-Z%]`)

func verbs(s string) []string {
	var out []string
	for _, v := range verbRE.FindAllString(s, -1) {
		out = append(out, v[len(v)-1:])
	}
	return out
}

func TestEveryMessageHasSpanish(t *testing.T) {
	letters := regexp.MustCompile(`[A-Za-z]{2}`)
	msgs := sourceMessages(t)
	if len(msgs) < 140 {
		t.Fatalf("found only %d messages: the source patterns no longer match the code", len(msgs))
	}
	for _, msg := range msgs {
		if !letters.MatchString(msg) {
			continue // pure format strings such as "%q: %w"
		}
		es, ok := es[msg]
		if !ok {
			t.Errorf("no Spanish for %q", msg)
			continue
		}
		if es == msg && !identical[msg] {
			t.Errorf("Spanish equals English for %q; add it to identical if intended", msg)
		}
		if strings.Join(verbs(es), "") != strings.Join(verbs(msg), "") && !strings.Contains(es, "%[") {
			t.Errorf("fmt verbs differ:\n  en %q\n  es %q", msg, es)
		}
	}
}

func TestFromLocale(t *testing.T) {
	for in, want := range map[string]string{"es_MX.UTF-8": ES, "es-MX": ES, "en-US": EN, "EN_gb": EN, "fr-FR": "", "": "", "C": ""} {
		if got := fromLocale(in); got != want {
			t.Errorf("fromLocale(%q) = %q, want %q", in, got, want)
		}
	}
}

// The system's language wins when it is Spanish or English, the POSIX
// variables first; anything else gets Spanish (planV1 §13).
func TestDefaultFollowsTheSystem(t *testing.T) {
	for _, tc := range []struct{ lcAll, lang, want string }{
		{"en_US.UTF-8", "es_MX.UTF-8", EN}, // LC_ALL beats LANG
		{"", "es_MX.UTF-8", ES},
		{"", "en_GB", EN},
		{"fr_FR.UTF-8", "", ES},
	} {
		t.Setenv("LC_ALL", tc.lcAll)
		t.Setenv("LC_MESSAGES", "")
		t.Setenv("LANG", tc.lang)
		if got := Default(); got != tc.want {
			t.Errorf("LC_ALL=%q LANG=%q: Default() = %q, want %q", tc.lcAll, tc.lang, got, tc.want)
		}
	}
	// With no variable the OS is asked; whatever it says, the result is supported.
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		os.Unsetenv(k)
	}
	if got := Default(); got != ES && got != EN {
		t.Errorf("Default() = %q from the OS, want es or en", got)
	}
}

func TestSetAndTranslatedErrors(t *testing.T) {
	t.Cleanup(func() { Set(EN) })
	if err := Set("fr"); err == nil {
		t.Error("unsupported language must fail")
	}
	errDeclined := Error("unclosed quote")
	wrapped := errors.Join(errors.New("context"), errDeclined)
	if !errors.Is(wrapped, errDeclined) || errDeclined.Error() != "unclosed quote" {
		t.Fatal("Error must stay comparable and print English by default")
	}
	if err := Set(ES); err != nil {
		t.Fatal(err)
	}
	if errDeclined.Error() != "comilla sin cerrar" || T("never translated") != "never translated" {
		t.Errorf("Spanish lookups broken: %q", errDeclined.Error())
	}
}

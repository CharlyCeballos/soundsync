package desktop

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/CharlyCeballos/soundsync/internal/config"
)

const (
	spotifyID    = "0123456789abcdef0123456789abcdef"
	googleID     = "123-abc.apps.googleusercontent.com"
	googleSecret = "test-secret-not-a-real-one"
)

// newSetup is a backend on a computer without a .env.
func newSetup(t *testing.T) (*Settings, *host, string) {
	t.Helper()
	clearEnv(t)
	dir := filepath.Join(t.TempDir(), "soundsync")
	h := &host{}
	return New(h, Options{ConfigDir: dir}).Settings, h, filepath.Join(dir, config.FileName)
}

func states(fields []ConfigField) string {
	var out []string
	for _, f := range fields {
		out = append(out, f.State)
	}
	return strings.Join(out, " ")
}

func TestCredentialsAreSavedInTwoVisits(t *testing.T) {
	s, _, path := newSetup(t)
	if got := s.Status().Config; got.Found || got.SpotifyRedirect != config.DefaultSpotifyRedirectURI {
		t.Fatalf("first run = %+v", got)
	}
	if err := s.SaveCredentials(Credentials{}); err != nil || s.Status().Config.Found {
		t.Fatalf("nothing typed: err = %v, want no file", err)
	}
	if err := s.SaveCredentials(Credentials{SpotifyClientID: "  " + spotifyID + "\n"}); err != nil {
		t.Fatal(err)
	}
	if got := s.Status().Config; !got.Found || got.OK || states(got.Fields) != "set set missing missing set" {
		t.Fatalf("after Spotify = %+v", got)
	}
	if err := s.SaveCredentials(Credentials{GoogleClientID: googleID, GoogleClientSecret: googleSecret}); err != nil {
		t.Fatal(err)
	}
	if got := s.Status().Config; !got.OK {
		t.Fatalf("after Google = %+v", got)
	}
	if f, err := config.ReadFile(path); err != nil || f.Getenv(config.EnvSpotifyClientID) != spotifyID {
		t.Errorf("the Spotify ID of the first visit was lost: %v", err)
	}
}

func TestMalformedCredentialsAreNeverSaved(t *testing.T) {
	s, _, _ := newSetup(t)
	typed := Credentials{SpotifyClientID: spotifyID, GoogleClientSecret: "GOCS"}
	if got := states(s.CheckCredentials(typed)); got != "set missing invalid" {
		t.Errorf("check = %q", got)
	}
	if err := s.SaveCredentials(typed); err == nil || strings.Contains(err.Error(), "GOCS") {
		t.Errorf("err = %v, want one that does not echo the secret", err)
	}
	if s.Status().Config.Found {
		t.Error("a half-right form must not leave a file")
	}
}

func TestImportGoogleClient(t *testing.T) {
	s, h, _ := newSetup(t)
	if ok, err := s.ImportGoogleClient(); ok || err != nil {
		t.Fatalf("cancelled dialog = %v, %v", ok, err)
	}

	h.openPath = filepath.Join(t.TempDir(), "client_secret_123.json")
	if ok, err := s.ImportGoogleClient(); ok || !errors.Is(err, os.ErrNotExist) {
		t.Errorf("file that is gone = %v, %v", ok, err)
	}
	write := func(text string) {
		t.Helper()
		if err := os.WriteFile(h.openPath, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(`{"web":{}}`)
	if ok, err := s.ImportGoogleClient(); ok || !errors.Is(err, config.ErrGoogleWebClient) {
		t.Errorf("web client = %v, %v", ok, err)
	}
	if s.Status().Config.Found {
		t.Error("a refused file must not create the .env")
	}
	write(`{"installed":{"client_id":"` + googleID + `","client_secret":"` + googleSecret + `"}}`)
	if ok, err := s.ImportGoogleClient(); !ok || err != nil {
		t.Fatalf("import = %v, %v", ok, err)
	}
	if got := states(s.Status().Config.Fields); got != "missing set set set set" {
		t.Errorf("after the import = %q", got)
	}
}

func TestCredentialsWithoutAConfigFolder(t *testing.T) {
	s := New(&host{}, Options{}).Settings
	if err := s.SaveCredentials(Credentials{SpotifyClientID: spotifyID}); !errors.Is(err, ErrNoConfigDir) {
		t.Errorf("err = %v, want ErrNoConfigDir", err)
	}
}

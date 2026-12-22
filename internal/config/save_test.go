package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	testSpotifyID = "0123456789abcdef0123456789abcdef"
	testGoogleID  = "123-abc.apps.googleusercontent.com"
	testSecret    = "test-secret-not-a-real-one"
)

func TestSaveCreatesTheExampleWithTheValues(t *testing.T) {
	path := filepath.Join(t.TempDir(), "soundsync", FileName) // the folder does not exist yet
	if err := Save(path, map[string]string{EnvSpotifyClientID: testSpotifyID}); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if want := strings.Replace(Example, "SPOTIFY_CLIENT_ID=\n", "SPOTIFY_CLIENT_ID="+testSpotifyID+"\n", 1); string(b) != want {
		t.Errorf("file = %q, want the example with the ID filled in", b)
	}
}

func TestSaveChangesOnlyItsLines(t *testing.T) {
	cases := []struct{ name, before, after string }{
		{"keeps comments and other settings",
			"# mine\nSPOTIFY_CLIENT_ID=old\nSPOTIFY_REDIRECT_URI=http://127.0.0.1:9000/cb # moved\n",
			"# mine\nSPOTIFY_CLIENT_ID=" + testSpotifyID + "\nSPOTIFY_REDIRECT_URI=http://127.0.0.1:9000/cb # moved\n"},
		{"Windows line ends", "SPOTIFY_CLIENT_ID=\r\nOTHER=1\r\n", "SPOTIFY_CLIENT_ID=" + testSpotifyID + "\r\nOTHER=1\r\n"},
		{"a commented line is not the setting", "# SPOTIFY_CLIENT_ID=x\n", "# SPOTIFY_CLIENT_ID=x\nSPOTIFY_CLIENT_ID=" + testSpotifyID + "\n"},
		{"no line break at the end", "OTHER=1", "OTHER=1\nSPOTIFY_CLIENT_ID=" + testSpotifyID + "\n"},
		{"the last one counts", "SPOTIFY_CLIENT_ID=a\nSPOTIFY_CLIENT_ID=b\n", "SPOTIFY_CLIENT_ID=a\nSPOTIFY_CLIENT_ID=" + testSpotifyID + "\n"},
		{"export and spaces", "export SPOTIFY_CLIENT_ID = 'a'\n", "SPOTIFY_CLIENT_ID=" + testSpotifyID + "\n"},
		{"empty file", "", "SPOTIFY_CLIENT_ID=" + testSpotifyID + "\n"},
	}
	for _, c := range cases {
		path := filepath.Join(t.TempDir(), FileName)
		if err := os.WriteFile(path, []byte(c.before), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := Save(path, map[string]string{EnvSpotifyClientID: testSpotifyID}); err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if b, _ := os.ReadFile(path); string(b) != c.after {
			t.Errorf("%s: file = %q, want %q", c.name, b, c.after)
		}
	}
}

func TestSaveLeavesTheFileAloneWhenUnsure(t *testing.T) {
	const before = "SPOTIFY_CLIENT_ID=old\nOTHER=1\n"
	cases := []struct{ name, before, value string }{
		{"a line break would add a setting", before, "x\nOTHER=2"},
		{"a comment mark would cut the value", before, "x #y"},
		{"a variable would be expanded", before, "x$OTHER"},
		{"an open quote would swallow the rest", before, "'x"},
		{"the old value spans lines", "SPOTIFY_CLIENT_ID=\"a\nb\"\nOTHER=1\n", testSpotifyID},
		{"the file does not parse", "SPOTIFY_CLIENT_ID='a\n", testSpotifyID},
	}
	for _, c := range cases {
		dir := t.TempDir()
		path := filepath.Join(dir, FileName)
		if err := os.WriteFile(path, []byte(c.before), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := Save(path, map[string]string{EnvSpotifyClientID: c.value}); err == nil {
			t.Errorf("%s: saved", c.name)
		}
		if b, _ := os.ReadFile(path); string(b) != c.before {
			t.Errorf("%s: file = %q, want it untouched", c.name, b)
		}
		if left, _ := os.ReadDir(dir); len(left) != 1 {
			t.Errorf("%s: %d files in the folder, want only the .env", c.name, len(left))
		}
	}
}

func TestSaveFollowsALink(t *testing.T) {
	dir := t.TempDir()
	target, link := filepath.Join(dir, "dotfiles.env"), filepath.Join(dir, FileName)
	if err := os.WriteFile(target, []byte("OTHER=1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Skip("no symbolic links here:", err)
	}
	if err := Save(link, map[string]string{EnvSpotifyClientID: testSpotifyID}); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Errorf("the link was replaced: %v %v", info, err)
	}
	if b, _ := os.ReadFile(target); !strings.Contains(string(b), testSpotifyID) {
		t.Errorf("target = %q", b)
	}
}

func TestParseGoogleClient(t *testing.T) {
	client := `{"client_id":"` + testGoogleID + `","project_id":"soundsync","client_secret":"` + testSecret + `","redirect_uris":["http://localhost"]}`
	id, secret, err := ParseGoogleClient(strings.NewReader(`{"installed":` + client + `}`))
	if err != nil || id != testGoogleID || secret != testSecret {
		t.Errorf("desktop client = %q, %q, %v", id, secret, err)
	}
	for name, c := range map[string]struct {
		text string
		want error
	}{
		"web client":       {`{"web":` + client + `}`, ErrGoogleWebClient},
		"service account":  {`{"type":"service_account","private_key":"x"}`, ErrNotGoogleClient},
		"no secret":        {`{"installed":{"client_id":"` + testGoogleID + `"}}`, ErrNotGoogleClient},
		"not JSON":         {"SPOTIFY_CLIENT_ID=x", ErrNotGoogleClient},
		"empty":            {"", ErrNotGoogleClient},
		"another document": {`["installed"]`, ErrNotGoogleClient},
		"far too big":      {`{"pad":"` + strings.Repeat("x", maxGoogleClientFile) + `","installed":` + client + `}`, ErrNotGoogleClient},
	} {
		if _, _, err := ParseGoogleClient(strings.NewReader(c.text)); !errors.Is(err, c.want) {
			t.Errorf("%s: err = %v, want %v", name, err, c.want)
		}
	}
}

package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func envFrom(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestFromEnvValid(t *testing.T) {
	cfg, err := FromEnv(envFrom(map[string]string{
		EnvSpotifyClientID:    " " + validSpotifyID + " ",
		EnvGoogleClientID:     validGoogleID,
		EnvGoogleClientSecret: validSecret,
	}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.SpotifyClientID != validSpotifyID {
		t.Errorf("client ID not trimmed: %q", cfg.SpotifyClientID)
	}
	if got := cfg.SpotifyRedirectURI.String(); got != DefaultSpotifyRedirectURI {
		t.Errorf("spotify redirect default = %q", got)
	}
	if got := cfg.GoogleRedirectURI.String(); got != DefaultGoogleRedirectURI {
		t.Errorf("google redirect default = %q", got)
	}
	if cfg.GoogleClientSecret != validSecret {
		t.Errorf("secret not loaded: %q", cfg.GoogleClientSecret)
	}
}

// Values shaped like the real ones; none is a real credential.
const (
	validSpotifyID = "0123456789abcdef0123456789ABCDEF"
	validGoogleID  = "123-abc.apps.googleusercontent.com"
	validSecret    = "test-secret-not-a-real-one"
)

// A value pasted wrong (todo P.4: a 4-character secret looked fine until the
// token exchange) is refused before any browser opens, says what the value
// should look like, and never echoes it.
func TestFromEnvRejectsMalformedValues(t *testing.T) {
	cases := []struct {
		key, value, want string
	}{
		{EnvSpotifyClientID, "spot-abc123", "32 characters"},
		{EnvSpotifyClientID, "0123456789abcdef0123456789abcdeg", "32 characters"},
		{EnvGoogleClientID, "123-abc", ".apps.googleusercontent.com"},
		{EnvGoogleClientSecret, "GOCS", "incomplete"},
	}
	for _, c := range cases {
		env := map[string]string{
			EnvSpotifyClientID:    validSpotifyID,
			EnvGoogleClientID:     validGoogleID,
			EnvGoogleClientSecret: validSecret,
		}
		env[c.key] = c.value
		_, err := FromEnv(envFrom(env))
		if err == nil {
			t.Errorf("%s=%s: no error", c.key, c.value)
			continue
		}
		msg := err.Error()
		if !strings.Contains(msg, c.key) || !strings.Contains(msg, c.want) {
			t.Errorf("%s=%s: error %q should name the key and say %q", c.key, c.value, msg, c.want)
		}
		if strings.Contains(msg, c.value) {
			t.Errorf("%s: error echoes the value: %q", c.key, msg)
		}
		if got := Status(err, c.key); got != StatusInvalid {
			t.Errorf("%s: status %q, want %q", c.key, got, StatusInvalid)
		}
	}
}

func TestStatusOfEachSetting(t *testing.T) {
	_, err := FromEnv(envFrom(map[string]string{
		EnvGoogleClientID:    validGoogleID,
		EnvGoogleRedirectURI: "https://example.com/callback",
	}))
	for key, want := range map[string]string{
		EnvSpotifyClientID:    StatusMissing,
		EnvSpotifyRedirectURI: StatusSet,
		EnvGoogleClientID:     StatusSet,
		EnvGoogleClientSecret: StatusMissing,
		EnvGoogleRedirectURI:  StatusInvalid,
	} {
		if got := Status(err, key); got != want {
			t.Errorf("%s: status %q, want %q", key, got, want)
		}
	}
}

func TestFromEnvReportsAllErrors(t *testing.T) {
	_, err := FromEnv(envFrom(map[string]string{
		EnvGoogleRedirectURI: "https://example.com/callback",
	}))
	if err == nil {
		t.Fatal("expected error")
	}
	msg := err.Error()
	for _, want := range []string{EnvSpotifyClientID, EnvGoogleClientID, EnvGoogleClientSecret, EnvGoogleRedirectURI} {
		if !strings.Contains(msg, want) {
			t.Errorf("error %q does not mention %s", msg, want)
		}
	}
}

func TestValidateLoopbackRedirect(t *testing.T) {
	cases := []struct {
		raw string
		ok  bool
	}{
		{"http://127.0.0.1:8888/callback", true},
		{"http://[::1]:8889/callback", true},
		{"http://localhost:8888/callback", false},
		{"https://127.0.0.1:8888/callback", false},
		{"http://127.0.0.1/callback", false},
		{"http://127.0.0.1:8888", false},
		{"http://127.0.0.1:8888/", false},
		{"http://127.0.0.1:8888/callback?x=1", false},
		{"http://192.168.1.10:8888/callback", false},
		{"http://127.0.0.1:99999/callback", false},
	}
	for _, c := range cases {
		_, err := ValidateLoopbackRedirect(c.raw)
		if (err == nil) != c.ok {
			t.Errorf("%s: want ok=%v, got err=%v", c.raw, c.ok, err)
		}
	}
}

func TestReadFileEnvironmentWins(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	content := "SOUNDSYNC_TEST_A=from-file\nSOUNDSYNC_TEST_B=from-file\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SOUNDSYNC_TEST_A", "from-env")
	// Register B for cleanup, then make sure it is truly unset.
	t.Setenv("SOUNDSYNC_TEST_B", "")
	os.Unsetenv("SOUNDSYNC_TEST_B")

	f, err := ReadFile(path)
	if err != nil || !f.Loaded || f.Path != path {
		t.Fatalf("file=%+v err=%v", f, err)
	}
	if got := f.Getenv("SOUNDSYNC_TEST_A"); got != "from-env" {
		t.Errorf("env var overridden by file: %q", got)
	}
	if got := f.Getenv("SOUNDSYNC_TEST_B"); got != "from-file" {
		t.Errorf("file value not read: %q", got)
	}
	if _, set := os.LookupEnv("SOUNDSYNC_TEST_B"); set {
		t.Error("reading the file must not change the process environment")
	}
}

func TestReadFileSeesLaterEdits(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	t.Setenv("SOUNDSYNC_TEST_C", "")
	os.Unsetenv("SOUNDSYNC_TEST_C")
	for _, want := range []string{"first", "second"} {
		if err := os.WriteFile(path, []byte("SOUNDSYNC_TEST_C="+want+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		f, err := ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if got := f.Getenv("SOUNDSYNC_TEST_C"); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

func TestReadFileMissing(t *testing.T) {
	f, err := ReadFile(filepath.Join(t.TempDir(), "missing.env"))
	if err != nil || f.Loaded {
		t.Fatalf("file=%+v err=%v", f, err)
	}
}

func TestReadFileBadSyntax(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	for _, text := range []string{"GOOGLE_CLIENT_SECRET='GOCSPX-unclosed\n", "bad name!\nGOOGLE_CLIENT_SECRET=GOCSPX-later\n"} {
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		_, err := ReadFile(path)
		if err == nil {
			t.Fatalf("%q does not parse and must fail", text)
		}
		if !strings.Contains(err.Error(), path) || strings.Contains(err.Error(), "GOCSPX") {
			t.Errorf("error = %q, want the path and never the contents", err)
		}
	}
}

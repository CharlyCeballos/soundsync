package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// clearConfigEnv unsets every config variable for the duration of the test.
func clearConfigEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{
		"SPOTIFY_CLIENT_ID", "SPOTIFY_REDIRECT_URI",
		"GOOGLE_CLIENT_ID", "GOOGLE_CLIENT_SECRET", "GOOGLE_REDIRECT_URI",
	} {
		t.Setenv(k, "")
		os.Unsetenv(k)
	}
}

func TestConfigCheckValidNeverPrintsSecrets(t *testing.T) {
	clearConfigEnv(t)
	path := filepath.Join(t.TempDir(), ".env")
	env := "SPOTIFY_CLIENT_ID=0123456789abcdef0123456789abcdef\nGOOGLE_CLIENT_ID=goog-xyz789.apps.googleusercontent.com\nGOOGLE_CLIENT_SECRET=test-secret-not-a-real-one\n"
	if err := os.WriteFile(path, []byte(env), 0o600); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	if err := runConfigCheck(&out, path); err != nil {
		t.Fatalf("unexpected error: %v\n%s", err, out.String())
	}
	got := out.String()
	for _, secret := range []string{"spot-abc123", "goog-xyz789", "GOCSPX-supersecret"} {
		if strings.Contains(got, secret) {
			t.Errorf("output leaks %q:\n%s", secret, got)
		}
	}
	if !strings.Contains(got, "OK") {
		t.Errorf("expected OK in output:\n%s", got)
	}
}

func TestConfigCheckMalformedValues(t *testing.T) {
	clearConfigEnv(t)
	path := filepath.Join(t.TempDir(), ".env")
	env := "SPOTIFY_CLIENT_ID=spot-abc123\nGOOGLE_CLIENT_ID=goog-xyz789.apps.googleusercontent.com\nGOOGLE_CLIENT_SECRET=GOCS\n"
	if err := os.WriteFile(path, []byte(env), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := runConfigCheck(&out, path); err == nil {
		t.Fatalf("a malformed config must fail:\n%s", out.String())
	}
	got := out.String()
	mustContain(t, "config check", got, "32 characters", "looks incomplete (4 characters)")
	states := map[string]string{}
	for _, line := range strings.Split(got, "\n") {
		if f := strings.Fields(line); len(f) == 2 {
			states[f[0]] = f[1]
		}
	}
	for key, want := range map[string]string{"SPOTIFY_CLIENT_ID": "invalid", "GOOGLE_CLIENT_ID": "set", "GOOGLE_CLIENT_SECRET": "invalid"} {
		if states[key] != want {
			t.Errorf("%s shows %q, want %q:\n%s", key, states[key], want, got)
		}
	}
	for _, value := range []string{"spot-abc123", "GOCS"} {
		if strings.Contains(got, value) {
			t.Errorf("output echoes %q:\n%s", value, got)
		}
	}
}

func TestDefaultEnvFile(t *testing.T) {
	t.Chdir(t.TempDir())
	configDir := filepath.Join("home", "soundsync")
	if got, want := defaultEnvFile(configDir), filepath.Join(configDir, ".env"); got != want {
		t.Errorf("no ./.env: got %q, want %q", got, want)
	}
	if got := defaultEnvFile(""); got != ".env" {
		t.Errorf("no config folder: got %q, want .env", got)
	}
	if err := os.WriteFile(".env", nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := defaultEnvFile(configDir); got != ".env" {
		t.Errorf("./.env present: got %q, want .env", got)
	}
}

func TestConfigCheckMissingFile(t *testing.T) {
	clearConfigEnv(t)
	var out bytes.Buffer
	err := runConfigCheck(&out, filepath.Join(t.TempDir(), "missing.env"))
	if err == nil {
		t.Fatal("expected error with no config")
	}
	got := out.String()
	for _, want := range []string{"not found", "looks for .env in the current folder", "SPOTIFY_CLIENT_ID is required", "GOOGLE_CLIENT_ID is required", "GOOGLE_CLIENT_SECRET is required"} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q:\n%s", want, got)
		}
	}
}

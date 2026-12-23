// Package config loads Soundsync's local OAuth client configuration.
//
// Values come from process environment variables and a .env file; real
// environment variables always win over the file. The values are never
// logged, and only Save writes them, to that same file.
package config

import (
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/CharlyCeballos/soundsync/internal/i18n"

	"github.com/joho/godotenv"
)

// Environment variable names.
const (
	EnvSpotifyClientID    = "SPOTIFY_CLIENT_ID"
	EnvSpotifyRedirectURI = "SPOTIFY_REDIRECT_URI"
	EnvGoogleClientID     = "GOOGLE_CLIENT_ID"
	EnvGoogleClientSecret = "GOOGLE_CLIENT_SECRET"
	EnvGoogleRedirectURI  = "GOOGLE_REDIRECT_URI"
)

// Default loopback redirect URIs (must match what is registered on each platform).
const (
	DefaultSpotifyRedirectURI = "http://127.0.0.1:8888/callback"
	DefaultGoogleRedirectURI  = "http://127.0.0.1:8889/callback"
)

// The shape of each client credential, checked before any browser opens so a
// value pasted wrong fails here and not at the token exchange (todo P.4).
const (
	spotifyIDLength = 32 // hex
	googleIDSuffix  = ".apps.googleusercontent.com"
	// Google secrets measure 35 (GOCSPX-...) or 24 (older clients).
	minSecretLength = 20
)

// Setting statuses, as Status reports them.
const (
	StatusSet     = "set"
	StatusMissing = "missing"
	StatusInvalid = "invalid"
)

// fieldError is a FromEnv problem with one setting.
type fieldError struct {
	key     string
	missing bool
	err     error
}

func (e *fieldError) Error() string { return e.err.Error() }
func (e *fieldError) Unwrap() error { return e.err }

// Status says how the setting key fared in FromEnv's error: missing,
// invalid, or set (also for a nil error).
func Status(err error, key string) string {
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		for _, e := range joined.Unwrap() {
			if s := Status(e, key); s != StatusSet {
				return s
			}
		}
		return StatusSet
	}
	var fe *fieldError
	if !errors.As(err, &fe) || fe.key != key {
		return StatusSet
	}
	if fe.missing {
		return StatusMissing
	}
	return StatusInvalid
}

// Config holds the OAuth client settings for both platforms.
type Config struct {
	SpotifyClientID    string
	SpotifyRedirectURI *url.URL

	GoogleClientID string
	// GoogleClientSecret is required: Google's token endpoint rejects Desktop
	// clients without it even when PKCE is used ("client_secret is missing").
	// It is not confidential for Desktop clients, but it stays out of git.
	GoogleClientSecret string
	GoogleRedirectURI  *url.URL
}

// FileName is the name of the file Soundsync reads its OAuth clients from.
const FileName = ".env"

// Dir is Soundsync's folder under the OS config directory (%APPDATA% on
// Windows, ~/.config on Linux), or "" when the OS has none. It holds the
// .env of an installed copy, the privacy-policy acceptance and today's
// YouTube quota count.
func Dir() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "soundsync")
}

// File is a .env file read into memory. Reading never touches the process
// environment, so reading the file again picks up later edits (a GUI stays
// open while the user fixes the file).
type File struct {
	Path   string
	Loaded bool // the file existed and was read
	vars   map[string]string
}

// ReadFile reads the .env file at path. A missing file is not an error.
func ReadFile(path string) (File, error) {
	f := File{Path: path}
	if _, err := os.Stat(path); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return f, nil
		}
		return f, fmt.Errorf("read %s: %w", path, err)
	}
	vars, err := godotenv.Read(path)
	if err != nil {
		// The parser's own error quotes the file from the bad line on, client
		// secret included (todo I.17).
		return f, syntaxError(path)
	}
	f.Loaded, f.vars = true, vars
	return f, nil
}

func syntaxError(path string) error {
	return fmt.Errorf(i18n.T("%s has a line Soundsync cannot read: every setting goes on its own line, as NAME=value, and an opening quote needs its closing one"), path)
}

// Getenv returns key from the process environment when it is set there,
// even empty (real environment variables win over the file), else from the
// file. Pass it to FromEnv.
func (f File) Getenv(key string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return f.vars[key]
}

// FromEnv builds and validates a Config using getenv (usually os.Getenv).
// All validation problems are returned together.
func FromEnv(getenv func(string) string) (Config, error) {
	var cfg Config
	var errs []error

	cfg.SpotifyClientID = strings.TrimSpace(getenv(EnvSpotifyClientID))
	errs = append(errs, required(EnvSpotifyClientID, cfg.SpotifyClientID, i18n.T("%s is required")))

	cfg.GoogleClientID = strings.TrimSpace(getenv(EnvGoogleClientID))
	errs = append(errs, required(EnvGoogleClientID, cfg.GoogleClientID, i18n.T("%s is required")))

	cfg.GoogleClientSecret = strings.TrimSpace(getenv(EnvGoogleClientSecret))
	errs = append(errs, required(EnvGoogleClientSecret, cfg.GoogleClientSecret,
		i18n.T("%s is required (Google Desktop clients need it even with PKCE)")))

	var err error
	if cfg.SpotifyRedirectURI, err = redirectURI(getenv, EnvSpotifyRedirectURI, DefaultSpotifyRedirectURI); err != nil {
		errs = append(errs, err)
	}
	if cfg.GoogleRedirectURI, err = redirectURI(getenv, EnvGoogleRedirectURI, DefaultGoogleRedirectURI); err != nil {
		errs = append(errs, err)
	}

	return cfg, errors.Join(errs...)
}

// required checks a setting without a default: present, and shaped like the
// real value. Messages name the key but never echo the value.
func required(key, value, missingFormat string) error {
	if value == "" {
		return &fieldError{key: key, missing: true, err: fmt.Errorf(missingFormat, key)}
	}
	if err := CheckValue(key, value); err != nil {
		return &fieldError{key: key, err: err}
	}
	return nil
}

// CheckValue says what is wrong with the shape of a client credential; nil
// when it looks like the real thing.
func CheckValue(key, value string) error {
	switch key {
	case EnvSpotifyClientID:
		return spotifyIDShape(key, value)
	case EnvGoogleClientID:
		return googleIDShape(key, value)
	case EnvGoogleClientSecret:
		return secretShape(key, value)
	}
	return nil
}

func spotifyIDShape(key, v string) error {
	if _, err := hex.DecodeString(v); err == nil && len(v) == spotifyIDLength {
		return nil
	}
	return fmt.Errorf(i18n.T("%s should be the Client ID from the Spotify Developer Dashboard: 32 characters, digits 0-9 and letters a-f"), key)
}

func googleIDShape(key, v string) error {
	if len(v) > len(googleIDSuffix) && strings.HasSuffix(v, googleIDSuffix) {
		return nil
	}
	return fmt.Errorf(i18n.T("%s should be the Client ID of your Desktop client in Google Cloud, which ends in %s"), key, googleIDSuffix)
}

func secretShape(key, v string) error {
	if len(v) >= minSecretLength {
		return nil
	}
	return fmt.Errorf(i18n.T("%s looks incomplete (%d characters): copy the whole client secret from Google Cloud again"), key, len(v))
}

func redirectURI(getenv func(string) string, key, fallback string) (*url.URL, error) {
	raw := strings.TrimSpace(getenv(key))
	if raw == "" {
		raw = fallback
	}
	u, err := ValidateLoopbackRedirect(raw)
	if err != nil {
		return nil, &fieldError{key: key, err: fmt.Errorf("%s: %w", key, err)}
	}
	return u, nil
}

// ValidateLoopbackRedirect checks that raw is an http URI on a literal
// loopback IP with an explicit port, as required for PKCE loopback flows.
// "localhost" is rejected: Spotify no longer accepts it as a redirect host.
func ValidateLoopbackRedirect(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf(i18n.T("invalid URI %q: %w"), raw, err)
	}
	if u.Scheme != "http" {
		return nil, fmt.Errorf(i18n.T("%q must use http (loopback), got scheme %q"), raw, u.Scheme)
	}
	ip := net.ParseIP(u.Hostname())
	if ip == nil || !ip.IsLoopback() {
		return nil, fmt.Errorf(i18n.T("%q must use a loopback IP such as 127.0.0.1"), raw)
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil || port < 1 || port > 65535 {
		return nil, fmt.Errorf(i18n.T("%q must include an explicit port"), raw)
	}
	if u.Path == "" || u.Path == "/" {
		return nil, fmt.Errorf(i18n.T("%q must include a callback path such as /callback"), raw)
	}
	if u.RawQuery != "" || u.Fragment != "" {
		return nil, fmt.Errorf(i18n.T("%q must not include a query or fragment"), raw)
	}
	return u, nil
}

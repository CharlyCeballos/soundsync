package config

import (
	"encoding/json"
	"io"

	"github.com/CharlyCeballos/soundsync/internal/i18n"
)

// Errors of ParseGoogleClient.
const (
	ErrNotGoogleClient = i18n.Error("that is not the file Google Cloud gives for an OAuth client; it is named client_secret_….json")
	ErrGoogleWebClient = i18n.Error("that file is from a client of type Web application; create one of type Desktop app and download its file")
)

// maxGoogleClientFile is far above the real size, about 400 bytes.
const maxGoogleClientFile = 64 << 10

// ParseGoogleClient reads the client ID and secret from the JSON file that
// Google Cloud offers when an OAuth client is created. Only Desktop clients
// allow Soundsync's loopback redirect.
func ParseGoogleClient(r io.Reader) (id, secret string, err error) {
	type client struct {
		ID     string `json:"client_id"`
		Secret string `json:"client_secret"`
	}
	var file struct {
		Installed *client `json:"installed"` // Desktop app
		Web       *client `json:"web"`
	}
	if err := json.NewDecoder(io.LimitReader(r, maxGoogleClientFile)).Decode(&file); err != nil {
		return "", "", ErrNotGoogleClient
	}
	switch c := file.Installed; {
	case c != nil && CheckValue(EnvGoogleClientID, c.ID) == nil && CheckValue(EnvGoogleClientSecret, c.Secret) == nil:
		return c.ID, c.Secret, nil
	case c == nil && file.Web != nil:
		return "", "", ErrGoogleWebClient
	}
	return "", "", ErrNotGoogleClient
}

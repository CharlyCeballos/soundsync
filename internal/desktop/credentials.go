package desktop

import (
	"os"
	"strings"

	"github.com/CharlyCeballos/soundsync/internal/config"
	"github.com/CharlyCeballos/soundsync/internal/i18n"
)

// Credentials are the user's OAuth clients as typed in the setup form; an
// empty one leaves what the .env has. They only travel to the backend.
type Credentials struct {
	SpotifyClientID    string `json:"spotifyClientId"`
	GoogleClientID     string `json:"googleClientId"`
	GoogleClientSecret string `json:"googleClientSecret"`
}

// credentialKeys are the settings of Credentials, in the order they are asked.
var credentialKeys = []string{config.EnvSpotifyClientID, config.EnvGoogleClientID, config.EnvGoogleClientSecret}

// typed lists the values by setting name, without the empty ones.
func (c Credentials) typed() map[string]string {
	values := map[string]string{}
	for key, value := range map[string]string{
		config.EnvSpotifyClientID:    c.SpotifyClientID,
		config.EnvGoogleClientID:     c.GoogleClientID,
		config.EnvGoogleClientSecret: c.GoogleClientSecret,
	} {
		if value = strings.TrimSpace(value); value != "" {
			values[key] = value
		}
	}
	return values
}

// CheckCredentials says which typed values look right, as the user types.
func (s *Settings) CheckCredentials(c Credentials) []ConfigField {
	var fields []ConfigField
	typed := c.typed()
	for _, key := range credentialKeys {
		value, ok := typed[key]
		state := config.StatusSet
		switch {
		case !ok:
			state = config.StatusMissing
		case config.CheckValue(key, value) != nil:
			state = config.StatusInvalid
		}
		fields = append(fields, ConfigField{key, state})
	}
	return fields
}

// SaveCredentials writes the typed values to the .env, creating it if
// needed. One malformed value stops them all: nothing is saved by halves.
func (s *Settings) SaveCredentials(c Credentials) error {
	typed := c.typed()
	for _, key := range credentialKeys {
		if value, ok := typed[key]; ok {
			if err := config.CheckValue(key, value); err != nil {
				return err
			}
		}
	}
	return s.st.saveConfig(typed)
}

// ImportGoogleClient asks for the JSON file Google Cloud gives with a new
// client and stores its ID and secret. false means the user cancelled.
func (s *Settings) ImportGoogleClient() (bool, error) {
	path, err := s.st.host.OpenFile(i18n.T("Choose the file downloaded from Google Cloud"), "json")
	if err != nil || path == "" {
		return false, err
	}
	f, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer f.Close()
	id, secret, err := config.ParseGoogleClient(f)
	if err != nil {
		return false, err
	}
	err = s.st.saveConfig(map[string]string{config.EnvGoogleClientID: id, config.EnvGoogleClientSecret: secret})
	return err == nil, err
}

func (st *state) saveConfig(values map[string]string) error {
	if st.envFile() == "" {
		return ErrNoConfigDir
	}
	if len(values) == 0 {
		return nil
	}
	return config.Save(st.envFile(), values)
}

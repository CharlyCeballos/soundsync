package config

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"

	"github.com/CharlyCeballos/soundsync/internal/i18n"

	"github.com/joho/godotenv"
)

// ErrNotStored means the file would not read back as intended (a value with
// odd characters, a setting that spans lines), so it was left untouched.
const ErrNotStored = i18n.Error("Soundsync could not change the settings file safely, so it left it as it was; open the file and edit it by hand")

// Save stores values, setting name to value, in the .env at path. It only
// changes their lines: comments and other settings stay as the user left
// them. A missing file starts from Example.
func Save(path string, values map[string]string) error {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real // replace the file the link points to, not the link
	}
	text := Example
	switch old, err := os.ReadFile(path); {
	case err == nil:
		text = string(old)
	case !errors.Is(err, fs.ErrNotExist):
		return err
	}
	want, err := godotenv.Unmarshal(text)
	if err != nil {
		return syntaxError(path)
	}
	for _, key := range slices.Sorted(maps.Keys(values)) {
		text = setLine(text, key, values[key])
		want[key] = values[key]
	}
	// Reading it back is what keeps a pasted line break or quote from
	// changing any other setting.
	if got, err := godotenv.Unmarshal(text); err != nil || !maps.Equal(got, want) {
		return ErrNotStored
	}
	return replaceFile(path, text)
}

// setLine gives key a new value in the text of a .env. When it is set more
// than once the last line is the one that counts.
func setLine(text, key, value string) string {
	line := key + "=" + value
	re := regexp.MustCompile(`(?m)^[ \t]*(?:export[ \t]+)?` + regexp.QuoteMeta(key) + `[ \t]*[=:][^\r\n]*`)
	if all := re.FindAllStringIndex(text, -1); len(all) > 0 {
		last := all[len(all)-1]
		return text[:last[0]] + line + text[last[1]:]
	}
	if text != "" && text[len(text)-1] != '\n' {
		text += "\n"
	}
	return text + line + "\n"
}

// replaceFile writes text next to path and moves it into place, so a crash
// or a full disk never leaves half a file. Only the user can read it.
func replaceFile(path, text string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, FileName+"-*") // mode 0600
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // nothing left to remove once it is moved
	_, err = tmp.WriteString(text)
	if err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

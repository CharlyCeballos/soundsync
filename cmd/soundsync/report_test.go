package main

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/CharlyCeballos/soundsync/internal/fakeapi"
	"github.com/CharlyCeballos/soundsync/internal/report"
)

func TestYouTubeAddReportCSV(t *testing.T) {
	yt := fakeapi.NewChannel()
	yt.Seed("PLway", "junkV", "Totally Unrelated Song")
	yt.Seed("PLcov", "ninV", "Nine Inch Nails - Hurt (Official Video)")
	path := filepath.Join(t.TempDir(), "run.csv")
	out, errOut := runLines(t, newTestApp(t, yt), "youtube add Way Covers -y --report "+path, "exit")
	if errOut != "" {
		t.Fatalf("stderr: %s", errOut)
	}
	if !strings.Contains(out, "Report saved to "+path+" (6 rows).") {
		t.Errorf("no save confirmation:\n%s", out)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(raw), "\xef\xbb\xbf") {
		t.Fatal("CSV report must start with a UTF-8 BOM")
	}
	records, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(string(raw), "\xef\xbb\xbf"))).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	// The header is part of the report format: a change here breaks users' spreadsheets.
	const header = "playlist,position,spotify_artists,spotify_track,spotify_track_url,status,youtube_title,youtube_channel,youtube_video_url,why,attribution"
	if strings.Join(records[0], ",") != header {
		t.Errorf("header = %v", records[0])
	}
	// playlist, position, track, status, youtube url
	want := [][5]string{
		{"The Way to My Favorite Part", "1", "The Way (feat. Mac Miller)", "added", "https://www.youtube.com/watch?v=topicV"},
		{"The Way to My Favorite Part", "2", "", "not searchable: podcast episode", ""},
		{"The Way to My Favorite Part", "3", "My Favorite Part", "added", "https://www.youtube.com/watch?v=firstV"},
		{"The Way to My Favorite Part", "", "", "removed", "https://www.youtube.com/watch?v=junkV"},
		{"Covers", "1", "Hallelujah", "added", "https://www.youtube.com/watch?v=hallV"},
		{"Covers", "2", "Hurt", "kept yours", "https://www.youtube.com/watch?v=ninV"},
	}
	if len(records) != len(want)+1 {
		t.Fatalf("rows = %d, want %d:\n%v", len(records)-1, len(want), records)
	}
	for i, w := range want {
		r := records[i+1]
		got := [5]string{r[0], r[1], r[3], r[5], r[8]}
		if w[2] == "" {
			got[2] = "" // the episode's name is not checked
		}
		if got != w {
			t.Errorf("row %d = %v, want %v", i+1, got, w)
		}
		if r[10] != report.Attribution {
			t.Errorf("row %d attribution = %q", i+1, r[10])
		}
	}
	if records[1][4] != "https://open.spotify.com/track/way1" {
		t.Errorf("Spotify link back missing: %q", records[1][4])
	}
}

func TestYouTubeAddReportJSONEvenWhenCancelled(t *testing.T) {
	yt := fakeapi.NewChannel()
	path := filepath.Join(t.TempDir(), "run.json")
	runLines(t, newTestApp(t, yt), "youtube add Covers --report "+path, "n", "exit")
	var got struct {
		Attribution string       `json:"attribution"`
		Rows        []report.Row `json:"rows"`
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if got.Attribution != report.Attribution || len(got.Rows) != 2 || got.Rows[0].Status != "to add (not done)" {
		t.Errorf("unexpected report %+v", got)
	}
}

func TestYouTubeAddReportPathCheckedBeforeLogin(t *testing.T) {
	dir := t.TempDir()
	existing := filepath.Join(dir, "old.csv")
	os.WriteFile(existing, []byte("keep me"), 0o600)
	yt := fakeapi.NewChannel()
	_, errOut := runLines(t, newTestApp(t, yt),
		"youtube add Covers --report "+existing,
		"youtube add Covers --report "+filepath.Join(dir, "run.txt"),
		"exit")
	// Paths read as typed: %q doubled Windows backslashes.
	mustContain(t, "stderr", errOut, `"`+existing+`" already exists; choose another file name`, "use a .csv or .json file name")
	if searches, _ := counts(yt); searches != 0 {
		t.Errorf("searches = %d, want 0", searches)
	}
	if b, _ := os.ReadFile(existing); string(b) != "keep me" {
		t.Error("an existing file must never be overwritten")
	}
}

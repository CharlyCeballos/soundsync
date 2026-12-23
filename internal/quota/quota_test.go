package quota

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// meterAt is a session that counts in dir at a time the test can move.
func meterAt(dir string, now *time.Time) *Meter {
	m := NewMeter(dir)
	m.now = func() time.Time { return *now }
	return m
}

func want(t *testing.T, m *Meter, units, searches int64) {
	t.Helper()
	if u, s := m.Today(); u != units || s != searches {
		t.Errorf("today = %d units and %d searches, want %d and %d", u, s, units, searches)
	}
}

var noon = time.Date(2026, 12, 23, 20, 0, 0, 0, time.UTC) // 12:00 in California

func TestTheDayIsSharedByEverySession(t *testing.T) {
	dir, now := t.TempDir(), noon
	first := meterAt(dir, &now)
	first.Add(1665, 57)

	second := meterAt(dir, &now) // the app was closed and opened again
	want(t, second, 1665, 57)

	first.Add(1, 1) // or both are open at once
	second.Add(50, 0)
	want(t, first, 1716, 58)
	want(t, second, 1716, 58)
}

// Google also counts what other programs spend: its word raises the count,
// for every session, and never lowers it.
func TestGooglesWordRaisesTheCount(t *testing.T) {
	dir, now := t.TempDir(), noon
	m := meterAt(dir, &now)
	m.Add(1665, 57)
	m.AtLeast(0, 100)
	want(t, m, 1665, 100)
	m.AtLeast(10000, 0)
	want(t, meterAt(dir, &now), 10000, 100)
}

func TestMidnightInCaliforniaStartsOver(t *testing.T) {
	for _, midnight := range []time.Time{
		time.Date(2026, 12, 24, 8, 0, 0, 0, time.UTC), // winter time
		time.Date(2026, 7, 24, 7, 0, 0, 0, time.UTC),  // summer time
	} {
		dir, now := t.TempDir(), midnight.Add(-time.Second)
		open := meterAt(dir, &now)
		open.Add(100, 100)
		want(t, meterAt(dir, &now), 100, 100)
		if r := open.Resets(); !r.Equal(midnight) {
			t.Errorf("resets at %v, want %v", r, midnight)
		}

		now = midnight
		want(t, open, 0, 0) // no need to close the app
		want(t, meterAt(dir, &now), 0, 0)
		open.Add(1, 1)
		want(t, meterAt(dir, &now), 1, 1)
	}
}

func TestWithoutAFileTheSessionStillCounts(t *testing.T) {
	now := noon
	for _, dir := range []string{"", filepath.Join(t.TempDir(), "missing")} {
		m := meterAt(dir, &now)
		m.Add(50, 0)
		m.Add(1, 1)
		want(t, m, 51, 1)
	}
}

func TestADamagedFileCountsAsNothing(t *testing.T) {
	now := noon
	for _, text := range []string{"", "hello", "2026-12-23", "2026-12-23 many units 3 searches\n", "2026-12-23 -5 units -5 searches\n"} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, fileName), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		m := meterAt(dir, &now)
		want(t, m, 0, 0)
		m.Add(1, 1)
		want(t, meterAt(dir, &now), 1, 1) // and is replaced by a good one
	}
}

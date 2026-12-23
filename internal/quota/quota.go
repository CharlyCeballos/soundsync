// Package quota counts what Soundsync spends of the YouTube quota that Google
// gives the user's Cloud project each day. The count is kept in a small file,
// so another session the same day, in the desktop app or on the command line,
// starts from what is left. Google has the last word: its own count also has
// what other programs spent.
package quota

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
	_ "time/tzdata" // Windows has no time zone files
)

const (
	fileName = "youtube-quota"
	// fileFormat is the whole file: "2026-12-23 1665 units 57 searches".
	fileFormat = "%s %d units %d searches\n"
)

// pacific is where Google's quota day ends, at midnight.
var pacific, _ = time.LoadLocation("America/Los_Angeles")

// Meter counts the units and searches spent today. It is safe for
// concurrent use.
type Meter struct {
	file string // "" = count in memory only
	now  func() time.Time

	mu              sync.Mutex
	day             string
	units, searches int64
}

// NewMeter keeps the count in dir, or only in memory if dir is "".
func NewMeter(dir string) *Meter {
	m := &Meter{now: time.Now}
	if dir != "" {
		m.file = filepath.Join(dir, fileName)
	}
	return m
}

// Today is what every session spent since midnight Pacific time.
func (m *Meter) Today() (units, searches int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.refresh()
	return m.units, m.searches
}

// Add counts one more call. If the file cannot be written, this session
// still counts right and the next one starts lower: Google refuses what is
// over the limit, so that is not worth stopping a copy for.
//
// shortcut: two programs that add at the same instant can lose one of the
// two counts. Lock the file if that ever matters.
func (m *Meter) Add(units, searches int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.refresh()
	m.units += units
	m.searches += searches
	m.save()
}

// AtLeast raises today's count to what Google says is gone.
func (m *Meter) AtLeast(units, searches int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.refresh()
	m.units = max(m.units, units)
	m.searches = max(m.searches, searches)
	m.save()
}

// Resets is when the count starts over: the next midnight Pacific time.
func (m *Meter) Resets() time.Time {
	year, month, day := m.now().In(pacific).Date()
	return time.Date(year, month, day+1, 0, 0, 0, 0, pacific)
}

func (m *Meter) save() {
	if m.file != "" {
		_ = os.WriteFile(m.file, fmt.Appendf(nil, fileFormat, m.day, m.units, m.searches), 0o600)
	}
}

// refresh starts from zero on a new day and takes in what other sessions
// spent. The file already has this session's calls, unless it could not be
// written: the higher count is the right one.
func (m *Meter) refresh() {
	today := m.now().In(pacific).Format(time.DateOnly)
	if m.day != today {
		m.day, m.units, m.searches = today, 0, 0
	}
	b, err := os.ReadFile(m.file)
	if err != nil {
		return
	}
	var day string
	var units, searches int64
	if _, err := fmt.Sscanf(string(b), fileFormat, &day, &units, &searches); err != nil || day != today {
		return
	}
	m.units, m.searches = max(m.units, units), max(m.searches, searches)
}

package main

import (
	"bytes"
	"io"
	"strings"
	"unicode"
)

// tableWriter aligns tab-separated columns by terminal display width rather
// than rune count, so emojis and fullwidth characters do not skew later
// columns (todo R.8).
type tableWriter struct {
	out io.Writer
	pad int
	buf bytes.Buffer
}

func newTable(out io.Writer, pad int) *tableWriter {
	return &tableWriter{out: out, pad: pad}
}

func (t *tableWriter) Write(p []byte) (int, error) {
	return t.buf.Write(p)
}

func (t *tableWriter) Flush() error {
	if t.buf.Len() == 0 {
		return nil
	}
	raw := t.buf.String()
	t.buf.Reset()

	trailingNL := strings.HasSuffix(raw, "\n")
	if trailingNL {
		raw = raw[:len(raw)-1]
	}
	lines := strings.Split(raw, "\n")
	rows := make([][]string, len(lines))
	var widths []int
	for i, line := range lines {
		cols := strings.Split(line, "\t")
		rows[i] = cols
		// The last column is never padded, so only 0..len-2 drive widths.
		for c := 0; c < len(cols)-1; c++ {
			w := displayWidth(cols[c])
			if c >= len(widths) {
				widths = append(widths, w)
			} else if w > widths[c] {
				widths[c] = w
			}
		}
	}

	var out strings.Builder
	for i, cols := range rows {
		for c, col := range cols {
			out.WriteString(col)
			if c < len(cols)-1 {
				spaces := widths[c] - displayWidth(col) + t.pad
				if spaces < 1 {
					spaces = 1
				}
				out.WriteString(strings.Repeat(" ", spaces))
			}
		}
		if i < len(rows)-1 || trailingNL {
			out.WriteByte('\n')
		}
	}
	_, err := io.WriteString(t.out, out.String())
	return err
}

// displayWidth estimates how many monospace terminal cells s occupies.
func displayWidth(s string) int {
	w := 0
	zwj := false
	for _, r := range s {
		if r == '\u200d' { // zero-width joiner glues the next emoji into this glyph
			zwj = true
			continue
		}
		if isZeroWidth(r) {
			continue
		}
		if zwj {
			zwj = false
			continue
		}
		if isWide(r) {
			w += 2
		} else {
			w++
		}
	}
	return w
}

func isZeroWidth(r rune) bool {
	if r >= 0xFE00 && r <= 0xFE0F { // variation selectors (e.g. U+FE0F emoji presentation)
		return true
	}
	if r >= 0x1F3FB && r <= 0x1F3FF { // emoji skin-tone modifiers
		return true
	}
	return unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) || unicode.Is(unicode.Cf, r)
}

func isWide(r rune) bool {
	switch {
	case r >= 0x1F000: // emojis, pictographs, supplemental CJK
		return true
	case r >= 0x2600 && r <= 0x27BF: // misc symbols & dingbats (e.g. ❤️, ✨)
		return true
	case r >= 0x2300 && r <= 0x23FF, r >= 0x2B00 && r <= 0x2BFF: // technical & misc symbols (⌚, ⭐)
		return true
	case r >= 0x1100 && r <= 0x115F, // Hangul Jamo
		r >= 0x2E80 && r <= 0xA4CF, // CJK, Hiragana, Katakana, Yi
		r >= 0xAC00 && r <= 0xD7A3, // Hangul Syllables
		r >= 0xF900 && r <= 0xFAFF, // CJK Compatibility Ideographs
		r >= 0xFE10 && r <= 0xFE6F, // Vertical / Small Forms
		r >= 0xFF00 && r <= 0xFF60, // Fullwidth Forms
		r >= 0xFFE0 && r <= 0xFFE6:
		return true
	}
	return false
}

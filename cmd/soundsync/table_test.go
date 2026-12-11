package main

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func TestDisplayWidth(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"Covers", 6},
		{"Tristes 😢😓", 12},
		{"Surfin' 🏄", 10},
		{"Para regresar 😈💕💝", 20},
		{"cafe\u0301", 4}, // combining acute accent
		{"❤️", 2},         // U+2764 + U+FE0F variation selector
		{"👨‍👩‍👧", 2},      // ZWJ family emoji
		{"👋🏽", 2},         // emoji + skin tone modifier
		{"日本語", 6},        // wide CJK
	}
	for _, c := range cases {
		if got := displayWidth(c.in); got != c.want {
			t.Errorf("displayWidth(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestTableAlignsEmojisByVisualWidth(t *testing.T) {
	var buf bytes.Buffer
	tw := newTable(&buf, 2)
	fmt.Fprintln(tw, "  #\tNAME\tTRACKS")
	fmt.Fprintln(tw, "  1\tTristes 😢😓\t6")
	fmt.Fprintln(tw, "  2\tTwelve chars\t7")
	tw.Flush()

	lines := strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("got %d lines:\n%s", len(lines), buf.String())
	}
	// Each row's TRACKS column must start at the same visual column.
	col := func(line, marker string) int {
		i := strings.Index(line, marker)
		if i < 0 {
			t.Fatalf("line %q missing %q", line, marker)
		}
		return displayWidth(line[:i])
	}
	c0, c1, c2 := col(lines[0], "TRACKS"), col(lines[1], "6"), col(lines[2], "7")
	if c0 != c1 || c1 != c2 {
		t.Errorf("misaligned TRACKS columns (%d, %d, %d):\n%s", c0, c1, c2, buf.String())
	}
}

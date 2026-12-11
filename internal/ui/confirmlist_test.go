package ui

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func TestConfirmList(t *testing.T) {
	lines := []Line{{Note, "  would add a"}}
	for _, tc := range []struct {
		keys          string
		yes, canceled bool
	}{
		{"\r", false, false},
		{"y", true, false},
		{"n", false, false},
		{"\x1b[C\r", true, false},
		{"\x1b[C\x1b[D\r", false, false},
		{"\x1b", false, true},
		{"\x03", false, true},
	} {
		yes, canceled := keys(tc.keys).ConfirmList("Changes:", lines, "Go?")
		if yes != tc.yes || canceled != tc.canceled {
			t.Errorf("keys %q: got (%v, %v), want (%v, %v)", tc.keys, yes, canceled, tc.yes, tc.canceled)
		}
	}
}

func TestConfirmListScrolls(t *testing.T) {
	var lines []Line
	for i := range 60 {
		lines = append(lines, Line{Note, fmt.Sprintf("  would change file-%02d, and this text is long enough to wrap at eighty columns", i)})
	}
	m := newListConfirm("Changes:", lines, "Go?")
	view := func() []string {
		out := strings.Split(ansi.ReplaceAllString(m.View().Content, ""), "\n")
		if len(out) > 24 {
			t.Errorf("the screen is %d lines high, more than 24", len(out))
		}
		for _, l := range out {
			if w := lipgloss.Width(l); w > 80 {
				t.Errorf("a line is %d columns wide, more than 80: %q", w, l)
			}
		}
		return out
	}
	first := view()
	if first[0] != "Changes:" || !strings.Contains(first[1], "file-00") || !strings.HasPrefix(first[len(first)-2], "Go?") {
		t.Errorf("the screen does not start with the header and the first change, or does not end with the question:\n%s", strings.Join(first, "\n"))
	}
	for range 200 {
		m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	}
	if last := view(); !slices.ContainsFunc(last, func(l string) bool { return strings.Contains(l, "file-59") }) || strings.Contains(last[1], "file-00") {
		t.Errorf("scrolling down did not reach the last change:\n%s", strings.Join(last, "\n"))
	}
}

func TestConfirmListDumbTerminal(t *testing.T) {
	t.Setenv("TERM", "dumb")
	if yes, _ := keys("y").ConfirmList("Changes:", []Line{{Note, "  would add a"}}, "Go?"); !yes {
		t.Error("y on a dumb terminal did not answer yes")
	}
}

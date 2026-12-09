package ui

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func tree() []Option {
	return []Option{
		{Value: "profile", Label: "Select profile", Preview: "Tells envsetup what kind of machine this is."},
		{Value: "shell", Label: "Shell", Desc: "Link shell config, Set up zsh", Preview: "Opens Link shell config and Set up zsh.", Children: []Option{
			{Value: "shell/link", Label: "Link shell config", Preview: "Copies shell/ and loads it."},
			{Value: "shell/zsh", Label: "Set up zsh", Preview: "Installs zsh."},
		}},
		{Value: "quit", Label: "Quit", Preview: "Closes the menu."},
	}
}

func keyPress(k string) tea.KeyPressMsg {
	switch k {
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "left":
		return tea.KeyPressMsg{Code: tea.KeyLeft}
	case "right":
		return tea.KeyPressMsg{Code: tea.KeyRight}
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case "backspace":
		return tea.KeyPressMsg{Code: tea.KeyBackspace}
	case "ctrl+c":
		return tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
	}
	return tea.KeyPressMsg{Code: []rune(k)[0], Text: k}
}

func drive(c *columns, keys ...string) {
	for _, k := range keys {
		c.Update(keyPress(k))
	}
}

func screen(t *testing.T, c *columns, width, height int) []string {
	t.Helper()
	c.Update(tea.WindowSizeMsg{Width: width, Height: height})
	lines := strings.Split(ansi.ReplaceAllString(c.View().Content, ""), "\n")
	if len(lines) > height {
		t.Errorf("the menu is %d lines high, more than %d:\n%s", len(lines), height, strings.Join(lines, "\n"))
	}
	for _, l := range lines {
		if w := lipgloss.Width(l); w > width {
			t.Errorf("a line is %d columns wide, more than %d: %q", w, width, l)
		}
	}
	return lines
}

func row(lines []string, text string) string {
	if i := slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, text) }); i >= 0 {
		return lines[i]
	}
	return ""
}

func TestColumnsWide(t *testing.T) {
	c := newColumns("Profile: home", tree())
	for _, tc := range []struct {
		keys    []string
		title   string
		columns [][]string
	}{
		{nil, "", [][]string{{"Profile: home", "> Select profile", "Tells envsetup what kind of machine this is."}, {"Shell"}}},
		{[]string{"j"}, "", [][]string{{"Profile: home", "  Select profile", "Opens Link shell config and Set up zsh."}, {"> Shell"}, {"Quit", "Link shell config"}, {"Set up zsh"}}},
		{[]string{"l"}, "Shell", [][]string{{"  Select profile", "> Link shell config", "Copies shell/ and loads it."}, {"> Shell", "Set up zsh"}, {"Quit"}}},
		{[]string{"j"}, "Shell", [][]string{{"  Select profile", "  Link shell config", "Installs zsh."}, {"> Shell", "> Set up zsh"}}},
		{[]string{"h"}, "", [][]string{{"Profile: home", "  Select profile", "Opens Link shell config"}, {"> Shell"}, {"Quit", "Link shell config"}}},
		{[]string{"/", "q"}, "/q", [][]string{{"Profile: home", "> Quit", "Closes the menu."}}},
	} {
		drive(c, tc.keys...)
		lines := screen(t, c, 120, 30)
		text := strings.Join(lines, "\n")
		if strings.TrimSpace(lines[0]) != tc.title {
			t.Errorf("after %q: the title is %q, want %q:\n%s", tc.keys, lines[0], tc.title, text)
		}
		for _, cols := range tc.columns {
			r := row(lines, cols[0])
			for i := 1; i < len(cols); i++ {
				if before, _, found := strings.Cut(r, cols[i]); !found || !strings.Contains(before, cols[i-1]) {
					t.Errorf("after %q: want %q, then %q on one row:\n%s", tc.keys, cols[i-1], cols[i], text)
				}
			}
			if r == "" {
				t.Errorf("after %q: no row with %q:\n%s", tc.keys, cols[0], text)
			}
		}
		if !strings.Contains(lines[len(lines)-1], "esc/ctrl+c cancel") {
			t.Errorf("after %q: the last line is not the help line:\n%s", tc.keys, text)
		}
	}
}

func TestColumnsNarrow(t *testing.T) {
	c := newColumns("Profile: home", tree())
	lines := screen(t, c, 80, 24)
	if lines[0] != "Profile: home" || !strings.HasPrefix(lines[1], "> Select profile") || !strings.Contains(lines[2], "Shell  Link shell config, Set up zsh") {
		t.Errorf("want the header, then the list with descriptions:\n%s", strings.Join(lines, "\n"))
	}
	if i := slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, "Tells envsetup") }); i <= 3 {
		t.Errorf("want the preview below the list:\n%s", strings.Join(lines, "\n"))
	}
	drive(c, "j", "l")
	lines = screen(t, c, 80, 24)
	if lines[0] != "Shell" || !strings.HasPrefix(lines[1], "> Link shell config") || row(lines, "Copies shell/") == "" {
		t.Errorf("want the group name, its children and a preview:\n%s", strings.Join(lines, "\n"))
	}
	if short := screen(t, c, 80, 6); row(short, "Copies shell/") != "" || row(short, "> Link shell config") == "" {
		t.Errorf("on a 6-line terminal, want the list without a preview:\n%s", strings.Join(short, "\n"))
	}
}

func TestColumnsScroll(t *testing.T) {
	var opts []Option
	for _, name := range []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j"} {
		opts = append(opts, Option{Value: name, Children: Options(name + "1")})
	}
	c := newColumns("", opts)
	drive(c, "down", "down", "down", "down", "down", "down", "down", "down", "down", "down")
	lines := screen(t, c, 120, 8)
	if row(lines, "> j") == "" || row(lines, "  a") != "" {
		t.Errorf("want the list scrolled to the cursor:\n%s", strings.Join(lines, "\n"))
	}
}

func TestColumnsHelpListsEveryKey(t *testing.T) {
	lines := screen(t, newColumns("", tree()), 120, 30)
	for _, b := range []struct{ keys, help string }{
		{"↑/k", "up"}, {"↓/j", "down"}, {"→/l/enter", "open"}, {"←/h", "back"}, {"/", "filter"}, {"esc/ctrl+c", "cancel"},
	} {
		if !strings.Contains(lines[len(lines)-1], b.keys+" "+b.help) {
			t.Errorf("the help line has no %q: %q", b.keys+" "+b.help, lines[len(lines)-1])
		}
	}
}

func TestColumnsKeys(t *testing.T) {
	for _, tc := range []struct {
		keys     []string
		want     string
		picked   bool
		done     bool
		selected string
	}{
		{keys: []string{"enter"}, want: "profile", picked: true, done: true},
		{keys: []string{"l"}, want: "profile", picked: true, done: true},
		{keys: []string{"j", "l", "enter"}, want: "shell/link", picked: true, done: true},
		{keys: []string{"down", "right", "down", "right"}, want: "shell/zsh", picked: true, done: true},
		{keys: []string{"j", "j", "k", "enter", "j", "enter"}, want: "shell/zsh", picked: true, done: true},
		{keys: []string{"up", "k", "enter"}, want: "profile", picked: true, done: true},
		{keys: []string{"j", "j", "j", "j", "enter"}, want: "quit", picked: true, done: true},
		{keys: []string{"j", "l", "h"}, selected: "Shell"},
		{keys: []string{"j", "l", "left", "j"}, selected: "Quit"},
		{keys: []string{"j", "l", "esc"}, selected: "Shell"},
		{keys: []string{"h", "left"}, selected: "Select profile"},
		{keys: []string{"esc"}, done: true},
		{keys: []string{"j", "l", "esc", "esc"}, done: true},
		{keys: []string{"j", "l", "ctrl+c"}, done: true},
		{keys: []string{"/", "q", "enter"}, want: "quit", picked: true, done: true},
		{keys: []string{"/", "s", "h", "enter", "/", "z", "enter"}, want: "shell/zsh", picked: true, done: true},
		{keys: []string{"/", "j", "k", "h", "l"}, selected: "no match"},
		{keys: []string{"/", "z", "z", "enter"}, selected: "no match"},
		{keys: []string{"/", "q", "backspace", "backspace", "j"}, selected: "Shell"},
		{keys: []string{"/", "s", "l", "esc"}, done: true},
		{keys: []string{"j", "l", "/", "z", "left"}, selected: "Shell"},
	} {
		c := newColumns("", tree())
		drive(c, tc.keys...)
		if c.value != tc.want || c.picked != tc.picked || c.done != tc.done {
			t.Errorf("keys %q: got (%q, picked %v, done %v), want (%q, %v, %v)", tc.keys, c.value, c.picked, c.done, tc.want, tc.picked, tc.done)
		}
		if tc.selected == "" {
			continue
		}
		o, ok := c.hovered()
		if got := map[bool]string{true: o.label(), false: "no match"}[ok]; got != tc.selected || len(c.stack) != 1 {
			t.Errorf("keys %q: the cursor is on %q in column %d, want %q in the top column", tc.keys, got, len(c.stack), tc.selected)
		}
	}
}

func TestChooseTree(t *testing.T) {
	for _, tc := range []struct {
		keys   string
		want   string
		wantOK bool
	}{
		{"jl\r", "shell/link", true},
		{"jljl", "shell/zsh", true},
		{"jlh\x1b", "", false},
		{"jl\x03", "", false},
	} {
		got, ok := keys(tc.keys).Choose("Profile: home", tree()...)
		if got != tc.want || ok != tc.wantOK {
			t.Errorf("keys %q: got (%q, %v), want (%q, %v)", tc.keys, got, ok, tc.want, tc.wantOK)
		}
	}
	t.Setenv("TERM", "dumb")
	if got, ok := keys("3\n").Choose("Profile: home", tree()...); got != "quit" || !ok {
		t.Errorf("Choose on a dumb terminal: got (%q, %v), want (quit, true)", got, ok)
	}
}

func TestScriptChooseTree(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SMOKE_LOG", filepath.Join(dir, "log"))
	t.Setenv("SMOKE_CHOICES", filepath.Join(dir, "choices"))
	write(t, os.Getenv("SMOKE_CHOICES"), "shell\nESC\nshell\nshell/zsh\n")
	if got, ok := New().Choose("Profile: home", tree()...); got != "shell/zsh" || !ok {
		t.Errorf("got (%q, %v), want (shell/zsh, true)", got, ok)
	}
	top := "gum choose Select profile Shell  Link shell config, Set up zsh Quit\n"
	group := "gum choose --header Shell Link shell config Set up zsh\n"
	if got, want := read(t, os.Getenv("SMOKE_LOG")), top+group+top+group; got != want {
		t.Errorf("logged:\n%s\nwant:\n%s", got, want)
	}
}

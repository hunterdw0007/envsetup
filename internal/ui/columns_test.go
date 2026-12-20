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
		{nil, "Profile: home", [][]string{{"> Select profile", "Tells envsetup what kind of machine this is."}, {"Shell"}}},
		{[]string{"j"}, "Profile: home", [][]string{{"  Select profile", "Opens Link shell config and Set up zsh."}, {"> Shell"}, {"Quit", "Link shell config"}, {"Set up zsh"}}},
		{[]string{"l"}, "Profile: home › Shell", [][]string{{"  Select profile", "> Link shell config", "Copies shell/ and loads it."}, {"> Shell", "Set up zsh"}, {"Quit"}}},
		{[]string{"j"}, "Profile: home › Shell", [][]string{{"  Select profile", "  Link shell config", "Installs zsh."}, {"> Shell", "> Set up zsh"}}},
		{[]string{"h"}, "Profile: home", [][]string{{"  Select profile", "Opens Link shell config"}, {"> Shell"}, {"Quit", "Link shell config"}}},
		{[]string{"/", "q"}, "Profile: home  /q", [][]string{{"> Quit", "Closes the menu."}}},
	} {
		drive(c, tc.keys...)
		lines := screen(t, c, 120, 30)
		text := strings.Join(lines, "\n")
		if lines[0] != "envsetup" || lines[1] != tc.title {
			t.Errorf("after %q: the title bar and path are %q and %q, want envsetup and %q:\n%s", tc.keys, lines[0], lines[1], tc.title, text)
		}
		if !strings.HasPrefix(lines[2], "╭") || !strings.HasPrefix(lines[len(lines)-2], "╰") {
			t.Errorf("after %q: want bordered columns between the path and the help:\n%s", tc.keys, text)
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
	if lines[1] != "Profile: home" || !strings.HasPrefix(lines[3], "│ > Select profile") || strings.Trim(lines[4], "│ ") != "Shell" {
		t.Errorf("want the path, then the list in a box without descriptions:\n%s", strings.Join(lines, "\n"))
	}
	if i := slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, "Tells envsetup") }); i <= slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, "Quit") }) {
		t.Errorf("want the preview below the list:\n%s", strings.Join(lines, "\n"))
	}
	drive(c, "j", "l")
	lines = screen(t, c, 80, 24)
	if lines[1] != "Profile: home › Shell" || !strings.HasPrefix(lines[3], "│ > Link shell config") || row(lines, "Copies shell/") == "" {
		t.Errorf("want the profile and the group in the header, then the children and a preview:\n%s", strings.Join(lines, "\n"))
	}
	if short := screen(t, c, 80, 6); row(short, "Copies shell/") != "" || row(short, "> Link shell config") == "" {
		t.Errorf("on a 6-line terminal, want the list without a preview:\n%s", strings.Join(short, "\n"))
	}
}

func TestColumnsShortTerminal(t *testing.T) {
	for _, size := range [][2]int{{120, 4}, {120, 3}, {120, 1}, {80, 2}, {80, 1}} {
		c := newColumns("Profile: home", tree())
		drive(c, "j", "j")
		if lines := screen(t, c, size[0], size[1]); row(lines, "> Quit") == "" {
			t.Errorf("at %dx%d, want the cursor on Quit:\n%s", size[0], size[1], strings.Join(lines, "\n"))
		}
		drive(c, "k", "l", "j")
		if lines := screen(t, c, size[0], size[1]); row(lines, "> Set up zsh") == "" {
			t.Errorf("at %dx%d, want the cursor on Set up zsh:\n%s", size[0], size[1], strings.Join(lines, "\n"))
		}
	}
}

var helpItems = []string{"↑/k up", "↓/j down", "→/l/enter open", "←/h back", "/ filter", "esc/ctrl+c cancel"}

func TestColumnsHelpWrapsOnNarrowTerminal(t *testing.T) {
	for _, width := range []int{120, 80, 60, 40, 20} {
		lines := screen(t, newColumns("Profile: home", tree()), width, 30)
		start := slices.IndexFunc(lines, func(l string) bool { return strings.HasPrefix(l, "↑/k up") })
		if start < 0 {
			t.Fatalf("at %d columns, no help line:\n%s", width, strings.Join(lines, "\n"))
		}
		help := strings.Join(lines[start:], " • ")
		for _, item := range helpItems {
			if !strings.Contains(help, item) {
				t.Errorf("at %d columns, the help has no %q:\n%s", width, item, strings.Join(lines[start:], "\n"))
			}
		}
		wantLines := 1
		if width < 80 {
			wantLines = 2
		}
		if width >= 60 && len(lines)-start != wantLines {
			t.Errorf("at %d columns, the help is %d lines, want %d", width, len(lines)-start, wantLines)
		}
	}
}

func TestColumnsNarrowEveryHeight(t *testing.T) {
	for _, width := range []int{80, 60, 40} {
		for height := 1; height <= 30; height++ {
			for _, keys := range [][]string{nil, {"j", "j"}, {"j", "l", "j"}, {"/", "z", "z"}} {
				c := newColumns("Profile: home", tree())
				drive(c, keys...)
				lines := screen(t, c, width, height)
				if !keysOK(c, lines) {
					t.Errorf("at %dx%d after %q, the cursor row is missing:\n%s", width, height, keys, strings.Join(lines, "\n"))
				}
			}
		}
	}
}

func keysOK(c *columns, lines []string) bool {
	o, ok := c.hovered()
	if !ok {
		return row(lines, "no match") != ""
	}
	return row(lines, "> "+o.label()) != ""
}

func TestColumnsHeightIsFixed(t *testing.T) {
	for _, width := range []int{60, 120} {
		c := newColumns("Profile: home", tree())
		first := screen(t, c, width, 30)
		for _, k := range []string{"j", "j", "j", "/", "q", "z", "backspace", "backspace"} {
			drive(c, k)
			if lines := screen(t, c, width, 30); len(lines) != len(first) {
				t.Errorf("at %d columns after %q, the menu is %d lines high, want %d as on the first item:\n%s", width, k, len(lines), len(first), strings.Join(lines, "\n"))
			}
		}
	}
	c := newColumns("Profile: home", tree())
	c.stack[0].cursor = 1
	lines := screen(t, c, 60, 30)
	if i, j := slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, "Opens Link shell config") }), slices.IndexFunc(lines, func(l string) bool { return strings.Trim(l, "│ ") == "Set up zsh" }); i < 0 || j <= i {
		t.Errorf("want the group's children below its preview:\n%s", strings.Join(lines, "\n"))
	}
}

func TestColumnsResize(t *testing.T) {
	c := newColumns("Profile: home", tree())
	drive(c, "j", "l")
	for _, tc := range []struct {
		width int
		title string
	}{{120, "Profile: home › Shell"}, {80, "Profile: home › Shell"}, {120, "Profile: home › Shell"}, {60, "Profile: home › Shell"}} {
		lines := screen(t, c, tc.width, 24)
		wide := strings.Contains(row(lines, "> Link shell config"), "Select profile")
		if lines[1] != tc.title || wide != (tc.width >= wideWidth) {
			t.Errorf("at %d columns, want the title %q and three columns %v:\n%s", tc.width, tc.title, tc.width >= wideWidth, strings.Join(lines, "\n"))
		}
	}
}

func TestClipEndsWithEllipsis(t *testing.T) {
	if got := clip("Select profile", 8); got != "Select …" {
		t.Errorf("clip = %q, want %q", got, "Select …")
	}
	for _, tc := range []struct {
		text  string
		width int
		want  string
	}{{"Quit", 8, "Quit"}, {"Quit", 2, "Q…"}, {"Quit", 1, "…"}, {"Quit", 0, ""}, {"Quit", -1, ""}} {
		if got := clip(tc.text, tc.width); got != tc.want {
			t.Errorf("clip(%q, %d) = %q, want %q", tc.text, tc.width, got, tc.want)
		}
	}
}

func rightColumn(lines []string, first string) string {
	start := slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, first) })
	if start < 0 {
		return ""
	}
	offset := strings.Index(lines[start], first)
	var right []string
	for _, l := range lines[start:] {
		if strings.HasPrefix(l, "│") && len(l) > offset {
			right = append(right, strings.TrimSuffix(strings.TrimSpace(l[offset:]), "│"))
		}
	}
	return strings.Join(strings.Fields(strings.Join(right, " ")), " ")
}

func TestColumnsGroupPreview(t *testing.T) {
	previews := map[string]string{
		"Config":   "Dry run: nothing changes. Opens Paste config and Edit config. They change your own config.sh, never this repo.",
		"Software": "Dry run: nothing changes. Select a profile first. Opens Install packages (12) and Run installers (3). It uses sudo and the network.",
	}
	opts := []Option{
		{Value: "profile", Label: "Select profile (current: none)", Preview: "Dry run: nothing changes. Tells envsetup what kind of machine this is."},
		{Value: "config", Label: "Config", Preview: previews["Config"], Children: []Option{{Value: "config/paste", Label: "Paste config"}, {Value: "config/edit", Label: "Edit config"}}},
		{Value: "software", Label: "Software", Preview: previews["Software"], Children: []Option{{Value: "software/packages", Label: "Install packages"}, {Value: "software/installers", Label: "Run installers"}}},
	}
	for _, width := range []int{wideWidth, 120} {
		c := newColumns("Profile: none", opts)
		for _, group := range []struct{ label, first, last string }{{"Config", "Paste config", "Edit config"}, {"Software", "Install packages", "Run installers"}} {
			drive(c, "j")
			lines := screen(t, c, width, 24)
			right := rightColumn(lines[:len(lines)-1], "Dry run:")
			if want := previews[group.label] + " " + group.first + " " + group.last; right != want {
				t.Errorf("at %d columns, the right column for %s is %q, want %q", width, group.label, right, want)
			}
		}
	}
}

func TestColumnsWidthCutoff(t *testing.T) {
	label := "Select profile (current: work (full))"
	opts := append([]Option{{Value: "profile", Label: label, Preview: "About profiles."}}, tree()[1:]...)
	c := newColumns("Profile: work (full)", opts)
	if lines := screen(t, c, wideWidth-1, 24); lines[1] != "Profile: work (full)" || !strings.HasPrefix(lines[3], "│ > "+label) || row(lines, "About profiles.") == row(lines, label) {
		t.Errorf("at %d columns, want one list under the path, and the preview below it:\n%s", wideWidth-1, strings.Join(lines, "\n"))
	}
	if lines := screen(t, c, wideWidth, 24); !strings.Contains(row(lines, "About profiles."), "> "+label+" │") {
		t.Errorf("at %d columns, want the whole label and the preview on one row:\n%s", wideWidth, strings.Join(lines, "\n"))
	}
	drive(c, "j", "l")
	if lines := screen(t, c, wideWidth, 24); !strings.Contains(row(lines, label), "  "+label+" │") {
		t.Errorf("at %d columns in a group, want the whole label in the left column:\n%s", wideWidth, strings.Join(lines, "\n"))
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
	for _, item := range helpItems {
		if !strings.Contains(lines[len(lines)-1], item) {
			t.Errorf("the help line has no %q: %q", item, lines[len(lines)-1])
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
		{keys: []string{"j", "j", "/", "backspace", "enter"}, want: "quit", picked: true, done: true},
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

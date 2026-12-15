package ui

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"slices"
	"strings"
	"syscall"
	"testing"
	"testing/iotest"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func toggleItems() []Option {
	return []Option{
		{Value: "a", Label: "alpha 1.0", Desc: "first", Preview: "Installs alpha."},
		{Value: "b", Label: "beta 2.0", Preview: "Installs beta."},
		{Value: "c", Label: "gamma 3.0", Preview: "Installs gamma."},
	}
}

var runAction = Option{Value: "run", Label: "Run installers"}

func toggleScreen(t *testing.T, m *toggles, width, height int) []string {
	t.Helper()
	m.Update(tea.WindowSizeMsg{Width: width, Height: height})
	lines := strings.Split(ansi.ReplaceAllString(m.View().Content, ""), "\n")
	if len(lines) > height {
		t.Errorf("the list is %d lines high, more than %d:\n%s", len(lines), height, strings.Join(lines, "\n"))
	}
	for _, l := range lines {
		if w := lipgloss.Width(l); w > width {
			t.Errorf("a line is %d columns wide, more than %d: %q", w, width, l)
		}
	}
	return lines
}

func TestToggleKeys(t *testing.T) {
	for _, tc := range []struct {
		keys    []string
		actions []Option
		on      []string
		action  string
		acting  bool
		done    bool
	}{
		{keys: []string{" ", "enter"}, on: []string{"a", "b"}, done: true},
		{keys: []string{"j", " ", "h"}, done: true},
		{keys: []string{"down", "down", " ", "up", " ", "left"}, on: []string{"c"}, done: true},
		{keys: []string{" ", " ", " ", "enter"}, on: []string{"a", "b"}, done: true},
		{keys: []string{" ", "esc"}, on: []string{"a", "b"}, done: true},
		{keys: []string{" ", "ctrl+c"}, on: []string{"a", "b"}, done: true},
		{keys: []string{"l", "right", "r", "x"}, on: []string{"b"}},
		{keys: []string{"k", " ", "r"}, actions: []Option{runAction}, on: []string{"a", "b"}, action: "run", done: true},
		{keys: []string{"x"}, actions: []Option{runAction}, on: []string{"b"}, acting: true, done: true},
		{keys: []string{"/", "g", "a", "m", " "}, on: []string{"b", "c"}},
		{keys: []string{"/", "h", "j", "k", "l", "r", "x"}, on: []string{"b"}},
		{keys: []string{"/", "g", "backspace", "backspace", "j", " ", "enter"}, done: true},
		{keys: []string{"/", "z", "z", " ", "enter"}, on: []string{"b"}, done: true},
		{keys: []string{"/", "g", "esc", " "}, on: []string{"b", "c"}},
		{keys: []string{"/", "g", "esc", "esc"}, on: []string{"b"}, done: true},
		{keys: []string{"/", "g", " ", "ctrl+c"}, on: []string{"b", "c"}, done: true},
	} {
		m := newToggles("Extras", toggleItems(), []string{"b"}, tc.actions)
		for _, k := range tc.keys {
			m.Update(keyPress(k))
		}
		got := onValues(m.items, m.on)
		if !slices.Equal(got, tc.on) || m.action != tc.action || m.acting != tc.acting || m.done != tc.done {
			t.Errorf("keys %q: got (on %q, action %q, acting %v, done %v), want (%q, %q, %v, %v)",
				tc.keys, got, m.action, m.acting, m.done, tc.on, tc.action, tc.acting, tc.done)
		}
	}
}

func TestToggleWide(t *testing.T) {
	m := newToggles("Extras", toggleItems(), []string{"b"}, []Option{runAction})
	m.Update(keyPress("j"))
	lines := toggleScreen(t, m, 120, 30)
	text := strings.Join(lines, "\n")
	if first := row(lines, "○ alpha 1.0"); lines[1] != "Extras" || !strings.Contains(first, "  ○ alpha 1.0") || !strings.Contains(first, "Installs beta.") {
		t.Errorf("want the path, the items and the preview of the item under the cursor:\n%s", text)
	}
	if row(lines, "> ● beta 2.0") == "" {
		t.Errorf("want the cursor on beta, which is on:\n%s", text)
	}
	m.Update(keyPress(" "))
	if r := row(toggleScreen(t, m, 120, 30), "> ○ beta 2.0"); r == "" {
		t.Errorf("space did not turn beta off:\n%s", text)
	}
	help := lines[len(lines)-1]
	for _, want := range []string{"↑/k up", "↓/j down", "space toggle", "/ filter", "r run", "x actions", "enter/←/h/esc save and go back"} {
		if !strings.Contains(help, want) {
			t.Errorf("the help line has no %q: %q", want, help)
		}
	}
}

func TestToggleNarrow(t *testing.T) {
	m := newToggles("Git settings", toggleItems(), nil, nil)
	lines := toggleScreen(t, m, 80, 24)
	text := strings.Join(lines, "\n")
	if lines[1] != "Git settings" || strings.Trim(lines[3], "│ ") != "> ○ alpha 1.0" || row(lines, "Installs alpha.") == "" {
		t.Errorf("want the path, the items and a preview:\n%s", text)
	}
	if help := lines[len(lines)-1]; strings.Contains(help, "r run") || strings.Contains(help, "actions") || !strings.Contains(help, "space toggle") {
		t.Errorf("without actions, the help line lists r or x: %q", help)
	}
	m.Update(keyPress("/"))
	m.Update(keyPress("b"))
	if lines := toggleScreen(t, m, 80, 24); lines[1] != "Git settings  /b" || !strings.HasPrefix(lines[3], "│ > ○ beta 2.0") {
		t.Errorf("want the filter in the title and beta first:\n%s", strings.Join(lines, "\n"))
	}
	m.Update(keyPress("esc"))
	if lines := toggleScreen(t, m, 80, 24); lines[1] != "Git settings" || row(lines, "> ○ beta 2.0") == "" {
		t.Errorf("esc did not close only the filter, with the cursor still on beta:\n%s", strings.Join(lines, "\n"))
	}
	m.Update(keyPress("esc"))
	if m.View().Content != "" {
		t.Errorf("a closed list still draws: %q", m.View().Content)
	}
}

func TestToggleHelpWraps(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {60, 24}, {40, 20}} {
		m := newToggles("Extras", toggleItems(), nil, []Option{runAction})
		lines := toggleScreen(t, m, size[0], size[1])
		text := strings.Join(lines, "\n")
		for _, want := range []string{"> ○ alpha 1.0", "Installs alpha.", "space toggle", "r run", "x actions", "enter/←/h/esc save and go back"} {
			if !strings.Contains(text, want) {
				t.Errorf("at %dx%d, no %q:\n%s", size[0], size[1], want, text)
			}
		}
	}
}

func TestTermToggle(t *testing.T) {
	for _, tc := range []struct {
		keys   string
		on     []string
		action string
	}{
		{" \r", []string{"a", "b"}, ""},
		{"j h", nil, ""},
		{" \x1b", []string{"a", "b"}, ""},
		{"jj r", []string{"b", "c"}, "run"},
	} {
		on, action := keys(tc.keys).Toggle("Extras", toggleItems(), []string{"b"}, runAction)
		if !slices.Equal(on, tc.on) || action != tc.action {
			t.Errorf("keys %q: got (%q, %q), want (%q, %q)", tc.keys, on, action, tc.on, tc.action)
		}
	}
	t.Setenv("TERM", "dumb")
	var out bytes.Buffer
	tm := &term{in: iotest.OneByteReader(strings.NewReader("1\n2\n0\n")), out: &out}
	if on, action := tm.Toggle("Extras", toggleItems(), []string{"b"}, runAction); !slices.Equal(on, []string{"a"}) || action != "" {
		t.Errorf("Toggle on a dumb terminal: got (%q, %q), want ([a], \"\")", on, action)
	}
	if text := ansi.ReplaceAllString(out.String(), ""); !strings.Contains(text, "Extras") || !strings.Contains(text, "gamma 3.0") {
		t.Errorf("the plain list drew no header or no items:\n%s", text)
	}
}

func TestScriptToggleEscKeepsTheSet(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SMOKE_LOG", dir+"/log")
	t.Setenv("SMOKE_CHOICES", dir+"/choices")
	write(t, dir+"/choices", "ESC\n")
	for range 2 {
		if on, action := New().Toggle("Extras", toggleItems(), []string{"c", "a", "zeta"}, runAction); !slices.Equal(on, []string{"a", "c"}) || action != "" {
			t.Errorf("ESC or no answer: got (%q, %q), want ([a c], \"\")", on, action)
		}
	}
}

func TestScriptToggleSignal(t *testing.T) {
	if os.Getenv("UI_TOGGLE_SIGNAL") != "" {
		New().Toggle("Extras", toggleItems(), nil)
		return
	}
	dir := t.TempDir()
	write(t, dir+"/choices", "SIGTERM\n")
	cmd := exec.Command(os.Args[0], "-test.run=^TestScriptToggleSignal$")
	cmd.Env = append(os.Environ(), "UI_TOGGLE_SIGNAL=1", "SMOKE_CHOICES="+dir+"/choices", "SMOKE_LOG="+dir+"/log")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	err := cmd.Run()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.Sys().(syscall.WaitStatus).Signal() != syscall.SIGTERM {
		t.Errorf("SIGTERM as an answer: err %v, want a stop by SIGTERM", err)
	}
}

func TestScriptToggleUnknownItemExits(t *testing.T) {
	if os.Getenv("UI_UNKNOWN_ITEM") != "" {
		New().Toggle("Extras", toggleItems(), nil, runAction)
		return
	}
	for answer, want := range map[string]string{
		"a,zeta":                 `"zeta" is not an item of: alpha 1.0  first | beta 2.0 | gamma 3.0`,
		"a | Install everything": `"a | Install everything" is not an action of Extras`,
	} {
		dir := t.TempDir()
		write(t, dir+"/choices", answer+"\n")
		cmd := exec.Command(os.Args[0], "-test.run=^TestScriptToggleUnknownItemExits$")
		cmd.Env = append(os.Environ(), "UI_UNKNOWN_ITEM=1", "SMOKE_CHOICES="+dir+"/choices", "SMOKE_LOG="+dir+"/log")
		out, err := cmd.CombinedOutput()
		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.ExitCode() != 2 || !strings.Contains(string(out), want) {
			t.Errorf("answer %q: err %v, output:\n%s", answer, err, out)
		}
	}
}

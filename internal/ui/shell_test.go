package ui

import (
	"io"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

func newTestShell(t *testing.T, width, height int) *shell {
	t.Helper()
	s := newShell(&chrome{title: "envsetup v9.9.9"})
	w, err := newWork(func() {})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(w.close)
	s.work = w
	s.Update(tea.WindowSizeMsg{Width: width, Height: height})
	return s
}

func shellScreen(t *testing.T, s *shell) []string {
	t.Helper()
	lines := strings.Split(ansi.ReplaceAllString(s.View().Content, ""), "\n")
	if len(lines) > s.height {
		t.Errorf("the screen is %d lines high, more than %d", len(lines), s.height)
	}
	return lines
}

func waitFor(t *testing.T, s *shell, text string) []string {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		lines := shellScreen(t, s)
		if row(lines, text) != "" {
			return lines
		}
		if time.Now().After(deadline) {
			t.Fatalf("no %q on the screen:\n%s", text, strings.Join(lines, "\n"))
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func openMenu(s *shell) chan answer {
	reply := make(chan answer, 1)
	s.Update(pickMsg{header: "Profile: home", options: tree(), reply: reply})
	return reply
}

func pressKeys(s *shell, keys ...string) {
	for _, k := range keys {
		s.Update(keyPress(k))
	}
}

func TestShellRunsTheActionInTheWorkPane(t *testing.T) {
	s := newTestShell(t, 130, 30)
	reply := openMenu(s)
	pressKeys(s, "j", "l", "enter")
	if r := <-reply; r.text != "shell/link" || !r.ok {
		t.Fatalf("the menu answered %+v, want shell/link", r)
	}
	_, _ = io.WriteString(s.work.tty, "copied the shell config\n")
	lines := waitFor(t, s, "copied the shell config")
	r := row(lines, "copied the shell config")
	if !strings.Contains(r, "> Link shell config") || !strings.Contains(row(lines, "> Shell"), "Set up zsh") {
		t.Errorf("want the menu columns next to the output:\n%s", strings.Join(lines, "\n"))
	}
	if !strings.Contains(row(lines, "╭"), "Link shell config ─") || !strings.Contains(lines[len(lines)-1], "Keys go to Link shell config") {
		t.Errorf("want the work pane titled with the action, and the keys sent to it:\n%s", strings.Join(lines, "\n"))
	}
	pressKeys(s, "j")
	if lines := shellScreen(t, s); row(lines, "copied the shell config") == "" {
		t.Errorf("a key during the action moved the menu:\n%s", strings.Join(lines, "\n"))
	}
	openMenu(s)
	lines = shellScreen(t, s)
	if !strings.Contains(row(lines, "╭"), "Link shell config · done") || row(lines, "copied the shell config") == "" {
		t.Errorf("after the action, want its output and a done title:\n%s", strings.Join(lines, "\n"))
	}
	pressKeys(s, "j")
	if lines := shellScreen(t, s); row(lines, "copied the shell config") != "" || row(lines, "Installs zsh.") == "" {
		t.Errorf("moving the cursor did not bring the previews back:\n%s", strings.Join(lines, "\n"))
	}
}

func TestShellFailedTitle(t *testing.T) {
	s := newTestShell(t, 130, 30)
	reply := openMenu(s)
	pressKeys(s, "enter")
	<-reply
	s.Update(failMsg{})
	_, _ = io.WriteString(s.work.tty, "That step didn't finish.\n")
	waitFor(t, s, "That step didn't finish.")
	openMenu(s)
	if lines := shellScreen(t, s); !strings.Contains(row(lines, "╭"), "Select profile · failed") {
		t.Errorf("want a failed title:\n%s", strings.Join(lines, "\n"))
	}
}

func TestShellAsksInTheWorkPane(t *testing.T) {
	s := newTestShell(t, 130, 30)
	reply := openMenu(s)
	pressKeys(s, "j", "l", "enter")
	<-reply
	_, _ = io.WriteString(s.work.tty, "before the question\n")
	waitFor(t, s, "before the question")
	w := &confirmWidget{prompt: "Make these changes?", reply: make(chan [2]bool, 1)}
	s.Update(askMsg{w})
	lines := shellScreen(t, s)
	ask, out := row(lines, "Make these changes?"), row(lines, "before the question")
	if out == "" || strings.Index(ask, "Make these changes?") != strings.Index(out, "before the question") {
		t.Errorf("want the question in the work pane under the output:\n%s", strings.Join(lines, "\n"))
	}
	if !strings.Contains(lines[len(lines)-1], "y/n") {
		t.Errorf("want the question's keys in the key line: %q", lines[len(lines)-1])
	}
	pressKeys(s, "y")
	if r := <-w.reply; r != [2]bool{true, false} {
		t.Errorf("y answered %v, want yes", r)
	}
	if s.widget != nil {
		t.Error("the question stayed open")
	}
}

func TestShellWorkPaneTakesTheBody(t *testing.T) {
	for _, tc := range []struct {
		name   string
		width  int
		output string
	}{
		{"an editor's own screen", 130, "\x1b[?1049hEDITOR\n"},
		{"a narrow terminal", 90, "narrow output\n"},
	} {
		s := newTestShell(t, tc.width, 30)
		reply := openMenu(s)
		pressKeys(s, "j", "l", "enter")
		<-reply
		_, _ = io.WriteString(s.work.tty, tc.output)
		text := strings.TrimSpace(strings.TrimPrefix(tc.output, "\x1b[?1049h"))
		lines := waitFor(t, s, text)
		if row(lines, "Select profile") != "" || !strings.HasPrefix(row(lines, text), "│ "+text) {
			t.Errorf("%s: want the work pane across the whole body:\n%s", tc.name, strings.Join(lines, "\n"))
		}
		if !strings.HasPrefix(lines[2], "╭─ Link shell config") {
			t.Errorf("%s: the work pane lost its border or title:\n%s", tc.name, strings.Join(lines, "\n"))
		}
	}
}

func TestShellMenuKeepsItsPlace(t *testing.T) {
	s := newTestShell(t, 130, 30)
	reply := openMenu(s)
	pressKeys(s, "j", "l", "j", "enter")
	if r := <-reply; r.text != "shell/zsh" {
		t.Fatalf("got %q, want shell/zsh", r.text)
	}
	openMenu(s)
	if o, _ := s.menu.hovered(); o.Value != "shell/zsh" || len(s.menu.stack) != 2 {
		t.Errorf("the menu came back at %q in column %d, want shell/zsh in column 2", o.Value, len(s.menu.stack))
	}
}

func TestShellStartOutputAndWelcome(t *testing.T) {
	s := newTestShell(t, 130, 30)
	s.chrome.welcome = []string{"Welcome to envsetup."}
	if lines := shellScreen(t, s); !strings.HasPrefix(lines[2], "╭─ Starting") {
		t.Errorf("before the menu, want the work pane alone:\n%s", strings.Join(lines, "\n"))
	}
	_, _ = io.WriteString(s.work.tty, "pulled the config repo\n")
	waitFor(t, s, "pulled the config repo")
	reply := openMenu(s)
	lines := shellScreen(t, s)
	if !strings.Contains(row(lines, "╭"), "Start · done") || row(lines, "Welcome to envsetup.") == "" {
		t.Errorf("want the start output and the welcome next to the menu:\n%s", strings.Join(lines, "\n"))
	}
	pressKeys(s, "enter")
	<-reply
	openMenu(s)
	if lines := shellScreen(t, s); row(lines, "Welcome to envsetup.") != "" {
		t.Errorf("the welcome stayed after the first action:\n%s", strings.Join(lines, "\n"))
	}
}

func TestShellCancelAndStop(t *testing.T) {
	s := newTestShell(t, 130, 30)
	reply := openMenu(s)
	pressKeys(s, "esc")
	if r := <-reply; r.ok {
		t.Errorf("esc at the top picked %q", r.text)
	}
	if _, cmd := s.Update(stopMsg{}); cmd == nil || s.View().Content != "" {
		t.Error("stop did not quit and clear the screen")
	}
}

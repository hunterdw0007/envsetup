package ui

import (
	"bytes"
	"io"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var ansi = regexp.MustCompile("\x1b\\[[0-9;]*m")

func TestTheme(t *testing.T) {
	t.Setenv("TTY_FORCE", "1")
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("NO_COLOR", "")
	for k := Plain; k <= Welcome; k++ {
		var buf bytes.Buffer
		(&term{}).print(&buf, k, []string{"first", "second"})
		out := buf.String()
		if plain := ansi.ReplaceAllString(out, ""); !strings.Contains(plain, "first") || !strings.Contains(plain, "second") {
			t.Errorf("kind %d lost its text: %q", k, out)
		}
		if k != Plain && out == "first\nsecond\n" {
			t.Errorf("kind %d has no look of its own", k)
		}
	}
}

func TestPrintColor(t *testing.T) {
	for _, tc := range []struct {
		name      string
		env       map[string]string
		wantColor bool
	}{
		{"not a terminal", nil, false},
		{"NO_COLOR", map[string]string{"TTY_FORCE": "1", "TERM": "xterm-256color", "NO_COLOR": "1"}, false},
		{"terminal", map[string]string{"TTY_FORCE": "1", "TERM": "xterm-256color"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("NO_COLOR", "")
			t.Setenv("TTY_FORCE", "")
			t.Setenv("CLICOLOR_FORCE", "")
			for k, v := range tc.env {
				t.Setenv(k, v)
			}
			var buf bytes.Buffer
			(&term{}).print(&buf, Success, []string{"hi"})
			hasColor := strings.Contains(buf.String(), "38;")
			if hasColor != tc.wantColor || ansi.ReplaceAllString(buf.String(), "") != "hi\n" {
				t.Errorf("got %q, want color %v", buf.String(), tc.wantColor)
			}
		})
	}
}

func keys(s string) *term { return &term{in: strings.NewReader(s), out: io.Discard} }

func TestMain(m *testing.M) {
	os.Setenv("TERM", "xterm-256color")
	os.Exit(m.Run())
}

func TestDumbTerminal(t *testing.T) {
	t.Setenv("TERM", "dumb")
	if got, ok := keys("2\n").Choose("Pick", Options("a", "b")...); !ok || got != "b" {
		t.Errorf("Choose 2: got (%q, %v), want (b, true)", got, ok)
	}
	if got, ok := keys("j\r").Choose("Pick", Options("a", "b")...); ok {
		t.Errorf("Choose with no number before the end of input: got (%q, true), want a cancel", got)
	}
}

func TestChoose(t *testing.T) {
	opts := Options("a", "b", "c")
	for _, tc := range []struct {
		keys   string
		want   string
		wantOK bool
	}{
		{"\r", "a", true},
		{"j\r", "b", true},
		{"\x1b[B\x1b[B\r", "c", true},
		{"jjk\r", "b", true},
		{"j\x1b", "", false},
		{"\x03", "", false},
	} {
		got, ok := keys(tc.keys).Choose("Pick", opts...)
		if got != tc.want || ok != tc.wantOK {
			t.Errorf("keys %q: got (%q, %v), want (%q, %v)", tc.keys, got, ok, tc.want, tc.wantOK)
		}
	}
}

func TestChooseFilter(t *testing.T) {
	opts := Options("apple", "banana", "cherry", "axb", "ab")
	for _, tc := range []struct {
		keys   string
		want   string
		wantOK bool
	}{
		{"/nn\r", "banana", true},
		{"/ab\r", "ab", true},
		{"/rr\r", "cherry", true},
		{"/j\r\x7f\x7fj\r", "banana", true},
		{"/a\x1b[B\r", "axb", true},
		{"/zq\x7f\x7f\x7fj\r", "banana", true},
		{"/zz\r\x7f\x7fb\r", "banana", true},
		{"/zz\x7f\x7fe\r", "apple", true},
		{"/ch\x1b", "", false},
	} {
		got, ok := keys(tc.keys).Choose("Pick", opts...)
		if got != tc.want || ok != tc.wantOK {
			t.Errorf("keys %q: got (%q, %v), want (%q, %v)", tc.keys, got, ok, tc.want, tc.wantOK)
		}
	}
}

func TestConfirm(t *testing.T) {
	for _, tc := range []struct {
		keys          string
		defaultNo     bool
		yes, canceled bool
	}{
		{"\r", false, true, false},
		{"\r", true, false, false},
		{"y", true, true, false},
		{"n", false, false, false},
		{"\x1b", false, false, true},
		{"\x03", true, false, true},
	} {
		yes, canceled := keys(tc.keys).Confirm("Sure?", tc.defaultNo)
		if yes != tc.yes || canceled != tc.canceled {
			t.Errorf("keys %q, defaultNo %v: got (%v, %v), want (%v, %v)", tc.keys, tc.defaultNo, yes, canceled, tc.yes, tc.canceled)
		}
	}
}

func TestInputAndWrite(t *testing.T) {
	if got, ok := keys("Jane Doe\r").Input("Your name", ""); got != "Jane Doe" || !ok {
		t.Errorf("Input: got (%q, %v)", got, ok)
	}
	if got, ok := keys("\r").Input("Your name", "Name"); got != "" || !ok {
		t.Errorf("Input with no text: got (%q, %v)", got, ok)
	}
	if got, ok := keys("Jane\x1b").Input("Your name", ""); got != "" || ok {
		t.Errorf("Input cancelled: got (%q, %v)", got, ok)
	}
	if got, ok := keys("[a]\nb = 1\n\n\r").Write("Config"); got != "[a]\nb = 1" || !ok {
		t.Errorf("Write: got (%q, %v)", got, ok)
	}
	if got, ok := keys("text\x1b").Write("Config"); got != "" || ok {
		t.Errorf("Write cancelled: got (%q, %v)", got, ok)
	}
}

func drawn(s string) (*term, *bytes.Buffer) {
	var out bytes.Buffer
	return &term{in: strings.NewReader(s), out: &out}, &out
}

func TestFormsDrawTheirText(t *testing.T) {
	t.Setenv("TERM", "dumb")
	tm, out := drawn("1\n")
	if _, ok := tm.Choose("Pick a fruit", Option{Value: "a", Desc: "crunchy apple"}, Option{Value: "b"}); !ok {
		t.Fatal("Choose was cancelled")
	}
	text := ansi.ReplaceAllString(out.String(), "")
	if !strings.Contains(text, "Pick a fruit") || !strings.Contains(text, "crunchy apple") {
		t.Errorf("Choose drew no header or no description:\n%s", text)
	}
	tm, out = drawn("x\n")
	if _, ok := tm.Input("placeholder", "Your name here"); !ok {
		t.Fatal("Input was cancelled")
	}
	if text := ansi.ReplaceAllString(out.String(), ""); !strings.Contains(text, "Your name here") {
		t.Errorf("Input drew no header:\n%s", text)
	}
}

func TestFormsPrintNoErrorOnSuccess(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stderr
	os.Stderr = w
	keys("\r").Confirm("Sure?", false)
	keys("\x1b").Confirm("Sure?", false)
	os.Stderr = old
	w.Close()
	if got, _ := io.ReadAll(r); len(got) > 0 {
		t.Errorf("the forms printed %q to stderr", got)
	}
}

func TestChoosePreview(t *testing.T) {
	var opts []Option
	for _, name := range []string{"apple", "banana", "cherry", "date", "elder", "fig", "grape", "kiwi", "lemon", "mango", "quit"} {
		opts = append(opts, Option{Value: name, Desc: "fruit", Preview: "About " + name + ": " + strings.Repeat(name+" is good. ", 40)})
	}
	opts[1].Preview = "Short banana text."
	f := form(newChooser("", opts))
	f.Init()
	f.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	press := func(keys string) {
		for _, r := range keys {
			f.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
		}
	}
	view := func() []string { return strings.Split(ansi.ReplaceAllString(f.View(), ""), "\n") }
	first := view()
	if len(first) > 24 {
		t.Fatalf("the menu is %d lines high, more than 24:\n%s", len(first), strings.Join(first, "\n"))
	}
	top := slices.IndexFunc(first, func(l string) bool { return strings.Contains(l, "About apple:") })
	if top < 12 {
		t.Fatalf("the preview starts on line %d, not below the 11 items:\n%s", top, strings.Join(first, "\n"))
	}
	for _, tc := range []struct {
		keys, item, preview string
	}{
		{"", "> apple", "About apple: apple is good."},
		{"j", "> banana", "Short banana text."},
		{"jj", "> date", "About date: date is good."},
		{"/mn", "> mango", "About mango: mango is good."},
		{"\x7f\x7fqt", "> quit", "About quit: quit is good."},
		{"zz", "> no match", ""},
	} {
		press(tc.keys)
		lines := view()
		text := strings.Join(lines, "\n")
		if got := strings.TrimSpace(lines[top]); !strings.Contains(text, tc.item) || !strings.HasPrefix(got, tc.preview) || (tc.preview == "") != (got == "") {
			t.Errorf("after %q: want %q highlighted and line %d to start with %q, got %q:\n%s", tc.keys, tc.item, top, tc.preview, got, text)
		}
		if len(lines) != len(first) {
			t.Errorf("after %q: the menu is %d lines high, want %d:\n%s", tc.keys, len(lines), len(first), text)
		}
		for _, l := range lines {
			if w := lipgloss.Width(l); w > 80 {
				t.Errorf("after %q: a line is %d columns wide: %q", tc.keys, w, l)
			}
		}
	}
}

func TestChoosePreviewShortTerminal(t *testing.T) {
	names := []string{"apple", "banana", "cherry", "date", "elder", "fig", "grape", "kiwi", "lemon", "mango", "quit"}
	render := func(preview bool) string {
		var opts []Option
		for _, name := range names {
			o := Option{Value: name}
			if preview {
				o.Preview = "About " + name
			}
			opts = append(opts, o)
		}
		f := form(newChooser("", opts))
		f.Init()
		f.Update(tea.WindowSizeMsg{Width: 80, Height: 10})
		return ansi.ReplaceAllString(f.View(), "")
	}
	with, without := render(true), render(false)
	if with != without || !strings.Contains(with, "> apple") || !strings.Contains(with, "kiwi") {
		t.Errorf("on a 10-line terminal, want the list as it is without previews:\n%s\nwant:\n%s", with, without)
	}
}

func TestChooseWithoutPreview(t *testing.T) {
	f := form(newChooser("Pick", Options("a", "b")))
	f.Init()
	f.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if got := len(strings.Split(f.View(), "\n")); got > 5 {
		t.Errorf("a list without previews is %d lines high, want no space for a preview", got)
	}
}

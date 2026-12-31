package ui

import (
	"bytes"
	"io"
	"os"
	"regexp"
	"strings"
	"testing"

	"charm.land/huh/v2"
)

var ansi = regexp.MustCompile("\x1b\\[[0-9;]*m")

func TestTheme(t *testing.T) {
	t.Setenv("TTY_FORCE", "1")
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("NO_COLOR", "")
	for k := Plain; k <= Welcome; k++ {
		var buf bytes.Buffer
		term{}.print(&buf, k, []string{"first", "second"})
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
			term{}.print(&buf, Success, []string{"hi"})
			hasColor := strings.Contains(buf.String(), "38;")
			if hasColor != tc.wantColor || ansi.ReplaceAllString(buf.String(), "") != "hi\n" {
				t.Errorf("got %q, want color %v", buf.String(), tc.wantColor)
			}
		})
	}
}

func keys(s string) term { return term{in: strings.NewReader(s), out: io.Discard} }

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

func TestDumbTerminalEndOfInput(t *testing.T) {
	t.Setenv("TERM", "dumb")
	for _, input := range []string{"bad\n", "0", "3", "-1"} {
		if got, ok := keys(input).Choose("Pick", Options("a", "b")...); ok {
			t.Errorf("Choose %q: got %q, want a cancel", input, got)
		}
	}
	if got, ok := keys("2").Choose("Pick", Options("a", "b")...); !ok || got != "b" {
		t.Errorf("Choose 2 without a newline: got (%q, %v), want (b, true)", got, ok)
	}
}

type brokenInput struct{}

func (brokenInput) Read([]byte) (int, error) {
	panic(io.ErrUnexpectedEOF)
}

func TestDumbTerminalKeepsInputPanics(t *testing.T) {
	t.Setenv("TERM", "dumb")
	defer func() {
		if got := recover(); got != io.ErrUnexpectedEOF {
			t.Errorf("got panic %v, want %v", got, io.ErrUnexpectedEOF)
		}
	}()
	term{in: brokenInput{}, out: io.Discard}.Choose("Pick", Options("a", "b")...)
}

func TestRunKeepsFormPanics(t *testing.T) {
	t.Setenv("TERM", "dumb")
	const bug = "validation bug"
	field := huh.NewSelect[string]().Options(huh.NewOption("a", "a")).Validate(func(string) error {
		panic(bug)
	})
	defer func() {
		if got := recover(); got != bug {
			t.Errorf("got panic %v, want %q", got, bug)
		}
	}()
	keys("1").run(field)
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
		{"/j\r", "b", true},
		{"j\x1b", "", false},
		{"\x03", "", false},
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

func drawn(s string) (term, *bytes.Buffer) {
	var out bytes.Buffer
	return term{in: strings.NewReader(s), out: &out}, &out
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

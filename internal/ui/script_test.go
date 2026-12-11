package ui

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func capture(t *testing.T, f **os.File, fn func()) string {
	t.Helper()
	tmp, err := os.CreateTemp(t.TempDir(), "out")
	if err != nil {
		t.Fatal(err)
	}
	defer tmp.Close()
	old := *f
	*f = tmp
	defer func() { *f = old }()
	fn()
	data, err := os.ReadFile(tmp.Name())
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

type result struct {
	out string
	ok  bool
}

func TestScriptMatchesFakeGum(t *testing.T) {
	gum, err := filepath.Abs("../../tests/gum.sh")
	if err != nil {
		t.Fatal(err)
	}
	unset := "<unset>"
	for _, tc := range []struct {
		name     string
		choices  string
		confirms string
		input    string
		write    string
		args     []string
		call     func(t *testing.T, u UI) result
	}{
		{
			name: "choose with a header", choices: "two words\nb\n",
			args: []string{"choose", "--header", "Pick one", "two words", "b"},
			call: func(_ *testing.T, u UI) result { return pick(u.Choose("Pick one", Options("two words", "b")...)) },
		},
		{
			name: "choose without a header", choices: "b\n",
			args: []string{"choose", "a", "b"},
			call: func(_ *testing.T, u UI) result { return pick(u.Choose("", Options("a", "b")...)) },
		},
		{
			name: "choose ESC", choices: "ESC\nb\n",
			args: []string{"choose", "a", "b"},
			call: func(_ *testing.T, u UI) result { return pick(u.Choose("", Options("a", "b")...)) },
		},
		{
			name: "choose with no answer left",
			args: []string{"choose", "a"},
			call: func(_ *testing.T, u UI) result { return pick(u.Choose("", Options("a")...)) },
		},
		{
			name: "choose with an empty answer", choices: "\na\n",
			args: []string{"choose", "a"},
			call: func(_ *testing.T, u UI) result { return pick(u.Choose("", Options("a")...)) },
		},
		{
			name: "choose with an unknown signal", choices: "SIGFOO\n",
			args: []string{"choose", "SIGFOO"},
			call: func(_ *testing.T, u UI) result { return pick(u.Choose("", Options("SIGFOO")...)) },
		},
		{
			name: "toggle: the answer lists the values of the items that end on", choices: "a,b\n",
			args: []string{"choose", "--no-limit", "--header", "Extras", "--selected", "beta 2.0", "alpha 1.0  first", "beta 2.0", "gamma 3.0"},
			call: func(_ *testing.T, u UI) result { return toggled(u.Toggle("Extras", toggleItems(), []string{"b"})) },
		},
		{
			name: "toggle: an action follows a space, a bar and a space", choices: "a,c | run\n",
			args: []string{"choose", "--no-limit", "--header", "Extras", "alpha 1.0  first", "beta 2.0", "gamma 3.0"},
			call: func(_ *testing.T, u UI) result { return toggled(u.Toggle("Extras", toggleItems(), nil, runAction)) },
		},
		{
			name: "toggle: NONE turns every item off", choices: "NONE\n",
			args: []string{"choose", "--no-limit", "--header", "Extras", "--selected", "alpha 1.0  first,gamma 3.0", "alpha 1.0  first", "beta 2.0", "gamma 3.0"},
			call: func(_ *testing.T, u UI) result { return toggled(u.Toggle("Extras", toggleItems(), []string{"c", "a"})) },
		},
		{
			name: "toggle with an unknown signal", choices: "SIGFOO\n",
			args: []string{"choose", "--no-limit", "--header", "Extras", "SIGFOO"},
			call: func(_ *testing.T, u UI) result { return toggled(u.Toggle("Extras", Options("SIGFOO"), nil)) },
		},
		{
			name: "confirm yes", confirms: "yes\n",
			args: []string{"confirm", "Sure?"},
			call: func(t *testing.T, u UI) result { return confirm(t, u, "Sure?", false, false) },
		},
		{
			name: "confirm no", confirms: "no\nyes\n",
			args: []string{"confirm", "--default=false", "Sure?"},
			call: func(t *testing.T, u UI) result { return confirm(t, u, "Sure?", true, false) },
		},
		{
			name: "confirm with no answer left",
			args: []string{"confirm", "Sure?"},
			call: func(t *testing.T, u UI) result { return confirm(t, u, "Sure?", false, false) },
		},
		{
			name: "confirm cancelled", confirms: "ESC\nyes\n",
			args: []string{"confirm", "Sure?"},
			call: func(t *testing.T, u UI) result { return confirm(t, u, "Sure?", false, true) },
		},
		{
			name: "input name", input: unset,
			args: []string{"input", "--placeholder", "Your name"},
			call: func(_ *testing.T, u UI) result { return pick(u.Input("Your name", "")) },
		},
		{
			name: "input email with a header", input: unset,
			args: []string{"input", "--placeholder", "you@example.com", "--header", "Git email"},
			call: func(_ *testing.T, u UI) result { return pick(u.Input("you@example.com", "Git email")) },
		},
		{
			name: "input @ in the header only", input: unset,
			args: []string{"input", "--placeholder", "name", "--header", "a@b"},
			call: func(_ *testing.T, u UI) result { return pick(u.Input("name", "a@b")) },
		},
		{
			name: "input SMOKE_INPUT", input: "Jane Doe\n\n",
			args: []string{"input", "--placeholder", "you@example.com"},
			call: func(_ *testing.T, u UI) result { return pick(u.Input("you@example.com", "")) },
		},
		{
			name: "input empty SMOKE_INPUT", input: "",
			args: []string{"input", "--placeholder", "Your name"},
			call: func(_ *testing.T, u UI) result { return pick(u.Input("Your name", "")) },
		},
		{
			name: "input ESC", input: "ESC",
			args: []string{"input", "--placeholder", "Your name"},
			call: func(_ *testing.T, u UI) result { return pick(u.Input("Your name", "")) },
		},
		{
			name: "write", input: unset, write: "[a]\n\tb = 1\n\n",
			args: []string{"write", "--char-limit", "0", "--height", "15", "--show-line-numbers", "--header", "Git config"},
			call: func(_ *testing.T, u UI) result { return pick(u.Write("Git config")) },
		},
		{
			name: "write empty", input: unset, write: "",
			args: []string{"write", "--char-limit", "0", "--height", "15", "--show-line-numbers", "--header", "Git config"},
			call: func(_ *testing.T, u UI) result { return pick(u.Write("Git config")) },
		},
		{
			name: "write ESC", input: unset, write: "ESC",
			args: []string{"write", "--char-limit", "0", "--height", "15", "--show-line-numbers", "--header", "Git config"},
			call: func(_ *testing.T, u UI) result { return pick(u.Write("Git config")) },
		},
		{
			name: "write unset", input: unset, write: unset,
			args: []string{"write", "--char-limit", "0", "--height", "15", "--show-line-numbers", "--header", "Git config"},
			call: func(_ *testing.T, u UI) result { return pick(u.Write("Git config")) },
		},
		{
			name: "style on stdout",
			args: []string{"style", "--bold", "--foreground", "4", "first", "last line"},
			call: func(t *testing.T, u UI) result {
				return printed(capture(t, &os.Stdout, func() { u.Print(Step, "first", "last line") }))
			},
		},
		{
			name: "style on stderr",
			args: []string{"style", "--border", "rounded", "--padding", "1 2", "--bold", "only"},
			call: func(t *testing.T, u UI) result {
				return printed(capture(t, &os.Stderr, func() { u.Eprint(Title, "only") }))
			},
		},
		{
			name: "style without text",
			args: []string{"style", "--bold"},
			call: func(t *testing.T, u UI) result {
				return printed(capture(t, &os.Stdout, func() { u.Print(Heading) }))
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			setup := func(name string) {
				t.Setenv("SMOKE_LOG", filepath.Join(dir, name+".log"))
				t.Setenv("SMOKE_CHOICES", filepath.Join(dir, name+".choices"))
				t.Setenv("SMOKE_CONFIRMS", filepath.Join(dir, name+".confirms"))
				write(t, os.Getenv("SMOKE_CHOICES"), tc.choices)
				write(t, os.Getenv("SMOKE_CONFIRMS"), tc.confirms)
				for k, v := range map[string]string{"SMOKE_INPUT": tc.input, "SMOKE_WRITE": tc.write} {
					t.Setenv(k, v)
					if v == unset {
						os.Unsetenv(k)
					}
				}
			}

			setup("bash")
			cmd := exec.Command("bash", append([]string{gum}, tc.args...)...)
			out, err := cmd.Output()
			var exit *exec.ExitError
			if err != nil && !errors.As(err, &exit) {
				t.Fatal(err)
			}
			want := result{strings.TrimRight(string(out), "\n"), err == nil}

			setup("go")
			got := tc.call(t, New())

			if got != want {
				t.Errorf("got %+v, the fake gum gave %+v", got, want)
			}
			if g, w := read(t, filepath.Join(dir, "go.log")), read(t, filepath.Join(dir, "bash.log")); g != w || w == "" {
				t.Errorf("logged %q, the fake gum logged %q", g, w)
			}
		})
	}
}

func TestScriptConfirmListMatchesFakeGum(t *testing.T) {
	gum, err := filepath.Abs("../../tests/gum.sh")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	setup := func(name string) {
		t.Setenv("SMOKE_LOG", filepath.Join(dir, name+".log"))
		t.Setenv("SMOKE_CONFIRMS", filepath.Join(dir, name+".confirms"))
		t.Setenv("SMOKE_CHOICES", filepath.Join(dir, name+".choices"))
		write(t, os.Getenv("SMOKE_CONFIRMS"), "yes\n")
	}
	setup("bash")
	out, err := exec.Command("bash", gum, "pager", "Changes:", "  would add a", "  would ask: b?").Output()
	if err != nil {
		t.Fatal(err)
	}
	yes := exec.Command("bash", gum, "confirm", "--default=false", "Go?").Run() == nil

	setup("go")
	var gotYes, cancelled bool
	got := capture(t, &os.Stdout, func() {
		gotYes, cancelled = New().ConfirmList("Changes:", []Line{{Note, "  would add a"}, {Warn, "  would ask: b?"}}, "Go?")
	})
	if got != string(out) || gotYes != yes || !yes || cancelled {
		t.Errorf("printed %q, yes %v, cancelled %v; the fake gum printed %q, yes %v", got, gotYes, cancelled, out, yes)
	}
	if g, w := read(t, filepath.Join(dir, "go.log")), read(t, filepath.Join(dir, "bash.log")); g != w || !strings.Contains(w, "gum pager Changes:") {
		t.Errorf("logged %q, the fake gum logged %q", g, w)
	}
}

func pick(text string, ok bool) result { return result{text, ok} }

func toggled(on []string, action string) result {
	text := strings.Join(on, ",")
	if text == "" {
		text = "NONE"
	}
	if action != "" {
		text += " | " + action
	}
	return result{text, true}
}

func confirm(t *testing.T, u UI, prompt string, defaultNo, wantCancel bool) result {
	yes, cancelled := u.Confirm(prompt, defaultNo)
	if cancelled != wantCancel {
		t.Errorf("Confirm cancelled: %v, want %v", cancelled, wantCancel)
	}
	return result{"", yes}
}

func printed(out string) result { return result{strings.TrimRight(out, "\n"), true} }

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestPickValue(t *testing.T) {
	opts := []Option{
		{Value: "Select profile", Label: "Select profile (current: home)"},
		{Value: "work", Desc: "bash · 3 packages"},
		{Value: "Paste config"},
		{Value: "config", Label: "Config", Desc: "Paste config, Edit config"},
		{Value: "config/paste", Label: "Paste config"},
		{Value: "config/pasted", Label: "Pasted"},
		{Value: "shell", Label: "Shell", Desc: "Link shell config"},
	}
	for answer, want := range map[string]string{
		"work":                              "work",
		"work  bash · 3 packages":           "work",
		"work  (as gum returns it)":         "work",
		"Select profile":                    "Select profile",
		"Select profile (current: home)":    "Select profile",
		"Select profile (current: work)":    "",
		"Paste config now":                  "",
		"Paste config":                      "Paste config",
		"Paste":                             "",
		"Quit":                              "",
		"config/past":                       "",
		"shell/link":                        "",
		"config":                            "config",
		"config/paste":                      "config/paste",
		"config/pasted":                     "config/pasted",
		"Config  Paste config, Edit config": "config",
	} {
		got, found := pickValue(answer, opts)
		if got != want || found != (want != "") {
			t.Errorf("pickValue(%q) = %q, %v, want %q", answer, got, found, want)
		}
	}
}

func TestScriptChooseUnknownAnswerExits(t *testing.T) {
	if os.Getenv("UI_UNKNOWN_ANSWER") == "1" {
		New().Choose("", Options("a")...)
		return
	}
	dir := t.TempDir()
	write(t, dir+"/choices", "b\n")
	cmd := exec.Command(os.Args[0], "-test.run=^TestScriptChooseUnknownAnswerExits$")
	cmd.Env = append(os.Environ(), "UI_UNKNOWN_ANSWER=1", "SMOKE_CHOICES="+dir+"/choices", "SMOKE_LOG="+dir+"/log")
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 2 || !strings.Contains(string(out), `"b" is not an option of: a`) {
		t.Errorf("err %v, output:\n%s", err, out)
	}
}

func TestGumFlagsCoverEveryKind(t *testing.T) {
	for k := Plain + 1; k <= Welcome; k++ {
		if len(gumFlags[k]) == 0 {
			t.Errorf("kind %d has no gum flags", k)
		}
	}
}

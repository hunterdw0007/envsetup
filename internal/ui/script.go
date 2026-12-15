package ui

import (
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"syscall"
)

type script struct{}

func newScript() UI { return script{} }

func (script) log(args ...[]string) {
	f, err := os.OpenFile(os.Getenv("SMOKE_LOG"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintln(f, join(append([][]string{{"gum"}}, args...)...))
}

func pop(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	first, rest, _ := strings.Cut(string(data), "\n")
	_ = os.WriteFile(path, []byte(rest), 0o644)
	return first
}

var gumFlags = map[Kind][]string{
	Success: {"--foreground", "2"},
	Warn:    {"--foreground", "3"},
	Fail:    {"--foreground", "1"},
	Note:    {"--foreground", "6"},
	Ask:     {"--foreground", "4"},
	Step:    {"--bold", "--foreground", "4"},
	Heading: {"--bold"},
	Title:   {"--border", "rounded", "--padding", "1 2", "--bold"},
	Welcome: {"--border", "normal", "--padding", "0 1"},
}

func (s script) style(w io.Writer, k Kind, lines []string) {
	args := append(append([]string{"style"}, gumFlags[k]...), lines...)
	s.log(args)
	fmt.Fprintln(w, args[len(args)-1])
}

func (s script) Print(k Kind, lines ...string)  { s.style(os.Stdout, k, lines) }
func (s script) Eprint(k Kind, lines ...string) { s.style(os.Stderr, k, lines) }

func gumLine(o Option) string {
	if o.Desc != "" {
		return o.label() + "  " + o.Desc
	}
	return o.label()
}

func (s script) Choose(header string, options ...Option) (string, bool) {
	if isTree(options) {
		header = ""
	}
	return Walk(s.list, header, options)
}

func (s script) list(header string, options ...Option) (string, bool) {
	args := []string{"choose"}
	if header != "" {
		args = append(args, "--header", header)
	}
	lines := make([]string, len(options))
	for i, o := range options {
		lines[i] = gumLine(o)
	}
	s.log(args, lines)
	answer := pop(os.Getenv("SMOKE_CHOICES"))
	if answer == "" || answer == "ESC" {
		return "", false
	}
	signal(answer)
	value, found := pickValue(answer, options)
	if !found {
		fmt.Fprintf(os.Stderr, "SMOKE_CHOICES: %q is not an option of: %s\n", answer, strings.Join(lines, " | "))
		os.Exit(2)
	}
	return value, true
}

func signal(answer string) {
	if sig, ok := map[string]syscall.Signal{"SIGINT": syscall.SIGINT, "SIGTERM": syscall.SIGTERM, "SIGHUP": syscall.SIGHUP}[answer]; ok {
		_ = syscall.Kill(0, sig)
		select {}
	}
}

func pickValue(answer string, options []Option) (string, bool) {
	word, _, _ := strings.Cut(answer, " ")
	for _, o := range options {
		if answer == o.Value || answer == gumLine(o) || (o.Desc != "" && word == o.Value) {
			return o.Value, true
		}
	}
	return "", false
}

func (s script) Confirm(prompt string, defaultNo bool) (bool, bool) {
	args := []string{"confirm"}
	if defaultNo {
		args = append(args, "--default=false")
	}
	s.log(args, []string{prompt})
	switch pop(os.Getenv("SMOKE_CONFIRMS")) {
	case "yes":
		return true, false
	case "ESC":
		return false, true
	}
	return false, false
}

func (s script) ConfirmList(header string, lines []Line, prompt string) (bool, bool) {
	text := []string{header}
	for _, l := range lines {
		text = append(text, strings.Split(l.Text, "\n")...)
	}
	s.log([]string{"pager"}, text)
	fmt.Println(strings.Join(text, "\n"))
	return s.Confirm(prompt, true)
}

func (s script) Input(placeholder, header string) (string, bool) {
	args := []string{"input", "--placeholder", placeholder}
	if header != "" {
		args = append(args, "--header", header)
	}
	s.log(args)
	v, set := os.LookupEnv("SMOKE_INPUT")
	switch {
	case set && v == "ESC":
		return "", false
	case set:
		return strings.TrimRight(v, "\n"), true
	case strings.Contains(strings.Join(args, " "), "@"):
		return "smoke@example.com", true
	default:
		return "Smoke Test", true
	}
}

func (s script) Write(header string) (string, bool) {
	s.log([]string{"write", "--char-limit", "0", "--height", "15", "--show-line-numbers", "--header", header})
	v, set := os.LookupEnv("SMOKE_WRITE")
	if !set || v == "ESC" {
		return "", false
	}
	return strings.TrimRight(v, "\n"), true
}

func (s script) Toggle(header string, items []Option, on []string, actions ...Option) ([]string, string) {
	lines := make([]string, len(items))
	var selected []string
	for i, o := range items {
		lines[i] = gumLine(o)
		if slices.Contains(on, o.Value) {
			selected = append(selected, lines[i])
		}
	}
	args := []string{"choose", "--no-limit", "--header", header}
	if len(selected) > 0 {
		args = append(args, "--selected", strings.Join(selected, ","))
	}
	s.log(args, lines)
	answer := pop(os.Getenv("SMOKE_CHOICES"))
	signal(answer)
	picked := map[string]bool{}
	if answer == "" || answer == "ESC" {
		for _, v := range on {
			picked[v] = true
		}
		return onValues(items, picked), ""
	}
	picks, action, _ := strings.Cut(answer, " | ")
	for _, p := range strings.Split(picks, ",") {
		value, found := pickValue(p, items)
		if !found && p != "NONE" {
			fmt.Fprintf(os.Stderr, "SMOKE_CHOICES: %q is not an item of: %s\n", p, strings.Join(lines, " | "))
			os.Exit(2)
		}
		picked[value] = found
	}
	if action != "" {
		var found bool
		if action, found = pickValue(action, actions); !found {
			fmt.Fprintf(os.Stderr, "SMOKE_CHOICES: %q is not an action of %s\n", answer, header)
			os.Exit(2)
		}
	}
	return onValues(items, picked), action
}

func (script) Terminal() *os.File { return nil }
func (script) Close()             {}

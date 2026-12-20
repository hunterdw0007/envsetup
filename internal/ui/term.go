package ui

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	xansi "github.com/charmbracelet/x/ansi"
	xterm "github.com/charmbracelet/x/term"
)

type term struct {
	in      io.Reader
	out     io.Writer
	chrome  *chrome
	printed bool
	live    bool
	sh      *session
}

func newTerm() UI {
	live := os.Getenv("TERM") != "dumb" && xterm.IsTerminal(os.Stderr.Fd())
	return &term{out: os.Stderr, chrome: &chrome{}, live: live}
}

func (t *term) programOptions() []tea.ProgramOption {
	opts := []tea.ProgramOption{tea.WithOutput(t.out), tea.WithWindowSize(80, 24)}
	if t.in != nil {
		opts = append(opts, tea.WithInput(t.in))
	}
	return opts
}

func (t *term) settle() {
	if !t.printed {
		return
	}
	t.printed = false
	fmt.Fprint(t.out, "\n"+desc.Render("Press enter to continue."))
	in := t.in
	if in == nil {
		in = os.Stdin
	}
	b := make([]byte, 1)
	for {
		n, err := in.Read(b)
		if err != nil || n == 1 && (b[0] == '\n' || b[0] == '\r') {
			break
		}
	}
	fmt.Fprintln(t.out)
}

func (t *term) show(w io.Writer, k Kind, lines []string) {
	if t.chrome != nil && os.Getenv("TERM") != "dumb" && (k == Title || k == Welcome) {
		if t.sh != nil {
			t.sh.prog.Send(chromeMsg{k, lines})
		} else {
			t.chrome.set(k, lines)
		}
		return
	}
	t.printed = true
	if sh := t.start(); sh != nil {
		width := int(sh.model.work.width.Load())
		fmt.Fprintln(sh.model.work.tty, xansi.Wrap(theme[k].Render(strings.Join(lines, "\n")), width, ""))
		if k == Fail {
			sh.prog.Send(failMsg{})
		}
		return
	}
	t.print(w, k, lines)
}

var (
	indigo  = lipgloss.Color("#7571F9")
	fuchsia = lipgloss.Color("#F780E2")
	green   = lipgloss.Color("#02BF87")
	red     = lipgloss.Color("#ED567A")
	amber   = lipgloss.Color("#F5A623")
	grey    = lipgloss.Color("#8A8A8A")
)

var theme = map[Kind]lipgloss.Style{
	Plain:   lipgloss.NewStyle(),
	Success: lipgloss.NewStyle().Foreground(green),
	Warn:    lipgloss.NewStyle().Foreground(amber),
	Fail:    lipgloss.NewStyle().Foreground(red).Bold(true),
	Note:    lipgloss.NewStyle().Foreground(grey).Italic(true),
	Ask:     lipgloss.NewStyle().Foreground(indigo).Bold(true),
	Step:    lipgloss.NewStyle().Foreground(fuchsia).Bold(true),
	Heading: lipgloss.NewStyle().Bold(true),
	Title: lipgloss.NewStyle().Bold(true).Foreground(fuchsia).
		Border(lipgloss.RoundedBorder()).BorderForeground(indigo).Padding(0, 2),
	Welcome: lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(grey).Padding(0, 1),
}

func (*term) print(w io.Writer, k Kind, lines []string) {
	_, _ = lipgloss.Fprintln(w, theme[k].Render(strings.Join(lines, "\n")))
}

func (t *term) Print(k Kind, lines ...string)  { t.show(os.Stdout, k, lines) }
func (t *term) Eprint(k Kind, lines ...string) { t.show(os.Stderr, k, lines) }

func keyMap() *huh.KeyMap {
	km := huh.NewDefaultKeyMap()
	km.Quit.SetKeys(menuKeys.Cancel.Keys()...)
	km.Select.Filter.SetKeys()
	km.Text.Submit.SetHelp("enter", "save")
	return km
}

func form(field huh.Field) *huh.Form {
	return huh.NewForm(huh.NewGroup(field)).WithKeyMap(keyMap()).WithShowHelp(true)
}

func (t *term) run(field huh.Field) (ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	f := form(field).WithProgramOptions(tea.WithWindowSize(80, 24)).WithOutput(t.out)
	if t.in != nil {
		f = f.WithInput(t.in)
	}
	err := f.Run()
	if err != nil && !errors.Is(err, huh.ErrUserAborted) {
		fmt.Fprintln(os.Stderr, err)
	}
	return err == nil
}

var (
	desc         = lipgloss.NewStyle().Foreground(grey)
	previewStyle = desc.PaddingLeft(2).MarginTop(1)
)

func newChooser(header string, options []Option) *filterSelect {
	opts := make([]huh.Option[string], len(options))
	labels := make([]string, len(options))
	var previews map[string]string
	for i, o := range options {
		if o.Preview != "" {
			if previews == nil {
				previews = map[string]string{}
			}
			previews[o.Value] = o.Preview
		}
		labels[i] = o.label()
		key := labels[i]
		if o.Desc != "" {
			key += "  " + desc.Render(o.Desc)
		}
		opts[i] = huh.NewOption(key, o.Value)
	}
	sel := newFilterSelect(header, opts, labels)
	sel.previews = previews
	return sel
}

func (t *term) Choose(header string, options ...Option) (string, bool) {
	if t.start() != nil {
		return t.liveChoose(header, options)
	}
	if os.Getenv("TERM") != "dumb" {
		return t.miller(header, options)
	}
	return Walk(t.list, header, options)
}

func (t *term) list(header string, options ...Option) (string, bool) {
	var choice string
	sel := newChooser(header, options)
	sel.Value(&choice)
	if !t.run(sel) {
		return "", false
	}
	return choice, true
}

func (t *term) Confirm(prompt string, defaultNo bool) (bool, bool) {
	if t.start() != nil {
		return t.liveConfirm(prompt, defaultNo)
	}
	yes := !defaultNo
	if !t.run(huh.NewConfirm().Title(prompt).Affirmative("Yes").Negative("No").Value(&yes)) {
		return false, true
	}
	return yes, false
}

func (t *term) Input(placeholder, header string) (string, bool) {
	if t.start() != nil {
		return t.liveInput(placeholder, header)
	}
	var text string
	in := huh.NewInput().Placeholder(placeholder).Value(&text)
	if header != "" {
		in = in.Title(header)
	}
	if !t.run(in) {
		return "", false
	}
	return text, true
}

func (t *term) Write(header string) (string, bool) {
	if t.start() != nil {
		return t.liveWrite(header)
	}
	var text string
	field := huh.NewText().Title(header).Description("Press esc to cancel.").
		CharLimit(0).Lines(15).ShowLineNumbers(true).Value(&text)
	if !t.run(field) {
		return "", false
	}
	return strings.TrimRight(text, "\n"), true
}

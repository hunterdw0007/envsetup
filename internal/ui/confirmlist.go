package ui

import (
	"fmt"
	"os"
	"strings"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
)

type listConfirm struct {
	header, prompt       string
	lines                []Line
	vp                   viewport.Model
	width                int
	yes, done, cancelled bool
}

func newListConfirm(header string, lines []Line, prompt string) *listConfirm {
	m := &listConfirm{header: header, lines: lines, prompt: prompt, vp: viewport.New()}
	m.resize(80, 24)
	return m
}

func (m *listConfirm) resize(width, height int) {
	m.width = width
	text := make([]string, len(m.lines))
	for i, l := range m.lines {
		text[i] = theme[l.Kind].Width(width).Render(l.Text)
	}
	m.vp.SetWidth(width)
	m.vp.SetContent(strings.Join(text, "\n"))
	m.vp.SetHeight(max(min(m.vp.TotalLineCount(), height-4), 1))
}

func (m *listConfirm) Init() tea.Cmd { return nil }

func (m *listConfirm) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.resize(msg.Width, msg.Height)
		return m, nil
	case tea.KeyPressMsg:
		switch msg.String() {
		case "y", "Y":
			m.yes, m.done = true, true
			return m, tea.Quit
		case "n", "N":
			m.yes, m.done = false, true
			return m, tea.Quit
		case "enter":
			m.done = true
			return m, tea.Quit
		case "esc", "ctrl+c":
			m.cancelled = true
			return m, tea.Quit
		case "left", "right", "h", "l", "tab":
			m.yes = !m.yes
			return m, nil
		}
	}
	var cmd tea.Cmd
	m.vp, cmd = m.vp.Update(msg)
	return m, cmd
}

func (m *listConfirm) View() tea.View {
	if m.done || m.cancelled {
		return tea.NewView("")
	}
	yes, no := desc.Render(" Yes "), cursorStyle.Bold(true).Render("[No]")
	if m.yes {
		yes, no = cursorStyle.Bold(true).Render("[Yes]"), desc.Render(" No ")
	}
	keys := "↑/↓ scroll · ←/→ choose · enter select · y/n · esc cancel"
	if !m.vp.AtTop() || !m.vp.AtBottom() {
		keys = fmt.Sprintf("%3.f%% · %s", m.vp.ScrollPercent()*100, keys)
	}
	return tea.NewView(strings.Join([]string{
		clip(theme[Heading].Render(m.header), m.width),
		m.vp.View(),
		"",
		clip(theme[Ask].Render(m.prompt)+"  "+yes+" "+no, m.width),
		clip(desc.Render(keys), m.width),
	}, "\n"))
}

func (t term) ConfirmList(header string, lines []Line, prompt string) (bool, bool) {
	if os.Getenv("TERM") == "dumb" {
		t.Print(Heading, header)
		for _, l := range lines {
			t.Print(l.Kind, l.Text)
		}
		return t.Confirm(prompt, true)
	}
	opts := []tea.ProgramOption{tea.WithOutput(t.out), tea.WithWindowSize(80, 24)}
	if t.in != nil {
		opts = append(opts, tea.WithInput(t.in))
	}
	res, err := tea.NewProgram(newListConfirm(header, lines, prompt), opts...).Run()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return false, true
	}
	m := res.(*listConfirm)
	return m.done && m.yes, !m.done
}

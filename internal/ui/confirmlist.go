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
	chrome               *chrome
	height               int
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
	m.width, m.height = width, height
	if fits(width, height, "\n") {
		width -= 4
		height -= 2
	}
	m.fit(width, height-4)
}

func (m *listConfirm) fit(width, height int) {
	text := make([]string, len(m.lines))
	for i, l := range m.lines {
		text[i] = theme[l.Kind].Width(width).Render(l.Text)
	}
	m.vp.SetWidth(width)
	m.vp.SetContent(strings.Join(text, "\n"))
	m.vp.SetHeight(max(min(m.vp.TotalLineCount(), height), 1))
}

func (m *listConfirm) keys() string {
	keys := "↑/↓ scroll · " + yesNoKeys
	if !m.vp.AtTop() || !m.vp.AtBottom() {
		keys = fmt.Sprintf("%3.f%% · %s", m.vp.ScrollPercent()*100, keys)
	}
	return keys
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
	keys := m.keys()
	ask := theme[Ask].Render(m.prompt) + "  " + buttons(m.yes)
	content := strings.Join([]string{clip(theme[Heading].Render(m.header), m.width), m.vp.View(), "", clip(ask, m.width), clip(desc.Render(keys), m.width)}, "\n")
	if help := ask + "\n" + desc.Render(keys); fits(m.width, m.height, help) {
		content = m.chrome.frame(m.width, m.height, m.header, func(w, h int) string {
			return pane("Changes", m.vp.View(), w, h, true)
		}, help)
	}
	v := tea.NewView(content)
	v.AltScreen = true
	return v
}

func (t *term) ConfirmList(header string, lines []Line, prompt string) (bool, bool) {
	if os.Getenv("TERM") == "dumb" {
		t.Print(Heading, header)
		for _, l := range lines {
			t.Print(l.Kind, l.Text)
		}
		return t.Confirm(prompt, true)
	}
	if t.start() != nil {
		return t.liveConfirmList(header, lines, prompt)
	}
	m := newListConfirm(header, lines, prompt)
	m.chrome = t.chrome
	res, err := tea.NewProgram(m, t.programOptions()...).Run()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return false, true
	}
	m = res.(*listConfirm)
	return m.done && m.yes, !m.done
}

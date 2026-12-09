package ui

import (
	"fmt"
	"os"
	"slices"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
)

type toggles struct {
	*columns
	items, actions []Option
	on             map[string]bool
	action         string
	acting         bool
}

func newToggles(header string, items []Option, on []string, actions []Option) *toggles {
	t := &toggles{columns: newColumns(header, nil), items: items, actions: actions, on: map[string]bool{}}
	for _, v := range on {
		t.on[v] = true
	}
	t.mark()
	return t
}

func (t *toggles) mark() {
	opts := make([]Option, len(t.items))
	for i, o := range t.items {
		o.Label = map[bool]string{true: "● ", false: "○ "}[t.on[o.Value]] + o.label()
		opts[i] = o
	}
	t.stack[0].options = opts
}

func (t *toggles) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if k, ok := msg.(tea.KeyPressMsg); ok {
		return t, t.press(k)
	}
	t.columns.Update(msg)
	return t, nil
}

func (t *toggles) press(k tea.KeyPressMsg) tea.Cmd {
	switch {
	case t.filtering && k.String() == "esc":
		col := t.current()
		if vis := visible(col.options, t.query); col.cursor < len(vis) {
			col.cursor = vis[col.cursor]
		}
		t.query, t.filtering = nil, false
		return nil
	case key.Matches(k, menuKeys.Toggle):
		if o, ok := t.hovered(); ok {
			t.on[o.Value] = !t.on[o.Value]
			t.mark()
		}
		return nil
	case t.filtering && (k.Text != "" || k.Code == tea.KeyBackspace), key.Matches(k, menuKeys.Up, menuKeys.Down, menuKeys.Filter):
		return t.columns.press(k)
	case key.Matches(k, menuKeys.Save):
	case len(t.actions) > 0 && key.Matches(k, menuKeys.Run):
		t.action = t.actions[0].Value
	case len(t.actions) > 0 && key.Matches(k, menuKeys.Actions):
		t.acting = true
	default:
		return nil
	}
	t.done = true
	return tea.Quit
}

func (t *toggles) View() tea.View {
	if t.done {
		return tea.NewView("")
	}
	bindings := []key.Binding{menuKeys.Up, menuKeys.Down, menuKeys.Toggle, menuKeys.Filter}
	if len(t.actions) > 0 {
		bindings = append(bindings, menuKeys.Run, menuKeys.Actions)
	}
	bindings = append(bindings, menuKeys.Save)
	keys := helpLines(t.width, bindings)
	if t.width < wideWidth || t.height < minWideHeight {
		return tea.NewView(t.narrow(keys))
	}
	return tea.NewView(t.wide() + "\n\n" + keys)
}

func (t term) Toggle(header string, items []Option, on []string, actions ...Option) ([]string, string) {
	if os.Getenv("TERM") == "dumb" {
		return t.plainToggle(header, items, on), ""
	}
	m := newToggles(header, items, on, actions)
	for {
		m.done, m.acting, m.action = false, false, ""
		opts := []tea.ProgramOption{tea.WithOutput(t.out), tea.WithWindowSize(80, 24)}
		if t.in != nil {
			opts = append(opts, tea.WithInput(t.in))
		}
		if _, err := tea.NewProgram(m, opts...).Run(); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
		if !m.acting {
			return onValues(items, m.on), m.action
		}
		if action, ok := t.list(header, actions...); ok {
			return onValues(items, m.on), action
		}
	}
}

func (t term) plainToggle(header string, items []Option, on []string) []string {
	opts := make([]huh.Option[string], len(items))
	for i, o := range items {
		opts[i] = huh.NewOption(o.label(), o.Value).Selected(slices.Contains(on, o.Value))
	}
	var picked []string
	if !t.run(huh.NewMultiSelect[string]().Title(header).Options(opts...).Value(&picked)) {
		return on
	}
	return picked
}

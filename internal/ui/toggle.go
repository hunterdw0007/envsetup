package ui

import (
	"fmt"
	"os"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
)

type toggles struct {
	*columns
	items, actions []Option
	on             map[string]bool
	action         string
	saved, acting  bool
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
	case key.Matches(k, menuKeys.Cancel):
		t.done = true
		return tea.Quit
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
	t.saved, t.done = true, true
	return tea.Quit
}

func (t *toggles) View() tea.View {
	if t.done {
		return tea.NewView("")
	}
	bindings := []key.Binding{menuKeys.Up, menuKeys.Down, menuKeys.Toggle, menuKeys.Filter, menuKeys.Save}
	if len(t.actions) > 0 {
		bindings = append(bindings, menuKeys.Run, menuKeys.Actions)
	}
	keys := helpLines(t.width, append(bindings, menuKeys.Cancel))
	if t.width < wideWidth || t.height < minWideHeight {
		return tea.NewView(t.narrow(keys))
	}
	return tea.NewView(t.wide() + "\n\n" + keys)
}

func (t term) Toggle(header string, items []Option, on []string, actions ...Option) ([]string, string, bool) {
	m := newToggles(header, items, on, actions)
	for {
		m.done, m.saved, m.acting, m.action = false, false, false, ""
		opts := []tea.ProgramOption{tea.WithOutput(t.out), tea.WithWindowSize(80, 24)}
		if t.in != nil {
			opts = append(opts, tea.WithInput(t.in))
		}
		if _, err := tea.NewProgram(m, opts...).Run(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return nil, "", false
		}
		if !m.saved {
			return nil, "", false
		}
		if !m.acting {
			return onValues(items, m.on), m.action, true
		}
		if action, ok := t.list(header, actions...); ok {
			return onValues(items, m.on), action, true
		}
	}
}

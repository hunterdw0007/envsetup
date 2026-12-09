package ui

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type menuKeyMap struct {
	Up, Down, Open, Back, Filter, Cancel key.Binding
	Toggle, Save, Run, Actions           key.Binding
}

func (k menuKeyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Up, k.Down, k.Open, k.Back, k.Filter, k.Cancel}
}

var menuKeys = menuKeyMap{
	Up:     key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
	Down:   key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
	Open:   key.NewBinding(key.WithKeys("right", "l", "enter"), key.WithHelp("→/l/enter", "open")),
	Back:   key.NewBinding(key.WithKeys("left", "h"), key.WithHelp("←/h", "back")),
	Filter: key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "filter")),
	Cancel: key.NewBinding(key.WithKeys("esc", "ctrl+c"), key.WithHelp("esc/ctrl+c", "cancel")),

	Toggle:  key.NewBinding(key.WithKeys("space"), key.WithHelp("space", "toggle")),
	Save:    key.NewBinding(key.WithKeys("enter", "left", "h", "esc", "ctrl+c"), key.WithHelp("enter/←/h/esc", "save and go back")),
	Run:     key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "run")),
	Actions: key.NewBinding(key.WithKeys("x"), key.WithHelp("x", "actions")),
}

const (
	wideWidth     = 110
	minWideHeight = 8
	columnGap     = 2
)

var (
	cursorStyle = lipgloss.NewStyle().Foreground(fuchsia)
	parentStyle = lipgloss.NewStyle().Foreground(indigo).Bold(true)
)

func isTree(options []Option) bool {
	return slices.ContainsFunc(options, func(o Option) bool { return len(o.Children) > 0 })
}

func Walk(choose func(header string, options ...Option) (string, bool), header string, options []Option) (string, bool) {
	for {
		value, ok := choose(header, options...)
		if !ok {
			return "", false
		}
		i := slices.IndexFunc(options, func(o Option) bool { return o.Value == value })
		if i < 0 || len(options[i].Children) == 0 {
			return value, true
		}
		if value, ok = Walk(choose, options[i].label(), options[i].Children); ok {
			return value, true
		}
	}
}

func (t term) miller(header string, options []Option) (string, bool) {
	opts := []tea.ProgramOption{tea.WithOutput(t.out), tea.WithWindowSize(80, 24)}
	if t.in != nil {
		opts = append(opts, tea.WithInput(t.in))
	}
	m, err := tea.NewProgram(newColumns(header, options), opts...).Run()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return "", false
	}
	c := m.(*columns)
	return c.value, c.picked
}

type column struct {
	options []Option
	cursor  int
}

type columns struct {
	header        string
	stack         []column
	query         []rune
	filtering     bool
	width, height int
	value         string
	picked, done  bool
}

func newColumns(header string, options []Option) *columns {
	return &columns{header: header, stack: []column{{options: options}}, width: 80, height: 24}
}

func visible(options []Option, query []rune) []int {
	labels := make([]string, len(options))
	for i, o := range options {
		labels[i] = o.label()
	}
	return rank(string(query), labels)
}

func (c *columns) current() *column { return &c.stack[len(c.stack)-1] }

func (c *columns) hovered() (Option, bool) {
	col := c.current()
	vis := visible(col.options, c.query)
	if col.cursor >= len(vis) {
		return Option{}, false
	}
	return col.options[vis[col.cursor]], true
}

func (c *columns) Init() tea.Cmd { return nil }

func (c *columns) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		c.width, c.height = msg.Width, msg.Height
	case tea.KeyPressMsg:
		return c, c.press(msg)
	}
	return c, nil
}

func (c *columns) press(k tea.KeyPressMsg) tea.Cmd {
	col := c.current()
	switch {
	case key.Matches(k, menuKeys.Cancel):
		if k.String() == "esc" && len(c.stack) > 1 {
			c.back()
			return nil
		}
		c.done = true
		return tea.Quit
	case c.filtering && k.Code == tea.KeyBackspace:
		if len(c.query) == 0 {
			c.filtering = false
		} else {
			c.query = c.query[:len(c.query)-1]
			col.cursor = 0
		}
	case c.filtering && k.Text != "":
		c.query = append(c.query, []rune(k.Text)...)
		col.cursor = 0
	case key.Matches(k, menuKeys.Filter):
		c.filtering = true
	case key.Matches(k, menuKeys.Up):
		col.cursor = max(col.cursor-1, 0)
	case key.Matches(k, menuKeys.Down):
		col.cursor = max(min(col.cursor+1, len(visible(col.options, c.query))-1), 0)
	case key.Matches(k, menuKeys.Back):
		c.back()
	case key.Matches(k, menuKeys.Open):
		return c.open()
	}
	return nil
}

func (c *columns) open() tea.Cmd {
	col := c.current()
	vis := visible(col.options, c.query)
	if col.cursor >= len(vis) {
		return nil
	}
	col.cursor = vis[col.cursor]
	c.query, c.filtering = nil, false
	o := col.options[col.cursor]
	if len(o.Children) == 0 {
		c.value, c.picked, c.done = o.Value, true, true
		return tea.Quit
	}
	c.stack = append(c.stack, column{options: o.Children})
	return nil
}

func (c *columns) back() {
	if len(c.stack) == 1 {
		return
	}
	c.stack = c.stack[:len(c.stack)-1]
	c.query, c.filtering = nil, false
}

func (c *columns) title(header string) string {
	if len(c.stack) > 1 {
		parent := c.stack[len(c.stack)-2]
		header = parent.options[parent.cursor].label()
	}
	return filterTitle(header, c.filtering, c.query)
}

func rows(options []Option, vis []int, cursor int, style lipgloss.Style, height, width int) string {
	height = max(height, 1)
	if len(vis) == 0 {
		return clip(desc.Render("no match"), width)
	}
	lines := make([]string, len(vis))
	for n, i := range vis {
		prefix, label := "  ", options[i].label()
		if n == cursor {
			prefix, label = style.Render("> "), style.Render(label)
		}
		lines[n] = clip(prefix+label, width)
	}
	top := max(0, min(cursor-height+1, len(lines)-height))
	return strings.Join(lines[top:min(len(lines), top+height)], "\n")
}

func clip(s string, width int) string {
	switch {
	case lipgloss.Width(s) <= width:
		return s
	case width < 2:
		return strings.Repeat("…", max(width, 0))
	}
	return lipgloss.NewStyle().MaxWidth(width-1).Render(s) + "…"
}

func labelWidth(options []Option) int {
	w := 0
	for _, o := range options {
		w = max(w, lipgloss.Width(o.label())+2)
	}
	return w
}

func helpLines(width int, bindings []key.Binding) string {
	h := help.New()
	sep := h.Styles.ShortSeparator.Render(h.ShortSeparator)
	var lines []string
	line := ""
	for _, b := range bindings {
		item := h.ShortHelpView([]key.Binding{b})
		switch {
		case line == "":
			line = item
		case lipgloss.Width(line+sep+item) <= width:
			line += sep + item
		default:
			lines = append(lines, line)
			line = item
		}
	}
	return strings.Join(append(lines, line), "\n")
}

func preview(o Option, width int) string {
	text := desc.Width(width).Render(o.Preview)
	if len(o.Children) > 0 {
		text += "\n\n" + rows(o.Children, visible(o.Children, nil), -1, cursorStyle, len(o.Children), width)
	}
	return text
}

func previewHeight(options []Option, width int) int {
	h := 0
	for _, o := range options {
		h = max(h, lipgloss.Height(preview(o, width)))
	}
	return h
}

func (c *columns) View() tea.View {
	if c.done {
		return tea.NewView("")
	}
	keys := helpLines(c.width, menuKeys.ShortHelp())
	if c.width < wideWidth || c.height < minWideHeight {
		return tea.NewView(c.narrow(keys))
	}
	return tea.NewView(c.wide() + "\n\n" + keys)
}

func (c *columns) path() string {
	path := c.header
	for _, p := range c.stack[:len(c.stack)-1] {
		if path != "" {
			path += " › "
		}
		path += p.options[p.cursor].label()
	}
	return filterTitle(path, c.filtering, c.query)
}

func (c *columns) narrow(keys string) string {
	col := c.current()
	listWant := min(len(col.options), 3)
	footer := "\n\n" + keys
	avail := c.height - lipgloss.Height(footer)
	if avail < listWant {
		footer = ""
		avail = c.height - 1
	}
	title := clip(c.path(), c.width) + "\n"
	if avail < listWant {
		title = ""
		avail = c.height
	}
	avail = max(avail, 1)
	width := c.width - 2
	previewWant := previewHeight(col.options, width)
	listRows := min(len(col.options), max(avail-previewWant-1, listWant), avail)
	listRows = max(listRows, 1)
	previewRows := min(previewWant, avail-listRows-1)
	list := rows(col.options, visible(col.options, c.query), col.cursor, cursorStyle, listRows, c.width)
	out := title + lipgloss.NewStyle().Height(listRows).MaxHeight(listRows).Render(list)
	if previewRows > 0 {
		o, _ := c.hovered()
		out += "\n\n" + lipgloss.NewStyle().PaddingLeft(2).Height(previewRows).MaxHeight(previewRows).Render(preview(o, width))
	}
	return out + footer
}

func (c *columns) wide() string {
	col := c.current()
	height := max(c.height-4, 1)
	maxWidth := c.width * 2 / 5
	leftWidth := min(lipgloss.Width(c.header), maxWidth)
	left := clip(c.header, leftWidth)
	if len(c.stack) > 1 {
		parent := c.stack[len(c.stack)-2]
		leftWidth = min(labelWidth(parent.options), maxWidth)
		left = rows(parent.options, visible(parent.options, nil), parent.cursor, parentStyle, height, leftWidth)
	}
	midWidth := min(labelWidth(col.options), maxWidth)
	rightWidth := c.width - leftWidth - midWidth - 2*columnGap
	mid := rows(col.options, visible(col.options, c.query), col.cursor, cursorStyle, height, midWidth)
	right := ""
	if o, ok := c.hovered(); ok {
		right = preview(o, rightWidth)
	}
	height = min(height, max(lipgloss.Height(left), len(col.options), previewHeight(col.options, rightWidth)))
	box := func(s string, w int) string {
		return lipgloss.NewStyle().Width(w).Height(height).MaxHeight(height).Render(s)
	}
	return clip(c.title(""), c.width) + "\n" + lipgloss.JoinHorizontal(lipgloss.Top,
		box(left, leftWidth+columnGap), box(mid, midWidth+columnGap), box(right, rightWidth))
}

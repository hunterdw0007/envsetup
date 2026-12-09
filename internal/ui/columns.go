package ui

import (
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type menuKeyMap struct {
	Up, Down, Open, Back, Filter, Cancel key.Binding
}

func (k menuKeyMap) ShortHelp() []key.Binding {
	v := reflect.ValueOf(k)
	all := make([]key.Binding, v.NumField())
	for i := range all {
		all[i] = v.Field(i).Interface().(key.Binding)
	}
	return all
}

var menuKeys = menuKeyMap{
	Up:     key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
	Down:   key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
	Open:   key.NewBinding(key.WithKeys("right", "l", "enter"), key.WithHelp("→/l/enter", "open")),
	Back:   key.NewBinding(key.WithKeys("left", "h"), key.WithHelp("←/h", "back")),
	Filter: key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "filter")),
	Cancel: key.NewBinding(key.WithKeys("esc", "ctrl+c"), key.WithHelp("esc/ctrl+c", "cancel")),
}

const (
	wideWidth = 110
	columnGap = 2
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

func rows(options []Option, vis []int, cursor int, style lipgloss.Style, withDesc bool, height, width int) string {
	height = max(height, 1)
	if len(vis) == 0 {
		return desc.Render("no match")
	}
	lines := make([]string, len(vis))
	for n, i := range vis {
		prefix, label := "  ", options[i].label()
		if n == cursor {
			prefix, label = style.Render("> "), style.Render(label)
		}
		if withDesc && options[i].Desc != "" {
			label += "  " + desc.Render(options[i].Desc)
		}
		lines[n] = clip(prefix+label, width)
	}
	top := max(0, min(cursor-height+1, len(lines)-height))
	return strings.Join(lines[top:min(len(lines), top+height)], "\n")
}

func clip(s string, width int) string {
	return lipgloss.NewStyle().MaxWidth(width).Render(s)
}

func labelWidth(options []Option) int {
	w := 0
	for _, o := range options {
		w = max(w, lipgloss.Width(o.label())+2)
	}
	return w
}

func (c *columns) View() tea.View {
	if c.done {
		return tea.NewView("")
	}
	h := help.New()
	h.SetWidth(c.width)
	keys := h.ShortHelpView(menuKeys.ShortHelp())
	if c.width < wideWidth {
		return tea.NewView(c.narrow() + "\n\n" + keys)
	}
	return tea.NewView(c.wide() + "\n\n" + keys)
}

func (c *columns) narrow() string {
	col := c.current()
	title := clip(c.title(c.header), c.width)
	height := max(c.height-lipgloss.Height(title)-2, 1)
	preview := height-previewLines-1 >= previewLines
	if preview {
		height -= previewLines + 1
	}
	list := rows(col.options, visible(col.options, c.query), col.cursor, cursorStyle, true, height, c.width)
	out := title + "\n" + lipgloss.NewStyle().Height(min(len(col.options), height)).Render(list)
	if preview {
		o, _ := c.hovered()
		out += "\n" + previewStyle.Width(c.width).Height(previewLines).MaxHeight(previewLines+1).Render(o.Preview)
	}
	return out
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
		left = rows(parent.options, visible(parent.options, nil), parent.cursor, parentStyle, false, height, leftWidth)
	}
	midWidth := min(labelWidth(col.options), maxWidth)
	rightWidth := c.width - leftWidth - midWidth - 2*columnGap
	mid := rows(col.options, visible(col.options, c.query), col.cursor, cursorStyle, false, height, midWidth)
	right := ""
	if o, ok := c.hovered(); ok && len(o.Children) > 0 {
		right = desc.Width(rightWidth).Render(o.Preview) + "\n\n" +
			rows(o.Children, visible(o.Children, nil), -1, cursorStyle, false, len(o.Children), rightWidth)
	} else if ok {
		right = desc.Width(rightWidth).Render(o.Preview)
	}
	height = min(height, max(lipgloss.Height(left), len(col.options), lipgloss.Height(right)))
	box := func(s string, w int) string {
		return lipgloss.NewStyle().Width(w).Height(height).MaxHeight(height).Render(s)
	}
	return clip(c.title(""), c.width) + "\n" + lipgloss.JoinHorizontal(lipgloss.Top,
		box(left, leftWidth+columnGap), box(mid, midWidth+columnGap), box(right, rightWidth))
}

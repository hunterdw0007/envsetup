package ui

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
	xansi "github.com/charmbracelet/x/ansi"
)

type pickMsg struct {
	header  string
	options []Option
	reply   chan answer
}

type askMsg struct{ w widget }

type chromeMsg struct {
	kind  Kind
	lines []string
}

type (
	redrawMsg struct{}
	failMsg   struct{}
	stopMsg   struct{}
)

const (
	idle    = ""
	running = "running"
	done    = "done"
	failed  = "failed"
)

type shell struct {
	chrome        *chrome
	work          *work
	width, height int
	menu          *columns
	menuReply     chan answer
	action, state string
	failed        bool
	browsing      bool
	widget        widget
	stopped       bool
	workCursor    *uv.Position
	origin        [2]int
}

func newShell(c *chrome) *shell {
	return &shell{chrome: c, width: 80, height: 24}
}

func (s *shell) Init() tea.Cmd { return nil }

func (s *shell) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		s.width, s.height = msg.Width, msg.Height
	case pickMsg:
		s.showMenu(msg)
	case askMsg:
		s.widget = msg.w
	case chromeMsg:
		s.chrome.set(msg.kind, msg.lines)
	case failMsg:
		s.failed = true
	case stopMsg:
		s.stopped = true
		return s, tea.Quit
	case tea.PasteMsg:
		switch {
		case s.widget != nil:
			s.feed(msg)
		case s.menuReply == nil:
			s.work.em.Paste(msg.Content)
		}
	case tea.KeyPressMsg:
		s.press(msg)
	}
	return s, nil
}

func (c *chrome) set(k Kind, lines []string) {
	switch k {
	case Title:
		c.title = lines[0]
		if len(lines) > 1 {
			c.badge = lines[1]
		}
	case Welcome:
		c.welcome = lines
	}
}

func (s *shell) showMenu(msg pickMsg) {
	if s.state == running {
		s.state = done
		if s.failed {
			s.state = failed
		}
	}
	if s.state == idle {
		s.action, s.state = "Start", done
		if s.failed {
			s.state = failed
		}
	}
	if s.menu == nil {
		s.menu = newColumns(msg.header, msg.options)
		s.menu.chrome = s.chrome
	} else {
		s.menu.reload(msg.header, msg.options)
	}
	s.menuReply = msg.reply
	s.browsing = false
}

func (s *shell) showWork() bool { return !s.browsing && s.work.transcript() != "" }

func (s *shell) feed(msg tea.Msg) {
	if s.widget.update(msg) {
		w := s.widget
		s.widget = nil
		w.finish()
	}
}

func (s *shell) press(k tea.KeyPressMsg) {
	switch {
	case s.widget != nil:
		s.feed(k)
	case s.menuReply != nil:
		s.browsing = true
		s.menu.press(k)
		if s.menu.done {
			s.pick()
		}
	default:
		s.work.em.SendKey(uv.KeyPressEvent(k))
	}
}

func (s *shell) pick() {
	m, reply := s.menu, s.menuReply
	s.menuReply = nil
	s.chrome.welcome = nil
	if m.picked {
		col := m.current()
		s.action = col.options[col.cursor].label()
		s.state, s.failed, s.browsing = running, false, false
		s.work.clear()
	}
	reply <- answer{m.value, m.picked}
	m.done, m.picked, m.value = false, false, ""
}

func (c *columns) reload(header string, options []Option) {
	var path []string
	for _, col := range c.stack {
		if col.cursor < len(col.options) {
			path = append(path, col.options[col.cursor].Value)
		}
	}
	c.header, c.query, c.filtering = header, nil, false
	c.stack = []column{{options: options}}
	for depth, v := range path {
		col := c.current()
		i := slices.IndexFunc(col.options, func(o Option) bool { return o.Value == v })
		if i < 0 {
			return
		}
		col.cursor = i
		if depth == len(path)-1 || len(col.options[i].Children) == 0 {
			return
		}
		c.stack = append(c.stack, column{options: col.options[i].Children})
	}
}

func (s *shell) View() tea.View {
	if s.stopped {
		return tea.NewView("")
	}
	s.workCursor = nil
	keys := s.keys()
	content := s.tiny()
	if fits(s.width, s.height, keys) {
		content = s.chrome.frame(s.width, s.height, s.crumb(), s.body, keys)
	}
	v := tea.NewView(content)
	v.AltScreen = true
	if s.workCursor != nil && fits(s.width, s.height, keys) {
		v.Cursor = tea.NewCursor(s.origin[0]+s.workCursor.X, s.origin[1]+s.workCursor.Y)
	}
	return v
}

func (s *shell) keys() string {
	switch {
	case s.widget != nil:
		return s.widget.help(s.width)
	case s.menuReply != nil:
		return helpLines(s.width, menuKeys.ShortHelp())
	}
	return clip(desc.Render("Keys go to "+s.action+" while it runs."), s.width)
}

func (s *shell) crumb() string {
	if s.menu == nil {
		return ""
	}
	return s.menu.path()
}

func (s *shell) workSide() *side {
	return &side{title: s.workTitle(), render: s.workView, active: s.menuReply == nil}
}

func (s *shell) workTitle() string {
	switch {
	case s.action == "" && s.menu == nil:
		return "Starting"
	case s.state == done:
		return s.action + " · done"
	case s.state == failed:
		return s.action + " · failed"
	}
	return s.action
}

func (s *shell) body(width, height int) string {
	focusWork := s.menuReply == nil
	switch {
	case s.menu == nil || focusWork && (width < wideWidth || s.work.em.IsAltScreen()):
		s.origin = [2]int{2, 3}
		w := s.workSide()
		return pane(w.title, w.render(width-4, height-2), width, height, true)
	case width < wideWidth:
		below := s.workSide()
		if !s.showWork() {
			below = s.menu.about()
		}
		out, top := s.menu.stacked(width, height, !focusWork, below)
		s.origin = [2]int{2, 2 + top + 1}
		return out
	}
	right := s.workSide()
	if !s.showWork() {
		right = s.menu.about()
	}
	out, x := s.menu.wide(width, height, !focusWork, right)
	s.origin = [2]int{x + 2, 3}
	return out
}

func (s *shell) workView(width, height int) string {
	s.work.resize(width, height)
	screen := s.work.screen()
	if s.widget == nil {
		if s.menuReply == nil && !s.work.em.CursorHidden() {
			pos := s.work.em.CursorPosition()
			s.workCursor = &pos
		}
		return strings.Join(screen, "\n")
	}
	n := min(s.widget.rows(width, height), height)
	if n >= height-1 {
		return s.widget.view(width, height)
	}
	for len(screen) > 0 && strings.TrimSpace(xansi.Strip(screen[len(screen)-1])) == "" {
		screen = screen[:len(screen)-1]
	}
	keep := height - n - 1
	screen = screen[max(len(screen)-keep, 0):]
	for len(screen) < keep {
		screen = append(screen, "")
	}
	return strings.Join(append(screen, "", s.widget.view(width, n)), "\n")
}

func (s *shell) tiny() string {
	switch {
	case s.widget != nil:
		return s.widget.view(s.width, s.height)
	case s.menuReply != nil:
		s.menu.width, s.menu.height = s.width, s.height
		return s.menu.plain(s.keys())
	}
	screen := s.work.screen()
	return strings.Join(screen[max(len(screen)-s.height, 0):], "\n")
}

package ui

import (
	"slices"
	"strings"

	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type widget interface {
	update(msg tea.Msg) (done bool)
	view(width, height int) string
	rows(width, height int) int
	help(width int) string
	finish()
}

type answer struct {
	text string
	ok   bool
}

func buttons(yes bool) string {
	if yes {
		return cursorStyle.Bold(true).Render("[Yes]") + " " + desc.Render(" No ")
	}
	return desc.Render(" Yes ") + " " + cursorStyle.Bold(true).Render("[No]")
}

func yesNo(k tea.KeyPressMsg, yes *bool) (done, cancelled bool) {
	switch k.String() {
	case "y", "Y":
		*yes = true
		return true, false
	case "n", "N":
		*yes = false
		return true, false
	case "enter":
		return true, false
	case "esc", "ctrl+c":
		return true, true
	case "left", "right", "h", "l", "tab":
		*yes = !*yes
	}
	return false, false
}

const yesNoKeys = "←/→ choose · enter select · y/n · esc cancel"

type confirmWidget struct {
	prompt         string
	yes, cancelled bool
	reply          chan [2]bool
}

func (c *confirmWidget) update(msg tea.Msg) bool {
	k, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return false
	}
	done, cancelled := yesNo(k, &c.yes)
	c.cancelled = cancelled
	return done
}

func (c *confirmWidget) view(width, _ int) string {
	return clip(theme[Ask].Render(c.prompt)+"  "+buttons(c.yes), width)
}

func (c *confirmWidget) rows(int, int) int { return 1 }
func (c *confirmWidget) help(width int) string {
	return clip(desc.Render(yesNoKeys), width)
}
func (c *confirmWidget) finish() { c.reply <- [2]bool{c.yes && !c.cancelled, c.cancelled} }

type inputWidget struct {
	header string
	in     textinput.Model
	ok     bool
	reply  chan answer
}

func newInputWidget(placeholder, header string) *inputWidget {
	in := textinput.New()
	in.Placeholder = placeholder
	in.Focus()
	return &inputWidget{header: header, in: in, reply: make(chan answer, 1)}
}

func (w *inputWidget) update(msg tea.Msg) bool {
	if k, ok := msg.(tea.KeyPressMsg); ok {
		switch k.String() {
		case "enter":
			w.ok = true
			return true
		case "esc", "ctrl+c":
			return true
		}
	}
	w.in, _ = w.in.Update(msg)
	return false
}

func (w *inputWidget) view(width, _ int) string {
	w.in.SetWidth(max(width-2, 1))
	line := w.in.View()
	if w.header == "" {
		return line
	}
	return clip(theme[Ask].Render(w.header), width) + "\n" + line
}

func (w *inputWidget) rows(int, int) int {
	if w.header == "" {
		return 1
	}
	return 2
}

func (w *inputWidget) help(width int) string {
	return clip(desc.Render("enter save · esc cancel"), width)
}
func (w *inputWidget) finish() { w.reply <- answer{w.in.Value(), w.ok} }

type writeWidget struct {
	header string
	ta     textarea.Model
	ok     bool
	reply  chan answer
}

func newWriteWidget(header string) *writeWidget {
	ta := textarea.New()
	ta.CharLimit = 0
	ta.MaxHeight = 0
	ta.Focus()
	return &writeWidget{header: header, ta: ta, reply: make(chan answer, 1)}
}

func (w *writeWidget) update(msg tea.Msg) bool {
	if k, ok := msg.(tea.KeyPressMsg); ok {
		switch k.String() {
		case "enter":
			w.ok = true
			return true
		case "esc", "ctrl+c":
			return true
		case "alt+enter", "ctrl+j":
			w.ta.InsertRune('\n')
			return false
		}
	}
	w.ta, _ = w.ta.Update(msg)
	return false
}

func (w *writeWidget) view(width, height int) string {
	w.ta.SetWidth(width)
	w.ta.SetHeight(max(height-1, 1))
	return clip(theme[Ask].Render(w.header), width) + "\n" + w.ta.View()
}

func (w *writeWidget) rows(_, height int) int { return height }
func (w *writeWidget) help(width int) string {
	return clip(desc.Render("enter save · alt+enter or ctrl+j new line · esc cancel"), width)
}
func (w *writeWidget) finish() { w.reply <- answer{strings.TrimRight(w.ta.Value(), "\n"), w.ok} }

type listWidget struct {
	c     *columns
	reply chan answer
}

func (w *listWidget) update(msg tea.Msg) bool {
	if k, ok := msg.(tea.KeyPressMsg); ok {
		w.c.press(k)
	}
	return w.c.done
}

func (w *listWidget) view(width, height int) string { return w.c.paneView(width, height) }
func (w *listWidget) rows(_, height int) int        { return height }
func (w *listWidget) help(width int) string         { return helpLines(width, menuKeys.ShortHelp()) }
func (w *listWidget) finish()                       { w.reply <- answer{w.c.value, w.c.picked} }

type toggleWidget struct {
	t     *toggles
	reply chan struct{}
}

func (w *toggleWidget) update(msg tea.Msg) bool {
	if k, ok := msg.(tea.KeyPressMsg); ok {
		w.t.press(k)
	}
	return w.t.done
}

func (w *toggleWidget) view(width, height int) string { return w.t.paneView(width, height) }
func (w *toggleWidget) rows(_, height int) int        { return height }
func (w *toggleWidget) help(width int) string         { return helpLines(width, w.t.bindings()) }
func (w *toggleWidget) finish()                       { w.reply <- struct{}{} }

type confirmListWidget struct {
	m     *listConfirm
	reply chan [2]bool
}

func (w *confirmListWidget) update(msg tea.Msg) bool {
	w.m.Update(msg)
	return w.m.done || w.m.cancelled
}

func (w *confirmListWidget) view(width, height int) string {
	w.m.fit(width, height-3)
	return strings.Join([]string{clip(theme[Heading].Render(w.m.header), width), w.m.vp.View(), "", clip(theme[Ask].Render(w.m.prompt)+"  "+buttons(w.m.yes), width)}, "\n")
}

func (w *confirmListWidget) rows(_, height int) int { return height }
func (w *confirmListWidget) help(width int) string  { return clip(desc.Render(w.m.keys()), width) }
func (w *confirmListWidget) finish()                { w.reply <- [2]bool{w.m.done && w.m.yes, !w.m.done} }

func (c *columns) paneView(width, height int) string {
	col := c.current()
	var lines []string
	if title := c.path(); title != "" {
		lines = append(lines, theme[Ask].Render(clip(title, width)))
	}
	avail := max(height-len(lines), 1)
	o, ok := c.hovered()
	prev := ""
	if ok && slices.ContainsFunc(col.options, hasPreview) {
		prev = preview(o, width)
	}
	listRows := min(len(col.options), avail)
	if prev != "" {
		listRows = min(len(col.options), max(avail-lipgloss.Height(prev)-1, avail/2))
	}
	listRows = max(listRows, 1)
	lines = append(lines, rows(col.options, visible(col.options, c.query), col.cursor, cursorStyle, listRows, width))
	if prev != "" && avail-listRows > 1 {
		lines = append(lines, "", lipgloss.NewStyle().MaxHeight(avail-listRows-1).Render(prev))
	}
	return strings.Join(lines, "\n")
}

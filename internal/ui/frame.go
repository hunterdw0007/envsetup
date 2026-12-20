package ui

import (
	"cmp"
	"strings"

	"charm.land/lipgloss/v2"
)

type chrome struct {
	title, badge string
	welcome      []string
}

const (
	minFrameWidth  = 20
	minFrameHeight = 8
)

var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(fuchsia)
	badgeStyle = lipgloss.NewStyle().Bold(true).Foreground(amber)
	crumbStyle = lipgloss.NewStyle().Bold(true)
	paneTitle  = lipgloss.NewStyle().Bold(true)
)

func fits(width, height int, help string) bool {
	return width >= minFrameWidth && height >= minFrameHeight && height-2-lipgloss.Height(help) >= 3
}

func (c *chrome) bar(width int) string {
	title, badge := "envsetup", ""
	if c != nil {
		title = cmp.Or(c.title, title)
		if c.badge != "" {
			badge = badgeStyle.Render(c.badge)
		}
	}
	left := titleStyle.Render(clip(title, width))
	gap := width - lipgloss.Width(left) - lipgloss.Width(badge)
	if badge == "" || gap < 2 {
		return left
	}
	return left + strings.Repeat(" ", gap) + badge
}

func (c *chrome) frame(width, height int, crumb string, body func(w, h int) string, help string) string {
	lines := strings.Split(help, "\n")
	for i, l := range lines {
		lines[i] = clip(l, width)
	}
	help = strings.Join(lines, "\n")
	bodyHeight := height - 2 - lipgloss.Height(help)
	return strings.Join([]string{c.bar(width), crumbStyle.Render(clip(crumb, width)), body(width, bodyHeight), help}, "\n")
}

func pane(title, content string, width, height int, active bool) string {
	b := lipgloss.RoundedBorder()
	edge := lipgloss.NewStyle().Foreground(grey)
	if active {
		edge = edge.Foreground(indigo)
	}
	inner := width - 4
	head := ""
	if title != "" && width > 5 {
		head = " " + paneTitle.Render(clip(title, width-5)) + " "
	}
	top := edge.Render(b.TopLeft+b.Top) + head + edge.Render(strings.Repeat(b.Top, max(width-3-lipgloss.Width(head), 0))+b.TopRight)
	lines := strings.Split(content, "\n")
	out := []string{top}
	for i := range max(height-2, 0) {
		l := ""
		if i < len(lines) {
			l = clip(lines[i], inner)
		}
		out = append(out, edge.Render(b.Left)+" "+l+strings.Repeat(" ", max(inner-lipgloss.Width(l), 0))+" "+edge.Render(b.Right))
	}
	return strings.Join(append(out, edge.Render(b.BottomLeft+strings.Repeat(b.Bottom, max(width-2, 0))+b.BottomRight)), "\n")
}

package ui

import (
	"cmp"
	"slices"
	"unicode"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
)

func match(query, text string) (score int, ok bool) {
	q := []rune(query)
	i := 0
	prev, last := ' ', -2
	for j, r := range []rune(text) {
		if i == len(q) {
			break
		}
		if unicode.ToLower(r) == unicode.ToLower(q[i]) {
			score++
			if last == j-1 {
				score += 2
			}
			if !unicode.IsLetter(prev) && !unicode.IsDigit(prev) {
				score += 2
			}
			last = j
			i++
		}
		prev = r
	}
	return score, i == len(q)
}

func rank(query string, texts []string) []int {
	type hit struct{ i, score int }
	var hits []hit
	for i, t := range texts {
		if s, ok := match(query, t); ok {
			hits = append(hits, hit{i, s})
		}
	}
	slices.SortStableFunc(hits, func(a, b hit) int { return b.score - a.score })
	idx := make([]int, len(hits))
	for n, h := range hits {
		idx[n] = h.i
	}
	return idx
}

type filterSelect struct {
	*huh.Select[string]
	header    string
	all       []huh.Option[string]
	labels    []string
	query     []rune
	filtering bool
	none      bool
	previews  map[string]string
	width     int
	rows      int
}

func newFilterSelect(header string, all []huh.Option[string], labels []string) *filterSelect {
	f := &filterSelect{Select: huh.NewSelect[string]().Options(all...), header: header, all: all, labels: labels}
	f.retitle()
	return f
}

func filterTitle(header string, filtering bool, query []rune) string {
	if !filtering {
		return header
	}
	if header != "" {
		header += "  "
	}
	return header + "/" + string(query)
}

func (f *filterSelect) retitle() {
	f.Select.Title(cmp.Or(filterTitle(f.header, f.filtering, f.query), " "))
}

func (f *filterSelect) apply() {
	f.retitle()
	hits := rank(string(f.query), f.labels)
	f.none = len(hits) == 0
	if f.none {
		f.Select.Options(huh.NewOption(desc.Render("no match"), "").Selected(true))
		return
	}
	opts := make([]huh.Option[string], len(hits))
	for n, i := range hits {
		opts[n] = f.all[i]
	}
	opts[0] = opts[0].Selected(true)
	f.Select.Options(opts...)
}

func (f *filterSelect) handle(k tea.KeyPressMsg) bool {
	if !f.filtering {
		if !key.Matches(k, menuKeys.Filter) {
			return false
		}
		f.filtering = true
		f.apply()
		return true
	}
	switch {
	case k.Code == tea.KeyBackspace:
		if len(f.query) == 0 {
			f.filtering = false
		} else {
			f.query = f.query[:len(f.query)-1]
		}
	case k.Text != "":
		f.query = append(f.query, []rune(k.Text)...)
	default:
		return f.none && k.Code == tea.KeyEnter
	}
	f.apply()
	return true
}

func (f *filterSelect) Update(msg tea.Msg) (huh.Model, tea.Cmd) {
	if k, ok := msg.(tea.KeyPressMsg); ok && f.handle(k) {
		return f, nil
	}
	_, cmd := f.Select.Update(msg)
	return f, cmd
}

func (f *filterSelect) KeyBinds() []key.Binding {
	return append([]key.Binding{menuKeys.Filter}, f.Select.KeyBinds()...)
}

const previewLines = 5

func (f *filterSelect) View() string {
	list := f.Select.View()
	if f.previews == nil {
		return list
	}
	f.rows = max(f.rows, lipgloss.Height(list))
	hovered, _ := f.Select.Hovered()
	box := previewStyle.Width(cmp.Or(f.width, 80)).Height(previewLines).MaxHeight(previewLines + 1)
	return lipgloss.NewStyle().Height(f.rows).Render(list) + "\n" + box.Render(f.previews[hovered])
}

func (f *filterSelect) WithWidth(width int) huh.Field {
	f.width = width
	f.Select.WithWidth(width)
	return f
}

func (f *filterSelect) WithHeight(height int) huh.Field {
	if f.previews != nil && height-previewLines-1 >= previewLines {
		height -= previewLines + 1
	} else {
		f.previews = nil
	}
	f.rows = 0
	f.Select.WithHeight(height)
	return f
}

package setup

import (
	"slices"
	"strings"

	"github.com/hunterdw0007/envsetup/internal/ui"
)

const wouldPrefix = "  would "

type answer struct {
	text string
	ok   bool
}

type planUI struct {
	ui.UI
	planning bool
	lines    []ui.Line
	answers  map[string]answer
}

func (p *planUI) Print(k ui.Kind, lines ...string) {
	if !p.planning {
		p.UI.Print(k, lines...)
		return
	}
	p.lines = append(p.lines, ui.Line{Kind: k, Text: strings.Join(lines, "\n")})
}

func (p *planUI) Eprint(k ui.Kind, lines ...string) {
	if !p.planning {
		p.UI.Eprint(k, lines...)
		return
	}
	p.Print(k, lines...)
}

func (p *planUI) Confirm(prompt string, defaultNo bool) (bool, bool) {
	if !p.planning {
		return p.UI.Confirm(prompt, defaultNo)
	}
	p.Print(ui.Note, wouldPrefix+"ask: "+prompt)
	return false, true
}

func (p *planUI) Toggle(header string, items []ui.Option, on []string, actions ...ui.Option) ([]string, string) {
	if !p.planning {
		return p.UI.Toggle(header, items, on, actions...)
	}
	p.Print(ui.Note, wouldPrefix+"ask: "+header)
	return on, ""
}

func (p *planUI) reply(key string, ask func() (string, bool)) (string, bool) {
	if a, ok := p.answers[key]; ok && !p.planning {
		delete(p.answers, key)
		return a.text, a.ok
	}
	text, ok := ask()
	if p.planning {
		p.answers[key] = answer{text, ok}
	}
	return text, ok
}

func (p *planUI) Choose(header string, options ...ui.Option) (string, bool) {
	return p.reply("choose\n"+header, func() (string, bool) { return p.UI.Choose(header, options...) })
}

func (p *planUI) Input(placeholder, header string) (string, bool) {
	return p.reply("input\n"+placeholder+"\n"+header, func() (string, bool) { return p.UI.Input(placeholder, header) })
}

func (p *planUI) Write(header string) (string, bool) {
	return p.reply("write\n"+header, func() (string, bool) { return p.UI.Write(header) })
}

func (p *planUI) changes() bool {
	return slices.ContainsFunc(p.lines, func(l ui.Line) bool { return strings.HasPrefix(l.Text, wouldPrefix) })
}

func (s *Setup) confirmed(step func() error) func() error {
	return s.confirmedAs("Make these changes?", step)
}

func (s *Setup) confirmedAs(prompt string, step func() error) func() error {
	return func() error {
		if s.DryRun {
			return step()
		}
		orig := s.UI
		plan := &planUI{UI: orig, planning: true, answers: map[string]answer{}}
		s.UI, s.DryRun, s.planning = plan, true, true
		err := step()
		s.UI, s.DryRun, s.planning, s.asked = orig, false, false, ""
		if err != nil || !plan.changes() {
			for _, l := range plan.lines {
				orig.Print(l.Kind, strings.Split(l.Text, "\n")...)
			}
			if err == nil {
				s.Note("Nothing to change.")
			}
			return err
		}
		if yes, _ := orig.ConfirmList("envsetup would make these changes:", plan.lines, prompt); !yes {
			s.Say("Nothing changed.")
			return ErrCancelled
		}
		plan.planning = false
		for _, l := range plan.lines {
			s.accepted = append(s.accepted, strings.Split(l.Text, "\n")...)
		}
		s.UI = plan
		defer func() { s.UI, s.accepted = orig, nil }()
		return step()
	}
}

func (s *Setup) onScreen(text string) bool { return slices.Contains(s.accepted, wouldPrefix+text) }

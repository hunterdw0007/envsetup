package ui

import (
	"cmp"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
)

type session struct {
	prog           *tea.Program
	model          *shell
	done           chan struct{}
	stdout, stderr *os.File
}

func (t *term) start() *session {
	if t.sh != nil || !t.live || t.chrome == nil || t.chrome.title == "" {
		return t.sh
	}
	model := newShell(t.chrome)
	sh := &session{model: model, done: make(chan struct{})}
	sh.prog = tea.NewProgram(model, t.programOptions()...)
	w, err := newWork(func() { sh.prog.Send(redrawMsg{}) })
	if err != nil {
		t.live = false
		return nil
	}
	model.work = w
	sh.stdout, sh.stderr = os.Stdout, os.Stderr
	os.Stdout, os.Stderr = w.tty, w.tty
	go func() {
		if _, err := sh.prog.Run(); err != nil {
			fmt.Fprintln(sh.stderr, err)
		}
		close(sh.done)
	}()
	t.sh = sh
	return sh
}

func await[T any](sh *session, w widget, reply chan T, cancelled T) T {
	sh.prog.Send(askMsg{w})
	select {
	case r := <-reply:
		return r
	case <-sh.done:
		return cancelled
	}
}

func (t *term) Terminal() *os.File {
	if t.sh == nil {
		return nil
	}
	t.sh.model.work.flush()
	return t.sh.model.work.tty
}

func (t *term) Close() {
	sh := t.sh
	if sh == nil {
		return
	}
	t.sh = nil
	sh.prog.Send(stopMsg{})
	<-sh.done
	os.Stdout, os.Stderr = sh.stdout, sh.stderr
	text := sh.model.work.transcript()
	ran := sh.model.action != ""
	sh.model.work.close()
	if ran && text != "" {
		fmt.Fprintln(os.Stdout, text)
	}
}

func (t *term) menu(header string, options []Option) (string, bool) {
	reply := make(chan answer, 1)
	t.sh.prog.Send(pickMsg{header: header, options: options, reply: reply})
	select {
	case r := <-reply:
		return r.text, r.ok
	case <-t.sh.done:
		return "", false
	}
}

func (t *term) liveChoose(header string, options []Option) (string, bool) {
	if isTree(options) {
		return t.menu(header, options)
	}
	w := &listWidget{c: newColumns(header, options), reply: make(chan answer, 1)}
	r := await(t.sh, w, w.reply, answer{})
	if r.ok {
		t.echo(header, labelOf(options, r.text))
	}
	return r.text, r.ok
}

func (t *term) liveConfirm(prompt string, defaultNo bool) (bool, bool) {
	w := &confirmWidget{prompt: prompt, yes: !defaultNo, reply: make(chan [2]bool, 1)}
	r := await(t.sh, w, w.reply, [2]bool{false, true})
	t.echoYes(prompt, r)
	return r[0], r[1]
}

func (t *term) liveInput(placeholder, header string) (string, bool) {
	w := newInputWidget(placeholder, header)
	r := await(t.sh, w, w.reply, answer{})
	if r.ok {
		t.echo(cmp.Or(header, placeholder), r.text)
	}
	return r.text, r.ok
}

func (t *term) liveWrite(header string) (string, bool) {
	w := newWriteWidget(header)
	r := await(t.sh, w, w.reply, answer{})
	return r.text, r.ok
}

func (t *term) liveToggle(header string, items []Option, on []string, actions []Option) ([]string, string) {
	m := newToggles(header, items, on, actions)
	for {
		m.done, m.acting, m.action = false, false, ""
		w := &toggleWidget{t: m, reply: make(chan struct{}, 1)}
		await(t.sh, w, w.reply, struct{}{})
		if !m.acting {
			return onValues(items, m.on), m.action
		}
		if action, ok := t.liveChoose(header, actions); ok {
			return onValues(items, m.on), action
		}
	}
}

func (t *term) liveConfirmList(header string, lines []Line, prompt string) (bool, bool) {
	w := &confirmListWidget{m: newListConfirm(header, lines, prompt), reply: make(chan [2]bool, 1)}
	r := await(t.sh, w, w.reply, [2]bool{false, true})
	t.echoYes(prompt, r)
	return r[0], r[1]
}

func (t *term) echo(question, reply string) {
	t.show(os.Stdout, Note, []string{question + " " + reply})
}

func (t *term) echoYes(prompt string, r [2]bool) {
	reply := map[bool]string{true: "Yes", false: "No"}[r[0]]
	if r[1] {
		reply = "cancelled"
	}
	t.echo(prompt, reply)
}

func labelOf(options []Option, value string) string {
	for _, o := range options {
		if o.Value == value {
			return o.label()
		}
	}
	return value
}

package ui

import (
	"io"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"charm.land/cvt"
	xansi "github.com/charmbracelet/x/ansi"
	"github.com/creack/pty"
	"golang.org/x/sys/unix"
)

type work struct {
	em          *cvt.SafeEmulator
	master, tty *os.File
	cols, rows  int
	width       atomic.Int64
}

func newWork(redraw func()) (*work, error) {
	master, tty, err := pty.Open()
	if err != nil {
		return nil, err
	}
	w := &work{em: cvt.NewSafeEmulator(80, 24), master: master, tty: tty}
	w.resize(80, 24)
	go func() {
		buf := make([]byte, 32*1024)
		for {
			n, err := master.Read(buf)
			if n > 0 {
				_, _ = w.em.Write(buf[:n])
				redraw()
			}
			if err != nil {
				return
			}
		}
	}()
	go func() { _, _ = io.Copy(master, w.em) }()
	return w, nil
}

func (w *work) resize(cols, rows int) {
	cols, rows = max(cols, 1), max(rows, 1)
	if cols == w.cols && rows == w.rows {
		return
	}
	w.cols, w.rows = cols, rows
	w.width.Store(int64(cols))
	w.em.Resize(cols, rows)
	_ = pty.Setsize(w.master, &pty.Winsize{Rows: uint16(rows), Cols: uint16(cols)})
	time.AfterFunc(winchAgain, w.winch)
}

const winchAgain = 200 * time.Millisecond

func (w *work) winch() {
	control(w.master, func(fd int) {
		if pgrp, err := unix.IoctlGetInt(fd, unix.TIOCGPGRP); err == nil && pgrp > 0 {
			_ = unix.Kill(-pgrp, unix.SIGWINCH)
		}
	})
}

func control(f *os.File, fn func(fd int)) {
	if rc, err := f.SyscallConn(); err == nil {
		_ = rc.Control(func(fd uintptr) { fn(int(fd)) })
	}
}

func (w *work) flush() {
	control(w.tty, func(fd int) { _ = unix.IoctlSetInt(fd, unix.TCFLSH, unix.TCIFLUSH) })
}

func (w *work) clear() { _, _ = io.WriteString(w.tty, "\x1b[H\x1b[2J") }

func (w *work) screen() []string {
	return strings.Split(w.em.Render(), "\n")
}

func (w *work) transcript() string {
	lines := w.screen()
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
	}
	for len(lines) > 0 && strings.TrimSpace(xansi.Strip(lines[len(lines)-1])) == "" {
		lines = lines[:len(lines)-1]
	}
	return strings.Join(lines, "\n")
}

func (w *work) close() {
	_ = w.tty.Close()
	_ = w.master.Close()
	_ = w.em.Close()
}

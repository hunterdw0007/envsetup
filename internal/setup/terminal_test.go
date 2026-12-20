package setup

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/creack/pty"
)

func TestCmdUsesTheUITerminal(t *testing.T) {
	master, tty, err := pty.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer master.Close()
	defer tty.Close()
	u := newFakeUI(t)
	u.tty = tty
	s := &Setup{UI: u}
	c := s.Cmd("/bin/sh", "-c", `printf 'to the terminal\n' >/dev/tty; printf 'to stdout\n'`)
	c.Stdin = nil
	out, err := output(c, true)
	if err != nil {
		t.Fatalf("the command failed: %v", err)
	}
	if out != "to stdout" {
		t.Errorf("stdout = %q, want %q", out, "to stdout")
	}
	got := make(chan string, 1)
	go func() {
		buf := make([]byte, 256)
		n, _ := master.Read(buf)
		got <- string(buf[:n])
	}()
	select {
	case text := <-got:
		if !strings.Contains(text, "to the terminal") {
			t.Errorf("the UI terminal got %q, want the line written to /dev/tty", text)
		}
	case <-time.After(5 * time.Second):
		t.Error("nothing that the command wrote to /dev/tty reached the UI terminal")
	}

	u.tty = nil
	c = s.Cmd("/bin/sh", "-c", "true")
	if c.SysProcAttr != nil || c.Stdout != os.Stdout {
		t.Error("without a UI terminal, a command does not use the normal terminal")
	}
}

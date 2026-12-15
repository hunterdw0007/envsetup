package setup

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"github.com/hunterdw0007/envsetup/internal/ui"
)

const (
	RCBegin = "# >>> envsetup >>>"
	RCEnd   = "# <<< envsetup <<<"
)

type Setup struct {
	UI      ui.UI
	Root    string
	Tmp     string
	Version string
	DryRun  bool

	Home       string
	State      string
	StateDir   string
	Data       string
	Installed  string
	ShellD     string
	ChshMarker string
	SSHMarker  string
	GitFile    string
	UserConfig string
	Clone      string

	Cfg       *Config
	warned    string
	asked     string
	firstFail string
	nextSteps []string
	planning  bool
	accepted  []string
	startEnv  []string
}

var ErrFailed = errors.New("step failed")

var ErrCancelled = errors.New("cancelled")

func (s *Setup) paths() {
	s.Home = os.Getenv("HOME")
	state := os.Getenv("ENVSETUP_STATE")
	if state == "" || os.Getenv("ENVSETUP_STATE_HOME") != s.Home {
		if x := os.Getenv("XDG_CONFIG_HOME"); strings.HasPrefix(x, "/") {
			state = x + "/envsetup"
		} else {
			state = s.Home + "/.config/envsetup"
		}
		if !isDir(state) && isDir(s.Home+"/.config/envsetup") {
			state = s.Home + "/.config/envsetup"
		}
	}
	s.State, s.StateDir = state, state
	s.ChshMarker = state + "/chsh"
	s.SSHMarker = state + "/ssh-key"
	s.ShellD = state + "/shell.d"
	s.GitFile = state + "/gitconfig"
	s.UserConfig = state + "/config.sh"
	s.Clone = state + "/repo"
	s.Data = xdg("XDG_DATA_HOME", s.Home+"/.local/share") + "/envsetup"
	s.Installed = xdg("XDG_STATE_HOME", s.Home+"/.local/state") + "/envsetup/installed"
}

func xdg(name, def string) string {
	if v := os.Getenv(name); strings.HasPrefix(v, "/") {
		return v
	}
	return def
}

func (s *Setup) CacheDir() string {
	if v := os.Getenv("XDG_CACHE_HOME"); v != "" {
		return v + "/envsetup"
	}
	return s.Home + "/.cache/envsetup"
}

func (s *Setup) Would(text string) { s.UI.Print(ui.Note, "  would "+text) }

func (s *Setup) Say(lines ...string) { s.UI.Print(ui.Plain, lines...) }

func (s *Setup) Success(lines ...string) { s.UI.Print(ui.Success, lines...) }

func (s *Setup) Warn(lines ...string) { s.UI.Print(ui.Warn, lines...) }

func (s *Setup) Fail(lines ...string) {
	if s.firstFail == "" && len(lines) > 0 {
		s.firstFail = lines[0]
	}
	s.UI.Print(ui.Fail, lines...)
}

func (s *Setup) Note(lines ...string) { s.UI.Print(ui.Note, lines...) }

func HasCmd(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func (s *Setup) Cmd(name string, args ...string) *exec.Cmd {
	c := exec.Command(name, args...)
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	if tty := s.terminal(); tty != nil {
		c.Stdin, c.Stdout, c.Stderr = tty, tty, tty
		c.ExtraFiles = []*os.File{tty}
		c.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 3}
	}
	c.Env = s.Environ()
	return c
}

func (s *Setup) Run(name string, args ...string) error { return s.Cmd(name, args...).Run() }

func (s *Setup) Output(name string, args ...string) (string, error) {
	return output(s.Cmd(name, args...), false)
}

func output(c *exec.Cmd, quiet bool) (string, error) {
	c.Stdout = nil
	if quiet {
		c.Stderr = nil
	}
	out, err := c.Output()
	return strings.TrimRight(string(out), "\n"), err
}

func (s *Setup) Quiet(name string, args ...string) error {
	c := s.Cmd(name, args...)
	c.Stdin, c.Stdout, c.Stderr = nil, nil, nil
	return c.Run()
}

func (s *Setup) Environ() []string { return s.environ(os.Environ()) }

func (s *Setup) environ(base []string) []string {
	env := append(slices.Clip(base), "ENVSETUP_ROOT="+s.Root, "ENVSETUP_TMP="+s.Tmp, "ENVSETUP_MENU_CONFIG="+s.MenuFile())
	if s.DryRun && readlink(s.State+"/config.sh") == s.Clone+"/config.sh" {
		env = append(env, "ENVSETUP_REPO_CONFIG="+s.UserConfig)
	}
	return env
}

var geteuid = os.Geteuid

func (s *Setup) AsRoot(args ...string) error {
	switch {
	case geteuid() == 0:
		return s.Run(args[0], args[1:]...)
	case HasCmd("sudo"):
		return s.Run("sudo", args...)
	case HasCmd("doas"):
		return s.Run("doas", args...)
	}
	fmt.Fprintf(os.Stderr, "This command needs root, but this machine has no sudo or doas: %s\n", strings.Join(args, " "))
	return ErrFailed
}

func (s *Setup) Lib(fn string, args ...string) *exec.Cmd {
	return s.Cmd("bash", append([]string{"-c", `source "$ENVSETUP_ROOT/lib/common.sh" && "$@"`, "envsetup", fn}, args...)...)
}

func Quote(v string) string {
	out, err := exec.Command("bash", "-c", `printf %q "$1"`, "bash", v).Output()
	if err != nil {
		panic(err)
	}
	return string(out)
}

func (s *Setup) ReadState(name, def string) string {
	b, err := os.ReadFile(filepath.Join(s.StateDir, name))
	if err != nil {
		return def
	}
	return strings.TrimRight(string(b), "\n")
}

func (s *Setup) SaveState(name, value string) error {
	if err := os.MkdirAll(s.StateDir, 0o777); err != nil {
		return err
	}
	if value == "" {
		err := os.Remove(filepath.Join(s.StateDir, name))
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return err
	}
	return os.WriteFile(filepath.Join(s.StateDir, name), []byte(value+"\n"), 0o666)
}

func (s *Setup) Lite() bool { return s.Cfg.Profile == "work" && s.Cfg.Mode == "lite" }

func isDir(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}

func exists(p string) bool {
	_, err := os.Lstat(p)
	return err == nil
}

func isFile(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.Mode().IsRegular()
}

func exitCode(err error) int {
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		if ws, ok := ee.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
			return 128 + int(ws.Signal())
		}
		return ee.ExitCode()
	}
	if err != nil {
		return 1
	}
	return 0
}

func (s *Setup) terminal() *os.File {
	if s.UI == nil {
		return nil
	}
	return s.UI.Terminal()
}

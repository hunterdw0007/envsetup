package setup

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"github.com/hunterdw0007/envsetup/internal/ui"
)

func TestMain(m *testing.M) {
	if bin := os.Getenv("ENVSETUP_FAKE_BIN"); bin != "" {
		name := filepath.Base(os.Args[0])
		if _, err := os.Lstat(filepath.Join(bin, name)); err == nil {
			os.Exit(runFake(filepath.Dir(bin), name, os.Args[1:]))
		}
	}
	os.Exit(m.Run())
}

func runFake(dir, name string, args []string) int {
	f, err := os.OpenFile(filepath.Join(dir, "calls"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		fmt.Fprintln(os.Stderr, "fake:", err)
		return 127
	}
	line, _ := json.Marshal(append([]string{name}, args...))
	fmt.Fprintf(f, "%s\n", line)
	f.Close()
	var cmds map[string]fakeCmd
	data, _ := os.ReadFile(filepath.Join(dir, "fakes.json"))
	_ = json.Unmarshal(data, &cmds)
	c, ok := cmds[name]
	if !ok {
		fmt.Fprintln(os.Stderr, "fake: the test did not expect", name)
		return 127
	}
	if c.Real != "" {
		err := syscall.Exec(c.Real, append([]string{name}, args...), os.Environ())
		fmt.Fprintln(os.Stderr, "fake:", err)
		return 127
	}
	fmt.Print(c.Out)
	return c.Code
}

var guarded = []string{
	"apt-get", "apt", "dnf", "yum", "zypper", "pacman", "apk", "brew", "nix-env", "rpm",
	"dpkg", "snap", "flatpak", "docker",
	"sudo", "sudoedit", "doas", "pkexec", "su", "run0", "chsh",
	"curl", "wget", "git", "gh", "ssh-keygen", "ssh", "zsh", "gpg",
}

type fakeCmd struct {
	Out  string
	Code int
	Real string
}

type fakes struct {
	t    *testing.T
	dir  string
	bin  string
	real string
	path string
	cmds map[string]fakeCmd
}

func fakeCommands(t *testing.T) *fakes {
	t.Helper()
	dir := t.TempDir()
	f := &fakes{t: t, dir: dir, bin: filepath.Join(dir, "bin"), real: realDir(t, os.Getenv("PATH")), path: os.Getenv("PATH"), cmds: map[string]fakeCmd{}}
	if err := os.Mkdir(f.bin, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range guarded {
		f.link(name)
	}
	f.save()
	t.Setenv("ENVSETUP_FAKE_BIN", f.bin)
	t.Setenv("GORACE", "atexit_sleep_ms=0")
	t.Setenv("PATH", f.bin+":"+f.real)
	t.Cleanup(func() {
		if u := f.unexpected(); len(u) > 0 {
			t.Errorf("unexpected commands:\n%s", strings.Join(u, "\n"))
		}
	})
	return f
}

var realDirs = map[string]string{}

func realDir(t *testing.T, path string) string {
	t.Helper()
	if dir, ok := realDirs[path]; ok {
		return dir
	}
	key := path + "\n" + strings.Join(guarded, " ")
	for _, d := range filepath.SplitList(path) {
		if fi, err := os.Stat(d); err == nil {
			key += "\n" + fi.ModTime().String()
		}
	}
	dir := filepath.Join(os.TempDir(), fmt.Sprintf("envsetup-real-%x", sha256.Sum256([]byte(key)))[:len("envsetup-real-")+16])
	if !isDir(dir) {
		tmp, err := os.MkdirTemp("", "envsetup-real-new.")
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range filepath.SplitList(path) {
			entries, _ := os.ReadDir(d)
			for _, e := range entries {
				if fi, err := os.Stat(filepath.Join(d, e.Name())); err == nil && !fi.IsDir() && fi.Mode()&0o111 != 0 && !slices.Contains(guarded, e.Name()) {
					_ = os.Symlink(filepath.Join(d, e.Name()), filepath.Join(tmp, e.Name()))
				}
			}
		}
		if err := os.Rename(tmp, dir); err != nil {
			os.RemoveAll(tmp)
			if !isDir(dir) {
				t.Fatal(err)
			}
		}
	}
	realDirs[path] = dir
	return dir
}

func (f *fakes) link(name string) {
	f.t.Helper()
	exe, err := os.Executable()
	if err != nil {
		f.t.Fatal(err)
	}
	if err := os.Symlink(exe, filepath.Join(f.bin, name)); err != nil && !os.IsExist(err) {
		f.t.Fatal(err)
	}
}

func (f *fakes) save() {
	f.t.Helper()
	data, err := json.Marshal(f.cmds)
	if err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.dir, "fakes.json"), data, 0o644); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fakes) set(name string, c fakeCmd) {
	f.t.Helper()
	f.cmds[name] = c
	f.link(name)
	f.save()
}

func (f *fakes) passThrough(name string) {
	f.t.Helper()
	for _, d := range filepath.SplitList(f.path) {
		p := filepath.Join(d, name)
		if fi, err := os.Stat(p); err == nil && fi.Mode().IsRegular() && fi.Mode()&0o111 != 0 {
			f.set(name, fakeCmd{Real: p})
			return
		}
	}
	f.t.Fatalf("no real %s on PATH", name)
}

func (f *fakes) remove(name string) {
	f.t.Helper()
	delete(f.cmds, name)
	f.save()
	if err := os.Remove(filepath.Join(f.bin, name)); err != nil && !os.IsNotExist(err) {
		f.t.Fatal(err)
	}
	if _, err := os.Lstat(filepath.Join(f.real, name)); err != nil {
		return
	}
	if own := filepath.Join(f.dir, "real"); f.real != own {
		if err := os.Mkdir(own, 0o755); err != nil {
			f.t.Fatal(err)
		}
		entries, _ := os.ReadDir(f.real)
		for _, e := range entries {
			if target, err := os.Readlink(filepath.Join(f.real, e.Name())); err == nil {
				_ = os.Symlink(target, filepath.Join(own, e.Name()))
			}
		}
		f.real = own
		f.t.Setenv("PATH", f.bin+":"+f.real)
	}
	if err := os.Remove(filepath.Join(f.real, name)); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fakes) rawCalls() [][]string {
	f.t.Helper()
	data, _ := os.ReadFile(filepath.Join(f.dir, "calls"))
	var calls [][]string
	for _, line := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
		if line == "" {
			continue
		}
		var call []string
		if err := json.Unmarshal([]byte(line), &call); err != nil {
			f.t.Fatalf("call log line %q: %v", line, err)
		}
		calls = append(calls, call)
	}
	return calls
}

func (f *fakes) calls() []string {
	var out []string
	for _, c := range f.rawCalls() {
		out = append(out, strings.Join(c, " "))
	}
	return out
}

func (f *fakes) unexpected() []string {
	var out []string
	for _, c := range f.rawCalls() {
		if _, ok := f.cmds[c[0]]; !ok {
			out = append(out, strings.Join(c, " "))
		}
	}
	return out
}

const cancel = "<cancel>"

var kindNames = map[ui.Kind]string{
	ui.Plain: "plain", ui.Success: "success", ui.Warn: "warn", ui.Fail: "fail", ui.Note: "note",
	ui.Ask: "ask", ui.Step: "step", ui.Heading: "heading", ui.Title: "title", ui.Welcome: "welcome",
}

type fakeUI struct {
	tty     *os.File
	t       *testing.T
	answers []string
	log     []string
	items   map[string][]ui.Option
}

func newFakeUI(t *testing.T) *fakeUI {
	u := &fakeUI{t: t}
	t.Cleanup(func() {
		if len(u.answers) > 0 {
			t.Errorf("answers left: %q", u.answers)
		}
	})
	return u
}

func (u *fakeUI) answer(answers ...string) { u.answers = append(u.answers, answers...) }

func (u *fakeUI) next(call string) string {
	u.t.Helper()
	u.log = append(u.log, call)
	if len(u.answers) == 0 {
		u.t.Fatalf("no answer left for %q", call)
	}
	a := u.answers[0]
	u.answers = u.answers[1:]
	return a
}

func (u *fakeUI) Print(k ui.Kind, lines ...string) {
	for _, l := range lines {
		u.log = append(u.log, kindNames[k]+": "+l)
	}
}

func (u *fakeUI) Eprint(k ui.Kind, lines ...string) { u.Print(k, lines...) }

func (u *fakeUI) Choose(header string, options ...ui.Option) (string, bool) {
	u.t.Helper()
	return ui.Walk(u.list, header, options)
}

func (u *fakeUI) list(header string, options ...ui.Option) (string, bool) {
	u.t.Helper()
	a := u.next("choose: " + header)
	if a == cancel {
		return "", false
	}
	if !slices.ContainsFunc(options, func(o ui.Option) bool { return o.Value == a }) {
		u.t.Fatalf("answer %q is not an option of %q: %+v", a, header, options)
	}
	return a, true
}

func (u *fakeUI) Confirm(prompt string, defaultNo bool) (bool, bool) {
	u.t.Helper()
	switch a := u.next("confirm: " + prompt); a {
	case "yes":
		return true, false
	case "no":
		return false, false
	case cancel:
		return false, true
	default:
		u.t.Fatalf("answer %q to %q is not yes, no or cancel", a, prompt)
		return false, false
	}
}

func (u *fakeUI) ConfirmList(header string, lines []ui.Line, prompt string) (bool, bool) {
	u.t.Helper()
	u.log = append(u.log, "screen: "+header)
	for _, l := range lines {
		for _, text := range strings.Split(l.Text, "\n") {
			u.log = append(u.log, "screen "+kindNames[l.Kind]+": "+text)
		}
	}
	return u.Confirm(prompt, true)
}

func (u *fakeUI) Input(placeholder, header string) (string, bool) {
	u.t.Helper()
	a := u.next("input: " + header)
	return a, a != cancel
}

func (u *fakeUI) Write(header string) (string, bool) {
	u.t.Helper()
	a := u.next("write: " + header)
	return a, a != cancel
}

func (u *fakeUI) Toggle(header string, items []ui.Option, on []string, actions ...ui.Option) ([]string, string) {
	u.t.Helper()
	a := u.next("toggle: " + header + " [" + strings.Join(on, ",") + "]")
	if u.items == nil {
		u.items = map[string][]ui.Option{}
	}
	u.items[header] = items
	if a == cancel {
		return on, ""
	}
	picks, action, _ := strings.Cut(a, " | ")
	var result []string
	for _, p := range strings.Split(picks, ",") {
		if p != "" && !slices.ContainsFunc(items, func(o ui.Option) bool { return o.Value == p }) {
			u.t.Fatalf("answer %q is not an item of %q: %+v", p, header, items)
		}
	}
	for _, o := range items {
		if slices.Contains(strings.Split(picks, ","), o.Value) {
			result = append(result, o.Value)
		}
	}
	if action != "" && !slices.ContainsFunc(actions, func(o ui.Option) bool { return o.Value == action }) {
		u.t.Fatalf("answer %q is not an action of %q: %+v", action, header, actions)
	}
	return result, action
}

func newTestSetup(t *testing.T, profile, mode string) (*Setup, *fakeUI, *fakes) {
	t.Helper()
	sandbox(t)
	t.Setenv("SHELL", "/bin/bash")
	f := fakeCommands(t)
	u := newFakeUI(t)
	s := &Setup{UI: u, Root: os.Getenv("ENVSETUP_FILES"), Tmp: t.TempDir(), Version: "v0.0.0-test"}
	s.paths()
	f.passThrough("git")
	cfg, err := s.Load(profile, mode, s.UserConfig, true)
	if err != nil {
		t.Fatal(err)
	}
	s.Cfg = cfg
	delete(f.cmds, "git")
	f.save()
	if err := os.Remove(filepath.Join(f.dir, "calls")); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return s, u, f
}

func snapshotHome(t *testing.T) map[string]string {
	t.Helper()
	home := os.Getenv("HOME")
	snap := map[string]string{}
	err := filepath.WalkDir(home, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		switch {
		case d.Type()&fs.ModeSymlink != 0:
			target, err := os.Readlink(p)
			snap[p] = "-> " + target
			return err
		case d.IsDir():
			snap[p] = "dir"
		default:
			data, err := os.ReadFile(p)
			snap[p] = string(data)
			return err
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return snap
}

func diffSnapshots(before, after map[string]string) []string {
	var d []string
	for p, v := range before {
		if w, ok := after[p]; !ok || w != v {
			d = append(d, p)
		}
	}
	for p := range after {
		if _, ok := before[p]; !ok {
			d = append(d, p)
		}
	}
	slices.Sort(d)
	return d
}

func (f *fakes) realGit() {
	f.t.Helper()
	f.t.Setenv("GIT_CONFIG_GLOBAL", os.Getenv("HOME")+"/.gitconfig")
	f.t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	f.passThrough("git")
}

func writeTestFile(t *testing.T, file, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readTestFile(t *testing.T, file string) string {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func checkUILog(t *testing.T, got, want []string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("UI log:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func fakeScript(t *testing.T, f *fakes, name, text string) {
	t.Helper()
	script := filepath.Join(t.TempDir(), name)
	writeTestFile(t, script, "#!/bin/sh\n"+text)
	if err := os.Chmod(script, 0o755); err != nil {
		t.Fatal(err)
	}
	f.set(name, fakeCmd{Real: script})
}

func fakeKeygen(t *testing.T, f *fakes) {
	t.Helper()
	fakeScript(t, f, "ssh-keygen", "echo private >\"$6\"\necho \"ssh-ed25519 AAAA $4\" >\"$6.pub\"\n")
}

func failingGit(t *testing.T, f *fakes, part string, code int) {
	t.Helper()
	fakeScript(t, f, "git", "case \"$*\" in *'"+part+"'*) exit "+strconv.Itoa(code)+";; esac\nexec '"+f.cmds["git"].Real+"' \"$@\"\n")
}

func TestFakeCommands(t *testing.T) {
	sandbox(t)
	f := fakeCommands(t)
	f.set("curl", fakeCmd{Out: "hello", Code: 3})
	s := &Setup{}
	out, err := s.Output("curl", "-fsSL", "https://example.com")
	if out != "hello" || exitCode(err) != 3 {
		t.Errorf("curl = %q, %v; want hello, exit 3", out, err)
	}
	f.set("echo", fakeCmd{})
	if out, _ := s.Output("echo", "real"); out != "" {
		t.Errorf("fake echo printed %q", out)
	}
	if err := s.Quiet("sudo", "true"); exitCode(err) != 127 {
		t.Errorf("sudo that the test did not set: %v, want exit 127", err)
	}
	want := []string{"curl -fsSL https://example.com", "echo real", "sudo true"}
	if got := f.calls(); !slices.Equal(got, want) {
		t.Errorf("calls = %q, want %q", got, want)
	}
	if got := f.unexpected(); !slices.Equal(got, []string{"sudo true"}) {
		t.Errorf("unexpected = %q, want the sudo call", got)
	}
	f.set("gh", fakeCmd{})
	if err := s.Quiet("gh", "a\n  \nb", " "); err != nil {
		t.Fatal(err)
	}
	if got := f.rawCalls(); len(got) != 4 || !slices.Equal(got[3], []string{"gh", "a\n  \nb", " "}) {
		t.Errorf("rawCalls = %q, want the gh call with its 2 arguments last", got)
	}
	f.cmds["sudo"] = fakeCmd{}
	if !HasCmd("bash") || !HasCmd("zsh") {
		t.Error("PATH lost a real command or a fake")
	}
	f.remove("zsh")
	f.remove("bash")
	if HasCmd("zsh") || HasCmd("bash") {
		t.Error("remove left the command on PATH")
	}
}

func TestFakeUI(t *testing.T) {
	u := newFakeUI(t)
	u.answer("b", "yes", cancel, "text")
	if v, ok := u.Choose("Pick", ui.Options("a", "b")...); v != "b" || !ok {
		t.Errorf("Choose = %q, %v", v, ok)
	}
	if yes, cancelled := u.Confirm("Sure?", true); !yes || cancelled {
		t.Errorf("Confirm = %v, %v", yes, cancelled)
	}
	if _, cancelled := u.Confirm("Again?", true); !cancelled {
		t.Error("cancel did not cancel")
	}
	if v, ok := u.Input("", "Name"); v != "text" || !ok {
		t.Errorf("Input = %q, %v", v, ok)
	}
	u.Print(ui.Warn, "one", "two")
	want := []string{"choose: Pick", "confirm: Sure?", "confirm: Again?", "input: Name", "warn: one", "warn: two"}
	if !slices.Equal(u.log, want) {
		t.Errorf("log = %q, want %q", u.log, want)
	}
}

func TestSnapshotHome(t *testing.T) {
	home := sandbox(t)
	if err := os.WriteFile(home+"/a", []byte("1"), 0o644); err != nil {
		t.Fatal(err)
	}
	before := snapshotHome(t)
	if before[home+"/a"] != "1" || before[home] != "dir" {
		t.Fatalf("snapshot = %q", before)
	}
	if err := os.Symlink("a", home+"/l"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(home+"/a", []byte("2"), 0o644); err != nil {
		t.Fatal(err)
	}
	after := snapshotHome(t)
	if after[home+"/l"] != "-> a" {
		t.Errorf("snapshot of a link = %q", after[home+"/l"])
	}
	if d := diffSnapshots(before, after); !slices.Equal(d, []string{home + "/a", home + "/l"}) {
		t.Errorf("diffSnapshots = %q, want the changed file and the new link", d)
	}
}

func TestSetUpZshDryRun(t *testing.T) {
	s, u, f := newTestSetup(t, "home", "full")
	s.DryRun = true
	f.remove("zsh")
	if err := os.WriteFile(s.Home+"/.zshrc", []byte("# mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	before := snapshotHome(t)
	if err := s.SetUpZsh(); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"note:   would install zsh (as root)",
		"note:   would ask to make zsh your login shell (chsh)",
		"note:   would install oh-my-zsh with its installer from github.com",
		"note:   would copy shell/ (v0.0.0-test) to " + s.Data + ", which new shells load",
		"note:   would add a 5-line block to " + s.Home + "/.zshrc that loads shell/ from " + s.Data,
	}
	if !slices.Equal(u.log, want) {
		t.Errorf("UI log:\n%s\nwant:\n%s", strings.Join(u.log, "\n"), strings.Join(want, "\n"))
	}
	if d := diffSnapshots(before, snapshotHome(t)); len(d) > 0 {
		t.Errorf("the dry run changed HOME: %q", d)
	}
	if c := f.calls(); len(c) > 0 {
		t.Errorf("the dry run ran %q", c)
	}
}

func (u *fakeUI) Terminal() *os.File { return u.tty }
func (u *fakeUI) Close()             {}

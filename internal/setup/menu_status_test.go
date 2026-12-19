package setup

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/hunterdw0007/envsetup/internal/ui"
)

func menuSetup(t *testing.T, profile, mode string) (*Setup, *fakeUI, *fakes) {
	t.Helper()
	t.Setenv("ENVSETUP_REPO_URL", filepath.Join(t.TempDir(), "no-repo"))
	t.Setenv("EDITOR", "true")
	t.Setenv("GORACE", "atexit_sleep_ms=0")
	s, u, f := newTestSetup(t, profile, mode)
	f.passThrough("git")
	for _, m := range []string{"brew", "dnf", "zypper", "pacman", "apk", "nix-env"} {
		f.remove(m)
	}
	f.set("apt-get", fakeCmd{})
	f.set("dpkg-query", fakeCmd{Out: "install ok installed"})
	return s, u, f
}

func menuCapture(t *testing.T, std **os.File, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := *std
	*std = w
	done := make(chan string)
	go func() {
		b, _ := io.ReadAll(r)
		done <- string(b)
	}()
	defer func() { *std = old }()
	fn()
	w.Close()
	return <-done
}

func menuLogged(u *fakeUI, prefix string) bool {
	return slices.ContainsFunc(u.log, func(l string) bool { return strings.HasPrefix(l, prefix) })
}

func menuCount(u *fakeUI, prefix string) int {
	n := 0
	for _, l := range u.log {
		if strings.HasPrefix(l, prefix) {
			n++
		}
	}
	return n
}

func menuSave(t *testing.T, s *Setup, name, value string) {
	t.Helper()
	if err := s.SaveState(name, value); err != nil {
		t.Fatal(err)
	}
}

func menuGit(t *testing.T, args ...string) {
	t.Helper()
	if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
		t.Fatalf("git %q: %v\n%s", args, err, out)
	}
}

func TestMainMenuItems(t *testing.T) {
	for _, tc := range []struct {
		path    []string
		answers []string
		want    string
	}{
		{[]string{"config", "config/paste"}, []string{cancel}, "write: Paste your settings or shell code."},
		{[]string{"config", "config/edit"}, nil, "note: Dry run: you are editing a copy of your config."},
		{[]string{"shell", "shell/link"}, nil, "note:   would copy shell/"},
		{[]string{"shell", "shell/zsh"}, nil, "note:   would install oh-my-zsh"},
		{[]string{"shell", "shell/xdg"}, nil, "note:   would download xdg-ninja's notes"},
		{[]string{"git", "git/configure"}, nil, "note:   would ask for your git user.name"},
		{[]string{"git", "git/settings"}, []string{cancel}, "toggle: Git settings [advice.statushints,"},
		{[]string{"git", "git/ssh"}, nil, "note:   would create the SSH key"},
		{[]string{"software", "software/packages"}, []string{"git | software/packages"}, "note:   already installed ("},
		{[]string{"software", "software/installers"}, []string{"docker | software/installers"}, "note:   would run 1 installer scripts"},
		{[]string{"software", "software/extras"}, []string{cancel}, "toggle: Extras []"},
		{[]string{"preview"}, nil, "heading: What Run everything would do for home. Nothing changes:"},
		{[]string{"run"}, nil, "heading: Dry run: what Run everything would do for home:"},
		{[]string{"status"}, nil, ""},
		{[]string{"uninstall"}, nil, "plain: Left in place:"},
	} {
		t.Run(strings.Join(tc.path, ">"), func(t *testing.T) {
			s, u, _ := menuSetup(t, "home", "full")
			menuSave(t, s, "profile", "home")
			s.DryRun = true
			u.answer(tc.path...)
			u.answer(tc.answers...)
			u.answer("quit")
			out := menuCapture(t, &os.Stdout, s.MainMenu)
			if tc.want != "" && !menuLogged(u, tc.want) {
				t.Errorf("no %q in:\n%s", tc.want, strings.Join(u.log, "\n"))
			}
			if tc.path[0] == "status" && !strings.Contains(out, "ok       profile: home\n") {
				t.Errorf("Check status printed:\n%s", out)
			}
			if got, want := menuCount(u, "choose: "), len(tc.path)+1; got != want {
				t.Errorf("the menu opened %d times, want %d (the path, then quit)", got, want)
			}
			if menuLogged(u, "fail: ") || menuLogged(u, "welcome: ") {
				t.Errorf("a failure or the welcome:\n%s", strings.Join(u.log, "\n"))
			}
		})
	}
}

func TestMenuTree(t *testing.T) {
	var top []string
	for _, n := range menuTree {
		top = append(top, n.id)
		for _, c := range n.children {
			if !strings.HasPrefix(c.id, n.id+"/") {
				t.Errorf("%q is not under %q", c.id, n.id)
			}
		}
	}
	wantTop := []string{"profile", "preview", "run", "config", "shell", "git", "software", "status", "uninstall", "quit"}
	if !slices.Equal(top, wantTop) {
		t.Errorf("top level = %q, want %q", top, wantTop)
	}
	s, _, _ := menuSetup(t, "home", "full")
	opts := s.menuOptions(menuTree, "home")
	if opts[4].Value != "shell" || opts[4].Label != "Shell" || opts[4].Desc != "Link shell config, Set up zsh + oh-my-zsh, Move dotfiles to XDG dirs" {
		t.Errorf("the Shell option = %+v", opts[4])
	}
	if kids := opts[4].Children; len(kids) != 3 || kids[0].Value != "shell/link" || kids[0].Preview == "" || len(kids[0].Children) != 0 {
		t.Errorf("the Shell children = %+v", kids)
	}
}

func TestMainMenuHeaderNamesProfileAndMode(t *testing.T) {
	s, u, _ := menuSetup(t, "work", "lite")
	menuSave(t, s, "profile", "work")
	menuSave(t, s, "mode", "lite")
	u.answer("quit")
	s.MainMenu()
	if !menuLogged(u, "choose: Profile: work (lite)") {
		t.Errorf("the menu header does not name the profile and the mode:\n%s", strings.Join(u.log, "\n"))
	}
}

func TestMainMenuGroupCancel(t *testing.T) {
	s, u, f := menuSetup(t, "home", "full")
	menuSave(t, s, "profile", "home")
	u.answer("git", cancel, "quit")
	s.MainMenu()
	if !menuLogged(u, "choose: Profile: home") || !menuLogged(u, "choose: Git") || menuCount(u, "choose: ") != 3 {
		t.Errorf("esc in Git did not go back to the menu:\n%s", strings.Join(u.log, "\n"))
	}
	ran := slices.ContainsFunc(f.calls(), func(c string) bool { return !strings.HasPrefix(c, "git config --file ") })
	if ran || menuLogged(u, "fail: ") {
		t.Errorf("esc in a group ran %q:\n%s", f.calls(), strings.Join(u.log, "\n"))
	}
}

func TestMainMenuNeedsProfile(t *testing.T) {
	s, u, f := menuSetup(t, "", "")
	u.answer("software", "software/packages", "software", "software/installers", "software", "software/extras", "preview", "run")
	u.answer("quit")
	s.MainMenu()
	if got := menuCount(u, "fail: Select a profile first."); got != 5 {
		t.Errorf("%d failures, want 5:\n%s", got, strings.Join(u.log, "\n"))
	}
	if menuCount(u, "welcome: Welcome to envsetup.") != 1 {
		t.Errorf("no welcome, or more than one:\n%s", strings.Join(u.log, "\n"))
	}
	if slices.ContainsFunc(f.calls(), func(c string) bool { return strings.HasPrefix(c, "apt-get ") }) {
		t.Errorf("an action ran without a profile: %q", f.calls())
	}
}

func TestMainMenuEnds(t *testing.T) {
	s, u, _ := menuSetup(t, "home", "full")
	u.answer(cancel)
	s.MainMenu()

	u.answer("uninstall")
	s.MainMenu()
	if !menuLogged(u, "plain: Left in place:") {
		t.Errorf("Uninstall did not run:\n%s", strings.Join(u.log, "\n"))
	}
}

func TestMainMenuFailedStep(t *testing.T) {
	s, u, _ := menuSetup(t, "work", "lite")
	menuSave(t, s, "profile", "work")
	menuSave(t, s, "mode", "lite")
	t.Setenv("EDITOR", "false")
	u.answer("config", "config/edit", "quit")
	s.MainMenu()
	if s.Cfg.Mode != "lite" || menuCount(u, "fail: That step didn't finish.") != 1 || menuCount(u, "choose: ") != 3 {
		t.Errorf("mode %q:\n%s", s.Cfg.Mode, strings.Join(u.log, "\n"))
	}
}

func TestPreviewEverythingWritesNothing(t *testing.T) {
	s, u, f := menuSetup(t, "home", "full")
	f.set("dpkg-query", fakeCmd{Code: 1})
	menuSave(t, s, "profile", "home")
	before := snapshotHome(t)
	u.answer("preview", "quit")
	s.MainMenu()
	if d := diffSnapshots(before, snapshotHome(t)); len(d) > 0 {
		t.Errorf("Preview everything changed HOME: %q", d)
	}
	if s.DryRun {
		t.Error("the session is still a dry run")
	}
	for _, step := range []string{"note:   would copy shell/", "note:   would write ", "note:   would install ", "note:   would run ", "note:   would create the SSH key"} {
		if !menuLogged(u, step) {
			t.Errorf("no %q in:\n%s", step, strings.Join(u.log, "\n"))
		}
	}
	for _, c := range f.calls() {
		if !strings.HasPrefix(c, "git config ") && !strings.HasPrefix(c, "git -C ") && !strings.HasPrefix(c, "dpkg-query -W ") {
			t.Errorf("the preview ran %q", c)
		}
	}
}

func TestRunEverythingDryRun(t *testing.T) {
	s, u, _ := menuSetup(t, "home", "full")
	before := snapshotHome(t)
	s.DryRun = true
	s.Cfg.XDGNinja = "1"
	s.RunEverything()
	if d := diffSnapshots(before, snapshotHome(t)); len(d) > 0 {
		t.Errorf("the dry run changed HOME: %q", d)
	}
	if !menuLogged(u, "note:   would download xdg-ninja's notes") {
		t.Errorf("no XDG step:\n%s", strings.Join(u.log, "\n"))
	}
}

func runSummary(t *testing.T, u *fakeUI) []string {
	t.Helper()
	i := slices.Index(u.log, "heading: Summary of Run everything:")
	if i < 0 {
		t.Fatalf("no summary in:\n%s", strings.Join(u.log, "\n"))
	}
	return u.log[i:]
}

func runEverythingSummary(t *testing.T, brewCode int, installer string) []string {
	t.Helper()
	s, u, _ := summarySetup(t, brewCode, installer)
	s.RunEverything()
	return runSummary(t, u)
}

func summarySetup(t *testing.T, brewCode int, installer string) (*Setup, *fakeUI, *fakes) {
	t.Helper()
	s, u, f := uninstallTest(t)
	f.set("brew", fakeCmd{Code: brewCode})
	f.remove("gh")
	fakeKeygen(t, f)
	tool := filepath.Join(t.TempDir(), "tool.sh")
	writeTestFile(t, tool, "exit 0\n")
	broken := filepath.Join(t.TempDir(), "broken.sh")
	writeTestFile(t, broken, installer)
	s.Cfg.ResolvedPackages = []string{"vim", "jq"}
	s.Cfg.ResolvedInstallers = []string{tool, broken}
	u.answer("Me", "me@example.com", "no")
	return s, u, f
}

func TestRunEverythingSummaryPlainError(t *testing.T) {
	s, u, f := summarySetup(t, 0, "exit 0\n")
	f.set("id", fakeCmd{Code: 1})
	u.answers = u.answers[:2]
	s.RunEverything()
	got := runSummary(t, u)
	if want := "fail:   Set up SSH key: failed. The error is above."; !slices.Contains(got, want) {
		t.Errorf("no %q in:\n%s", want, strings.Join(got, "\n"))
	}
}

func TestRunEverythingSummaryTwice(t *testing.T) {
	s, u, _ := summarySetup(t, 0, "exit 0\n")
	s.RunEverything()
	u.log = nil
	s.RunEverything()
	checkUILog(t, runSummary(t, u), []string{
		"heading: Summary of Run everything:",
		"success:   Link shell config: finished",
		"success:   Configure git: finished",
		"success:   Install packages: finished",
		"success:   Run installers: finished",
		"success:   Set up SSH key: finished",
		"heading: Next steps:",
		"plain:   - Open a new shell. It loads the new shell config.",
	})
}

func TestPkgInstallFailedNames(t *testing.T) {
	s, _, f := newTestSetup(t, "home", "full")
	f.set("brew", fakeCmd{Code: 1})
	if err := s.PkgInstall("brew", "vim", "jq"); err == nil {
		t.Fatal("PkgInstall returned nil")
	}
	if want := "Couldn't install: vim jq"; s.firstFail != want {
		t.Errorf("firstFail = %q, want %q", s.firstFail, want)
	}
	if got := readTestFile(t, s.Tmp+"/pkg-failed"); got != "vim jq\n" {
		t.Errorf("pkg-failed = %q", got)
	}
	f.set("brew", fakeCmd{})
	s.firstFail = ""
	if err := s.PkgInstall("brew", "vim"); err != nil {
		t.Fatal(err)
	}
	if s.firstFail != "" || exists(s.Tmp+"/pkg-failed") {
		t.Errorf("a good install kept the failed names: %q", s.firstFail)
	}
}

func TestRunEverythingSummaryDone(t *testing.T) {
	checkUILog(t, runEverythingSummary(t, 0, "exit 0\n"), []string{
		"heading: Summary of Run everything:",
		"success:   Link shell config: finished",
		"success:   Configure git: finished",
		"success:   Install packages: finished",
		"success:   Run installers: finished",
		"success:   Set up SSH key: finished",
		"heading: Next steps:",
		"plain:   - Open a new shell. It loads the new shell config.",
		"plain:   - Add your SSH key to GitHub at https://github.com/settings/keys.",
	})
}

func TestRunEverythingSummaryFailed(t *testing.T) {
	checkUILog(t, runEverythingSummary(t, 1, "exit 1\n"), []string{
		"heading: Summary of Run everything:",
		"success:   Link shell config: finished",
		"success:   Configure git: finished",
		"fail:   Install packages: failed. Couldn't install: vim jq",
		"fail:   Run installers: failed. Installers failed: broken.sh",
		"success:   Set up SSH key: finished",
		"heading: Next steps:",
		"plain:   - Open a new shell. It loads the new shell config.",
		"plain:   - Add your SSH key to GitHub at https://github.com/settings/keys.",
		"plain:   - Fix each failed action. Then run each one again from the menu.",
	})
}

func TestRunEverythingSummaryDryRun(t *testing.T) {
	s, u, _ := menuSetup(t, "work", "lite")
	s.DryRun = true
	s.Cfg.XDGNinja = "1"
	s.RunEverything()
	checkUILog(t, runSummary(t, u), []string{
		"heading: Summary of Run everything:",
		"note:   Link shell config: would run",
		"note:   Configure git: would run",
		"warn:   Install packages: skipped",
		"warn:   Run installers: skipped",
		"note:   Set up SSH key: would run",
		"note:   Move dotfiles to XDG dirs: would run",
	})
}

func TestRunStep(t *testing.T) {
	s, u, _ := menuSetup(t, "home", "full")
	exitErr := exec.Command("false").Run()
	for _, tc := range []struct {
		name   string
		err    error
		failed bool
		stderr string
	}{
		{"no error", nil, false, ""},
		{"ErrFailed", ErrFailed, true, ""},
		{"a failed command", exitErr, true, ""},
		{"config.sh ran exit", &ExitError{Code: 3}, true, ""},
		{"a plain error", errors.New("mkdir: no room"), true, "mkdir: no room\n"},
		{"a wrapped ErrFailed", fmt.Errorf("step: %w", ErrFailed), true, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u.log = nil
			s.asked = "left over"
			stderr := menuCapture(t, &os.Stderr, func() { s.RunStep(func() error { return tc.err }) })
			want := 0
			if tc.failed {
				want = 1
			}
			if got := menuCount(u, "fail: That step didn't finish."); got != want || len(u.log) != want {
				t.Errorf("log = %q, want %d failure line", u.log, want)
			}
			if stderr != tc.stderr {
				t.Errorf("stderr = %q, want %q", stderr, tc.stderr)
			}
			if s.asked != "" {
				t.Error("RunStep kept the last step's state")
			}
		})
	}
}

func TestPickProfile(t *testing.T) {
	s, u, _ := menuSetup(t, "", "")
	for _, tc := range []struct {
		answers       []string
		profile, mode string
	}{
		{[]string{"work", "lite"}, "work", "lite"},
		{[]string{"home"}, "home", ""},
		{[]string{cancel}, "home", ""},
		{[]string{"work", cancel}, "home", ""},
		{[]string{"work", "full"}, "work", "full"},
	} {
		u.answer(tc.answers...)
		if err := s.PickProfile(); err != nil {
			t.Fatal(err)
		}
		if p, m := s.ReadState("profile", ""), s.ReadState("mode", ""); p != tc.profile || m != tc.mode {
			t.Errorf("after %q: profile %q, mode %q; want %q, %q", tc.answers, p, m, tc.profile, tc.mode)
		}
	}
}

func TestProfileLabels(t *testing.T) {
	s, _, _ := menuSetup(t, "", "")
	label := func(p string) string { return s.profileLabel(p).Desc }
	home, err := s.Load("home", "full", s.UserConfig, true)
	if err != nil {
		t.Fatal(err)
	}
	n := len(home.ResolvedPackages)
	if want := fmt.Sprintf("bash · %d packages · 1 installer (docker)", n); label("home") != want {
		t.Errorf("home = %q, want %q", label("home"), want)
	}
	work, err := s.Load("work", "full", s.UserConfig, true)
	if err != nil {
		t.Fatal(err)
	}
	names := strings.Join(installerNames(work.ResolvedInstallers), ", ")
	if want := fmt.Sprintf("%d installers (%s)", len(work.ResolvedInstallers), names); !strings.HasSuffix(label("work"), want) || len(work.ResolvedInstallers) < 2 {
		t.Errorf("work = %q, want the suffix %q", label("work"), want)
	}
	want := fmt.Sprintf("uses sudo: installs %d packages and runs %d installers", len(work.ResolvedPackages), len(work.ResolvedInstallers))
	if got := s.modeLabels(); got[0].Value != "full" || got[0].Desc != want || got[1].Value != "lite" {
		t.Errorf("modeLabels = %+v, want %q first", got, want)
	}

	cfgFile := s.UserConfig
	if err := os.MkdirAll(filepath.Dir(cfgFile), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfgFile, []byte("ENVSETUP_SHELL=zsh\nENVSETUP_PACKAGES+=(smoke-extra)\nENVSETUP_SKIP=(docker)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if want := fmt.Sprintf("zsh + oh-my-zsh · %d packages · no installers", n+1); label("home") != want {
		t.Errorf("home with config.sh = %q, want %q", label("home"), want)
	}

	if err := os.WriteFile(cfgFile, []byte("exit 3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := s.profileLabel("home"); got.Value != "home" || got.Desc != "" {
		t.Errorf("profileLabel with exit = %+v", got)
	}
}

func statusReady(t *testing.T, s *Setup, f *fakes) {
	t.Helper()
	repo := t.TempDir()
	menuGit(t, "init", "-q", repo)
	menuGit(t, "-C", repo, "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "--allow-empty", "-m", "init")
	menuGit(t, "-C", repo, "tag", "v1.2.3")
	t.Setenv("ENVSETUP_REPO_URL", repo)
	s.Cfg.RepoURL = repo
	write := func(file, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(s.Data+"/version", "v1.0.0\n")
	write(s.Home+"/.bashrc", RCBegin+"\n# block\n"+RCEnd+"\n")
	write(s.UserConfig, "ENVSETUP_SHELL=bash\n")
	menuSave(t, s, "profile", "home")
	menuGit(t, "config", "--global", "--add", "include.path", s.GitFile)
	f.set("docker", fakeCmd{})
}

func menuStatus(t *testing.T, s *Setup) (int, string) {
	t.Helper()
	var missing int
	var err error
	out := menuCapture(t, &os.Stdout, func() { missing, err = s.Status() })
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	return missing, out
}

func TestStatusOK(t *testing.T) {
	s, _, f := menuSetup(t, "home", "full")
	statusReady(t, s, f)
	missing, out := menuStatus(t, s)
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	want := []string{
		"ok       new shells use v1.0.0 (newest release: v1.2.3)",
		"ok       profile: home",
		"ok       " + s.Home + "/.bashrc has the envsetup block",
		"ok       " + s.Home + "/.gitconfig includes " + s.GitFile,
		fmt.Sprintf("ok       all %d packages are installed", len(s.Cfg.ResolvedPackages)),
		"ok       no tool from 1 installers is missing",
		"ok       " + s.UserConfig + " loads without errors",
	}
	if missing != 0 || !slices.Equal(lines, want) {
		t.Errorf("Status = %d missing:\n%s\nwant:\n%s", missing, out, strings.Join(want, "\n"))
	}
}

func TestStatusMissing(t *testing.T) {
	for _, tc := range []struct {
		name   string
		break_ func(t *testing.T, s *Setup, f *fakes)
		want   string
	}{
		{"no copy of shell/", func(t *testing.T, s *Setup, f *fakes) { os.RemoveAll(s.Data) },
			"missing  no copy of shell/ in "},
		{"no profile", func(t *testing.T, s *Setup, f *fakes) { menuSave(t, s, "profile", "") },
			"missing  no saved profile. Select a profile in the menu"},
		{"no block", func(t *testing.T, s *Setup, f *fakes) { os.WriteFile(s.Home+"/.bashrc", nil, 0o644) },
			"has no envsetup block. Select Shell, then Link shell config"},
		{"no block in .zshrc for a zsh user", func(t *testing.T, s *Setup, f *fakes) { t.Setenv("SHELL", "/usr/bin/zsh") },
			"missing  " + "HOME/.zshrc has no envsetup block. Select Shell, then Link shell config"},
		{"no git include", func(t *testing.T, s *Setup, f *fakes) { os.Remove(s.Home + "/.gitconfig") },
			"does not include "},
		{"a package not installed", func(t *testing.T, s *Setup, f *fakes) { f.set("dpkg-query", fakeCmd{Code: 1}) },
			"missing  package git is not installed. Select Software, then Packages, then Install packages"},
		{"no package manager", func(t *testing.T, s *Setup, f *fakes) { f.remove("apt-get") },
			"missing  no supported package manager, so envsetup cannot check "},
		{"a tool not on PATH", func(t *testing.T, s *Setup, f *fakes) { f.remove("docker") },
			"missing  docker is not on PATH. Select Software, then Installers, then Run installers"},
		{"a clone with changes that are not committed", func(t *testing.T, s *Setup, f *fakes) {
			menuGit(t, "init", "-q", s.Clone)
			writeTestFile(t, s.Clone+"/notes.txt", "x\n")
		}, "missing  HOME/.config/envsetup/repo has changes that are not committed. Commit and push them\n"},
		{"a failed command in config.sh", func(t *testing.T, s *Setup, f *fakes) {
			os.WriteFile(s.UserConfig, []byte("false\n"), 0o644)
		}, "missing  "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, _, f := menuSetup(t, "home", "full")
			statusReady(t, s, f)
			tc.break_(t, s, f)
			missing, out := menuStatus(t, s)
			want := strings.ReplaceAll(tc.want, "HOME", s.Home)
			if !strings.Contains(out, want) {
				t.Errorf("no %q in:\n%s", want, out)
			}
			if got := strings.Count(out, "\nmissing ") + boolInt(strings.HasPrefix(out, "missing ")); got != missing || missing < 1 {
				t.Errorf("Status = %d missing, but printed %d:\n%s", missing, got, out)
			}
			if tc.name != "a package not installed" && missing != 1 {
				t.Errorf("Status = %d missing, want 1:\n%s", missing, out)
			}
		})
	}
}

func TestStatusCleanClone(t *testing.T) {
	s, _, f := menuSetup(t, "home", "full")
	statusReady(t, s, f)
	menuGit(t, "init", "-q", s.Clone)
	missing, out := menuStatus(t, s)
	if missing != 0 || strings.Contains(out, s.Clone) {
		t.Errorf("a clean clone: %d missing:\n%s", missing, out)
	}
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func TestStatusWork(t *testing.T) {
	s, _, f := menuSetup(t, "work", "full")
	statusReady(t, s, f)
	menuSave(t, s, "profile", "work")
	for _, tool := range []string{"aws", "helm", "kubectl", "terraform"} {
		f.set(tool, fakeCmd{})
	}
	if err := os.MkdirAll(filepath.Dir(s.Installed), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.Installed, []byte("kubectl 0.0.1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	pin, err := s.Pin("kubectl")
	if err != nil || pin == "" {
		t.Fatalf("no pin for kubectl: %v", err)
	}
	missing, out := menuStatus(t, s)
	if want := "missing  kubectl 0.0.1 differs from the pin " + pin + ". Select Software, then Installers, then Run installers"; missing != 1 || !strings.Contains(out, want) {
		t.Errorf("Status = %d missing, want 1 with %q:\n%s", missing, want, out)
	}
	if !strings.Contains(out, "ok       profile: work (full)") {
		t.Errorf("no work profile line:\n%s", out)
	}

	menuSave(t, s, "mode", "lite")
	missing, out = menuStatus(t, s)
	if missing != 0 || strings.Contains(out, "package") || strings.Contains(out, "installers") || !strings.Contains(out, "profile: work (lite)") {
		t.Errorf("work lite: %d missing:\n%s", missing, out)
	}
}

func TestStatusConfigRepo(t *testing.T) {
	s, _, f := menuSetup(t, "home", "full")
	statusReady(t, s, f)
	for _, dir := range []string{"shell.d", "installers"} {
		if err := os.MkdirAll(s.Clone+"/"+dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	shellLine := "ok       new shells load the files in " + s.Clone + "/shell.d"
	installersLine := "ok       Run installers runs the scripts in " + s.Clone + "/installers"
	missing, out := menuStatus(t, s)
	if missing != 0 || !strings.Contains(out, shellLine) || !strings.Contains(out, installersLine) {
		t.Errorf("Status = %d missing, want both clone folders:\n%s", missing, out)
	}

	writeTestFile(t, s.UserConfig, "ENVSETUP_INSTALLER_DIRS=()\n")
	if _, out = menuStatus(t, s); !strings.Contains(out, shellLine) || strings.Contains(out, installersLine) {
		t.Errorf("Status lists the clone's installers that config.sh removed:\n%s", out)
	}
}

func TestStatusConfig(t *testing.T) {
	s, _, f := menuSetup(t, "home", "full")
	statusReady(t, s, f)
	os.Remove(s.UserConfig)
	if _, out := menuStatus(t, s); !strings.Contains(out, "ok       no "+s.UserConfig+", so envsetup uses its defaults") {
		t.Errorf("no defaults line:\n%s", out)
	}
	if err := os.WriteFile(s.UserConfig, []byte("exit 4\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var err error
	menuCapture(t, &os.Stdout, func() { _, err = s.Status() })
	if exitOf(err) != 4 {
		t.Errorf("Status with exit 4: %v", err)
	}
}

func TestNewestRelease(t *testing.T) {
	s, _, f := menuSetup(t, "home", "full")
	if got := s.newestRelease(); got != "" {
		t.Errorf("newestRelease of a missing repo = %q", got)
	}
	if _, out := menuStatus(t, s); !strings.Contains(out, "(newest release: unknown, GitHub is out of reach)") {
		t.Errorf("no unknown release in:\n%s", out)
	}

	s.Cfg = nil
	t.Setenv("ENVSETUP_REPO_URL", "")
	f.set("git", fakeCmd{Out: "a\trefs/tags/v1.9.0\na\trefs/tags/v1.10.0\n"})
	cfgCalls := len(f.calls())
	if got := s.newestRelease(); got != "v1.10.0" {
		t.Errorf("newestRelease = %q, want v1.10.0", got)
	}
	want := "git ls-remote --tags --refs https://github.com/hunterdw0007/envsetup.git v*"
	if c := f.calls()[cfgCalls:]; len(c) != 1 || c[0] != want {
		t.Errorf("calls = %q, want %q", c, want)
	}
}

func TestMainStatus(t *testing.T) {
	s, _, f := menuSetup(t, "home", "full")
	statusReady(t, s, f)
	run := func() int {
		var code int
		menuCapture(t, &os.Stdout, func() { code = Main([]string{"--status"}, "v0.0.0-test") })
		return code
	}
	if code := run(); code != 0 {
		t.Errorf("--status with every part ok = %d, want 0", code)
	}
	f.remove("docker")
	if code := run(); code != 1 {
		t.Errorf("--status with a missing part = %d, want 1", code)
	}
	if err := os.WriteFile(s.UserConfig, []byte("exit 5\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code := run(); code != 5 {
		t.Errorf("--status with exit 5 in config.sh = %d, want 5", code)
	}
}

func TestMenuPreviews(t *testing.T) {
	s, _, _ := menuSetup(t, "home", "full")
	all := func(profile string) map[string]string {
		got := map[string]string{}
		for _, o := range s.menuOptions(menuTree, profile) {
			for _, o := range append([]ui.Option{o}, o.Children...) {
				got[o.Value] = o.Preview
			}
		}
		return got
	}
	home := all("home")
	seen := map[string]string{}
	for id, p := range home {
		if p == "" || seen[p] != "" {
			t.Errorf("%q has an empty preview or the same preview as %q: %q", id, seen[p], p)
		}
		seen[p] = id
		if strings.Contains(p, "Dry run") || strings.Contains(p, "Select a profile") {
			t.Errorf("%q: %q", id, p)
		}
	}
	if len(home) != 22 {
		t.Errorf("got %d previews, want 22", len(home))
	}
	extras := fmt.Sprintf("Turns each of the %d extras in installers/extras on or off. On now: none. ", len(s.extraNames()))
	if p := home["software/extras"]; len(s.extraNames()) < 2 || !strings.HasPrefix(p, extras) {
		t.Errorf("extras preview = %q, want %q", p, extras)
	}
	git := fmt.Sprintf("Turns each of the %d git settings that Configure git writes on or off. Off now: none. ", len(gitKeys(s.Cfg.GitConfig)))
	if p := home["git/settings"]; len(s.Cfg.GitConfig) < 2 || !strings.HasPrefix(p, git) {
		t.Errorf("git settings preview = %q, want %q", p, git)
	}
	pkgs := fmt.Sprintf("Lists %d packages to turn on or off. On now: %d packages. Off now: none. ", len(s.Cfg.ResolvedPackages), len(s.Cfg.ResolvedPackages))
	if p := home["software/packages"]; len(s.Cfg.ResolvedPackages) < 2 || !strings.Contains(p, pkgs) || strings.Contains(p, s.Cfg.ResolvedPackages[0]+",") {
		t.Errorf("packages preview = %q, want %q and no list of names", p, pkgs)
	}
	if p := home["profile"]; !strings.Contains(p, "in ~/.config/envsetup.") || !strings.Contains(p, "Uninstall deletes the choice.") {
		t.Errorf("profile preview = %q, want the state folder", p)
	}
	if p := home["shell/link"]; !strings.Contains(p, "No sudo, no network.") {
		t.Errorf("bash link preview = %q", p)
	}
	if p := home["run"]; strings.Contains(p, "XDG") {
		t.Errorf("run preview without ENVSETUP_XDG_NINJA = %q", p)
	}
	s.Cfg.Shell, s.Cfg.XDGNinja = "zsh", "1"
	if p := all("home")["shell/link"]; strings.Contains(p, "No sudo") || !strings.Contains(p, "Set up zsh + oh-my-zsh (sudo, network).") {
		t.Errorf("zsh link preview = %q", p)
	}
	if p := all("home")["run"]; !strings.Contains(p, "and Set up SSH key. Then it runs Move dotfiles to XDG dirs.") {
		t.Errorf("run preview with ENVSETUP_XDG_NINJA=1 = %q", p)
	}
	for id, p := range all("home") {
		for _, sentence := range strings.SplitAfter(p, ". ") {
			if n := len(strings.Fields(sentence)); n > 20 {
				t.Errorf("%q has a sentence of %d words: %q", id, n, sentence)
			}
		}
	}
	if p := home["software/installers"]; !strings.Contains(p, "Lists 1 installer to turn on or off") || !strings.Contains(p, "On now: 1 installer. Off now: none.") {
		t.Errorf("installers preview = %q", p)
	}
	if p := home["shell/link"]; !strings.Contains(p, "~/.local/share/envsetup") {
		t.Errorf("link preview = %q, want the copy's path under ~", p)
	}

	work, err := s.Load("work", "full", s.UserConfig, true)
	if err != nil {
		t.Fatal(err)
	}
	s.Cfg = work
	want := fmt.Sprintf("On now: %d installers.", len(work.ResolvedInstallers))
	if p := all("work")["software/installers"]; len(work.ResolvedInstallers) < 2 || !strings.Contains(p, want) {
		t.Errorf("work installers preview = %q, want %q", p, want)
	}

	s.Cfg.Mode = "lite"
	if p := all("work")["software/packages"]; p != "Work lite installs no packages, so it needs no sudo." {
		t.Errorf("lite packages preview = %q", p)
	}
	if p := all("work")["shell/zsh"]; !strings.HasPrefix(p, "Work lite installs nothing") {
		t.Errorf("lite zsh preview = %q", p)
	}
	if p := all("work")["run"]; !strings.Contains(p, "needs no sudo") {
		t.Errorf("lite run preview = %q", p)
	}

	if s.Cfg, err = s.Load("", "full", s.UserConfig, true); err != nil {
		t.Fatal(err)
	}
	none := all("")
	for _, id := range []string{"preview", "run", "software", "software/packages", "software/installers", "software/extras"} {
		if !strings.HasPrefix(none[id], "Select a profile first. ") {
			t.Errorf("%q before a profile = %q", id, none[id])
		}
	}
	if strings.Contains(none["profile"], "Select a profile first") {
		t.Errorf("profile before a profile = %q", none["profile"])
	}

	s.DryRun = true
	for id, p := range all("work") {
		if !strings.HasPrefix(p, "Dry run: nothing changes. ") {
			t.Errorf("%q in a dry run = %q", id, p)
		}
	}
}

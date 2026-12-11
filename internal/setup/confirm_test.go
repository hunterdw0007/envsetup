package setup

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/hunterdw0007/envsetup/internal/ui"
)

const screenHeader = "screen: envsetup would make these changes:"

func TestConfirmNoChangesNothing(t *testing.T) {
	for _, tc := range []struct {
		path, answers []string
	}{
		{[]string{"config", "config/paste"}, []string{"ENVSETUP_SHELL=zsh", "settings", "no"}},
		{[]string{"shell", "shell/link"}, []string{"no"}},
		{[]string{"shell", "shell/zsh"}, []string{"no"}},
		{[]string{"shell", "shell/xdg"}, []string{"no"}},
		{[]string{"git", "git/configure"}, []string{"no"}},
		{[]string{"git", "git/ssh"}, []string{"no"}},
		{[]string{"software", "software/packages"}, []string{"<packages> | software/packages", "no"}},
		{[]string{"software", "software/installers"}, []string{"<installers> | software/installers", "no"}},
		{[]string{"run"}, []string{"no"}},
		{[]string{"uninstall"}, []string{"no"}},
	} {
		t.Run(strings.Join(tc.path, ">"), func(t *testing.T) {
			if tc.path[len(tc.path)-1] == "shell/xdg" && !HasCmd("jq") {
				t.Skip("needs jq")
			}
			s, u, f := menuSetup(t, "home", "full")
			f.set("dpkg-query", fakeCmd{Code: 1})
			menuSave(t, s, "profile", "home")
			writeTestFile(t, s.Home+"/.bashrc", "# mine\n"+RCBegin+"\n"+RCEnd+"\n")
			before := snapshotHome(t)
			u.answer(tc.path...)
			on := strings.NewReplacer("<packages>", strings.Join(s.Cfg.ResolvedPackages, ","),
				"<installers>", strings.Join(installerNames(s.Cfg.ResolvedInstallers), ","))
			for _, a := range tc.answers {
				u.answer(on.Replace(a))
			}
			u.answer("quit")
			menuCapture(t, &os.Stdout, s.MainMenu)
			if d := diffSnapshots(before, snapshotHome(t)); len(d) > 0 {
				t.Errorf("a no changed %q", d)
			}
			if n := menuCount(u, screenHeader); n != 1 {
				t.Errorf("showed the screen %d times, want once:\n%s", n, strings.Join(u.log, "\n"))
			}
			if !menuLogged(u, "screen note:   would ") || !menuLogged(u, "plain: Nothing changed.") {
				t.Errorf("the screen lists no change, or the no did not say that nothing changed:\n%s", strings.Join(u.log, "\n"))
			}
			for _, c := range f.calls() {
				if name, _, _ := strings.Cut(c, " "); slices.Contains([]string{"apt-get", "sudo", "curl", "ssh-keygen", "chsh", "gh"}, name) {
					t.Errorf("a no ran %q", c)
				}
			}
		})
	}
}

func TestConfirmYesRuns(t *testing.T) {
	s, u, _ := menuSetup(t, "home", "full")
	u.answer("shell", "shell/link", "yes", "quit")
	menuCapture(t, &os.Stdout, s.MainMenu)
	if !strings.Contains(readTestFile(t, s.Home+"/.bashrc"), RCBegin) {
		t.Error("a yes did not link ~/.bashrc")
	}
	if !slices.Contains(u.log, "screen note:   would add a 5-line block to "+s.Home+"/.bashrc that loads shell/ from "+s.Data) {
		t.Errorf("the screen does not list the block:\n%s", strings.Join(u.log, "\n"))
	}
	if !menuLogged(u, "success: Linked shell config into "+s.Home+"/.bashrc") {
		t.Errorf("the real run did not run:\n%s", strings.Join(u.log, "\n"))
	}
}

func TestConfirmGitScreen(t *testing.T) {
	s, u, _ := menuSetup(t, "home", "full")
	writeTestFile(t, s.Home+"/.gitconfig", "[pull]\n\trebase = false\n")
	u.answer("git", "git/configure", "no", "quit")
	menuCapture(t, &os.Stdout, s.MainMenu)
	for _, want := range []string{
		"screen note:     + alias.a = add",
		"screen warn:     ~ pull.rebase: false → true (overrides your ~/.gitconfig)",
		"screen note:   would ask for your git user.name",
	} {
		if !slices.Contains(u.log, want) {
			t.Errorf("the screen has no %q:\n%s", want, strings.Join(u.log, "\n"))
		}
	}
}

func TestConfirmNothingToChange(t *testing.T) {
	s, u, _ := menuSetup(t, "home", "full")
	writeTestFile(t, s.Home+"/.ssh/id_ed25519", "mine\n")
	u.answer("git", "git/ssh", "quit")
	menuCapture(t, &os.Stdout, s.MainMenu)
	if menuLogged(u, "screen") || menuLogged(u, "confirm: ") {
		t.Errorf("asked about no change:\n%s", strings.Join(u.log, "\n"))
	}
	if !slices.Contains(u.log, "warn: An SSH key already exists: "+s.Home+"/.ssh/id_ed25519") || !slices.Contains(u.log, "note: Nothing to change.") {
		t.Errorf("did not say why nothing changes:\n%s", strings.Join(u.log, "\n"))
	}
}

func TestConfirmPasteAsksOnce(t *testing.T) {
	s, u, _ := menuSetup(t, "home", "full")
	u.answer("config", "config/paste", "ENVSETUP_SHELL=zsh", "settings", "yes", "quit")
	menuCapture(t, &os.Stdout, s.MainMenu)
	if got := readTestFile(t, s.UserConfig); !strings.Contains(got, "ENVSETUP_SHELL=zsh") {
		t.Errorf("config.sh = %q, want the pasted text", got)
	}
	if menuCount(u, "write: ") != 1 || menuCount(u, "choose: Where does the text go?") != 1 {
		t.Errorf("asked for the text or its place more than once:\n%s", strings.Join(u.log, "\n"))
	}
	if menuLogged(u, "screen warn: A dry run") {
		t.Errorf("the screen talks about a dry run:\n%s", strings.Join(u.log, "\n"))
	}
}

func TestConfirmXDGAsksOnce(t *testing.T) {
	s, u, _ := xdgSetup(t, xdgNote{"bar", "$HOME/.bar", "You can move the file to _$XDG_DATA_HOME/bar_."})
	xdgWrite(t, s.Home+"/.bar", "bar data")
	u.answer("yes")
	if err := s.confirmed(s.XDGTidy)(); err != nil {
		t.Fatal(err)
	}
	if xdgRead(s.Home+"/.local/share/bar") != "bar data" {
		t.Error("a yes did not move the dotfile")
	}
	if menuCount(u, "confirm: ") != 1 || !slices.Contains(u.log, "screen note:   would move ~/.bar to ~/.local/share/bar") {
		t.Errorf("asked more than once, or the screen did not list the move:\n%s", strings.Join(u.log, "\n"))
	}
}

func TestConfirmDryRunAsksNothing(t *testing.T) {
	s, u, _ := menuSetup(t, "home", "full")
	s.DryRun = true
	if err := s.confirmed(s.LinkShellConfig)(); err != nil {
		t.Fatal(err)
	}
	if menuLogged(u, "screen") || menuLogged(u, "confirm: ") || !menuLogged(u, "note:   would copy shell/") {
		t.Errorf("a dry run asked to accept, or listed no change:\n%s", strings.Join(u.log, "\n"))
	}
}

func TestConfirmPackagesInstalled(t *testing.T) {
	s, u, _ := menuSetup(t, "home", "full")
	menuSave(t, s, "profile", "home")
	u.answer("software", "software/packages", strings.Join(s.Cfg.ResolvedPackages, ",")+" | software/packages", "quit")
	menuCapture(t, &os.Stdout, s.MainMenu)
	if menuLogged(u, "screen") || !menuLogged(u, "note:   already installed (") || !slices.Contains(u.log, "note: Nothing to change.") {
		t.Errorf("all packages installed: want no screen, the installed list and nothing to change:\n%s", strings.Join(u.log, "\n"))
	}
}

func TestConfirmPasteCancel(t *testing.T) {
	for _, answers := range [][]string{{cancel}, {"x=1", cancel}, {"x=1", "shell", cancel}} {
		t.Run(strings.Join(answers, ">"), func(t *testing.T) {
			s, u, _ := menuSetup(t, "home", "full")
			u.answer("config", "config/paste")
			u.answer(answers...)
			u.answer("quit")
			menuCapture(t, &os.Stdout, s.MainMenu)
			if !slices.Contains(u.log, "plain: Nothing saved.") || menuLogged(u, "note: Nothing to change.") || menuLogged(u, "fail: ") || menuLogged(u, "screen") {
				t.Errorf("want only \"Nothing saved.\":\n%s", strings.Join(u.log, "\n"))
			}
		})
	}
}

func TestConfirmUninstallScreenKeepsOpen(t *testing.T) {
	s, u, _ := menuSetup(t, "home", "full")
	writeTestFile(t, s.UserConfig, "# mine\n")
	writeTestFile(t, s.Home+"/.bashrc", RCBegin+"\n"+RCEnd+"\n")
	u.answer("uninstall", "no", "quit")
	menuCapture(t, &os.Stdout, s.MainMenu)
	if !slices.Contains(u.log, "screen note:   would ask: Keep your own config ("+s.UserConfig+")?") {
		t.Errorf("the screen does not list the question about config.sh:\n%s", strings.Join(u.log, "\n"))
	}
	if menuLogged(u, "screen plain: - your config:") {
		t.Errorf("the screen lists config.sh as left in place before the user answered:\n%s", strings.Join(u.log, "\n"))
	}
}

func TestGitMultiValuedKeysAdd(t *testing.T) {
	if got := gitKey("URL.Git@Host:.InsteadOf"); got != "url.Git@Host:.insteadof" {
		t.Errorf("gitKey = %q, want the subsection kept as it is", got)
	}
	s, u, _ := gitTest(t, "home", "full")
	writeTestFile(t, s.Home+"/.gitconfig", "[credential]\n\thelper = store\n[url \"git@host:\"]\n\tinsteadOf = https://host/\n[url \"GIT@host:\"]\n\tpushInsteadOf = x\n")
	s.Cfg.GitConfig = []string{"credential.helper=cache", "url.git@host:.insteadof=h:", "url.git@host:.pushinsteadof=y", "Credential.Helper=store"}
	s.DryRun = true
	if err := s.ConfigureGit(); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"warn:     + credential.helper = cache (adds to store in your ~/.gitconfig)",
		"warn:     + url.git@host:.insteadof = h: (adds to https://host/ in your ~/.gitconfig)",
		"note:     + url.git@host:.pushinsteadof = y",
		"note:     = Credential.Helper = store (the same in your ~/.gitconfig)",
	} {
		if !slices.Contains(u.log, want) {
			t.Errorf("no %q in:\n%s", want, strings.Join(u.log, "\n"))
		}
	}
	if items := s.gitSettings(); items[0].Label != "credential.helper (adds to ~/.gitconfig)" {
		t.Errorf("the toggle list marks credential.helper as %q", items[0].Label)
	}
}

func TestPlanAsksNoToggle(t *testing.T) {
	u := newFakeUI(t)
	p := &planUI{UI: u, planning: true, answers: map[string]answer{}}
	got, action := p.Toggle("Extras", []ui.Option{{Value: "a"}, {Value: "b"}}, []string{"a"}, ui.Option{Value: "run"})
	if !slices.Equal(got, []string{"a"}) || action != "" || len(u.log) > 0 {
		t.Errorf("Toggle in the plan = %q, %q; log %q; want no change, no action and no question", got, action, u.log)
	}
	if len(p.lines) != 1 || p.lines[0].Text != "  would ask: Extras" {
		t.Errorf("plan lines = %+v", p.lines)
	}
}

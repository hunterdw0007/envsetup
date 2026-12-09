package setup

import (
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func repoSetup(t *testing.T) (*Setup, *fakeUI, *fakes, string) {
	t.Helper()
	s, u, f := newTestSetup(t, "home", "full")
	f.realGit()
	writeTestFile(t, s.Home+"/.gitconfig", "[user]\n\tname = t\n\temail = t@example.com\n")
	src := cfgRepo(t, f, map[string]string{
		"config.sh":          "ENVSETUP_SHELL=zsh\n",
		"shell.d/a.sh":       "from_a=1\n",
		"shell.d/b.sh":       "from_b=1\n",
		"installers/tool.sh": "#!/usr/bin/env bash\n",
		"installers/off.sh":  "#!/usr/bin/env bash\n",
		"README":             "x\n",
	})
	return s, u, f, src
}

func repoClone(t *testing.T, s *Setup, u *fakeUI, f *fakes, url string) {
	t.Helper()
	u.answer(url)
	if err := s.ConfigRepo(); err != nil {
		t.Fatal(err)
	}
	s.LoadConfig("home", "full")
	cfgClearCalls(t, f)
	u.log = nil
}

func repoCommits(t *testing.T, dir string) int {
	t.Helper()
	out, err := exec.Command("git", "-C", dir, "rev-list", "--count", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	n, err := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestConfigRepoSetUp(t *testing.T) {
	s, u, f, src := repoSetup(t)
	if err := s.SaveMenu("ENVSETUP_EXTRAS", "k9s"); err != nil {
		t.Fatal(err)
	}
	menu, mine := s.MenuFile(), readTestFile(t, s.MenuFile())
	cfgClearCalls(t, f)

	s.DryRun = true
	before := snapshotHome(t)
	u.answer(" " + src + " ")
	if err := s.ConfigRepo(); err != nil {
		t.Fatal(err)
	}
	if d := diffSnapshots(before, snapshotHome(t)); len(d) > 0 {
		t.Errorf("the dry run changed HOME: %q", d)
	}
	checkUILog(t, u.log, []string{
		"input: The URL of your config repo. envsetup clones it into " + s.Clone + ".",
		"note:   would clone " + src + " into " + s.Clone,
		"note:   would link " + s.State + "/config.sh to " + s.Clone + "/config.sh",
		"note:   would link " + menu + " to " + s.Clone + "/menu.sh",
	})
	if c := f.calls(); len(c) > 0 {
		t.Errorf("the dry run ran %q", c)
	}
	s.DryRun = false
	u.log = nil

	u.answer("")
	if err := s.ConfigRepo(); err != nil || len(f.calls()) > 0 || isDir(s.Clone) {
		t.Fatalf("an empty URL: %v, %q", err, f.calls())
	}

	repoClone(t, s, u, f, src)
	if readlink(menu) != s.Clone+"/menu.sh" || readTestFile(t, menu) != mine {
		t.Errorf("menu.sh links to %q and holds %q, want the old choices", readlink(menu), readTestFile(t, menu))
	}
	if readlink(s.UserConfig) != s.Clone+"/config.sh" || s.Cfg.Shell != "zsh" || !slices.Equal(s.Cfg.Extras, []string{"k9s"}) {
		t.Errorf("config.sh links to %q; shell %q, extras %q", readlink(s.UserConfig), s.Cfg.Shell, s.Cfg.Extras)
	}

	before = snapshotHome(t)
	u.answer(cancel)
	if err := s.ConfigRepo(); err != nil {
		t.Fatal(err)
	}
	if d := diffSnapshots(before, snapshotHome(t)); len(d) > 0 {
		t.Errorf("the second run changed HOME: %q", d)
	}
	checkUILog(t, u.log, []string{"toggle: Config repo [config.sh,shell.d/a.sh,shell.d/b.sh,installers/off.sh,installers/tool.sh]"})

	u.answer("yes", "no", "yes", "yes")
	if err := s.Uninstall(); err != nil {
		t.Fatalf("Uninstall: %v\n%s", err, strings.Join(u.log, "\n"))
	}
	if isDir(s.Clone) || isLink(menu) || readTestFile(t, menu) != mine || !cfgLoggedPrefix(u, "confirm: Keep menu.sh (") {
		t.Errorf("after Uninstall: clone %v, menu.sh link %v, holds %q", isDir(s.Clone), isLink(menu), cfgRead(t, menu))
	}
}

func TestConfigRepoOwnMenu(t *testing.T) {
	s, u, f, src := repoSetup(t)
	writeTestFile(t, src+"/menu.sh", MenuHeader+"\nENVSETUP_EXTRAS=(uv)\n")
	cfgGit(t, "-C", src, "add", "menu.sh")
	cfgGit(t, "-C", src, "commit", "-qm", "menu")
	menu := s.MenuFile()
	writeTestFile(t, menu+".bak", "older\n")
	writeTestFile(t, menu, "mine=1\n")
	repoClone(t, s, u, f, src)
	if isLink(menu) || readTestFile(t, menu) != "mine=1\n" {
		t.Errorf("with a menu.sh.bak there, menu.sh links to %q", readlink(menu))
	}
	if err := os.Remove(menu + ".bak"); err != nil {
		t.Fatal(err)
	}
	u.answer("no")
	if err := s.SyncConfigRepo(); err != nil {
		t.Fatal(err)
	}
	if readlink(menu) != s.Clone+"/menu.sh" || readTestFile(t, menu+".bak") != "mine=1\n" || !cfgLogged(u, "warn: Your old choices are in "+menu+".bak.") {
		t.Errorf("menu.sh links to %q, .bak holds %q\n%s", readlink(menu), cfgRead(t, menu+".bak"), strings.Join(u.log, "\n"))
	}
	u.answer("yes", "yes", "no", "no")
	if err := s.Uninstall(); err != nil {
		t.Fatal(err)
	}
	if exists(menu) || !cfgLogged(u, "plain: - your old menu choices: "+menu+".bak") {
		t.Errorf("Uninstall left menu.sh or did not list menu.sh.bak:\n%s", strings.Join(u.log, "\n"))
	}
}

func TestConfigRepoToggles(t *testing.T) {
	s, u, f, src := repoSetup(t)
	repoClone(t, s, u, f, src)
	all := "config.sh,shell.d/a.sh,shell.d/b.sh,installers/off.sh,installers/tool.sh"
	if !slices.Contains(s.Cfg.ResolvedInstallers, s.Clone+"/installers/off.sh") {
		t.Fatalf("installers before the toggle: %q", s.Cfg.ResolvedInstallers)
	}

	s.DryRun = true
	real := s.StateDir
	s.StateDir = s.Tmp + "/state"
	copyTree(real, s.StateDir)
	before := snapshotHome(t)
	menuBefore, _ := os.ReadFile(s.MenuFile())
	u.answer("shell.d/a.sh,installers/tool.sh,ENVSETUP_CONFIG_REPO_PUSH")
	if err := s.ConfigRepo(); err != nil {
		t.Fatal(err)
	}
	if err := s.OfferMenuCommit(menuBefore); err != nil {
		t.Fatal(err)
	}
	if d := diffSnapshots(before, snapshotHome(t)); len(d) > 0 {
		t.Errorf("the dry run changed HOME: %q", d)
	}
	for _, want := range []string{
		"note:   would save ENVSETUP_CONFIG_REPO_SKIP in " + s.State + "/menu.sh",
		"note:   would save ENVSETUP_CONFIG_REPO_PUSH in " + s.State + "/menu.sh",
		"note:   would ask to commit menu.sh in " + s.Clone,
		"note:   would push the commit",
	} {
		if !cfgLogged(u, want) {
			t.Errorf("no %q in:\n%s", want, strings.Join(u.log, "\n"))
		}
	}
	s.DryRun, s.StateDir = false, real
	s.LoadConfig("home", "full")

	u.answer("shell.d/a.sh,installers/tool.sh")
	if err := s.ConfigRepo(); err != nil {
		t.Fatal(err)
	}
	want := MenuHeader + "\nENVSETUP_CONFIG_REPO_SKIP=(config.sh shell.d/b.sh installers/off.sh)\n"
	if got := readTestFile(t, s.Clone+"/menu.sh"); got != want {
		t.Errorf("repo/menu.sh:\n%s\nwant:\n%s", got, want)
	}
	if s.Cfg.Shell != "bash" {
		t.Errorf("config.sh is off, but envsetup loaded it: shell %q", s.Cfg.Shell)
	}
	if slices.Contains(s.Cfg.ResolvedInstallers, s.Clone+"/installers/off.sh") || !slices.Contains(s.Cfg.ResolvedInstallers, s.Clone+"/installers/tool.sh") {
		t.Errorf("installers: %q, want tool.sh and not off.sh", s.Cfg.ResolvedInstallers)
	}
	if p := s.actionPreview("config/repo", "home"); !strings.Contains(p, "each of the 5 files ") || !strings.Contains(p, "Off now: config.sh, shell.d/b.sh, installers/off.sh.") {
		t.Errorf("preview = %q", p)
	}
	sh := exec.Command("bash", "--norc", "-i", "-c", `source "$ENVSETUP_ROOT/shell/init.sh"; printf %s "${from_a:+a}${from_b:+b}${ENVSETUP_SHELL:-}"`)
	sh.Env = append(os.Environ(), "ENVSETUP_ROOT="+s.Root)
	if out, err := sh.Output(); err != nil || string(out) != "a" {
		t.Errorf("a new bash: %q, %v, want only a.sh loaded and no config.sh", out, err)
	}

	before = snapshotHome(t)
	u.answer("shell.d/a.sh,installers/tool.sh")
	if err := s.ConfigRepo(); err != nil {
		t.Fatal(err)
	}
	if d := diffSnapshots(before, snapshotHome(t)); len(d) > 0 {
		t.Errorf("the second run changed %q", d)
	}

	writeTestFile(t, src+"/shell.d/c.sh", "from_c=1\n")
	writeTestFile(t, src+"/shell.d/a.sh", "from_a=2\n")
	cfgGit(t, "-C", src, "add", "-A")
	cfgGit(t, "-C", src, "commit", "-qm", "more")
	u.log = nil
	u.answer("yes")
	if err := s.SyncConfigRepo(); err != nil {
		t.Fatal(err)
	}
	if !cfgLogged(u, "plain: New files from the pull: shell.d/c.sh. They start on.") || !cfgLogged(u, "plain: Changed files from the pull: shell.d/a.sh.") {
		t.Errorf("the pull did not list its files:\n%s", strings.Join(u.log, "\n"))
	}
	s.LoadConfig("home", "full")
	u.answer(cancel)
	if err := s.ConfigRepo(); err != nil {
		t.Fatal(err)
	}
	if !cfgLogged(u, "toggle: Config repo [shell.d/a.sh,shell.d/c.sh,installers/tool.sh]") {
		t.Errorf("the new file did not start on:\n%s", strings.Join(u.log, "\n"))
	}

	writeTestFile(t, s.UserConfig, "ENVSETUP_CONFIG_REPO_SKIP=()\n")
	s.LoadConfig("home", "full")
	u.answer(all)
	if err := s.ConfigRepo(); err != nil {
		t.Fatal(err)
	}
	if !cfgLoggedPrefix(u, "warn: envsetup saved nothing for ENVSETUP_CONFIG_REPO_SKIP, because config.sh sets it.") || readTestFile(t, s.Clone+"/menu.sh") != want {
		t.Errorf("a toggle that config.sh overrides:\n%s", strings.Join(u.log, "\n"))
	}
}

func TestOfferMenuCommit(t *testing.T) {
	for _, tc := range []struct {
		name, answer string
		push, bare   bool
		commits      int
		log          string
	}{
		{"no", "no", false, true, 1, ""},
		{"yes", "yes", false, true, 2, "success: Committed menu.sh in %s"},
		{"push", "yes", true, true, 2, "success: Pushed menu.sh from %s"},
		{"failed push", "yes", true, false, 2, "warn: Couldn't push %s. The commit stays there."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, u, f, src := repoSetup(t)
			url := src
			if tc.bare {
				url = t.TempDir() + "/bare.git"
				cfgGit(t, "clone", "-q", "--bare", src, url)
			}
			repoClone(t, s, u, f, url)
			if err := s.OfferMenuCommit(nil); err != nil || len(u.log) > 0 {
				t.Fatalf("no change in the clone: %v\n%s", err, strings.Join(u.log, "\n"))
			}
			picks := "config.sh,installers/off.sh,installers/tool.sh"
			if tc.push {
				picks += "," + repoPush
			}
			before, _ := os.ReadFile(s.MenuFile())
			u.answer(picks, tc.answer)
			if err := s.ConfigRepo(); err != nil {
				t.Fatal(err)
			}
			if err := s.OfferMenuCommit(before); err != nil {
				t.Fatal(err)
			}
			if !cfgLogged(u, "confirm: Commit the change to menu.sh in your config repo ("+s.Clone+")?") {
				t.Errorf("no offer to commit:\n%s", strings.Join(u.log, "\n"))
			}
			if n := repoCommits(t, s.Clone); n != tc.commits {
				t.Errorf("%d commits in the clone, want %d", n, tc.commits)
			}
			if want := strings.ReplaceAll(tc.log, "%s", s.Clone); want != "" && !cfgLogged(u, want) {
				t.Errorf("no %q in:\n%s", want, strings.Join(u.log, "\n"))
			}
			pushed := slices.ContainsFunc(f.calls(), func(c string) bool { return strings.HasSuffix(c, " push -q") })
			if pushed != tc.push {
				t.Errorf("pushed = %v, want %v: %q", pushed, tc.push, f.calls())
			}
			if tc.push && tc.bare && repoCommits(t, url) != 2 {
				t.Errorf("the remote did not get the commit")
			}
		})
	}
}

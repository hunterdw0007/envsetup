package setup

import (
	"os"
	"os/exec"
	"slices"
	"testing"
)

const wantMenu = MenuHeader + "\n" +
	"ENVSETUP_EXTRAS=(fzf a\\ b)\n" +
	"ENVSETUP_SHELL=zsh\n"

func saveTestMenu(t *testing.T, s *Setup) {
	t.Helper()
	if err := s.SaveMenu("ENVSETUP_SHELL", "zsh"); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveMenu("ENVSETUP_EXTRAS", "fzf", "a b"); err != nil {
		t.Fatal(err)
	}
}

func TestSaveMenuDryRun(t *testing.T) {
	s, u, f := newTestSetup(t, "home", "full")
	f.realGit()
	before := snapshotHome(t)
	s.DryRun = true
	s.StateDir = s.Tmp + "/state"
	saveTestMenu(t, s)
	if d := diffSnapshots(before, snapshotHome(t)); len(d) > 0 {
		t.Errorf("the dry run changed HOME: %q", d)
	}
	checkUILog(t, u.log, []string{
		"note:   would save ENVSETUP_SHELL in " + s.State + "/menu.sh",
		"note:   would save ENVSETUP_EXTRAS in " + s.State + "/menu.sh",
	})
	cfg, err := s.Load("home", "full", s.UserConfig, true)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Shell != "zsh" || !slices.Equal(cfg.Extras, []string{"fzf", "a b"}) {
		t.Errorf("the dry run lost its choices: shell %q, extras %q", cfg.Shell, cfg.Extras)
	}
}

func TestSaveMenuRuns(t *testing.T) {
	s, u, _ := uninstallTest(t)
	saveTestMenu(t, s)
	if got := readTestFile(t, s.State+"/menu.sh"); got != wantMenu {
		t.Errorf("menu.sh:\n%s\nwant:\n%s", got, wantMenu)
	}
	cfg, err := s.Load("home", "full", s.UserConfig, true)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Shell != "zsh" || !slices.Equal(cfg.Extras, []string{"fzf", "a b"}) {
		t.Errorf("Load ignored menu.sh: shell %q, extras %q", cfg.Shell, cfg.Extras)
	}

	before := snapshotHome(t)
	saveTestMenu(t, s)
	if d := diffSnapshots(before, snapshotHome(t)); len(d) > 0 {
		t.Errorf("the second run changed %q", d)
	}
	checkUILog(t, u.log, nil)

	u.answer("yes", "yes")
	if err := s.Uninstall(); err != nil {
		t.Fatal(err)
	}
	if !exists(s.State + "/menu.sh") {
		t.Error("Uninstall with Keep: yes deleted menu.sh")
	}
	u.answer("yes", "no")
	if err := s.Uninstall(); err != nil {
		t.Fatal(err)
	}
	if exists(s.State + "/menu.sh") {
		t.Error("Uninstall with Keep: no left menu.sh")
	}
	if !slices.Contains(u.log, "confirm: Keep menu.sh ("+s.State+"/menu.sh)? It holds the choices that you made in the menu.") {
		t.Errorf("Uninstall did not ask about menu.sh: %q", u.log)
	}
}

func TestConfigWinsOverMenu(t *testing.T) {
	s, _, f := newTestSetup(t, "home", "full")
	f.realGit()
	saveTestMenu(t, s)
	writeTestFile(t, s.UserConfig, "ENVSETUP_SHELL=bash\n")
	cfg, err := s.Load("home", "full", s.UserConfig, true)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Shell != "bash" || !slices.Equal(cfg.Extras, []string{"fzf", "a b"}) {
		t.Errorf("shell %q, extras %q; want bash from config.sh and the extras from menu.sh", cfg.Shell, cfg.Extras)
	}
}

func TestSaveMenuRejects(t *testing.T) {
	s, _, _ := newTestSetup(t, "home", "full")
	for _, c := range [][]string{{"ENVSETUP_PROFILE", "work"}, {"ENVSETUP_INSTALLER_DIRS", "/x"}, {"PATH", "/x"}, {"ENVSETUP_SHELL"}, {"ENVSETUP_SHELL", "a", "b"}} {
		if err := s.SaveMenu(c[0], c[1:]...); err == nil {
			t.Errorf("SaveMenu(%q) saved", c)
		}
	}
	if _, err := os.Stat(s.State + "/menu.sh"); !os.IsNotExist(err) {
		t.Errorf("a rejected setting wrote menu.sh: %v", err)
	}
}

func TestNewShellsLoadMenuBeforeConfig(t *testing.T) {
	shells := map[string]string{}
	for _, name := range []string{"bash", "zsh"} {
		if p, err := exec.LookPath(name); err == nil {
			shells[name] = p
		}
	}
	s, _, _ := newTestSetup(t, "home", "full")
	writeTestFile(t, s.State+"/menu.sh", MenuHeader+"\nENVSETUP_SHELL=zsh\nENVSETUP_REPO_URL=menu\n")
	writeTestFile(t, s.UserConfig, "ENVSETUP_REPO_URL=config\n")
	for _, name := range []string{"bash", "zsh"} {
		t.Run(name, func(t *testing.T) {
			if shells[name] == "" {
				t.Skip(name + " is not installed")
			}
			out, err := exec.Command(shells[name], "-c", `ENVSETUP_ROOT=$1 ENVSETUP_STATE=$2 ENVSETUP_STATE_HOME=$HOME
source "$ENVSETUP_ROOT/shell/init.sh"
echo "$ENVSETUP_SHELL $ENVSETUP_REPO_URL"`, name, s.Root, s.State).Output()
			if err != nil {
				t.Fatal(err)
			}
			if got := string(out); got != "zsh config\n" {
				t.Errorf("a new %s got %q, want %q", name, got, "zsh config\n")
			}
		})
	}
}

func TestSaveMenuIgnoresExportedSettings(t *testing.T) {
	s, _, _ := newTestSetup(t, "home", "full")
	t.Setenv("ENVSETUP_REPO_URL", "https://example.com/fork.git")
	saveTestMenu(t, s)
	saveTestMenu(t, s)
	if got := readTestFile(t, s.MenuFile()); got != wantMenu {
		t.Errorf("menu.sh:\n%s\nwant:\n%s", got, wantMenu)
	}
}

func TestSaveMenuRoundTripsRiskyValues(t *testing.T) {
	s, _, f := newTestSetup(t, "home", "full")
	f.realGit()
	risky := []string{"$(touch " + s.Home + "/ran)", "a\nb", `it's "quoted"`, "`touch " + s.Home + "/ran`"}
	if err := s.SaveMenu("ENVSETUP_SKIP", risky...); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveMenu("ENVSETUP_REPO_URL", risky[1]); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveMenu("ENVSETUP_SHELL", "zsh"); err != nil {
		t.Fatal(err)
	}
	cfg, err := s.Load("home", "full", s.UserConfig, true)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(cfg.Skip, risky) || cfg.RepoURL != risky[1] || cfg.Shell != "zsh" {
		t.Errorf("skip %q, repo URL %q, shell %q; want %q, %q, zsh", cfg.Skip, cfg.RepoURL, cfg.Shell, risky, risky[1])
	}
	if exists(s.Home + "/ran") {
		t.Error("a saved value ran as a command")
	}
}

func TestRenderMenuSkipsEmptySingleValue(t *testing.T) {
	got, err := renderMenu(map[string][]string{"ENVSETUP_SHELL": nil, "ENVSETUP_SKIP": nil})
	if err != nil {
		t.Fatal(err)
	}
	if want := MenuHeader + "\nENVSETUP_SKIP=()\n"; string(got) != want {
		t.Errorf("renderMenu = %q, want %q", got, want)
	}
}

func TestUninstallDryRunKeepsMenu(t *testing.T) {
	s, u, _ := uninstallTest(t)
	writeTestFile(t, s.MenuFile(), wantMenu)
	s.DryRun = true
	before := snapshotHome(t)
	u.answer("yes", "no")
	if err := s.Uninstall(); err != nil {
		t.Fatal(err)
	}
	if d := diffSnapshots(before, snapshotHome(t)); len(d) > 0 {
		t.Errorf("the dry run changed %q", d)
	}
	if !slices.Contains(u.log, "note:   would delete "+s.State+"/menu.sh") {
		t.Errorf("UI log has no would delete line for menu.sh: %q", u.log)
	}
}

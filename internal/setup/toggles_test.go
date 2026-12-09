package setup

import (
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestExtrasDryRun(t *testing.T) {
	s, u, f := newTestSetup(t, "home", "full")
	f.realGit()
	s.DryRun = true
	s.StateDir = s.Tmp + "/state"
	before := snapshotHome(t)
	u.answer("lazygit,k9s | software/installers")
	if err := s.ToggleExtras(); err != nil {
		t.Fatal(err)
	}
	if d := diffSnapshots(before, snapshotHome(t)); len(d) > 0 {
		t.Errorf("the dry run changed HOME: %q", d)
	}
	for _, want := range []string{
		"note: Dry run: envsetup keeps your choices until you quit. It saves them nowhere.",
		"toggle: Extras []",
		"note:   would save ENVSETUP_EXTRAS in " + s.State + "/menu.sh",
	} {
		if !slices.Contains(u.log, want) {
			t.Errorf("no %q in:\n%s", want, strings.Join(u.log, "\n"))
		}
	}
	if !slices.Equal(s.Cfg.Extras, []string{"k9s", "lazygit"}) {
		t.Errorf("the dry run lost its choices: %q", s.Cfg.Extras)
	}
	if !menuLogged(u, "note:   would run ") || !strings.Contains(u.log[len(u.log)-1], "k9s lazygit") {
		t.Errorf("Run installers did not run with the new extras:\n%s", strings.Join(u.log, "\n"))
	}
}

func TestExtrasRuns(t *testing.T) {
	s, u, _ := uninstallTest(t)
	u.answer("lazygit,k9s")
	if err := s.ToggleExtras(); err != nil {
		t.Fatal(err)
	}
	want := MenuHeader + "\nENVSETUP_EXTRAS=(k9s lazygit)\n"
	if got := readTestFile(t, s.MenuFile()); got != want {
		t.Errorf("menu.sh:\n%s\nwant:\n%s", got, want)
	}
	if !slices.Equal(s.Cfg.Extras, []string{"k9s", "lazygit"}) {
		t.Errorf("the config did not reload: %q", s.Cfg.Extras)
	}
	if p := s.actionPreview("software/extras", "home"); !strings.Contains(p, "On now: k9s, lazygit. ") {
		t.Errorf("extras preview = %q", p)
	}

	u.answer("")
	if err := s.ToggleExtras(); err != nil {
		t.Fatal(err)
	}
	if got, want := readTestFile(t, s.MenuFile()), MenuHeader+"\nENVSETUP_EXTRAS=()\n"; got != want {
		t.Errorf("all extras off: menu.sh:\n%s\nwant:\n%s", got, want)
	}
	u.answer("k9s,lazygit")
	if err := s.ToggleExtras(); err != nil {
		t.Fatal(err)
	}

	before := snapshotHome(t)
	u.log = nil
	u.answer("k9s,lazygit", cancel)
	for range 2 {
		if err := s.ToggleExtras(); err != nil {
			t.Fatal(err)
		}
	}
	if d := diffSnapshots(before, snapshotHome(t)); len(d) > 0 {
		t.Errorf("the second run changed %q", d)
	}
	checkUILog(t, u.log, []string{"toggle: Extras [k9s,lazygit]", "toggle: Extras [k9s,lazygit]"})

	u.answer("yes", "no")
	if err := s.Uninstall(); err != nil {
		t.Fatal(err)
	}
	if exists(s.MenuFile()) {
		t.Error("Uninstall with Keep: no left menu.sh")
	}
}

func TestExtrasConfigWins(t *testing.T) {
	s, u, f := newTestSetup(t, "home", "full")
	f.realGit()
	writeTestFile(t, s.UserConfig, "ENVSETUP_EXTRAS=(uv)\n")
	s.LoadConfig("home", "full")
	u.answer("uv")
	if err := s.ToggleExtras(); err != nil {
		t.Fatal(err)
	}
	u.answer("k9s,uv")
	if err := s.ToggleExtras(); err != nil {
		t.Fatal(err)
	}
	if exists(s.MenuFile()) {
		t.Error("envsetup saved a toggle that config.sh overrides")
	}
	note := "note: config.sh loads after menu.sh, so its value wins."
	warn := "warn: envsetup saved nothing, because config.sh sets ENVSETUP_EXTRAS. Change it with Edit config, under Config."
	if menuCount(u, note) != 2 || menuCount(u, warn) != 1 || !slices.Contains(u.log, "toggle: Extras [uv]") {
		t.Errorf("want two notes, one warning and uv on:\n%s", strings.Join(u.log, "\n"))
	}
}

func TestConfigSetsSeesAppend(t *testing.T) {
	s, _, f := newTestSetup(t, "home", "full")
	f.realGit()
	if s.configSets("ENVSETUP_GIT_SKIP") {
		t.Error("configSets without config.sh = true")
	}
	writeTestFile(t, s.UserConfig, "ENVSETUP_GIT_SKIP+=(pull.rebase)\n")
	if !s.configSets("ENVSETUP_GIT_SKIP") || s.configSets("ENVSETUP_EXTRAS") {
		t.Error("configSets missed the += in config.sh, or saw a setting that config.sh does not set")
	}
}

func allGitKeysBut(s *Setup, skip string) string {
	return strings.Join(slices.DeleteFunc(gitKeys(s.Cfg.GitConfig), func(k string) bool { return k == skip }), ",")
}

func TestGitSettingsDryRun(t *testing.T) {
	s, u, f := newTestSetup(t, "home", "full")
	f.realGit()
	s.DryRun = true
	s.StateDir = s.Tmp + "/state"
	before := snapshotHome(t)
	u.answer(allGitKeysBut(s, "alias.aa") + " | git/configure")
	if err := s.ToggleGitSettings(); err != nil {
		t.Fatal(err)
	}
	if d := diffSnapshots(before, snapshotHome(t)); len(d) > 0 {
		t.Errorf("the dry run changed HOME: %q", d)
	}
	for _, want := range []string{
		"note:   would save ENVSETUP_GIT_SKIP in " + s.State + "/menu.sh",
		"note:   would write " + strconv.Itoa(len(s.Cfg.GitConfig)-1) + " git settings to " + s.GitFile + " and include it from ~/.gitconfig:",
	} {
		if !slices.Contains(u.log, want) {
			t.Errorf("no %q in:\n%s", want, strings.Join(u.log, "\n"))
		}
	}
	if !slices.Equal(s.Cfg.GitSkip, []string{"alias.aa"}) {
		t.Errorf("GitSkip = %q, want alias.aa", s.Cfg.GitSkip)
	}
}

func TestGitSettingsRuns(t *testing.T) {
	s, u, _ := uninstallTest(t)
	writeTestFile(t, s.Home+"/.gitconfig", "[user]\n\tname = Me\n\temail = me@example.com\n")
	u.answer(allGitKeysBut(s, "alias.aa")+" | git/configure", "yes")
	if err := s.ToggleGitSettings(); err != nil {
		t.Fatal(err)
	}
	if !menuLogged(u, screenHeader) {
		t.Errorf("Configure git from the toggle list showed no screen of changes:\n%s", strings.Join(u.log, "\n"))
	}
	if got, want := readTestFile(t, s.MenuFile()), MenuHeader+"\nENVSETUP_GIT_SKIP=(alias.aa)\n"; got != want {
		t.Errorf("menu.sh:\n%s\nwant:\n%s", got, want)
	}
	gen := readTestFile(t, s.GitFile)
	if strings.Contains(gen, "aa = ") || !strings.Contains(gen, "ap = add --patch") {
		t.Errorf("Configure git did not leave out only alias.aa:\n%s", gen)
	}

	before := snapshotHome(t)
	u.answer(allGitKeysBut(s, "alias.aa"))
	if err := s.ToggleGitSettings(); err != nil {
		t.Fatal(err)
	}
	if d := diffSnapshots(before, snapshotHome(t)); len(d) > 0 {
		t.Errorf("the second run changed %q", d)
	}

	u.answer(strings.Join(gitKeys(s.Cfg.GitConfig), ","))
	if err := s.ToggleGitSettings(); err != nil {
		t.Fatal(err)
	}
	if got, want := readTestFile(t, s.MenuFile()), MenuHeader+"\nENVSETUP_GIT_SKIP=()\n"; got != want {
		t.Errorf("all git settings on: menu.sh:\n%s\nwant:\n%s", got, want)
	}

	u.answer("yes", "no")
	if err := s.Uninstall(); err != nil {
		t.Fatal(err)
	}
	if exists(s.MenuFile()) || exists(s.GitFile) || strings.Contains(readTestFile(t, s.Home+"/.gitconfig"), "include") {
		t.Errorf("Uninstall left menu.sh, the generated gitconfig or the include:\n%s", readTestFile(t, s.Home+"/.gitconfig"))
	}
}

func TestConfigureGitSkipsKeys(t *testing.T) {
	s, _, f := newTestSetup(t, "home", "full")
	f.realGit()
	writeTestFile(t, s.Home+"/.gitconfig", "[user]\n\tname = Me\n\temail = me@example.com\n")
	s.Cfg.GitConfig = []string{"pull.rebase=true", "alias.s=status", "Alias.S=status --short", "push.default=current"}
	s.Cfg.GitSkip = []string{"alias.s"}
	if err := s.ConfigureGit(); err != nil {
		t.Fatal(err)
	}
	gen := readTestFile(t, s.GitFile)
	if strings.Contains(gen, "status") || !strings.Contains(gen, "rebase = true") || !strings.Contains(gen, "default = current") {
		t.Errorf("want every key but alias.s:\n%s", gen)
	}
}

func TestGitSettingsMarkOverrides(t *testing.T) {
	s, _, f := newTestSetup(t, "home", "full")
	f.realGit()
	writeTestFile(t, s.Home+"/.gitconfig", "[pull]\n\trebase = false\n[alias]\n\ts = status --short\n")
	s.Cfg.GitConfig = []string{"pull.rebase=true", "alias.s=status --short", "alias.a=add", "alias.a=add -A"}
	items := s.gitSettings()
	var got []string
	for _, o := range items {
		got = append(got, o.Value+"|"+o.Label+"|"+o.Desc)
	}
	want := []string{"pull.rebase|pull.rebase (overrides ~/.gitconfig)|true", "alias.s||status --short", "alias.a||add -A"}
	if !slices.Equal(got, want) {
		t.Errorf("items = %q, want %q", got, want)
	}
	if !strings.Contains(items[0].Preview, "overrides false in your ~/.gitconfig") {
		t.Errorf("preview = %q", items[0].Preview)
	}
}

func TestTogglesKeepUnlistedValues(t *testing.T) {
	s, u, f := newTestSetup(t, "home", "full")
	f.realGit()
	writeTestFile(t, s.MenuFile(), MenuHeader+"\nENVSETUP_EXTRAS=(gone k9s)\nENVSETUP_GIT_SKIP=(Alias.AA my.own)\n")
	s.LoadConfig("home", "full")
	u.answer("k9s,uv")
	if err := s.ToggleExtras(); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(u.log, "toggle: Extras [k9s]") || !slices.Equal(s.Cfg.Extras, []string{"k9s", "uv", "gone"}) {
		t.Errorf("extras = %q, want k9s, uv and the unlisted gone:\n%s", s.Cfg.Extras, strings.Join(u.log, "\n"))
	}
	keys := gitKeys(s.Cfg.GitConfig)
	u.answer(cancel)
	if err := s.ToggleGitSettings(); err != nil {
		t.Fatal(err)
	}
	if want := "toggle: Git settings [" + allGitKeysBut(s, "alias.aa") + "]"; u.log[len(u.log)-1] != want {
		t.Errorf("Alias.AA in ENVSETUP_GIT_SKIP did not turn alias.aa off: %q", u.log[len(u.log)-1])
	}
	u.answer(strings.Join(keys, ","))
	if err := s.ToggleGitSettings(); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(s.Cfg.GitSkip, []string{"my.own"}) {
		t.Errorf("GitSkip = %q, want only the unlisted my.own", s.Cfg.GitSkip)
	}
}

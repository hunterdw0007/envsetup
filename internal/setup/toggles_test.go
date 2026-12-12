package setup

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/hunterdw0007/envsetup/internal/ui"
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
	warn := "warn: envsetup did not save ENVSETUP_EXTRAS, because config.sh sets it. Change it with Edit config, under Config."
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
	writeTestFile(t, s.UserConfig, "ENVSETUP_GIT_SKIP+=(pull.rebase)\nENVSETUP_PACKAGES+=(mine)\n")
	if !s.configSets("ENVSETUP_GIT_SKIP") || s.configSets("ENVSETUP_EXTRAS") {
		t.Error("configSets missed the += in config.sh, or saw a setting that config.sh does not set")
	}
	if s.configSets("ENVSETUP_PACKAGES") {
		t.Error("configSets counted the += to ENVSETUP_PACKAGES in config.sh")
	}
	writeTestFile(t, s.UserConfig, "ENVSETUP_PACKAGES=(mine)\n")
	if !s.configSets("ENVSETUP_PACKAGES") {
		t.Error("configSets missed the = to ENVSETUP_PACKAGES in config.sh")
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

func allBut(values []string, drop ...string) string {
	return strings.Join(slices.DeleteFunc(slices.Clone(values), func(v string) bool { return slices.Contains(drop, v) }), ",")
}

func optionValues(items []ui.Option) []string {
	return itemValues(items, func(string) bool { return true })
}

func mustPin(t *testing.T, s *Setup, name string) string {
	t.Helper()
	pin, err := s.Pin(name)
	if err != nil || pin == "" {
		t.Fatalf("no pin for %s: %v", name, err)
	}
	return pin
}

func TestSoftwareListsFollowProfile(t *testing.T) {
	s, _, _ := menuSetup(t, "home", "full")
	home, homeInstallers := optionValues(s.packageItems()), optionValues(s.installerItems())
	if !slices.Equal(home, s.Cfg.ResolvedPackages) || !slices.Equal(homeInstallers, installerNames(s.Cfg.ResolvedInstallers)) {
		t.Errorf("home lists = %q and %q, want the resolved config", home, homeInstallers)
	}
	homePreview := s.actionPreview("software/installers", "home")
	s.LoadConfig("work", "full")
	work, workInstallers := optionValues(s.packageItems()), optionValues(s.installerItems())
	if !slices.Equal(work, s.Cfg.ResolvedPackages) || !slices.Equal(workInstallers, installerNames(s.Cfg.ResolvedInstallers)) {
		t.Errorf("work lists = %q and %q, want the resolved config", work, workInstallers)
	}
	if slices.Equal(home, work) || !slices.Contains(workInstallers, "kubectl") || slices.Contains(workInstallers, "docker") {
		t.Errorf("the profile change did not change the lists: %q, %q", work, workInstallers)
	}
	if p := s.actionPreview("software/installers", "work"); p == homePreview || !strings.Contains(p, fmt.Sprintf("Lists %d installers ", len(workInstallers))) {
		t.Errorf("work installers preview = %q", p)
	}
}

func TestInstallerPreviewVersions(t *testing.T) {
	s, _, _ := menuSetup(t, "work", "full")
	kubectl, helm, terraform := mustPin(t, s, "kubectl"), mustPin(t, s, "helm"), mustPin(t, s, "terraform")
	writeTestFile(t, s.Installed, "kubectl 0.0.1\nhelm "+helm+"\n")
	previews := map[string]string{}
	for _, o := range s.installerItems() {
		previews[o.Label] = o.Preview
	}
	for label, want := range map[string]string{
		"kubectl " + kubectl:     "The pinned version is " + kubectl + ". envsetup installed 0.0.1. An update to " + kubectl + " is waiting.",
		"helm " + helm:           "The pinned version is " + helm + ". envsetup installed " + helm + ". Off adds it",
		"terraform " + terraform: "envsetup has no record that it installed terraform.",
	} {
		if !strings.Contains(previews[label], want) {
			t.Errorf("preview of %q = %q, want %q", label, previews[label], want)
		}
	}
}

func TestPackagePreviewNamesManager(t *testing.T) {
	s, _, f := menuSetup(t, "home", "full")
	f.set("brew", fakeCmd{})
	previews := map[string]string{}
	for _, o := range s.packageItems() {
		previews[o.Value] = o.Preview
	}
	for pkg, want := range map[string]string{
		"git":           "Install packages installs git with brew. Off adds it to ENVSETUP_SKIP.",
		"python3":       "Install packages installs python3 as python with brew.",
		"bsdextrautils": "brew needs no package for bsdextrautils.",
	} {
		if !strings.HasPrefix(previews[pkg], want) {
			t.Errorf("preview of %s = %q, want %q", pkg, previews[pkg], want)
		}
	}
}

func TestPackagesDryRun(t *testing.T) {
	s, u, _ := menuSetup(t, "home", "full")
	s.DryRun = true
	s.StateDir = s.Tmp + "/state"
	before := snapshotHome(t)
	u.answer(allBut(s.Cfg.ResolvedPackages, "tig") + " | software/packages")
	if err := s.TogglePackages(); err != nil {
		t.Fatal(err)
	}
	if d := diffSnapshots(before, snapshotHome(t)); len(d) > 0 {
		t.Errorf("the dry run changed HOME: %q", d)
	}
	if !slices.Contains(u.log, "note:   would save ENVSETUP_SKIP in "+s.State+"/menu.sh") || !slices.Equal(s.Cfg.Skip, []string{"tig"}) {
		t.Errorf("Skip = %q:\n%s", s.Cfg.Skip, strings.Join(u.log, "\n"))
	}
	if last := u.log[len(u.log)-1]; !strings.HasPrefix(last, "note:   already installed (24): ") || slices.Contains(strings.Fields(last), "tig") {
		t.Errorf("Install packages did not run without tig: %q", last)
	}
}

func TestPackagesToggleRules(t *testing.T) {
	s, u, _ := menuSetup(t, "home", "full")
	writeTestFile(t, s.MenuFile(), MenuHeader+"\nENVSETUP_PACKAGES+=(mine kept)\nENVSETUP_SKIP=(docker)\n")
	s.LoadConfig("home", "full")
	u.answer(allBut(s.Cfg.ResolvedPackages, "tig", "mine"))
	if err := s.TogglePackages(); err != nil {
		t.Fatal(err)
	}
	want := MenuHeader + "\nENVSETUP_PACKAGES+=(kept)\nENVSETUP_SKIP=(docker tig)\n"
	if got := readTestFile(t, s.MenuFile()); got != want {
		t.Errorf("menu.sh:\n%s\nwant:\n%s", got, want)
	}
	if slices.Contains(s.Cfg.ResolvedPackages, "tig") || slices.Contains(s.Cfg.AllPackages, "mine") || !slices.Contains(s.Cfg.ResolvedPackages, "kept") {
		t.Errorf("the config did not reload: %q", s.Cfg.ResolvedPackages)
	}
	wantPreview := fmt.Sprintf("Lists %d packages to turn on or off. On now: %d packages. Off now: tig. ", len(s.Cfg.AllPackages), len(s.Cfg.AllPackages)-1)
	if p := s.actionPreview("software/packages", "home"); !strings.Contains(p, wantPreview) {
		t.Errorf("packages preview = %q, want %q", p, wantPreview)
	}

	before := snapshotHome(t)
	u.log = nil
	on := strings.Join(s.Cfg.ResolvedPackages, ",")
	u.answer(on, cancel)
	for range 2 {
		if err := s.TogglePackages(); err != nil {
			t.Fatal(err)
		}
	}
	if d := diffSnapshots(before, snapshotHome(t)); len(d) > 0 {
		t.Errorf("the second run changed %q", d)
	}
	checkUILog(t, u.log, []string{"toggle: Packages [" + on + "]", "toggle: Packages [" + on + "]"})

	u.answer(strings.Join(s.Cfg.AllPackages, ","))
	if err := s.TogglePackages(); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(s.Cfg.Skip, []string{"docker"}) || !slices.Contains(s.Cfg.ResolvedPackages, "tig") {
		t.Errorf("tig on: Skip = %q, packages = %q", s.Cfg.Skip, s.Cfg.ResolvedPackages)
	}
	if got, want := readTestFile(t, s.MenuFile()), MenuHeader+"\nENVSETUP_PACKAGES+=(kept)\nENVSETUP_SKIP=(docker)\n"; got != want {
		t.Errorf("readMenu did not keep only the additions: menu.sh:\n%s\nwant:\n%s", got, want)
	}

	s.LoadConfig("work", "full")
	if !slices.Contains(s.Cfg.ResolvedPackages, "nmap") || !slices.Contains(s.Cfg.ResolvedPackages, "kept") || slices.Contains(s.Cfg.ResolvedPackages, "neovim") {
		t.Errorf("after a profile change, packages = %q, want work's list and kept", s.Cfg.ResolvedPackages)
	}
	writeTestFile(t, s.UserConfig, "ENVSETUP_PACKAGES=(git)\n")
	s.LoadConfig("work", "full")
	if !slices.Equal(s.Cfg.ResolvedPackages, []string{"git"}) {
		t.Errorf("ENVSETUP_PACKAGES=(git) in config.sh did not win: %q", s.Cfg.ResolvedPackages)
	}

	u.answer("yes", "no", "no")
	if err := s.Uninstall(); err != nil {
		t.Fatal(err)
	}
	if exists(s.MenuFile()) {
		t.Error("Uninstall with Keep: no left menu.sh")
	}
}

func TestPackagesDuplicateAndCase(t *testing.T) {
	s, u, _ := menuSetup(t, "home", "full")
	writeTestFile(t, s.MenuFile(), MenuHeader+"\nENVSETUP_PACKAGES+=(mine Mine mine git)\n")
	s.LoadConfig("home", "full")
	values := optionValues(s.packageItems())
	if n := len(slices.DeleteFunc(slices.Clone(values), func(v string) bool { return v != "mine" && v != "git" })); n != 2 || !slices.Contains(values, "Mine") {
		t.Errorf("items = %q, want git and mine once, and Mine apart", values)
	}
	u.answer(allBut(s.Cfg.ResolvedPackages, "Mine"))
	if err := s.TogglePackages(); err != nil {
		t.Fatal(err)
	}
	if got, want := readTestFile(t, s.MenuFile()), MenuHeader+"\nENVSETUP_PACKAGES+=(mine mine git)\n"; got != want {
		t.Errorf("menu.sh:\n%s\nwant:\n%s", got, want)
	}
	if slices.Contains(s.Cfg.ResolvedPackages, "Mine") || !slices.Contains(s.Cfg.ResolvedPackages, "mine") || slices.Contains(s.Cfg.Skip, "mine") {
		t.Errorf("packages = %q, skip = %q, want only Mine gone", s.Cfg.ResolvedPackages, s.Cfg.Skip)
	}
}

func TestSoftwareListsInLite(t *testing.T) {
	s, _, _ := menuSetup(t, "work", "lite")
	note := "Work lite installs nothing. This list changes only what menu.sh saves. "
	for _, items := range [][]ui.Option{s.packageItems(), s.installerItems()} {
		if len(items) == 0 || !strings.HasPrefix(items[0].Preview, note) {
			t.Errorf("lite preview = %+v, want %q first", items, note)
		}
	}
	s.LoadConfig("work", "full")
	if p := s.packageItems()[0].Preview; strings.Contains(p, "Work lite") {
		t.Errorf("full preview = %q", p)
	}
}

func TestPackagesConfigWins(t *testing.T) {
	s, u, _ := menuSetup(t, "home", "full")
	writeTestFile(t, s.UserConfig, "ENVSETUP_PACKAGES+=(mine)\n")
	writeTestFile(t, s.MenuFile(), MenuHeader+"\nENVSETUP_PACKAGES+=(apt:ripgrep)\n")
	s.LoadConfig("home", "full")
	u.answer(allBut(s.Cfg.ResolvedPackages, "mine", "tig", "apt:ripgrep"))
	if err := s.TogglePackages(); err != nil {
		t.Fatal(err)
	}
	if got, want := readTestFile(t, s.MenuFile()), MenuHeader+"\nENVSETUP_PACKAGES+=()\nENVSETUP_SKIP=(tig)\n"; got != want {
		t.Errorf("+= in config.sh: menu.sh:\n%s\nwant:\n%s", got, want)
	}
	if !slices.Contains(u.log, "warn: config.sh adds mine to ENVSETUP_PACKAGES, so envsetup cannot turn it off.") || menuLogged(u, "note: config.sh sets") {
		t.Errorf("+= in config.sh: want one warning about mine and no note:\n%s", strings.Join(u.log, "\n"))
	}
	if !slices.Contains(s.Cfg.ResolvedPackages, "mine") || slices.Contains(s.Cfg.AllPackages, "apt:ripgrep") || slices.Contains(s.Cfg.ResolvedPackages, "tig") {
		t.Errorf("packages = %q, want mine on, apt:ripgrep gone and tig off", s.Cfg.ResolvedPackages)
	}

	writeTestFile(t, s.UserConfig, "ENVSETUP_PACKAGES=(git mine)\n")
	s.LoadConfig("home", "full")
	u.log = nil
	u.answer("git")
	if err := s.TogglePackages(); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"note: config.sh sets ENVSETUP_PACKAGES.",
		"warn: config.sh adds mine to ENVSETUP_PACKAGES, so envsetup cannot turn it off.",
	} {
		if !slices.Contains(u.log, want) {
			t.Errorf("= in config.sh: no %q in:\n%s", want, strings.Join(u.log, "\n"))
		}
	}
}

func TestInstallersToggle(t *testing.T) {
	s, u, f := menuSetup(t, "work", "full")
	for _, tool := range []string{"aws", "gh", "kubectl", "terraform"} {
		f.set(tool, fakeCmd{})
	}
	writeTestFile(t, s.MenuFile(), MenuHeader+"\nENVSETUP_SKIP=(tig)\n")
	s.LoadConfig("work", "full")
	names := installerNames(s.Cfg.ResolvedInstallers)
	u.answer(allBut(names, "helm")+" | software/installers", "yes")
	if err := s.ToggleInstallers(); err != nil {
		t.Fatal(err)
	}
	if got, want := readTestFile(t, s.MenuFile()), MenuHeader+"\nENVSETUP_SKIP=(tig helm)\n"; got != want {
		t.Errorf("menu.sh:\n%s\nwant:\n%s", got, want)
	}
	if !menuLogged(u, "step: Running kubectl.sh") || menuLogged(u, "step: Running helm.sh") {
		t.Errorf("Run installers did not run without helm:\n%s", strings.Join(u.log, "\n"))
	}
	if p := s.actionPreview("software/installers", "work"); !strings.Contains(p, "Off now: helm. ") {
		t.Errorf("installers preview = %q", p)
	}

	before := snapshotHome(t)
	u.answer(allBut(names, "helm"))
	if err := s.ToggleInstallers(); err != nil {
		t.Fatal(err)
	}
	if d := diffSnapshots(before, snapshotHome(t)); len(d) > 0 {
		t.Errorf("the second run changed %q", d)
	}

	u.answer(strings.Join(names, ","))
	if err := s.ToggleInstallers(); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(s.Cfg.Skip, []string{"tig"}) || !slices.Equal(installerNames(s.Cfg.ResolvedInstallers), names) {
		t.Errorf("helm on: Skip = %q, installers = %q", s.Cfg.Skip, s.Cfg.ResolvedInstallers)
	}

	u.answer("yes", "no")
	if err := s.Uninstall(); err != nil {
		t.Fatal(err)
	}
	if exists(s.MenuFile()) {
		t.Error("Uninstall with Keep: no left menu.sh")
	}
}

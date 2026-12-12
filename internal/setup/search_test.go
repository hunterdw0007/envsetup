package setup

import (
	"fmt"
	"github.com/hunterdw0007/envsetup/internal/ui"
	"slices"
	"strings"
	"testing"
)

var searchOutputs = map[string]string{
	"apt": "ripgrep - Recursively searches directories for a regex pattern\nripgrep-all - ripgrep, but also in PDFs",
	"dnf": "Last metadata expiration check: 0:01:02 ago.\n=== Name Exactly Matched: ripgrep ===\nripgrep.x86_64 : Line oriented search tool\n" +
		"Matched fields: name\n python3-ripgrep.noarch\tBindings",
	"zypper": "S | Name        | Summary       | Type\n--+-------------+---------------+--------\n  | ripgrep     | A search tool | package\ni | ripgrep-all | rga           | package",
	"pacman": "extra/ripgrep 14.1.0-1 [installed]\n    A search tool\nextra/ripgrep-all 0.10.6-1\n    rga",
	"apk":    "ripgrep-14.1.0-r0 - ripgrep recursively searches\nripgrep-doc-14.1.0-r0 - ripgrep (documentation)",
	"brew":   "==> Formulae\nripgrep\nripgrep-all",
	"nix":    `{"legacyPackages.x86_64-linux.ripgrep-all":{"pname":"ripgrep-all","description":"rga"},"legacyPackages.x86_64-linux.ripgrep":{"pname":"ripgrep","description":"A search tool"}}`,
}

func TestParseSearch(t *testing.T) {
	want := map[string][]found{
		"apt":    {{"ripgrep", "Recursively searches directories for a regex pattern"}, {"ripgrep-all", "ripgrep, but also in PDFs"}},
		"dnf":    {{"ripgrep", "Line oriented search tool"}, {"python3-ripgrep", "Bindings"}},
		"zypper": {{"ripgrep", "A search tool"}, {"ripgrep-all", "rga"}},
		"pacman": {{"ripgrep", "A search tool"}, {"ripgrep-all", "rga"}},
		"apk":    {{"ripgrep", "ripgrep recursively searches"}, {"ripgrep-doc", "ripgrep (documentation)"}},
		"brew":   {{"ripgrep", ""}, {"ripgrep-all", ""}},
		"nix":    {{"ripgrep", "A search tool"}, {"ripgrep-all", "rga"}},
	}
	for m, out := range searchOutputs {
		if got := parseSearch(m, out); !slices.Equal(got, want[m]) {
			t.Errorf("%s: got %q, want %q", m, got, want[m])
		}
		if got := parseSearch(m, ""); len(got) != 0 {
			t.Errorf("%s with no output: got %q", m, got)
		}
	}
}

func TestSearchEachManager(t *testing.T) {
	for m, cmd := range searchCmds {
		t.Run(m, func(t *testing.T) {
			s, u, f := newTestSetup(t, "home", "full")
			f.realGit()
			onlyManager(f, m)
			f.set(cmd[0], fakeCmd{Out: searchOutputs[m]})
			u.answer("ripgrep", m+":ripgrep", cancel)
			if err := s.SearchPackages(); err != nil {
				t.Fatal(err)
			}
			if got, want := readTestFile(t, s.MenuFile()), MenuHeader+"\nENVSETUP_PACKAGES+=("+m+":ripgrep)\n"; got != want {
				t.Errorf("menu.sh:\n%s\nwant:\n%s", got, want)
			}
			if call := strings.Join(append(slices.Clone(cmd), "ripgrep"), " "); !slices.Contains(pkgCalls(f, cmd[0]), call) {
				t.Errorf("no %q in %q", call, pkgCalls(f, cmd[0]))
			}
		})
	}
}

func TestSearchSavesAndInstalls(t *testing.T) {
	s, u, f := newTestSetup(t, "home", "full")
	f.realGit()
	onlyManager(f, "apt")
	f.set("sudo", fakeCmd{Real: "/usr/bin/env"})
	f.set("apt-cache", fakeCmd{Out: searchOutputs["apt"]})
	f.set("brew", fakeCmd{Out: "hello"})
	u.answer("ripgrep", "apt:ripgrep,brew:hello", cancel)
	if err := s.SearchPackages(); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(u.log, "input: Search brew, apt for a package. brew may use the network to search.") {
		t.Errorf("the search did not name the managers and the network:\n%s", strings.Join(u.log, "\n"))
	}
	if got, want := readTestFile(t, s.MenuFile()), MenuHeader+"\nENVSETUP_PACKAGES+=(brew:hello apt:ripgrep)\n"; got != want {
		t.Errorf("menu.sh:\n%s\nwant:\n%s", got, want)
	}
	if !slices.Contains(s.Cfg.ResolvedPackages, "apt:ripgrep") || !menuLogged(u, "toggle: Packages [") {
		t.Errorf("the Packages list did not reopen with the new items: %q", s.Cfg.ResolvedPackages)
	}
	found := u.items["Packages that match ripgrep. Turn on each one to add."]
	if i := slices.IndexFunc(found, func(o ui.Option) bool { return o.Value == "apt:ripgrep" }); i < 0 || found[i].Preview != "Recursively searches directories for a regex pattern" {
		t.Errorf("the search results do not preview the description: %+v", found)
	}

	u.answer("ripgrep", "apt:ripgrep", cancel)
	if err := s.SearchPackages(); err != nil {
		t.Fatal(err)
	}
	if got := readTestFile(t, s.MenuFile()); strings.Count(got, "apt:ripgrep") != 1 {
		t.Errorf("a second save added the package again:\n%s", got)
	}

	f.remove("brew")
	previews := map[string]string{}
	for _, o := range s.packageItems() {
		previews[o.Value] = o.Preview
	}
	if !strings.HasPrefix(previews["apt:ripgrep"], "Install packages installs ripgrep with apt. You added it") ||
		!strings.HasPrefix(previews["brew:hello"], "This machine has no brew, so Install packages skips brew:hello.") {
		t.Errorf("previews = %q and %q", previews["apt:ripgrep"], previews["brew:hello"])
	}
	f.set("dpkg-query", fakeCmd{Code: 1})
	s.DryRun = true
	if err := s.InstallPackages(); err != nil {
		t.Fatal(err)
	}
	s.DryRun = false
	if !menuLogged(u, "note:   would install ") || !strings.HasSuffix(u.log[len(u.log)-1], " ripgrep") || len(pkgCalls(f, "apt-get")) != 0 {
		t.Errorf("the dry run did not list apt:ripgrep as ripgrep:\n%s", strings.Join(u.log, "\n"))
	}
	if err := s.InstallPackages(); err != nil {
		t.Fatal(err)
	}
	install := pkgCalls(f, "apt-get")
	if len(install) != 2 || !strings.HasSuffix(install[1], " ripgrep") || strings.Contains(install[1], "hello") {
		t.Errorf("apt-get calls = %q, want ripgrep and no hello", install)
	}
	if !slices.Contains(u.log, "note: Skipping brew:hello: this machine has no brew.") {
		t.Errorf("no skip message:\n%s", strings.Join(u.log, "\n"))
	}

	f.set("brew", fakeCmd{})
	if err := s.InstallPackages(); err != nil {
		t.Fatal(err)
	}
	brew, apt := pkgCalls(f, "brew"), pkgCalls(f, "apt-get")
	if len(brew) == 0 || !strings.HasSuffix(brew[len(brew)-1], " hello") || apt[len(apt)-1] != "apt-get install -y ripgrep" {
		t.Errorf("with brew: brew calls = %q, apt-get calls = %q", brew, apt)
	}

	u.answer("yes", "no")
	if err := s.Uninstall(); err != nil {
		t.Fatal(err)
	}
	if exists(s.MenuFile()) {
		t.Error("Uninstall with Keep: no left menu.sh")
	}
}

func TestSearchDryRunAndNoResults(t *testing.T) {
	s, u, f := newTestSetup(t, "home", "full")
	f.realGit()
	onlyManager(f, "apt")
	f.set("apt-cache", fakeCmd{})
	s.DryRun = true
	s.StateDir = s.Tmp + "/state"
	before := snapshotHome(t)
	u.answer("nothing-matches")
	if err := s.SearchPackages(); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(u.log, "note: No package matches nothing-matches.") {
		t.Errorf("no note for no results:\n%s", strings.Join(u.log, "\n"))
	}
	f.set("apt-cache", fakeCmd{Out: searchOutputs["apt"]})
	u.answer("ripgrep", "apt:ripgrep", cancel)
	if err := s.SearchPackages(); err != nil {
		t.Fatal(err)
	}
	if d := diffSnapshots(before, snapshotHome(t)); len(d) > 0 {
		t.Errorf("the dry run changed HOME: %q", d)
	}
	if !slices.Contains(u.log, "note:   would save ENVSETUP_PACKAGES in "+s.State+"/menu.sh") || !slices.Contains(s.Cfg.ResolvedPackages, "apt:ripgrep") {
		t.Errorf("the dry run lost the choice: %q\n%s", s.Cfg.ResolvedPackages, strings.Join(u.log, "\n"))
	}
	f.set("apt-cache", fakeCmd{})
	u.answer("lib(")
	if err := s.SearchPackages(); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(pkgCalls(f, "apt-cache"), `apt-cache search --names-only lib\(`) || !slices.Contains(u.log, "note: Searching apt for lib(...") {
		t.Errorf("the term was not escaped for apt, or no note: %q\n%s", pkgCalls(f, "apt-cache"), strings.Join(u.log, "\n"))
	}
	u.answer("-rf")
	if err := s.SearchPackages(); err != nil || !slices.Contains(u.log, "warn: A search term cannot start with -.") {
		t.Errorf("a term with - = %v:\n%s", err, strings.Join(u.log, "\n"))
	}
}

func TestSearchConfigReplaces(t *testing.T) {
	s, u, f := newTestSetup(t, "home", "full")
	f.realGit()
	onlyManager(f, "apt")
	f.set("apt-cache", fakeCmd{Out: searchOutputs["apt"]})
	writeTestFile(t, s.UserConfig, "ENVSETUP_PACKAGES=(git)\n")
	s.LoadConfig("home", "full")
	u.answer("ripgrep", "apt:ripgrep", cancel)
	if err := s.SearchPackages(); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(u.log, "warn: config.sh sets ENVSETUP_PACKAGES, so envsetup does not install apt:ripgrep.") {
		t.Errorf("no warning:\n%s", strings.Join(u.log, "\n"))
	}
}

func TestSearchSkipsListedPick(t *testing.T) {
	s, u, f := newTestSetup(t, "home", "full")
	f.realGit()
	onlyManager(f, "apt")
	f.set("apt-cache", fakeCmd{Out: searchOutputs["apt"]})
	writeTestFile(t, s.UserConfig, "ENVSETUP_PACKAGES+=(apt:ripgrep)\n")
	s.LoadConfig("home", "full")
	u.answer("ripgrep", "apt:ripgrep,apt:ripgrep-all", cancel)
	if err := s.SearchPackages(); err != nil {
		t.Fatal(err)
	}
	if got := s.readMenu()["ENVSETUP_PACKAGES"]; !slices.Equal(got, []string{"apt:ripgrep-all"}) {
		t.Errorf("menu.sh ENVSETUP_PACKAGES = %q, want only apt:ripgrep-all", got)
	}
}

func TestPackagesSearchAction(t *testing.T) {
	s, u, f := newTestSetup(t, "home", "full")
	f.realGit()
	onlyManager(f, "apt")
	u.answer(strings.Join(s.Cfg.ResolvedPackages, ",")+" | search", cancel)
	if err := s.TogglePackages(); err != nil {
		t.Fatal(err)
	}
	if !menuLogged(u, "input: Search apt for a package.") {
		t.Errorf("Search packages did not ask for a term:\n%s", strings.Join(u.log, "\n"))
	}
}

func TestStatusTaggedPackages(t *testing.T) {
	s, _, f := menuSetup(t, "home", "full")
	statusReady(t, s, f)
	fakeScript(t, f, "dpkg-query", "for p; do :; done\n[ \"$p\" = mytool ] || echo 'install ok installed'\n")
	writeTestFile(t, s.MenuFile(), MenuHeader+"\nENVSETUP_PACKAGES+=(apt:mytool dnf:hello)\n")
	missing, out := menuStatus(t, s)
	for _, want := range []string{
		"missing  package apt:mytool is not installed. Select Software, then Packages, then Install packages\n",
		"skipped  package dnf:hello: this machine has no dnf\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in:\n%s", want, out)
		}
	}
	if missing != 1 || strings.Contains(out, "packages are installed") {
		t.Errorf("missing = %d, want 1 and no ok line for packages:\n%s", missing, out)
	}

	fakeScript(t, f, "dpkg-query", "echo 'install ok installed'\n")
	missing, out = menuStatus(t, s)
	if want := fmt.Sprintf("ok       all %d packages are installed\n", len(s.Cfg.ResolvedPackages)-1); missing != 0 || !strings.Contains(out, want) {
		t.Errorf("missing = %d, want 0 and %q:\n%s", missing, want, out)
	}

	writeTestFile(t, s.UserConfig, "ENVSETUP_PACKAGES=(dnf:hello)\n")
	missing, out = menuStatus(t, s)
	if missing != 0 || !strings.Contains(out, "skipped  package dnf:hello") || strings.Contains(out, "packages are installed") {
		t.Errorf("missing = %d, want 0, a skipped line and no ok line for packages:\n%s", missing, out)
	}
}

func TestInstallOnlySkippedPackages(t *testing.T) {
	s, u, f := newTestSetup(t, "home", "full")
	onlyManager(f, "apt")
	s.Cfg.ResolvedPackages = []string{"dnf:hello"}
	if err := s.InstallPackages(); err != nil {
		t.Fatal(err)
	}
	checkUILog(t, u.log, []string{"note: Skipping dnf:hello: this machine has no dnf."})
}

func TestInstallEPELFailsOtherManagerInstalls(t *testing.T) {
	s, u, f := newTestSetup(t, "home", "full")
	fakeOSRelease(t, s, map[string]string{"ID": "rocky", "ID_LIKE": "rhel centos fedora"})
	asUser(t, 0)
	onlyManager(f, "dnf")
	f.set("apk", fakeCmd{})
	f.set("sudo", fakeCmd{Real: "/usr/bin/env"})
	f.set("rpm", fakeCmd{Code: 1})
	f.set("crb", fakeCmd{Code: 1})
	u.answer("yes")
	s.Cfg.ResolvedPackages = []string{"vim", "apk:jq"}
	if err := s.InstallPackages(); err == nil {
		t.Error("InstallPackages = nil, want the crb error")
	}
	got := pkgCalls(f, "dnf", "crb", "apk")
	for _, want := range []string{"dnf install -y epel-release", "crb enable", "apk add jq"} {
		if !slices.Contains(got, want) {
			t.Errorf("calls = %q, want %q", got, want)
		}
	}
	if slices.ContainsFunc(got, func(c string) bool { return strings.Contains(c, "vim") }) {
		t.Errorf("dnf installed vim after the EPEL error: %q", got)
	}
}

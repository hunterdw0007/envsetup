package setup

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/hunterdw0007/envsetup/internal/ui"
)

func (s *Setup) InstallPackages() error {
	if s.Lite() {
		s.Warn("work (lite) does not assume sudo, so it installs no packages.")
		return nil
	}
	manager := s.PkgManager()
	if manager == "" {
		s.Fail("No supported package manager found.")
		return ErrFailed
	}
	managers := s.PkgManagers()
	pkgs, skipped := s.packagesByManager(manager, managers)
	for _, pkg := range skipped {
		m, _, _ := pkgTag(pkg)
		s.Note("Skipping " + pkg + ": this machine has no " + m + ".")
	}
	names := map[string][]string{}
	total := 0
	for m, list := range pkgs {
		for _, pkg := range list {
			if name := s.PkgName(m, pkg); name != "" {
				names[m] = append(names[m], name)
				total++
			}
		}
	}
	if total == 0 {
		if len(skipped) == 0 {
			s.Warn("No packages listed for " + s.Cfg.Profile + ".")
		}
		return nil
	}
	var first error
	for _, m := range managers {
		if len(names[m]) == 0 {
			continue
		}
		if m == "dnf" {
			if err := s.enableEPEL(); err != nil {
				first = cmp.Or(first, err)
				continue
			}
		}
		if s.DryRun {
			s.wouldInstall(m, names[m])
			continue
		}
		s.UI.Print(ui.Step, "Installing with "+m+": "+strings.Join(names[m], " "))
		if err := s.PkgInstall(m, pkgs[m]...); err != nil {
			first = cmp.Or(first, err)
		}
	}
	return first
}

func (s *Setup) packagesByManager(manager string, managers []string) (map[string][]string, []string) {
	pkgs := map[string][]string{}
	var skipped []string
	for _, pkg := range s.Cfg.ResolvedPackages {
		m, _, tagged := pkgTag(pkg)
		if !tagged {
			m = manager
		} else if !slices.Contains(managers, m) {
			skipped = append(skipped, pkg)
			continue
		}
		pkgs[m] = append(pkgs[m], pkg)
	}
	return pkgs, skipped
}

func (s *Setup) wouldInstall(manager string, names []string) {
	var missing, have []string
	for _, name := range names {
		if s.pkgInstalled(manager, name) {
			have = append(have, name)
		} else {
			missing = append(missing, name)
		}
	}
	how := manager
	if manager != "brew" && manager != "nix" {
		how += " (as root)"
	}
	if len(missing) > 0 {
		s.Would(fmt.Sprintf("install %d packages with %s: %s", len(missing), how, strings.Join(missing, " ")))
	}
	if len(have) > 0 {
		s.Note(fmt.Sprintf("  already installed (%d): %s", len(have), strings.Join(have, " ")))
	}
}

var rhelID = regexp.MustCompile(`^(rhel|ol)$`)

func (s *Setup) enableEPEL() error {
	guide := "To turn on EPEL yourself, see https://docs.fedoraproject.org/en-US/epel/getting-started/"
	id, _ := s.libOutput("envsetup::os_release", "ID")
	if !rhelID.MatchString(id) {
		if like, _ := s.libOutput("envsetup::os_release", "ID_LIKE"); !strings.Contains(" "+like+" ", " rhel ") {
			return nil
		}
	}
	if s.Quiet("rpm", "-q", "epel-release", "oracle-epel-release-el8", "oracle-epel-release-el9", "oracle-epel-release-el10") == nil {
		return nil
	}
	if id == "rhel" {
		s.Warn("EPEL is off. envsetup installs what the repos of RHEL have.", guide)
		return nil
	}
	if s.DryRun {
		s.Would("ask to turn on EPEL, Fedora's extra packages for " + id + ". About a third of the packages come from EPEL")
		return nil
	}
	if yes, _ := s.UI.Confirm("Turn on EPEL? EPEL is Fedora's extra package repo for "+id+". About a third of the packages come from it.", false); !yes {
		return nil
	}
	pkg := "epel-release"
	if id == "ol" {
		version, _ := s.libOutput("envsetup::os_release", "VERSION_ID")
		version, _, _ = strings.Cut(version, ".")
		pkg = "oracle-epel-release-el" + version
	}
	if s.AsRoot("dnf", "install", "-y", pkg) != nil {
		s.Warn("Couldn't turn on EPEL. envsetup installs what the repos of "+id+" have.", guide)
		return nil
	}
	if HasCmd("crb") {
		return s.AsRoot("crb", "enable")
	}
	return nil
}

func (s *Setup) pkgInstalled(manager, name string) bool {
	switch manager {
	case "apt":
		return s.quietOutput("dpkg-query", "-W", "-f=${Status}", name) == "install ok installed"
	case "dnf", "zypper":
		return s.Quiet("rpm", "-q", "--whatprovides", name) == nil
	case "pacman":
		return s.Quiet("pacman", "-T", name) == nil
	case "apk":
		return s.Quiet("apk", "info", "-e", name) == nil
	case "brew":
		return s.Quiet("brew", "list", name) == nil
	case "nix":
		return s.Quiet("nix-env", "-q", name) == nil || strings.Contains(s.quietOutput("nix", "profile", "list"), "."+name)
	}
	return false
}

func (s *Setup) quietOutput(name string, args ...string) string {
	out, _ := output(s.Cmd(name, args...), true)
	return out
}

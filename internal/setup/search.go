package setup

import (
	"encoding/json"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/hunterdw0007/envsetup/internal/ui"
)

var searchCmds = map[string][]string{
	"apt":    {"apt-cache", "search", "--names-only"},
	"dnf":    {"dnf", "search", "-q"},
	"zypper": {"zypper", "--non-interactive", "--quiet", "search", "-t", "package"},
	"pacman": {"pacman", "-Ss"},
	"apk":    {"apk", "search", "-v"},
	"brew":   {"brew", "search", "--formula"},
	"nix":    {"nix", "--extra-experimental-features", "nix-command flakes", "search", "nixpkgs", "--json"},
}

type found struct{ name, desc string }

var (
	apkLine = regexp.MustCompile(`^(\S+)-[^-\s]+-r\d+(?: - (.*))?$`)
	dnfArch = regexp.MustCompile(`\.(x86_64|aarch64|noarch|i686|armv7hl|ppc64le|s390x)$`)
)

func parseSearch(manager, out string) []found {
	var res []found
	lines := strings.Split(out, "\n")
	if manager == "nix" {
		var pkgs map[string]struct{ Description string }
		_ = json.Unmarshal([]byte(out), &pkgs)
		for _, key := range slices.Sorted(maps.Keys(pkgs)) {
			if parts := strings.SplitN(key, ".", 3); len(parts) == 3 {
				res = append(res, found{parts[2], pkgs[key].Description})
			}
		}
		return res
	}
	for i, l := range lines {
		var f found
		ok := false
		switch manager {
		case "apt":
			f.name, f.desc, ok = strings.Cut(l, " - ")
		case "dnf":
			if f.name, f.desc, ok = strings.Cut(l, " : "); !ok {
				f.name, f.desc, ok = strings.Cut(l, "\t")
			}
			f.name = strings.TrimSpace(f.name)
			ok = ok && dnfArch.MatchString(f.name)
			f.name = dnfArch.ReplaceAllString(f.name, "")
		case "zypper":
			if cols := strings.Split(l, "|"); len(cols) > 2 {
				f = found{strings.TrimSpace(cols[1]), cols[2]}
				ok = f.name != "" && f.name != "Name"
			}
		case "pacman":
			if l != "" && !strings.HasPrefix(l, " ") && i+1 < len(lines) {
				repoName, _, _ := strings.Cut(l, " ")
				_, f.name, ok = strings.Cut(repoName, "/")
				f.desc = lines[i+1]
			}
		case "apk":
			if m := apkLine.FindStringSubmatch(l); m != nil {
				f, ok = found{m[1], m[2]}, true
			}
		case "brew":
			f.name = strings.TrimSpace(l)
			ok = f.name != "" && !strings.HasPrefix(f.name, "==>")
		}
		if ok {
			res = append(res, found{f.name, strings.TrimSpace(f.desc)})
		}
	}
	return res
}

func (s *Setup) SearchPackages() error {
	managers := s.PkgManagers()
	if len(managers) == 0 {
		s.Fail("No supported package manager found.")
		return ErrFailed
	}
	header := "Search " + strings.Join(managers, ", ") + " for a package."
	if net := slices.DeleteFunc(slices.Clone(managers), func(m string) bool { return !slices.Contains([]string{"dnf", "zypper", "brew", "nix"}, m) }); len(net) > 0 {
		header += " " + strings.Join(net, ", ") + " may use the network to search."
	}
	term, ok := s.UI.Input("ripgrep", header)
	term = strings.TrimSpace(term)
	switch {
	case !ok || term == "":
		return nil
	case strings.HasPrefix(term, "-"):
		s.Warn("A search term cannot start with -.")
		return nil
	}
	s.Note("Searching " + strings.Join(managers, ", ") + " for " + term + "...")
	var results []ui.Option
	for _, m := range managers {
		word := term
		if slices.Contains([]string{"apt", "pacman", "nix"}, m) {
			word = regexp.QuoteMeta(term)
		}
		out, _ := output(s.Cmd(searchCmds[m][0], append(slices.Clone(searchCmds[m][1:]), word)...), true)
		for _, f := range parseSearch(m, out) {
			if v := m + ":" + f.name; !slices.ContainsFunc(results, func(o ui.Option) bool { return o.Value == v }) {
				results = append(results, ui.Option{Value: v, Desc: f.desc, Preview: f.desc})
			}
		}
	}
	if len(results) == 0 {
		s.Note("No package matches " + term + ".")
		return nil
	}
	picked, _ := s.UI.Toggle("Packages that match "+term+". Turn on each one to add.", results, nil)
	if len(picked) == 0 {
		return nil
	}
	added := s.readMenu()["ENVSETUP_PACKAGES"]
	for _, p := range picked {
		if !slices.Contains(added, p) && !slices.Contains(s.Cfg.Packages, p) {
			added = append(added, p)
		}
	}
	if err := s.SaveMenu("ENVSETUP_PACKAGES", added...); err != nil {
		return err
	}
	s.LoadConfig(s.Cfg.Profile, s.Cfg.Mode)
	if lost := slices.DeleteFunc(picked, func(p string) bool { return slices.Contains(s.Cfg.Packages, p) }); len(lost) > 0 {
		s.Warn("config.sh sets ENVSETUP_PACKAGES, so envsetup does not install "+strings.Join(lost, " ")+".",
			"Change it with Edit config, under Config.")
	}
	return s.TogglePackages()
}

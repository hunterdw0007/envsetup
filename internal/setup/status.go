package setup

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

type statusLines struct{ missing int }

func (l *statusLines) line(kind, text string) {
	fmt.Printf("%-8s %s\n", kind, text)
	if kind == "missing" {
		l.missing++
	}
}

func (s *Setup) Status() (int, error) {
	var l statusLines

	newest := s.newestRelease()
	if newest == "" {
		newest = "unknown, GitHub is out of reach"
	}
	newest = "newest release: " + newest
	if b, err := os.ReadFile(s.Data + "/version"); isFile(s.Data+"/version") && err == nil {
		l.line("ok", "new shells use "+strings.TrimRight(string(b), "\n")+" ("+newest+")")
	} else {
		l.line("missing", "no copy of shell/ in "+s.Data+". Select Shell, then Link shell config ("+newest+")")
	}

	profile, mode := s.ReadState("profile", ""), s.ReadState("mode", "full")
	cfg, err := s.Load(profile, mode, s.UserConfig, true)
	if err != nil {
		return 0, err
	}
	s.Cfg = cfg
	s.setenv(cfg)
	s.warned = cfg.Warning
	switch profile {
	case "":
		l.line("missing", "no saved profile. Select a profile in the menu")
	case "work":
		l.line("ok", "profile: work ("+mode+")")
	default:
		l.line("ok", "profile: "+profile)
	}

	for _, rc := range []string{s.Home + "/.bashrc", s.Home + "/.zshrc"} {
		if strings.HasSuffix(rc, "/.zshrc") && filepath.Base(os.Getenv("SHELL")) != "zsh" && cfg.Shell != "zsh" {
			continue
		}
		if b, err := os.ReadFile(rc); err == nil && strings.Contains(string(b), RCBegin) {
			l.line("ok", rc+" has the envsetup block")
		} else {
			l.line("missing", rc+" has no envsetup block. Select Shell, then Link shell config")
		}
	}

	if s.GitIncluded() {
		l.line("ok", s.Home+"/.gitconfig includes "+s.GitFile)
	} else {
		l.line("missing", s.Home+"/.gitconfig does not include "+s.GitFile+". Select Git, then Configure git")
	}

	if isDir(s.Clone + "/.git") {
		if out, _ := output(s.Cmd("git", "-C", s.Clone, "status", "--porcelain"), true); out != "" {
			l.line("missing", s.Clone+" has changes that are not committed. Commit and push them")
		}
	}
	if isDir(s.Clone + "/shell.d") {
		l.line("ok", "new shells load the files in "+s.Clone+"/shell.d")
	}
	if profile != "" && !s.Lite() {
		s.statusPackages(&l)
		if slices.Contains(cfg.InstallerDirs, s.Clone+"/installers") {
			l.line("ok", "Run installers runs the scripts in "+s.Clone+"/installers")
		}
		s.statusInstallers(&l)
	}

	switch {
	case cfg.Warning != "":
		l.line("missing", cfg.Warning)
	case isFile(s.UserConfig):
		l.line("ok", s.UserConfig+" loads without errors")
	default:
		l.line("ok", "no "+s.UserConfig+", so envsetup uses its defaults")
	}
	return l.missing, nil
}

func (s *Setup) statusPackages(l *statusLines) {
	manager, _ := output(s.Lib("envsetup::pkg_manager"), true)
	if manager == "" {
		l.line("missing", fmt.Sprintf("no supported package manager, so envsetup cannot check %d packages", len(s.Cfg.ResolvedPackages)))
		return
	}
	managers := s.PkgManagers()
	pkgs, skipped := s.packagesByManager(manager, managers)
	before, checked := l.missing, 0
	for _, m := range managers {
		for _, pkg := range pkgs[m] {
			checked++
			if name := s.PkgName(m, pkg); name != "" && !s.pkgInstalled(m, name) {
				l.line("missing", "package "+pkg+" is not installed. Select Software, then Packages, then Install packages")
			}
		}
	}
	for _, pkg := range skipped {
		m, _, _ := pkgTag(pkg)
		l.line("skipped", "package "+pkg+": this machine has no "+m)
	}
	if before == l.missing && (checked > 0 || len(skipped) == 0) {
		l.line("ok", fmt.Sprintf("all %d packages are installed", checked))
	}
}

func (s *Setup) statusInstallers(l *statusLines) {
	scripts := s.Cfg.ResolvedInstallers
	before := l.missing
	for i, name := range installerNames(scripts) {
		data, _ := os.ReadFile(scripts[i])
		cmd := installerCmd(string(data))
		if cmd == "" {
			continue
		}
		record := s.InstalledVersion(name)
		pin, err := s.Pin(name)
		if err != nil {
			pin = ""
		}
		if !HasCmd(cmd) {
			l.line("missing", cmd+" is not on PATH. Select Software, then Installers, then Run installers")
		} else if record != "" && pin != "" && record != pin {
			l.line("missing", name+" "+record+" differs from the pin "+pin+". Select Software, then Installers, then Run installers")
		}
	}
	if before == l.missing {
		l.line("ok", fmt.Sprintf("no tool from %d installers is missing", len(scripts)))
	}
}

var installerCheck = regexp.MustCompilePOSIX(`^envsetup::(has_cmd|up_to_date [^ ]+) ([^ ]+) && exit 0`)

func installerCmd(script string) string {
	lines := strings.Split(script, "\n")
	cmd := ""
	for _, line := range lines[:len(lines)-1] {
		if m := installerCheck.FindStringSubmatch(strings.Trim(line, " \t")); m != nil {
			cmd = m[2]
		}
	}
	return cmd
}

var releaseTag = regexp.MustCompile(`refs/tags/(v[0-9]*\.[0-9]*\.[0-9]*)$`)

func (s *Setup) newestRelease() string {
	url := os.Getenv("ENVSETUP_REPO_URL")
	if s.Cfg != nil {
		url = s.Cfg.RepoURL
	}
	if url == "" {
		url = "https://github.com/hunterdw0007/envsetup.git"
	}
	c := s.Cmd("timeout", "10", "git", "ls-remote", "--tags", "--refs", url, "v*")
	c.Env = append(c.Env, "GIT_TERMINAL_PROMPT=0")
	c.Stdin, c.Stdout, c.Stderr = nil, nil, nil
	out, _ := c.Output()
	return newestTag(string(out))
}

func newestTag(lsRemote string) string {
	best := ""
	for _, line := range strings.Split(lsRemote, "\n") {
		if m := releaseTag.FindStringSubmatch(line); m != nil && (best == "" || versionCompare(m[1], best) >= 0) {
			best = m[1]
		}
	}
	return best
}

func versionCompare(a, b string) int {
	if r := verrevcmp(a, b); r != 0 {
		return r
	}
	return strings.Compare(a, b)
}

func isDigit(c byte) bool { return '0' <= c && c <= '9' }

func order(s string, i int) int {
	switch {
	case i >= len(s):
		return 0
	case isDigit(s[i]):
		return 0
	case ('a' <= s[i] && s[i] <= 'z') || ('A' <= s[i] && s[i] <= 'Z'):
		return int(s[i])
	case s[i] == '~':
		return -1
	default:
		return int(s[i]) + 256
	}
}

func verrevcmp(a, b string) int {
	i, j := 0, 0
	for i < len(a) || j < len(b) {
		first := 0
		for (i < len(a) && !isDigit(a[i])) || (j < len(b) && !isDigit(b[j])) {
			if ac, bc := order(a, i), order(b, j); ac != bc {
				return ac - bc
			}
			i++
			j++
		}
		for i < len(a) && a[i] == '0' {
			i++
		}
		for j < len(b) && b[j] == '0' {
			j++
		}
		for i < len(a) && isDigit(a[i]) && j < len(b) && isDigit(b[j]) {
			if first == 0 {
				first = int(a[i]) - int(b[j])
			}
			i++
			j++
		}
		if i < len(a) && isDigit(a[i]) {
			return 1
		}
		if j < len(b) && isDigit(b[j]) {
			return -1
		}
		if first != 0 {
			return first
		}
	}
	return 0
}

func (s *Setup) setenv(c *Config) {
	if s.startEnv != nil {
		os.Clearenv()
		for _, kv := range s.startEnv {
			name, value, _ := strings.Cut(kv, "=")
			os.Setenv(name, value)
		}
	}
	for _, kv := range c.env {
		if name, value, ok := strings.Cut(kv, "="); ok {
			os.Setenv(name, value)
		} else {
			os.Unsetenv(name)
		}
	}
}

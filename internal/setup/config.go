package setup

import (
	"bytes"
	"os"
	"strconv"
	"strings"

	"github.com/hunterdw0007/envsetup/internal/ui"
)

type Config struct {
	Profile, Mode string

	Packages      []string
	GitConfig     []string
	GitSkip       []string
	InstallerDirs []string
	Extras        []string
	Skip          []string
	Shell         string
	XDGNinja      string
	Renamed       []string
	RepoURL       string
	RepoSkip      []string
	RepoPush      string

	ResolvedPackages   []string
	ResolvedInstallers []string
	AllPackages        []string
	AllInstallers      []string
	ProfilePackages    []string
	InstallersErr      string
	Warning            string

	env []string
}

const loadScript = `
source "$ENVSETUP_ROOT/lib/common.sh" || exit 1
source "$ENVSETUP_ROOT/lib/config.sh" || exit 1
envsetup::config_warning() { ENVSETUP_CONFIG_WARNED=$1; }
ENVSETUP_CONFIG_WARNED=
ENVSETUP_USER_CONFIG=$3
_ENVSETUP_DUMP=$4
_envsetup_dump() { local -n _envsetup_v=$1; printf '%s\0' "$1" "${#_envsetup_v[@]}" "${_envsetup_v[@]}" >>"$_ENVSETUP_DUMP"; }
readarray -d '' _ENV_BEFORE < <(env -0)
envsetup::load_config "$1" "$2"
readarray -d '' _ENV_AFTER < <(env -0)
readarray -t RESOLVED_PACKAGES < <(envsetup::resolved_packages)
readarray -t RESOLVED_INSTALLERS < <(envsetup::resolved_installers 2>/dev/null)
INSTALLERS_ERR=$(envsetup::resolved_installers 2>&1 >/dev/null)
readarray -t ALL_PACKAGES < <(ENVSETUP_SKIP=() && envsetup::resolved_packages)
readarray -t ALL_INSTALLERS < <(ENVSETUP_SKIP=() && envsetup::resolved_installers 2>/dev/null)
readarray -t PROFILE_PACKAGES < <(envsetup::profile_packages)
for _envsetup_name in ENVSETUP_PACKAGES ENVSETUP_GIT_CONFIG ENVSETUP_GIT_SKIP ENVSETUP_INSTALLER_DIRS ENVSETUP_EXTRAS ENVSETUP_SKIP \
	ENVSETUP_SHELL ENVSETUP_XDG_NINJA ENVSETUP_RENAMED ENVSETUP_CONFIG_WARNED RESOLVED_PACKAGES RESOLVED_INSTALLERS \
	INSTALLERS_ERR ENVSETUP_REPO_URL ENVSETUP_CONFIG_REPO_SKIP ENVSETUP_CONFIG_REPO_PUSH ALL_PACKAGES ALL_INSTALLERS PROFILE_PACKAGES _ENV_BEFORE _ENV_AFTER; do
	_envsetup_dump "$_envsetup_name"
done
`

type ExitError struct{ Code int }

func (e *ExitError) Error() string { return "config.sh exited with " + strconv.Itoa(e.Code) }

func (s *Setup) Load(profile, mode, file string, quiet bool) (*Config, error) {
	dump, err := os.CreateTemp("", "envsetup-config.")
	if err != nil {
		return nil, err
	}
	dump.Close()
	defer os.Remove(dump.Name())
	c := s.Cmd("bash", "-c", loadScript, "envsetup", profile, mode, file, dump.Name())
	if s.startEnv != nil {
		c.Env = s.environ(s.startEnv)
	}
	if quiet {
		c.Stdin, c.Stdout, c.Stderr = nil, nil, nil
	}
	err = c.Run()
	data, _ := os.ReadFile(dump.Name())
	vals := parseDump(data)
	if _, done := vals["_ENV_AFTER"]; !done {
		return nil, &ExitError{exitCode(err)}
	}
	first := func(name string) string {
		if v := vals[name]; len(v) > 0 {
			return v[0]
		}
		return ""
	}
	return &Config{
		Profile: profile, Mode: mode,
		Packages: vals["ENVSETUP_PACKAGES"], GitConfig: vals["ENVSETUP_GIT_CONFIG"], GitSkip: vals["ENVSETUP_GIT_SKIP"],
		InstallerDirs: vals["ENVSETUP_INSTALLER_DIRS"], Extras: vals["ENVSETUP_EXTRAS"], Skip: vals["ENVSETUP_SKIP"],
		Shell: first("ENVSETUP_SHELL"), XDGNinja: first("ENVSETUP_XDG_NINJA"), Renamed: vals["ENVSETUP_RENAMED"],
		RepoURL: first("ENVSETUP_REPO_URL"), RepoSkip: vals["ENVSETUP_CONFIG_REPO_SKIP"], RepoPush: first("ENVSETUP_CONFIG_REPO_PUSH"),
		ResolvedPackages: nonEmpty(vals["RESOLVED_PACKAGES"]), ResolvedInstallers: nonEmpty(vals["RESOLVED_INSTALLERS"]),
		AllPackages: nonEmpty(vals["ALL_PACKAGES"]), AllInstallers: nonEmpty(vals["ALL_INSTALLERS"]),
		ProfilePackages: nonEmpty(vals["PROFILE_PACKAGES"]),
		InstallersErr:   first("INSTALLERS_ERR"), Warning: first("ENVSETUP_CONFIG_WARNED"),
		env: envDiff(vals["_ENV_BEFORE"], vals["_ENV_AFTER"]),
	}, nil
}

func (s *Setup) LoadConfig(profile, mode string) {
	cfg, err := s.Load(profile, mode, s.UserConfig, false)
	if err != nil {
		s.Exit(exitOf(err))
	}
	s.Cfg = cfg
	s.setenv(cfg)
	s.ShowWarning(cfg.Warning)
}

func (s *Setup) ShowWarning(w string) {
	if w != "" && w != s.warned {
		s.warned = w
		s.UI.Eprint(ui.Warn, w)
	}
}

func exitOf(err error) int {
	if e, ok := err.(*ExitError); ok {
		return e.Code
	}
	return 1
}

func (s *Setup) SettingsOf(file string) string {
	c := s.Cmd("bash", "-c", `source "$ENVSETUP_ROOT/lib/common.sh" && source "$ENVSETUP_ROOT/lib/config.sh" &&
ENVSETUP_PROFILE=$1 ENVSETUP_MODE=$2 envsetup::settings_of "$3"`, "envsetup", s.cfgProfile(), s.cfgMode(), file)
	c.Stdin, c.Stdout, c.Stderr = nil, nil, nil
	out, _ := c.Output()
	return strings.TrimRight(string(out), "\n")
}

func (s *Setup) cfgProfile() string {
	if s.Cfg == nil {
		return ""
	}
	return s.Cfg.Profile
}

func (s *Setup) cfgMode() string {
	if s.Cfg == nil || s.Cfg.Mode == "" {
		return "full"
	}
	return s.Cfg.Mode
}

func parseDump(data []byte) map[string][]string {
	vals := map[string][]string{}
	f := bytes.Split(data, []byte{0})
	for i := 0; i+1 < len(f); {
		name := string(f[i])
		n, err := strconv.Atoi(string(f[i+1]))
		if err != nil || n < 0 || n > len(f)-i-2 {
			break
		}
		items := make([]string, n)
		for j := range n {
			items[j] = string(f[i+2+j])
		}
		vals[name] = items
		i += 2 + n
	}
	return vals
}

func nonEmpty(v []string) []string {
	if len(v) == 1 && v[0] == "" {
		return nil
	}
	return v
}

func envDiff(before, after []string) []string {
	old := map[string]string{}
	for _, kv := range before {
		name, value, _ := strings.Cut(kv, "=")
		old[name] = value
	}
	var diff []string
	for _, kv := range after {
		name, value, _ := strings.Cut(kv, "=")
		if v, ok := old[name]; !ok || v != value {
			diff = append(diff, kv)
		}
		delete(old, name)
	}
	for name := range old {
		if name != "_" {
			diff = append(diff, name)
		}
	}
	return diff
}

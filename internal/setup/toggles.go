package setup

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/hunterdw0007/envsetup/internal/ui"
)

func (s *Setup) extraNames() []string {
	scripts, _ := filepath.Glob(s.Root + "/installers/extras/*.sh")
	return installerNames(scripts)
}

func (s *Setup) ToggleExtras() error {
	names := s.extraNames()
	items := make([]ui.Option, len(names))
	for i, name := range names {
		pin, _ := s.Pin(name)
		items[i] = ui.Option{Value: name, Label: strings.TrimSpace(name + " " + pin),
			Preview: "Run installers installs " + name + " " + pin + " from installers/extras/" + name + ".sh. It checks the download (sudo, network)."}
	}
	on := itemValues(items, func(v string) bool { return slices.Contains(s.Cfg.Extras, v) })
	save := func(on []string) []string { return slices.Concat(on, unlisted(s.Cfg.Extras, items)) }
	return s.toggleList("ENVSETUP_EXTRAS", "Extras", items, on, save,
		ui.Option{Value: "software/installers", Label: "Run installers"}, s.RunInstallers)
}

func itemValues(items []ui.Option, keep func(string) bool) []string {
	var values []string
	for _, o := range items {
		if keep(o.Value) {
			values = append(values, o.Value)
		}
	}
	return values
}

func unlisted(saved []string, items []ui.Option) []string {
	return slices.DeleteFunc(slices.Clone(saved), func(v string) bool {
		return slices.ContainsFunc(items, func(o ui.Option) bool { return strings.EqualFold(o.Value, v) })
	})
}

func (s *Setup) gitSettings() []ui.Option {
	mine := map[string]string{}
	out, _ := output(s.Cmd("git", "config", "--global", "--list"), true)
	for _, kv := range strings.Split(out, "\n") {
		key, value, _ := strings.Cut(kv, "=")
		mine[strings.ToLower(key)] = value
	}
	var items []ui.Option
	for _, kv := range s.Cfg.GitConfig {
		key, value, _ := strings.Cut(kv, "=")
		o := ui.Option{Value: key, Desc: value, Preview: "Configure git sets " + key + " to " + value + " in " + s.tilde(s.GitFile) + "."}
		if old, ok := mine[strings.ToLower(key)]; ok && old != value {
			o.Label = key + " (overrides ~/.gitconfig)"
			o.Preview += " This value overrides " + old + " in your ~/.gitconfig."
		}
		if i := slices.IndexFunc(items, func(p ui.Option) bool { return p.Value == key }); i >= 0 {
			items[i] = o
		} else {
			items = append(items, o)
		}
	}
	return items
}

func gitKeys(entries []string) []string {
	var keys []string
	for _, kv := range entries {
		if key, _, _ := strings.Cut(kv, "="); !slices.Contains(keys, key) {
			keys = append(keys, key)
		}
	}
	return keys
}

func (s *Setup) ToggleGitSettings() error {
	items := s.gitSettings()
	on := itemValues(items, func(key string) bool { return !gitKeySet(s.Cfg.GitSkip, key) })
	save := func(on []string) []string {
		off := itemValues(items, func(key string) bool { return !slices.Contains(on, key) })
		return slices.Concat(off, unlisted(s.Cfg.GitSkip, items))
	}
	return s.toggleList("ENVSETUP_GIT_SKIP", "Git settings", items, on, save,
		ui.Option{Value: "git/configure", Label: "Configure git"}, s.ConfigureGit)
}

func (s *Setup) toggleList(setting, header string, items []ui.Option, on []string, save func(on []string) []string, action ui.Option, run func() error) error {
	mine := s.configSets(setting)
	if mine {
		s.Note("config.sh sets "+setting+".", "config.sh loads after menu.sh, so its value wins.", "So envsetup saves no change here.")
	}
	if s.DryRun {
		s.Note("Dry run: envsetup keeps your choices until you quit. It saves them nowhere.")
	}
	result, act := s.UI.Toggle(header, items, on, action)
	switch {
	case slices.Equal(result, on):
	case mine:
		s.Warn("envsetup saved nothing, because config.sh sets " + setting + ". Change it with Edit config, under Config.")
	default:
		if err := s.SaveMenu(setting, save(result)...); err != nil {
			return err
		}
		s.LoadConfig(s.Cfg.Profile, s.Cfg.Mode)
	}
	if act == "" {
		return nil
	}
	return run()
}

func (s *Setup) configSets(setting string) bool {
	probe := s.Tmp + "/menu-probe.sh"
	if os.WriteFile(probe, []byte(setting+"=(envsetup-probe)\n"), 0o600) != nil {
		return false
	}
	c := s.Cmd("bash", "-c", `source "$ENVSETUP_ROOT/lib/common.sh" && source "$ENVSETUP_ROOT/lib/config.sh" || exit 1
ENVSETUP_USER_CONFIG=$3
envsetup::load_config "$1" "$2" >/dev/null 2>&1
declare -n _envsetup_v=$4
printf %s "${_envsetup_v[*]}"`, "envsetup", s.cfgProfile(), s.cfgMode(), s.UserConfig, setting)
	if s.startEnv != nil {
		c.Env = s.environ(s.startEnv)
	}
	c.Env = append(c.Env, "ENVSETUP_MENU_CONFIG="+probe)
	c.Stdin = nil
	out, _ := output(c, true)
	return out != "envsetup-probe"
}

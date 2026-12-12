package setup

import (
	"maps"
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
	save := func(on []string) settings {
		return settings{"ENVSETUP_EXTRAS": slices.Concat(on, unlisted(s.Cfg.Extras, items))}
	}
	return s.toggleList("Extras", items, on, save,
		ui.Option{Value: "software/installers", Label: "Run installers"}, s.confirmed(s.RunInstallers))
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
	mine := s.gitMine()
	var items []ui.Option
	for _, kv := range s.Cfg.GitConfig {
		key, value, _ := strings.Cut(kv, "=")
		o := ui.Option{Value: key, Desc: value, Preview: "Configure git sets " + key + " to " + value + " in " + s.tilde(s.GitFile) + "."}
		switch mark, old := gitCompare(mine, key, value); mark {
		case gitOverrides:
			o.Label = key + " (overrides ~/.gitconfig)"
			o.Preview += " This value overrides " + old + " in your ~/.gitconfig."
		case gitAdds:
			o.Label = key + " (adds to ~/.gitconfig)"
			o.Preview += " git keeps " + old + " from your ~/.gitconfig and adds this value."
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
	save := func(on []string) settings {
		off := itemValues(items, func(key string) bool { return !slices.Contains(on, key) })
		return settings{"ENVSETUP_GIT_SKIP": slices.Concat(off, unlisted(s.Cfg.GitSkip, items))}
	}
	return s.toggleList("Git settings", items, on, save,
		ui.Option{Value: "git/configure", Label: "Configure git"}, s.confirmed(s.ConfigureGit))
}

type settings map[string][]string

type toggleAction struct {
	ui.Option
	run func() error
}

func (s *Setup) toggleList(header string, items []ui.Option, on []string, save func(on []string) settings, action ui.Option, run func() error, more ...toggleAction) error {
	actions := []ui.Option{action}
	for _, a := range more {
		actions = append(actions, a.Option)
	}
	before := save(on)
	names := slices.Sorted(maps.Keys(before))
	mine := slices.DeleteFunc(slices.Clone(names), func(name string) bool { return !s.configSets(name) })
	for _, name := range mine {
		s.Note("config.sh sets "+name+".", "config.sh loads after menu.sh, so its value wins.", "So envsetup saves no change to "+name+" here.")
	}
	if s.DryRun {
		s.Note("Dry run: envsetup keeps your choices until you quit. It saves them nowhere.")
	}
	result, act := s.UI.Toggle(header, items, on, actions...)
	after, saved := save(result), false
	for _, name := range names {
		switch {
		case slices.Equal(after[name], before[name]):
		case slices.Contains(mine, name):
			s.Warn("envsetup did not save " + name + ", because config.sh sets it. Change it with Edit config, under Config.")
		default:
			if err := s.SaveMenu(name, after[name]...); err != nil {
				return err
			}
			saved = true
		}
	}
	if saved {
		s.LoadConfig(s.Cfg.Profile, s.Cfg.Mode)
	}
	for _, a := range more {
		if act == a.Value {
			return a.run()
		}
	}
	if act == "" {
		return nil
	}
	return run()
}

func skipOff(skip, on, off []string) []string {
	skip = slices.DeleteFunc(slices.Clone(skip), func(v string) bool { return slices.Contains(on, v) })
	for _, v := range off {
		if !slices.Contains(skip, v) {
			skip = append(skip, v)
		}
	}
	return skip
}

func (s *Setup) packageItems() []ui.Option {
	manager, managers := s.PkgManager(), s.PkgManagers()
	items := make([]ui.Option, len(s.Cfg.AllPackages))
	for i, pkg := range s.Cfg.AllPackages {
		tag, name, tagged := pkgTag(pkg)
		if !tagged {
			name = s.PkgName(manager, pkg)
		}
		install := "Install packages installs " + pkg + " with " + manager + "."
		switch {
		case tagged && slices.Contains(managers, tag):
			install = "Install packages installs " + name + " with " + tag + "."
		case tagged:
			install = "This machine has no " + tag + ", so Install packages skips " + pkg + "."
		case manager == "":
			install = "envsetup found no supported package manager on this machine."
		case name == "":
			install = manager + " needs no package for " + pkg + ". The base system or another package includes it."
		case name != pkg:
			install = "Install packages installs " + pkg + " as " + name + " with " + manager + "."
		}
		off := "Off adds it to ENVSETUP_SKIP."
		if !slices.Contains(s.Cfg.ProfilePackages, pkg) {
			off = "You added it to ENVSETUP_PACKAGES. Off removes it from that list."
		}
		items[i] = ui.Option{Value: pkg, Preview: s.liteNote() + install + " " + off + " Off removes nothing from this machine."}
	}
	return items
}

func (s *Setup) TogglePackages() error {
	items, menuAdded := s.packageItems(), s.readMenu()["ENVSETUP_PACKAGES"]
	save := func(on []string) settings {
		var off, drop []string
		for _, o := range items {
			switch pkg := o.Value; {
			case slices.Contains(on, pkg):
			case slices.Contains(s.Cfg.ProfilePackages, pkg) || slices.Contains(s.Cfg.Skip, pkg):
				off = append(off, pkg)
			default:
				drop = append(drop, pkg)
			}
		}
		for _, pkg := range drop {
			if !slices.Contains(menuAdded, pkg) {
				s.Warn("config.sh adds "+pkg+" to ENVSETUP_PACKAGES, so envsetup cannot turn it off.", "Change it with Edit config, under Config.")
			}
		}
		added := slices.DeleteFunc(slices.Clone(menuAdded), func(p string) bool { return slices.Contains(drop, p) })
		return settings{"ENVSETUP_SKIP": skipOff(s.Cfg.Skip, on, off), "ENVSETUP_PACKAGES": added}
	}
	return s.toggleList("Packages", items, s.Cfg.ResolvedPackages, save,
		ui.Option{Value: "software/packages", Label: "Install packages"}, s.confirmed(s.InstallPackages),
		toggleAction{ui.Option{Value: "search", Label: "Search packages"}, s.SearchPackages})
}

func (s *Setup) liteNote() string {
	if s.Lite() {
		return "Work lite installs nothing. This list changes only what menu.sh saves. "
	}
	return ""
}

func updateWaiting(had, pin string) bool {
	return had != "" && pin != "" && had != pin
}

func (s *Setup) installerItems() []ui.Option {
	var items []ui.Option
	for _, script := range s.Cfg.AllInstallers {
		name := installerNames([]string{script})[0]
		if slices.ContainsFunc(items, func(o ui.Option) bool { return o.Value == name }) {
			continue
		}
		pin, _ := s.Pin(name)
		had := s.InstalledVersion(name)
		text := "Run installers runs " + s.tilde(script) + "."
		if pin == "" {
			text += " installers/versions.txt pins no version for it."
		} else {
			text += " The pinned version is " + pin + "."
		}
		switch {
		case had == "":
			text += " envsetup has no record that it installed " + name + "."
		case updateWaiting(had, pin):
			text += " envsetup installed " + had + ". An update to " + pin + " is waiting."
		default:
			text += " envsetup installed " + had + "."
		}
		items = append(items, ui.Option{Value: name, Label: strings.TrimSpace(name + " " + pin),
			Preview: s.liteNote() + text + " Off adds it to ENVSETUP_SKIP. Off removes nothing from this machine."})
	}
	return items
}

func (s *Setup) ToggleInstallers() error {
	items := s.installerItems()
	save := func(on []string) settings {
		off := itemValues(items, func(name string) bool { return !slices.Contains(on, name) })
		return settings{"ENVSETUP_SKIP": skipOff(s.Cfg.Skip, on, off)}
	}
	return s.toggleList("Installers", items, installerNames(s.Cfg.ResolvedInstallers), save,
		ui.Option{Value: "software/installers", Label: "Run installers"}, s.confirmed(s.RunInstallers))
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
	if setting == "ENVSETUP_PACKAGES" {
		return !slices.Contains(strings.Fields(out), "envsetup-probe")
	}
	return out != "envsetup-probe"
}

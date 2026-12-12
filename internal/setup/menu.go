package setup

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/hunterdw0007/envsetup/internal/ui"
)

type menuNode struct {
	id, name string
	children []menuNode
}

var menuTree = []menuNode{
	{id: "profile", name: "Select profile"},
	{id: "preview", name: "Preview everything"},
	{id: "run", name: "Run everything"},
	{id: "config", name: "Config", children: []menuNode{
		{id: "config/paste", name: "Paste config"},
		{id: "config/edit", name: "Edit config"},
		{id: "config/repo", name: "Config repo"},
	}},
	{id: "shell", name: "Shell", children: []menuNode{
		{id: "shell/link", name: "Link shell config"},
		{id: "shell/zsh", name: "Set up zsh + oh-my-zsh"},
		{id: "shell/xdg", name: "Move dotfiles to XDG dirs"},
	}},
	{id: "git", name: "Git", children: []menuNode{
		{id: "git/configure", name: "Configure git"},
		{id: "git/settings", name: "Git settings"},
		{id: "git/ssh", name: "Set up SSH key"},
	}},
	{id: "software", name: "Software", children: []menuNode{
		{id: "software/packages", name: "Packages"},
		{id: "software/installers", name: "Installers"},
		{id: "software/extras", name: "Extras"},
	}},
	{id: "status", name: "Check status"},
	{id: "uninstall", name: "Uninstall"},
	{id: "quit", name: "Quit"},
}

func (s *Setup) menuOptions(nodes []menuNode, profile string) []ui.Option {
	opts := make([]ui.Option, len(nodes))
	for i, n := range nodes {
		names := make([]string, len(n.children))
		for j, c := range n.children {
			names[j] = c.name
		}
		opts[i] = ui.Option{Value: n.id, Label: n.name, Desc: strings.Join(names, ", "),
			Preview: s.menuPreview(n.id, profile), Children: s.menuOptions(n.children, profile)}
	}
	return opts
}

func (s *Setup) MainMenu() {
	if s.ReadState("profile", "") == "" {
		s.UI.Print(ui.Welcome,
			"Welcome to envsetup. Nothing changes until you select an action.",
			"1. Select profile tells envsetup what kind of machine this is. You can change it at any time.",
			"2. Preview everything shows the changes. It does not make them.",
			"3. Run everything, or run the steps one at a time.",
			"Put your own changes in Paste config or Edit config, under Config. For more, run ./setup.sh --help")
	}
	for {
		profile := s.ReadState("profile", "")
		s.LoadConfig(profile, s.ReadState("mode", "full"))
		label := profile
		if label == "" {
			label = "none"
		}
		if profile == "work" {
			label += " (" + s.Cfg.Mode + ")"
		}
		opts := s.menuOptions(menuTree, profile)
		opts[0].Label += " (current: " + label + ")"
		choice, ok := s.UI.Choose("Profile: "+label, opts...)
		if !ok {
			return
		}
		switch choice {
		case "software/packages", "software/installers", "software/extras", "preview", "run":
			if profile == "" {
				s.Fail("Select a profile first.")
				continue
			}
		}
		menuBefore, _ := os.ReadFile(s.MenuFile())
		switch choice {
		case "profile":
			s.RunStep(s.PickProfile)
		case "config/paste":
			if s.DryRun {
				s.Note("Dry run: Paste config checks only the syntax of the text. It saves the text nowhere.")
			}
			s.RunStep(s.confirmed(s.PasteConfig))
		case "config/edit":
			if s.DryRun {
				s.Note("Dry run: you are editing a copy of your config. Your changes last until you quit.")
			}
			s.RunStep(s.EditConfig)
		case "config/repo":
			s.RunStep(s.ConfigRepo)
		case "shell/link":
			s.RunStep(s.confirmed(s.LinkShellConfig))
		case "shell/zsh":
			s.RunStep(s.confirmed(s.SetUpZsh))
		case "shell/xdg":
			s.RunStep(s.confirmed(s.XDGTidy))
		case "git/configure":
			s.RunStep(s.confirmed(s.ConfigureGit))
		case "git/settings":
			s.RunStep(s.ToggleGitSettings)
		case "git/ssh":
			s.RunStep(s.confirmed(s.SetUpSSHKey))
		case "software/packages":
			s.RunStep(s.TogglePackages)
		case "software/installers":
			s.RunStep(s.ToggleInstallers)
		case "software/extras":
			s.RunStep(s.ToggleExtras)
		case "preview":
			s.UI.Print(ui.Heading, "What Run everything would do for "+label+". Nothing changes:")
			dry := s.DryRun
			s.DryRun = true
			s.RunEverything()
			s.DryRun = dry
		case "run":
			if s.DryRun {
				s.UI.Print(ui.Heading, "Dry run: what Run everything would do for "+label+":")
			}
			s.RunStep(s.confirmed(func() error { s.RunEverything(); return nil }))
		case "status":
			s.RunStep(func() error { _, err := s.Status(); return err })
		case "uninstall":
			if s.Uninstall() == nil && !s.DryRun {
				return
			}
		default:
			return
		}
		s.RunStep(func() error { return s.OfferMenuCommit(menuBefore) })
	}
}

func (s *Setup) menuPreview(id, profile string) string {
	text := s.actionPreview(id, profile)
	if s.DryRun {
		text = "Dry run: nothing changes. " + text
	}
	return text
}

func (s *Setup) actionPreview(id, profile string) string {
	pkgs := len(s.Cfg.ResolvedPackages)
	scripts := len(s.Cfg.ResolvedInstallers)
	needsProfile := "Select a profile first. "
	if profile != "" {
		needsProfile = ""
	}
	switch id {
	case "profile":
		return "Tells envsetup what kind of machine this is: home or work. " +
			"It saves your choice in " + s.tilde(s.StateDir) + ". You can change it at any time. " +
			"No sudo, no network. Uninstall deletes the choice."
	case "preview":
		return needsProfile + "Shows what Run everything would do on this machine. It changes nothing."
	case "run":
		steps := fmt.Sprintf("Runs Link shell config, Configure git, Install packages (%d), Run installers (%d) and Set up SSH key.", pkgs, scripts)
		if s.Cfg.XDGNinja == "1" {
			steps += " Then it runs Move dotfiles to XDG dirs."
		}
		return needsProfile + steps + " " + s.sudoNote() +
			" It asks before it changes what may be yours. Uninstall undoes it, but keeps packages and tools."
	case "config":
		return "Opens Paste config, Edit config and Config repo. They change your own config, never this repo."
	case "config/paste":
		return "Adds the text that you paste to the end of config.sh, or saves it as a file in shell.d. " +
			"It saves nothing when bash -n finds an error. No sudo, no network. Uninstall asks before it deletes config.sh."
	case "config/edit":
		return "Opens config.sh in $EDITOR, and creates it from config.example.sh if it is missing. " +
			"It shows each setting that changed. No sudo, no network. Uninstall asks before it deletes config.sh."
	case "config/repo":
		return s.configRepoPreview()
	case "shell":
		return "Opens Link shell config, Set up zsh + oh-my-zsh and Move dotfiles to XDG dirs."
	case "shell/link":
		changes := "No sudo, no network."
		if s.Cfg.Shell == "zsh" {
			changes = "ENVSETUP_SHELL is zsh, so it also runs Set up zsh + oh-my-zsh (sudo, network)."
		}
		return "Copies shell/ to " + s.tilde(s.Data) + " and adds a block to your shell startup file, ~/.bashrc, that loads it. " +
			changes + " Uninstall removes the block and the copy."
	case "shell/zsh":
		install := "Installs zsh if it is missing (sudo), and oh-my-zsh from github.com (network). "
		if s.Lite() {
			install = "Work lite installs nothing, so zsh must already be installed. "
		}
		return install + "It links the shell config into ~/.zshrc, and asks before it changes your login shell. " +
			"Uninstall removes the block, and asks before it sets your login shell back to bash."
	case "shell/xdg":
		return "Downloads xdg-ninja's notes (network) and moves dotfiles out of $HOME into ~/.config, ~/.local and ~/.cache. " +
			"It lists the moves and asks first. No sudo. Uninstall moves the dotfiles back."
	case "git":
		return "Opens Configure git, Git settings and Set up SSH key."
	case "git/configure":
		return "Writes envsetup's git settings to " + s.tilde(s.GitFile) + " and includes it from ~/.gitconfig. " +
			"It asks for your name and email. No sudo, no network. Uninstall removes the include."
	case "git/settings":
		return "Turns each of the " + plural(len(gitKeys(s.Cfg.GitConfig)), "git setting") + " that Configure git writes on or off. " +
			"Off now: " + orNone(s.Cfg.GitSkip) + ". It saves the settings that are off as ENVSETUP_GIT_SKIP in menu.sh. " +
			"Run Configure git to apply them. No sudo, no network."
	case "git/ssh":
		return "Creates ~/.ssh/id_ed25519 if it is missing. No sudo. " +
			"It asks before it adds the key to GitHub with gh (network), and before it signs your commits. " +
			"Uninstall removes the signing settings and asks before it deletes the key."
	case "software":
		return needsProfile + fmt.Sprintf("Opens Packages (%d on), Installers (%d on) and Extras. ", pkgs, scripts) + s.sudoNote()
	case "software/packages":
		if s.Lite() {
			return "Work lite installs no packages, so it needs no sudo."
		}
		return needsProfile + "Lists " + plural(len(s.Cfg.AllPackages), "package") + " to turn on or off. On now: " + plural(pkgs, "package") + ". " +
			"Off now: " + orNone(offNames(s.Cfg.AllPackages, s.Cfg.ResolvedPackages)) + ". It saves your choices as ENVSETUP_SKIP and ENVSETUP_PACKAGES in menu.sh. " +
			"Install packages installs each package that is on with the package manager (sudo, network). " +
			"Search packages searches each package manager on this machine for more packages to add. " +
			"It skips installed packages. On RHEL and similar systems, it may ask to turn on EPEL. Off and Uninstall keep the packages."
	case "software/installers":
		if s.Lite() {
			return "Work lite runs no installers, so it needs no sudo."
		}
		names := installerNames(s.Cfg.AllInstallers)
		return needsProfile + "Lists " + plural(len(slices.Compact(slices.Sorted(slices.Values(names)))), "installer") + " to turn on or off, with each pinned and installed version. " +
			"On now: " + plural(scripts, "installer") + ". Off now: " + orNone(offNames(names, installerNames(s.Cfg.ResolvedInstallers))) + ". " +
			"It saves your choices as ENVSETUP_SKIP in menu.sh. Run installers runs each installer that is on. " +
			"Each one downloads a pinned tool and checks it (sudo, network). It skips installed tools. It lists the installers and asks first. " +
			"Off and Uninstall keep the tools."
	case "software/extras":
		return needsProfile + "Turns each of the " + plural(len(s.extraNames()), "extra") + " in installers/extras on or off. On now: " + orNone(s.Cfg.Extras) + ". " +
			"It saves them as ENVSETUP_EXTRAS in menu.sh. Run installers installs the extras that are on (sudo, network)."
	case "status":
		return "Checks what envsetup set up on this machine, and shows ok or missing for each part. It changes nothing."
	case "uninstall":
		return "Removes the block in your shell startup files, the copy of shell/, the git include and the SSH signing settings. " +
			"It moves back the dotfiles that envsetup moved. It asks first, and asks before it deletes what may be yours. " +
			"It asks before it sets your login shell back to bash. It keeps packages and tools."
	}
	return "Closes the menu. It changes nothing."
}

func offNames(all, on []string) []string {
	var off []string
	for _, v := range all {
		if !slices.Contains(on, v) && !slices.Contains(off, v) {
			off = append(off, v)
		}
	}
	return off
}

func orNone(names []string) string {
	if len(names) == 0 {
		return "none"
	}
	return strings.Join(names, ", ")
}

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return fmt.Sprintf("%d %ss", n, word)
}

func (s *Setup) sudoNote() string {
	if s.Lite() {
		return "Work lite skips packages and installers, so it needs no sudo."
	}
	return "It uses sudo and the network."
}

func (s *Setup) RunEverything() {
	type step struct {
		name string
		run  func() error
		skip bool
	}
	steps := []step{
		{"Link shell config", s.LinkShellConfig, false},
		{"Configure git", s.ConfigureGit, false},
		{"Install packages", s.InstallPackages, s.Lite()},
		{"Run installers", s.RunInstallers, s.Lite()},
		{"Set up SSH key", s.SetUpSSHKey, false},
	}
	if s.Cfg.XDGNinja == "1" {
		steps = append(steps, step{"Move dotfiles to XDG dirs", s.XDGTidy, false})
	}
	s.nextSteps = nil
	type row struct {
		kind ui.Kind
		text string
	}
	var rows []row
	failed := false
	for _, st := range steps {
		var err error
		var reason string
		if s.planning {
			s.UI.Print(ui.Heading, st.name+":")
		}
		s.RunStep(func() error {
			s.firstFail = ""
			err = st.run()
			reason = s.firstFail
			return err
		})
		switch {
		case err != nil:
			if reason == "" {
				reason = "The error is above."
			}
			rows = append(rows, row{ui.Fail, st.name + ": failed. " + reason})
			failed = true
		case st.skip:
			rows = append(rows, row{ui.Warn, st.name + ": skipped"})
		case s.DryRun:
			rows = append(rows, row{ui.Note, st.name + ": would run"})
		default:
			rows = append(rows, row{ui.Success, st.name + ": finished"})
			if st.name == "Link shell config" {
				s.nextSteps = append(s.nextSteps, "Open a new shell. It loads the new shell config.")
			}
		}
	}
	if s.planning {
		return
	}
	s.UI.Print(ui.Heading, "Summary of Run everything:")
	for _, r := range rows {
		s.UI.Print(r.kind, "  "+r.text)
	}
	if failed {
		s.nextSteps = append(s.nextSteps, "Fix each failed action. Then run each one again from the menu.")
	}
	if len(s.nextSteps) > 0 {
		s.UI.Print(ui.Heading, "Next steps:")
		for _, n := range s.nextSteps {
			s.UI.Print(ui.Plain, "  - "+n)
		}
	}
}

func (s *Setup) PickProfile() error {
	s.UI.Print(ui.Ask, "What kind of machine is this?")
	profile, ok := s.UI.Choose("", s.profileLabel("work"), s.profileLabel("home"))
	if !ok {
		return nil
	}
	mode := ""
	if profile == "work" {
		s.UI.Print(ui.Ask, "Do you have sudo on this machine?")
		if mode, ok = s.UI.Choose("", s.modeLabels()...); !ok {
			return nil
		}
	}
	if err := s.SaveState("mode", mode); err != nil {
		return err
	}
	return s.SaveState("profile", profile)
}

func (s *Setup) profileLabel(profile string) ui.Option {
	cfg, err := s.Load(profile, "full", s.UserConfig, true)
	if err != nil {
		return ui.Option{Value: profile}
	}
	if cfg.InstallersErr != "" {
		fmt.Fprintln(os.Stderr, cfg.InstallersErr)
	}
	summary := "bash"
	if cfg.Shell == "zsh" {
		summary = "zsh + oh-my-zsh"
	}
	summary += fmt.Sprintf(" · %d packages · ", len(cfg.ResolvedPackages))
	names := installerNames(cfg.ResolvedInstallers)
	switch len(names) {
	case 0:
		summary += "no installers"
	case 1:
		summary += "1 installer (" + names[0] + ")"
	default:
		summary += fmt.Sprintf("%d installers (%s)", len(names), strings.Join(names, ", "))
	}
	return ui.Option{Value: profile, Desc: summary}
}

func (s *Setup) modeLabels() []ui.Option {
	pkgs, scripts := 0, 0
	if cfg, err := s.Load("work", "full", s.UserConfig, true); err == nil {
		if cfg.InstallersErr != "" {
			fmt.Fprintln(os.Stderr, cfg.InstallersErr)
		}
		pkgs, scripts = len(cfg.ResolvedPackages), len(cfg.ResolvedInstallers)
	}
	return []ui.Option{
		{Value: "full", Desc: fmt.Sprintf("uses sudo: installs %d packages and runs %d installers", pkgs, scripts)},
		{Value: "lite", Desc: "no sudo: only the prompt, aliases, git config and SSH key; installs nothing"},
	}
}

func installerNames(scripts []string) []string {
	names := make([]string, len(scripts))
	for i, p := range scripts {
		names[i] = strings.TrimSuffix(filepath.Base(p), ".sh")
	}
	return names
}

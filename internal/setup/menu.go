package setup

import (
	"fmt"
	"os"
	"path/filepath"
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
	}},
	{id: "shell", name: "Shell", children: []menuNode{
		{id: "shell/link", name: "Link shell config"},
		{id: "shell/zsh", name: "Set up zsh + oh-my-zsh"},
		{id: "shell/xdg", name: "Move dotfiles to XDG dirs"},
	}},
	{id: "git", name: "Git", children: []menuNode{
		{id: "git/configure", name: "Configure git"},
		{id: "git/ssh", name: "Set up SSH key"},
	}},
	{id: "software", name: "Software", children: []menuNode{
		{id: "software/packages", name: "Install packages"},
		{id: "software/installers", name: "Run installers"},
	}},
	{id: "status", name: "Check status"},
	{id: "uninstall", name: "Uninstall"},
	{id: "quit", name: "Quit"},
}

func menuOptions(nodes []menuNode) []ui.Option {
	opts := make([]ui.Option, len(nodes))
	for i, n := range nodes {
		names := make([]string, len(n.children))
		for j, c := range n.children {
			names[j] = c.name
		}
		opts[i] = ui.Option{Value: n.id, Label: n.name, Desc: strings.Join(names, ", ")}
	}
	return opts
}

func menuGroup(id string) (menuNode, bool) {
	for _, n := range menuTree {
		if n.id == id && len(n.children) > 0 {
			return n, true
		}
	}
	return menuNode{}, false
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
		opts := menuOptions(menuTree)
		opts[0].Label += " (current: " + label + ")"
		choice, ok := s.UI.Choose("", opts...)
		if !ok {
			return
		}
		if group, isGroup := menuGroup(choice); isGroup {
			if choice, ok = s.UI.Choose(group.name, menuOptions(group.children)...); !ok {
				continue
			}
		}
		switch choice {
		case "software/packages", "software/installers", "preview", "run":
			if profile == "" {
				s.Fail("Select a profile first.")
				continue
			}
		}
		switch choice {
		case "profile":
			s.RunStep(s.PickProfile)
		case "config/paste":
			if s.DryRun {
				s.Note("Dry run: Paste config checks only the syntax of the text. It saves the text nowhere.")
			}
			s.RunStep(s.PasteConfig)
		case "config/edit":
			if s.DryRun {
				s.Note("Dry run: you are editing a copy of your config. Your changes last until you quit.")
			}
			s.RunStep(s.EditConfig)
		case "shell/link":
			s.RunStep(s.LinkShellConfig)
		case "shell/zsh":
			s.RunStep(s.SetUpZsh)
		case "shell/xdg":
			s.RunStep(s.XDGTidy)
		case "git/configure":
			s.RunStep(s.ConfigureGit)
		case "git/ssh":
			s.RunStep(s.SetUpSSHKey)
		case "software/packages":
			s.RunStep(s.InstallPackages)
		case "software/installers":
			s.RunStep(s.RunInstallers)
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
			s.RunEverything()
		case "status":
			s.RunStep(func() error { _, err := s.Status(); return err })
		case "uninstall":
			if s.Uninstall() == nil && !s.DryRun {
				return
			}
		default:
			return
		}
	}
}

func (s *Setup) RunEverything() {
	for _, step := range []func() error{s.LinkShellConfig, s.ConfigureGit, s.InstallPackages, s.RunInstallers, s.SetUpSSHKey} {
		s.RunStep(step)
	}
	if s.Cfg.XDGNinja == "1" {
		s.RunStep(s.XDGTidy)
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

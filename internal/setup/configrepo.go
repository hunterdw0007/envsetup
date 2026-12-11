package setup

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/hunterdw0007/envsetup/internal/ui"
)

const repoPush = "ENVSETUP_CONFIG_REPO_PUSH"

func (s *Setup) ConfigRepo() error {
	if isDir(s.Clone + "/.git") {
		return s.toggleConfigRepo()
	}
	return s.confirmed(s.cloneConfigRepo)()
}

func (s *Setup) cloneConfigRepo() error {
	url, ok := s.UI.Input("github.com/me/dotfiles", "The URL of your config repo. envsetup clones it into "+s.Clone+".")
	if url = strings.TrimSpace(url); !ok || url == "" {
		return nil
	}
	return s.syncConfigRepo(configRepoURL(url))
}

func (s *Setup) configRepoPreview() string {
	if !isDir(s.Clone + "/.git") {
		return "Asks for the URL of your config repo and clones it into " + s.tilde(s.Clone) + " (network). " +
			"It links config.sh and menu.sh to the clone, so every machine that uses the config repo gets the same choices. " +
			"No sudo. Uninstall asks before it deletes the clone."
	}
	text := "Turns each of the " + plural(len(s.configRepoFiles()), "file") + " in " + s.tilde(s.Clone) + " on or off. " +
		"Off now: " + orNone(s.Cfg.RepoSkip) + ". It saves them as ENVSETUP_CONFIG_REPO_SKIP in menu.sh. " +
		"It offers to commit a change to menu.sh. No sudo."
	if readlink(s.State+"/config.sh") != s.Clone+"/config.sh" {
		text += " You use your own config.sh, so the config.sh item changes nothing."
	}
	if readlink(s.State+"/menu.sh") != s.Clone+"/menu.sh" {
		text += " Your menu.sh is not in the clone, so the choices apply to this machine only."
	}
	return text
}

func (s *Setup) unlinkGoneMenu() error {
	link := s.State + "/menu.sh"
	if !strings.HasPrefix(readlink(link), s.Clone+"/") || isDir(s.Clone) {
		return nil
	}
	if s.DryRun {
		s.Would("delete the link " + link + ", because " + s.Clone + " is gone")
		return nil
	}
	if err := os.Remove(link); err != nil {
		return err
	}
	s.Warn(s.Clone+" is gone, so envsetup deleted the link "+link+".", "The menu saves its choices in a new "+link+".")
	return nil
}

func (s *Setup) linkRepoMenu(cloned bool) error {
	link, target := s.State+"/menu.sh", s.Clone+"/menu.sh"
	switch {
	case readlink(link) == target:
		return nil
	case isLink(link):
		if cloned {
			s.Warn(link + " is a link to another file, so envsetup keeps it as it is.")
		}
		return nil
	case !exists(link):
	case !isDir(s.Clone):
		s.Would("move " + link + " into the clone, or to " + link + ".bak if the clone has its own menu.sh")
	case !exists(target):
		if s.DryRun {
			s.Would("move " + link + " to " + target)
		} else if err := os.Rename(link, target); err != nil {
			return err
		} else {
			s.Success("Moved your menu choices to " + target)
		}
	case exists(link + ".bak"):
		s.Warn(link + ".bak already exists, so envsetup keeps " + link + " as it is.")
		return nil
	case s.DryRun:
		s.Would("move " + link + " to " + link + ".bak, because the clone has its own menu.sh")
	default:
		if err := os.Rename(link, link+".bak"); err != nil {
			return err
		}
		s.Warn("Your config repo has its own menu.sh, so envsetup uses its choices.", "Your old choices are in "+link+".bak.")
	}
	if s.DryRun {
		s.Would("link " + link + " to " + target)
		return nil
	}
	if err := os.Symlink(target, link); err != nil {
		return err
	}
	s.Success("Linked " + link + " to " + target)
	return nil
}

func (s *Setup) listPulled(head string) {
	out, _ := output(s.Cmd("git", "-C", s.Clone, "diff", "-z", "--name-status", "--no-renames", head, "HEAD"), true)
	fields := strings.Split(out, "\x00")
	files := s.configRepoFiles()
	var added, changed, on []string
	for i := 0; i+1 < len(fields); i += 2 {
		switch file := fields[i+1]; fields[i] {
		case "A":
			added = append(added, file)
			if slices.Contains(files, file) {
				on = append(on, file)
			}
		case "M":
			changed = append(changed, file)
		}
	}
	if len(added) > 0 {
		s.Say("New files from the pull: " + strings.Join(added, ", ") + ".")
	}
	if len(on) > 0 {
		s.Say("These new files start on under Config repo: " + strings.Join(on, ", ") + ".")
	}
	if len(changed) > 0 {
		s.Say("Changed files from the pull: " + strings.Join(changed, ", ") + ".")
	}
}

func (s *Setup) configRepoFiles() []string {
	var files []string
	if isFile(filepath.Join(s.Clone, "config.sh")) {
		files = append(files, "config.sh")
	}
	for _, dir := range []string{"shell.d", "installers"} {
		entries, _ := os.ReadDir(filepath.Join(s.Clone, dir))
		for _, e := range entries {
			name := e.Name()
			shell := strings.HasSuffix(name, ".sh") || dir == "shell.d" && (strings.HasSuffix(name, ".bash") || strings.HasSuffix(name, ".zsh"))
			if shell && isFile(filepath.Join(s.Clone, dir, name)) {
				files = append(files, dir+"/"+name)
			}
		}
	}
	return files
}

func (s *Setup) configRepoItems() []ui.Option {
	var items []ui.Option
	for _, file := range s.configRepoFiles() {
		use := "New shells load " + file + "."
		switch {
		case file == "config.sh":
			use = "envsetup and new shells load config.sh."
		case strings.HasPrefix(file, "installers/"):
			use = "Run installers runs " + file + "."
		}
		items = append(items, ui.Option{Value: file, Preview: use + " Off skips it on every machine that uses the config repo."})
	}
	return append(items, ui.Option{Value: repoPush, Label: "Push after each commit",
		Preview: "After envsetup commits menu.sh, it pushes the commit (network). It saves this choice as " + repoPush + "."})
}

func (s *Setup) toggleConfigRepo() error {
	items := s.configRepoItems()
	on := itemValues(items, func(v string) bool {
		if v == repoPush {
			return s.Cfg.RepoPush == "1"
		}
		return !slices.Contains(s.Cfg.RepoSkip, v)
	})
	if s.DryRun {
		s.Note("Dry run: envsetup keeps your choices until you quit. It saves them nowhere.")
	}
	result, _ := s.UI.Toggle("Config repo", items, on)
	if slices.Equal(result, on) {
		return nil
	}
	skip := slices.Concat(itemValues(items, func(v string) bool { return v != repoPush && !slices.Contains(result, v) }),
		unlisted(s.Cfg.RepoSkip, items))
	push := "0"
	if slices.Contains(result, repoPush) {
		push = "1"
	}
	if !slices.Equal(skip, s.Cfg.RepoSkip) {
		if err := s.saveRepoSetting("ENVSETUP_CONFIG_REPO_SKIP", skip...); err != nil {
			return err
		}
	}
	if push != s.Cfg.RepoPush {
		if err := s.saveRepoSetting(repoPush, push); err != nil {
			return err
		}
	}
	s.LoadConfig(s.Cfg.Profile, s.Cfg.Mode)
	return nil
}

func (s *Setup) saveRepoSetting(name string, values ...string) error {
	if s.configSets(name) {
		s.Warn("envsetup saved nothing for " + name + ", because config.sh sets it. Change it with Edit config, under Config.")
		return nil
	}
	return s.SaveMenu(name, values...)
}

func (s *Setup) OfferMenuCommit(before []byte) error {
	repo := s.Clone
	if readlink(s.State+"/menu.sh") != repo+"/menu.sh" {
		return nil
	}
	if after, _ := os.ReadFile(s.MenuFile()); bytes.Equal(before, after) {
		return nil
	}
	if !s.DryRun {
		if out, _ := output(s.Cmd("git", "-C", repo, "status", "--porcelain", "--", "menu.sh"), true); out == "" {
			return nil
		}
	}
	return s.confirmedAs("Commit menu.sh in your config repo?", s.commitMenu)()
}

func (s *Setup) commitMenu() error {
	repo := s.Clone
	if s.DryRun {
		s.Would("commit menu.sh in " + repo)
		if s.Cfg.RepoPush == "1" {
			s.Would("push the commit")
		}
		return nil
	}
	if s.Run("git", "-C", repo, "add", "--", "menu.sh") != nil ||
		s.Run("git", "-C", repo, "commit", "-q", "-m", "Update the menu choices", "--", "menu.sh") != nil {
		s.Fail("Couldn't commit menu.sh in " + repo + ".")
		return ErrFailed
	}
	s.Success("Committed menu.sh in " + repo)
	if s.Cfg.RepoPush != "1" {
		return nil
	}
	if s.Run("git", "-C", repo, "push", "-q") != nil {
		s.Warn("Couldn't push "+repo+". The commit stays there.", "Push it yourself, or the next pull may fail.")
		return nil
	}
	s.Success("Pushed menu.sh from " + repo)
	return nil
}

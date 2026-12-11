package setup

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"

	"github.com/hunterdw0007/envsetup/internal/ui"
)

var gitRESpecial = regexp.MustCompile(`[\]\[\\.*^$+?(){}|]`)

func escapeGitRE(p string) string { return gitRESpecial.ReplaceAllString(p, `\$0`) }

func fileHasLine(file, line string) bool {
	data, err := os.ReadFile(file)
	return err == nil && hasLine(string(data), line)
}

func (s *Setup) Uninstall() error {
	s.UI.Print(ui.Heading, "Uninstall removes what envsetup added.",
		"That is its block in your shell startup files, the copy of its shell config,",
		"its git include and its saved choices.",
		"Uninstall also moves back any dotfiles that envsetup moved.",
		"The packages and tools that envsetup installed stay.")
	return s.confirmedAs("Remove envsetup from this machine?", s.uninstall)()
}

func (s *Setup) uninstall() error {
	state, gitconfig, key := s.State, s.GitFile, s.Home+"/.ssh/id_ed25519"
	failed := false
	var kept []string
	chshByUs := isFile(s.ChshMarker)
	keyByUs := isFile(s.SSHMarker)
	for _, rc := range []string{s.Home + "/.bashrc", s.Home + "/.zshrc"} {
		if !isFile(rc) || !fileHasLine(rc, RCBegin) {
			continue
		}
		if s.DryRun {
			s.Would("remove the envsetup block from " + rc)
		} else if RemoveRCBlock(rc, "") == nil {
			s.Success("Removed the envsetup block from " + rc)
		} else {
			s.Fail("Couldn't edit " + rc)
			failed = true
		}
	}

	if s.GitIncluded() {
		if s.DryRun {
			s.Would("remove the include of " + gitconfig + " from ~/.gitconfig")
		} else if s.Run("git", "config", "--global", "--unset-all", "include.path", "^"+escapeGitRE(gitconfig)+"$") == nil {
			s.Success("Removed envsetup's include from ~/.gitconfig")
		} else {
			s.Fail("Couldn't edit ~/.gitconfig")
			failed = true
		}
	}

	if keyByUs {
		if signing, _ := s.Output("git", "config", "--global", "user.signingkey"); signing == key+".pub" {
			if s.DryRun {
				s.Would("remove the settings that sign your commits with " + key + " from ~/.gitconfig")
			} else {
				signFailed := false
				for _, f := range []string{"gpg.format", "user.signingkey", "commit.gpgsign"} {
					if err := s.Run("git", "config", "--global", "--unset-all", f); err != nil && exitCode(err) != 5 {
						signFailed = true
					}
				}
				if signFailed {
					s.Fail("Couldn't remove the settings that sign your commits from ~/.gitconfig")
					failed = true
				} else {
					s.Success("Removed the settings that sign your commits with " + key)
				}
			}
		}
	}

	if s.xdgRestore() != nil {
		failed = true
	}

	for _, f := range []string{gitconfig, gitconfig + ".tmp", state + "/profile", state + "/mode", s.Installed, s.ChshMarker, s.SSHMarker, s.Data,
		s.CacheDir() + "/kube-context", s.CacheDir() + "/fetchAll.log"} {
		if !statOK(f) {
			continue
		}
		if s.DryRun {
			s.Would("delete " + f)
		} else {
			_ = os.RemoveAll(f)
		}
	}
	cfg, menu := state+"/config.sh", state+"/menu.sh"
	if isDir(s.Clone) {
		if yes, cancelled := s.UI.Confirm("Keep "+s.Clone+"? It is the clone of your own config repo.", false); yes || cancelled {
			kept = s.keepAnswer(kept, "your config repo: "+s.Clone)
		} else if s.DryRun {
			s.Would("delete " + s.Clone)
		} else if !s.copyOutOfClone(cfg) || !s.copyOutOfClone(menu) {
			failed = true
		} else {
			_ = os.RemoveAll(s.Clone)
		}
	}
	if isLink(menu) && !isFile(menu) {
		if s.DryRun {
			s.Would("delete the link " + menu)
		} else {
			_ = os.Remove(menu)
		}
	}
	if isFile(cfg) || isLink(cfg) {
		if yes, cancelled := s.UI.Confirm("Keep your own config ("+cfg+")?", false); yes || cancelled {
			kept = s.keepAnswer(kept, "your config: "+cfg)
		} else if s.DryRun {
			s.Would("delete " + cfg)
		} else {
			_ = os.Remove(cfg)
		}
	}
	if isFile(menu) {
		if yes, cancelled := s.UI.Confirm("Keep menu.sh ("+menu+")? It holds the choices that you made in the menu.", false); yes || cancelled {
			kept = s.keepAnswer(kept, "your menu choices: "+menu)
		} else if s.DryRun {
			s.Would("delete " + menu)
		} else {
			_ = os.Remove(menu)
		}
	}
	if isDir(s.ShellD) {
		if entries, _ := os.ReadDir(s.ShellD); len(entries) > 0 {
			if yes, cancelled := s.UI.Confirm("Keep "+s.ShellD+"? It holds your own shell files.", false); yes || cancelled {
				kept = s.keepAnswer(kept, "your shell files: "+s.ShellD)
			} else if s.DryRun {
				s.Would("delete " + s.ShellD)
			} else {
				_ = os.RemoveAll(s.ShellD)
			}
		} else if s.DryRun {
			s.Would("delete the empty " + s.ShellD)
		} else {
			rmdir(s.ShellD, true)
		}
	}
	if keyByUs && statOK(key) {
		if yes, cancelled := s.UI.Confirm("Keep ~/.ssh/id_ed25519? It is this machine's SSH key.", false); yes || cancelled {
			kept = s.keepAnswer(kept, "your SSH key: "+key)
		} else if s.DryRun {
			s.Would("delete " + key + " and " + key + ".pub")
		} else {
			_ = os.Remove(key)
			_ = os.Remove(key + ".pub")
			rmdir(s.Home+"/.ssh", false)
		}
	}
	if !s.DryRun {
		for _, d := range []string{state, filepath.Dir(s.Installed), s.CacheDir()} {
			rmdir(d, false)
		}
	}

	if strings.HasSuffix(os.Getenv("SHELL"), "/zsh") && chshByUs {
		if yes, cancelled := s.UI.Confirm("Keep zsh as your login shell?", false); yes || cancelled {
			kept = s.keepAnswer(kept, "zsh as your login shell")
		} else if s.DryRun {
			s.Would("change your login shell back to bash (chsh)")
		} else {
			bash, _ := exec.LookPath("bash")
			if s.Run("chsh", "-s", bash) != nil {
				s.Fail("Couldn't change your login shell")
				failed = true
			}
		}
	}

	if statOK(state + "/config.sh.bak") {
		kept = append(kept, "your old config: "+state+"/config.sh.bak")
	}
	if statOK(menu + ".bak") {
		kept = append(kept, "your old menu choices: "+menu+".bak")
	}
	if isDir(s.Home + "/.oh-my-zsh") {
		kept = append(kept, "oh-my-zsh: remove it with uninstall_oh_my_zsh")
	}
	lines := []string{"Left in place:",
		"- the packages and tools that envsetup installed. They may be older than envsetup, so remove them yourself.",
		"- your git user.name and user.email"}
	for _, k := range kept {
		lines = append(lines, "- "+k)
	}
	s.Say(lines...)
	if failed {
		return ErrFailed
	}
	return nil
}

func (s *Setup) copyOutOfClone(link string) bool {
	target, _ := os.Readlink(link)
	if !isLink(link) || !strings.HasPrefix(target, s.Clone+"/") || !isFile(target) ||
		s.Run("cp", "--remove-destination", target, link) == nil {
		return true
	}
	s.Fail("Couldn't copy " + link + " out of " + s.Clone + ", so uninstall keeps the clone")
	return false
}

func rmdir(dir string, loud bool) {
	if err := syscall.Rmdir(dir); err != nil && loud {
		os.Stderr.WriteString("rmdir: failed to remove '" + dir + "': " + err.Error() + "\n")
	}
}

func (s *Setup) keepAnswer(kept []string, what string) []string {
	if s.planning {
		return kept
	}
	return append(kept, what)
}

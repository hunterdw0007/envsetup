package setup

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/hunterdw0007/envsetup/internal/ui"
)

func (s *Setup) SyncConfigRepo() error {
	return s.syncConfigRepo(configRepoURL(os.Getenv("ENVSETUP_CONFIG_REPO")))
}

func (s *Setup) syncConfigRepo(url string) error {
	repo, link := s.Clone, s.State+"/config.sh"
	cloned := false
	switch {
	case isDir(repo + "/.git"):
		origin, _ := output(s.Cmd("git", "-C", repo, "remote", "get-url", "origin"), true)
		if url != "" && url != origin {
			from := origin
			if from == "" {
				from = "an unknown URL"
			}
			s.Warn("ENVSETUP_CONFIG_REPO is " + url + ", but " + repo + " comes from " + from + ". envsetup keeps using " + repo + ".")
		}
		if exists(link) && readlink(link) != repo+"/config.sh" {
			return nil
		}
		if s.DryRun {
			s.Would("ask to pull " + repo)
		} else if yes, _ := s.UI.Confirm("Pull your config repo ("+repo+") before the menu opens?", false); yes {
			head, _ := output(s.Cmd("git", "-C", repo, "rev-parse", "HEAD"), true)
			if s.Run("git", "-C", repo, "pull", "-q", "--ff-only") != nil {
				s.Warn("Couldn't pull " + repo + ". Commit and push your edits there, or undo them. envsetup uses the config.sh that it has.")
			} else {
				s.listPulled(head)
			}
		}
	case url != "":
		if s.DryRun {
			s.Would("clone " + url + " into " + repo)
			s.Would("link " + link + " to " + repo + "/config.sh")
			return s.linkRepoMenu(true)
		}
		if s.Run("git", "clone", "-q", "--", url, repo) != nil {
			s.Warn("Couldn't clone " + url + ". Check the URL, then try again. envsetup goes on without your repo.")
			return s.unlinkGoneMenu()
		}
		s.Success("Cloned " + url + " into " + repo)
		cloned = true
	default:
		return s.unlinkGoneMenu()
	}
	if err := s.linkRepoConfig(); err != nil {
		return err
	}
	return s.linkRepoMenu(cloned)
}

func (s *Setup) linkRepoConfig() error {
	repo, link := s.Clone, s.State+"/config.sh"
	if !isFile(repo + "/config.sh") {
		s.Warn(repo + " has no config.sh, so envsetup links none.")
		return nil
	}
	if readlink(link) == repo+"/config.sh" {
		return nil
	}
	if exists(link) {
		yes, cancelled := s.UI.Confirm("Keep your own "+link+"? No moves it to "+link+".bak and links "+repo+"/config.sh instead.", false)
		if yes || cancelled {
			return nil
		}
		if exists(link + ".bak") {
			s.Warn(link + ".bak already exists, so envsetup keeps " + link + " as it is.")
			return nil
		}
		if err := os.Rename(link, link+".bak"); err != nil {
			return err
		}
		s.Success("Moved your old config.sh to " + link + ".bak")
	}
	if s.DryRun {
		s.Would("link " + link + " to " + repo + "/config.sh")
		return nil
	}
	if err := os.Remove(link); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := os.Symlink(repo+"/config.sh", link); err != nil {
		return err
	}
	s.Success("Linked " + link + " to " + repo + "/config.sh")
	return nil
}

var shortRepo = regexp.MustCompile(`^[^/:.]+/[^/:]+$`)

func configRepoURL(url string) string {
	if url == "" {
		return ""
	}
	if !strings.Contains(url, "/") && !strings.Contains(url, ":") {
		url = "github.com/" + url + "/envsetup-config"
	}
	if shortRepo.MatchString(url) {
		url = "github.com/" + url
	}
	if !strings.Contains(url, ":") && !strings.HasPrefix(url, "/") {
		url = "https://" + url
	}
	return url
}

func readlink(p string) string {
	t, _ := os.Readlink(p)
	return t
}

func (s *Setup) renamed() ([]string, error) {
	c := s.Cmd("bash", "-c", `source "$ENVSETUP_ROOT/lib/common.sh" && source "$ENVSETUP_ROOT/lib/config.sh" &&
printf '%s\0' "${ENVSETUP_RENAMED[@]}"`)
	c.Stdout = nil
	out, err := c.Output()
	if err != nil {
		return nil, err
	}
	var items []string
	for _, item := range strings.Split(string(out), "\x00") {
		if item != "" {
			items = append(items, item)
		}
	}
	return items, nil
}

func (s *Setup) MigrateConfig() error {
	file := s.UserConfig
	if !isFile(file) {
		return nil
	}
	items, err := s.renamed()
	if err != nil {
		return err
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	var found []string
	list := ""
	for _, item := range items {
		old, new, _ := strings.Cut(item, "=")
		if hasWord(string(data), old) {
			found = append(found, item)
			list += " " + old + " → " + new
		}
	}
	if len(found) == 0 {
		return nil
	}
	if s.DryRun {
		s.Would("ask to rename these settings in " + s.State + "/config.sh:" + list)
		return nil
	}
	if yes, _ := s.UI.Confirm("Some settings in "+file+" have a new name:"+list+". Rename them in "+file+"?", true); !yes {
		s.Warn("envsetup keeps " + file + " as it is and reads the old names. The next run asks again.")
		return nil
	}
	if err := writeThrough(file, renameWords(string(data), found)); err != nil {
		return err
	}
	s.Success("Renamed the settings in " + file + ":" + list)
	s.warnConfigRepo()
	return nil
}

var words = regexp.MustCompile(`[A-Za-z0-9_]+|[^A-Za-z0-9_]+`)

func hasWord(text, name string) bool {
	for _, tok := range words.FindAllString(text, -1) {
		if tok == name {
			return true
		}
	}
	return false
}

func renameWords(text string, items []string) string {
	return words.ReplaceAllStringFunc(text, func(tok string) string {
		for _, item := range items {
			if old, new, _ := strings.Cut(item, "="); tok == old {
				tok = new
			}
		}
		return tok
	})
}

func writeThrough(file, text string) error {
	f, err := os.OpenFile(file, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o666)
	if err != nil {
		return err
	}
	if _, err := f.WriteString(text); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func (s *Setup) warnConfigRepo() {
	if isLink(s.UserConfig) {
		s.Warn("This config.sh is in your config repo. Commit and push your edits there, or a later pull fails.")
	}
}

func isLink(p string) bool {
	fi, err := os.Lstat(p)
	return err == nil && fi.Mode()&fs.ModeSymlink != 0
}

func (s *Setup) EditConfig() error {
	file := s.UserConfig
	if _, err := os.Stat(file); err != nil && isLink(file) {
		s.Warn(file + " linked to a file that is gone. Edit config replaces the link with a new config.sh.")
		if err := os.Remove(file); err != nil {
			return err
		}
	}
	if !isFile(file) {
		if err := os.MkdirAll(filepath.Dir(file), 0o777); err != nil {
			return err
		}
		if err := copyFile(s.Root+"/config.example.sh", file); err != nil {
			return err
		}
	}
	s.warnConfigRepo()
	before := s.SettingsOf(file)
	args := editorArgs(os.Getenv("EDITOR"), HasCmd("nano"))
	args = append(args, file)
	if err := s.Run(args[0], args[1:]...); err != nil {
		return err
	}
	if !s.checkConfig(file, file+" has an error. Run envsetup config, or select Edit config under Config, to fix it:", "bash") {
		return ErrFailed
	}
	s.showChanges(before, s.SettingsOf(file))
	return nil
}

func editorArgs(editor string, nano bool) []string {
	switch {
	case editor != "":
		line, _, _ := strings.Cut(editor, "\n")
		return strings.Fields(line)
	case nano:
		return []string{"nano"}
	}
	return []string{"vi"}
}

func copyFile(src, dst string) error {
	fi, err := os.Stat(src)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, fi.Mode().Perm())
}

func (s *Setup) PasteConfig() error {
	text, ok := s.UI.Write("Paste your settings or shell code.")
	if !ok {
		return s.pasteCancelled()
	}
	choice, ok := s.UI.Choose("Where does the text go?",
		ui.Option{Value: "settings", Desc: "the end of config.sh"},
		ui.Option{Value: "shell", Desc: "a new file in shell.d, next to config.sh"})
	if !ok {
		return s.pasteCancelled()
	}
	if choice == "shell" {
		return s.addShellFile(text)
	}
	return s.addConfig(text)
}

func (s *Setup) pasteCancelled() error {
	s.Say("Nothing saved.")
	return ErrCancelled
}

func cleanText(text string) string {
	return strings.ReplaceAll(strings.TrimRight(text, "\n"), "\r", "")
}

func blank(text string) bool { return strings.Trim(text, " \t\n\v\f\r") == "" }

var shellFileName = regexp.MustCompile(`^[[:alnum:]_][[:alnum:]._-]*$`)

func (s *Setup) addShellFile(text string) error {
	text = cleanText(text)
	if blank(text) {
		s.Warn("The text is empty, so envsetup saved nothing.")
		return nil
	}
	add := s.Tmp + "/add.sh"
	if err := os.WriteFile(add, []byte(text+"\n"), 0o666); err != nil {
		return err
	}
	name, ok := s.UI.Input("aliases.sh", "File name. New bash and zsh shells load .sh files. Only bash loads .bash, and only zsh loads .zsh.")
	if !ok || name == "" {
		return s.pasteCancelled()
	}
	if !shellFileName.MatchString(name) {
		s.Warn(`"` + name + `" is not a file name, so envsetup saved nothing. Use letters, digits, dots, dashes and underscores.`)
		return nil
	}
	if !strings.HasSuffix(name, ".sh") && !strings.HasSuffix(name, ".bash") && !strings.HasSuffix(name, ".zsh") {
		name += ".sh"
	}
	var shells []string
	if !strings.HasSuffix(name, ".zsh") {
		shells = append(shells, "bash")
	}
	if !strings.HasSuffix(name, ".bash") && HasCmd("zsh") {
		shells = append(shells, "zsh")
	}
	if len(shells) == 0 {
		s.Warn("zsh is not installed, so envsetup cannot check " + name + ".")
	}
	for _, sh := range shells {
		if !s.checkConfig(add, "The text has an error in "+sh+", so envsetup saved nothing:", sh) {
			return ErrFailed
		}
		if s.DryRun {
			continue
		}
		opt := "-c"
		if sh == "zsh" {
			opt = "-fc"
		}
		c := s.Cmd(sh, opt, `. "$1" >/dev/null 2>&1; echo envsetup-ok`, "sh", add)
		c.Stdin, c.Stdout, c.Stderr = nil, nil, nil
		if out, _ := c.Output(); strings.TrimRight(string(out), "\n") != "envsetup-ok" {
			s.Fail("The text stops before its end in "+sh+", for example at an exit.",
				"Every new shell would then close. So envsetup saved nothing.")
			return ErrFailed
		}
	}
	if s.DryRun && !s.planning {
		s.Warn("A dry run does not run the text. It checks only the syntax.",
			"A real run also checks that the text runs to its end.")
	}
	file := s.ShellD + "/" + name
	if exists(file) {
		if s.DryRun {
			s.Would("ask to replace " + file)
			return nil
		}
		if yes, _ := s.UI.Confirm("Replace "+name+"?", true); !yes {
			s.Say("envsetup kept the old " + name + " and saved nothing.")
			return nil
		}
	}
	if s.DryRun {
		s.Would("save the text as " + file)
		return nil
	}
	if err := os.MkdirAll(s.ShellD, 0o777); err != nil {
		return err
	}
	if err := os.Remove(file); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := os.WriteFile(file, []byte(text+"\n"), 0o666); err != nil {
		return err
	}
	s.Success("Saved " + file + ". New interactive shells load it.")
	return nil
}

func (s *Setup) AddConfig(file string) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	return s.addConfig(string(data))
}

func (s *Setup) addConfig(text string) error {
	text = cleanText(text)
	if blank(text) {
		s.Warn("The text is empty, so envsetup saved nothing.")
		return nil
	}
	add, newFile := s.Tmp+"/add.sh", s.Tmp+"/config.new"
	if err := os.WriteFile(add, []byte(text+"\n"), 0o666); err != nil {
		return err
	}
	if !s.checkConfig(add, "The text has an error, so envsetup saved nothing:", "bash") {
		return ErrFailed
	}
	var old []byte
	if isFile(s.UserConfig) {
		if !s.checkConfig(s.UserConfig, "config.sh already has an error, so envsetup saved nothing. Run envsetup config, or select Edit config under Config, to fix it:", "bash") {
			return ErrFailed
		}
		var err error
		if old, err = os.ReadFile(s.UserConfig); err != nil {
			return err
		}
	}
	content := string(old)
	if content != "" && !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	content += text + "\n"
	if err := os.WriteFile(newFile, []byte(content), 0o666); err != nil {
		return err
	}
	if !s.checkConfig(newFile, "config.sh with the text at its end has an error, so envsetup saved nothing:", "bash") {
		return ErrFailed
	}
	if s.DryRun {
		s.Would("add the text to the end of config.sh")
		if !s.planning {
			s.Warn("A dry run does not run the text. It checks only the syntax.",
				"A real run also checks that config.sh runs to its end.", "Then it shows the changed settings.")
		}
		return nil
	}
	before := s.SettingsOf(s.UserConfig)
	after := s.SettingsOf(newFile)
	if after == "" {
		s.Fail("config.sh with the text would stop before its end, for example at an exit.",
			"A new shell would then close. So envsetup saved nothing.")
		return ErrFailed
	}
	if err := os.MkdirAll(filepath.Dir(s.UserConfig), 0o777); err != nil {
		return err
	}
	if err := writeThrough(s.UserConfig, content); err != nil {
		return err
	}
	s.Success("Added the text to the end of " + s.UserConfig)
	s.showChanges(before, after)
	s.warnConfigRepo()
	return nil
}

func (s *Setup) checkConfig(file, msg, shell string) bool {
	c := s.Cmd(shell, "-n", file)
	c.Stdout, c.Stderr = nil, nil
	out, err := c.CombinedOutput()
	if err == nil {
		return true
	}
	s.Fail(msg, syntaxError(strings.TrimRight(string(out), "\n"), file))
	return false
}

func syntaxError(err, file string) string {
	err = strings.ReplaceAll(err, file+": ", "")
	return strings.ReplaceAll(err, file+":", "line ")
}

var settingLabels = []string{"Packages", "Extras", "Skip", "Shell", "XDG ninja", "Git config", "Git skip", "Installer dirs", "Config repo skip", "Config repo push"}

func (s *Setup) showChanges(before, after string) {
	if after == "" {
		s.Warn("config.sh stops before its end, for example at an exit. So envsetup cannot show the changed settings.")
		return
	}
	lines := changes(before, after)
	if len(lines) == 0 {
		s.Say("No ENVSETUP_* setting changed.")
	}
	for _, line := range lines {
		s.Say(line)
	}
}

func changes(before, after string) []string {
	set := func(text string) map[string]bool {
		m := map[string]bool{}
		for _, line := range strings.Split(text, "\n") {
			if line != "" {
				m[line] = true
			}
		}
		return m
	}
	old, new := set(before), set(after)
	var out []string
	for _, label := range settingLabels {
		diff := ""
		for _, line := range strings.Split(after, "\n") {
			if v, ok := strings.CutPrefix(line, label+"|"); ok && !old[line] {
				diff += " +" + v
			}
		}
		for _, line := range strings.Split(before, "\n") {
			if v, ok := strings.CutPrefix(line, label+"|"); ok && !new[line] {
				diff += " -" + v
			}
		}
		if diff != "" {
			out = append(out, label+":"+diff)
		}
	}
	return out
}

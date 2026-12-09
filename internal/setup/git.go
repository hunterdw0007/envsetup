package setup

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

func gitKeySet(entries []string, key string) bool {
	for _, kv := range entries {
		k, _, _ := strings.Cut(kv, "=")
		if strings.ToLower(k) == strings.ToLower(key) {
			return true
		}
	}
	return false
}

func (s *Setup) gitGlobal(key string, quiet bool) string {
	out, _ := output(s.Cmd("git", "config", "--global", "--includes", key), quiet)
	return out
}

func (s *Setup) gitUnset(key string) bool {
	return !gitKeySet(s.Cfg.GitConfig, key) && s.gitGlobal(key, true) == ""
}

func (s *Setup) ConfigureGit() error {
	generated := s.GitFile
	entries := slices.DeleteFunc(slices.Clone(s.Cfg.GitConfig), func(kv string) bool {
		key, _, _ := strings.Cut(kv, "=")
		return gitKeySet(s.Cfg.GitSkip, key)
	})
	if s.DryRun {
		n := strconv.Itoa(len(entries))
		if s.GitIncluded() {
			s.Would("rewrite " + generated + " (" + n + " git settings)")
		} else {
			s.Would("write " + n + " git settings to " + generated + " and include it from ~/.gitconfig")
		}
		for _, key := range []string{"name", "email"} {
			if s.gitUnset("user." + key) {
				s.Would("ask for your git user." + key)
			}
		}
		return nil
	}

	if err := os.MkdirAll(filepath.Dir(generated), 0o777); err != nil {
		return err
	}
	tmp := generated + ".tmp"
	if err := os.WriteFile(tmp, []byte("# envsetup generates this file from git/gitconfig and config.sh. It overwrites any edits.\n"), 0o666); err != nil {
		return err
	}
	for _, kv := range entries {
		key, value, ok := strings.Cut(kv, "=")
		if !ok {
			value = kv
		}
		if err := s.Run("git", "config", "--file", tmp, "--add", key, value); err != nil {
			return err
		}
	}
	if err := os.Rename(tmp, generated); err != nil {
		return err
	}
	if s.GitIncluded() {
		s.Success("Updated " + generated)
	} else {
		if err := s.Run("git", "config", "--global", "--add", "include.path", generated); err != nil {
			return err
		}
		s.Success("Included " + generated + " in $HOME/.gitconfig")
	}

	hint := map[string]string{"name": "Your name", "email": "you@example.com"}
	for _, key := range []string{"name", "email"} {
		if s.gitGlobal("user."+key, true) != "" {
			continue
		}
		value, ok := s.UI.Input(hint[key], "")
		switch {
		case !ok || strings.TrimSpace(value) == "":
			s.Warn("Skipped user." + key + ". git needs it before your first commit: git config --global user." + key + " ...")
		case key == "email" && !strings.Contains(value, "@"):
			s.Warn(`Skipped user.email: "` + value + `" is not an email address`)
		default:
			if err := s.Run("git", "config", "--global", "user."+key, value); err != nil {
				return err
			}
		}
	}
	return nil
}

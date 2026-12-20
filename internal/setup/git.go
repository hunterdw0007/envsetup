package setup

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

func gitKey(key string) string {
	first, last := strings.Index(key, "."), strings.LastIndex(key, ".")
	if first < 0 {
		return strings.ToLower(key)
	}
	return strings.ToLower(key[:first]) + key[first:last] + strings.ToLower(key[last:])
}

func gitKeySet(entries []string, key string) bool {
	for _, kv := range entries {
		k, _, _ := strings.Cut(kv, "=")
		if gitKey(k) == gitKey(key) {
			return true
		}
	}
	return false
}

func gitMultiValued(key string) bool {
	k := gitKey(key)
	return k == "credential.helper" || strings.HasPrefix(k, "url.") && strings.HasSuffix(k, ".insteadof") ||
		strings.HasPrefix(k, "remote.") && strings.HasSuffix(k, ".fetch")
}

type gitMark int

const (
	gitNew gitMark = iota
	gitSame
	gitAdds
	gitOverrides
)

func gitCompare(mine map[string][]string, key, value string) (gitMark, string) {
	old, set := mine[gitKey(key)]
	switch {
	case !set:
		return gitNew, ""
	case slices.Contains(old, value):
		return gitSame, ""
	case gitMultiValued(key):
		return gitAdds, strings.Join(old, ", ")
	}
	return gitOverrides, strings.Join(old, ", ")
}

func (s *Setup) gitGlobal(key string, quiet bool) string {
	out, _ := output(s.Cmd("git", "config", "--global", "--includes", key), quiet)
	return out
}

func (s *Setup) gitUnset(key string) bool {
	return !gitKeySet(s.Cfg.GitConfig, key) && s.gitGlobal(key, true) == ""
}

const gitShown = 5

func (s *Setup) gitMine() map[string][]string {
	out, _ := output(s.Cmd("git", "config", "--global", "--includes", "--show-origin", "--list"), true)
	mine := map[string][]string{}
	for _, line := range splitLines(out) {
		origin, kv, _ := strings.Cut(line, "\t")
		if origin == "file:"+s.GitFile {
			continue
		}
		key, value, _ := strings.Cut(kv, "=")
		mine[gitKey(key)] = append(mine[gitKey(key)], value)
	}
	return mine
}

func (s *Setup) listGitSettings(entries []string) {
	mine := s.gitMine()
	shown, hidden := 0, 0
	for _, kv := range entries {
		key, value, _ := strings.Cut(kv, "=")
		mark, old := gitCompare(mine, key, value)
		switch {
		case mark == gitOverrides:
			s.Warn("    ~ " + key + ": " + old + " → " + value + " (overrides your ~/.gitconfig)")
		case mark == gitAdds:
			s.Warn("    + " + key + " = " + value + " (adds to " + old + " in your ~/.gitconfig)")
		case shown == gitShown:
			hidden++
		case mark == gitSame:
			s.Note("    = " + key + " = " + value + " (the same in your ~/.gitconfig)")
			shown++
		default:
			s.Note("    + " + key + " = " + value)
			shown++
		}
	}
	if hidden > 0 {
		s.Note("    +" + strconv.Itoa(hidden) + " more")
	}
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
			s.Would("rewrite " + generated + " (" + n + " git settings):")
		} else {
			s.Would("write " + n + " git settings to " + generated + " and include it from ~/.gitconfig:")
		}
		s.listGitSettings(entries)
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

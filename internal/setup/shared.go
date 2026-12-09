package setup

import (
	"errors"
	"io"
	"os"
	"strings"
)

func RemoveRCBlock(file, replacement string) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	var out, held strings.Builder
	inside := false
	for _, line := range splitLines(string(data)) {
		switch {
		case line == RCBegin:
			held.Reset()
			held.WriteString(line + "\n")
			inside = true
		case inside:
			held.WriteString(line + "\n")
			if line == RCEnd {
				inside = false
				held.Reset()
				out.WriteString(replacement)
			}
		default:
			out.WriteString(line + "\n")
		}
	}
	if inside {
		out.WriteString(held.String())
	}
	f, err := os.OpenFile(file, os.O_WRONLY|os.O_TRUNC, 0)
	if err != nil {
		return err
	}
	if _, err := f.WriteString(out.String()); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func splitLines(text string) []string {
	if text == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(text, "\n"), "\n")
}

func (s *Setup) GitIncluded() bool {
	out, _ := output(s.Cmd("git", "config", "--global", "--get-all", "include.path"), true)
	for _, line := range splitLines(out) {
		if line == s.GitFile {
			return true
		}
	}
	return false
}

func (s *Setup) PkgManager() string {
	out, _ := s.libOutput("envsetup::pkg_manager")
	return out
}

func (s *Setup) PkgName(manager, pkg string) string {
	out, _ := s.libOutput("envsetup::pkg_name", manager, pkg)
	return out
}

func (s *Setup) PkgInstall(manager string, pkgs ...string) error {
	var stderr strings.Builder
	c := s.Lib("envsetup::pkg_install", append([]string{manager}, pkgs...)...)
	c.Stderr = io.MultiWriter(os.Stderr, &stderr)
	err := c.Run()
	if _, failed, found := strings.Cut(stderr.String(), "Couldn't install: "); err != nil && found {
		failed, _, _ = strings.Cut(failed, "\n")
		return errors.Join(errors.New("Couldn't install: "+failed), err)
	}
	return err
}

func (s *Setup) Pin(name string) (string, error) {
	return output(s.Lib("envsetup::pin", name), true)
}

func (s *Setup) InstalledVersion(name string) string {
	out, _ := s.libOutput("envsetup::installed_version", name)
	return out
}

func (s *Setup) libOutput(fn string, args ...string) (string, error) {
	return output(s.Lib(fn, args...), false)
}

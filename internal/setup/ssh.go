package setup

import (
	"os"
	"strings"
)

func (s *Setup) gitSigns() bool {
	return s.gitGlobal("user.signingkey", false)+s.gitGlobal("commit.gpgsign", false) != ""
}

func hostname() string {
	if h, ok := os.LookupEnv("HOSTNAME"); ok {
		return h
	}
	h, _ := os.Hostname()
	return h
}

func (s *Setup) SetUpSSHKey() error {
	key := s.Home + "/.ssh/id_ed25519"
	const url = "https://github.com/settings/keys"
	user, err := s.Output("id", "-un")
	if err != nil {
		return err
	}
	comment := user + "@" + hostname()
	if _, err := os.Stat(key); err == nil {
		s.Warn("An SSH key already exists: " + key)
		return nil
	}
	if !HasCmd("ssh-keygen") {
		s.Fail("This machine has no ssh-keygen. Install openssh-client. Then run Set up SSH key again.")
		return ErrFailed
	}
	if s.DryRun {
		s.Would("create the SSH key " + key + " (" + comment + ")")
		s.Would("let ssh-keygen ask for a passphrase")
		if HasCmd("gh") {
			s.Would("ask to add it to your GitHub account with gh")
		} else {
			s.Would("show the public key, to add at " + url)
		}
		if !s.gitSigns() {
			s.Would("ask to sign your git commits with it")
			if HasCmd("gh") {
				s.Would("add it to your GitHub account as a signing key with gh, if you say yes to both questions")
			} else {
				s.Would("show where to add it as a signing key, if you say yes to signing: " + url)
			}
		}
		return nil
	}

	if !isDir(s.Home + "/.ssh") {
		if err := os.Mkdir(s.Home+"/.ssh", 0o700); err != nil {
			return err
		}
		if err := os.Chmod(s.Home+"/.ssh", 0o700); err != nil {
			return err
		}
	}
	if err := s.Run("ssh-keygen", "-t", "ed25519", "-C", comment, "-f", key); err != nil {
		return err
	}
	if err := makeMarker(s.SSHMarker); err != nil {
		return err
	}
	s.Success("Created the SSH key " + key)

	useGH := false
	if HasCmd("gh") {
		useGH, _ = s.UI.Confirm("Add the key to your GitHub account with gh?", false)
	}
	if useGH && s.Run("gh", "ssh-key", "add", key+".pub", "--title", comment) == nil {
		s.Success("Added the key to your GitHub account")
	} else {
		pub, _ := os.ReadFile(key + ".pub")
		s.Say("Add this public key at "+url+":", strings.TrimRight(string(pub), "\n"))
		s.nextSteps = append(s.nextSteps, "Add your SSH key to GitHub at "+url+".")
	}

	if s.gitSigns() {
		s.Warn("git already has signing settings, so envsetup leaves them as they are.")
		return nil
	}
	if yes, _ := s.UI.Confirm("Sign your git commits with this key?", false); !yes {
		return nil
	}
	for _, kv := range [][2]string{{"gpg.format", "ssh"}, {"user.signingkey", key + ".pub"}, {"commit.gpgsign", "true"}} {
		if err := s.Run("git", "config", "--global", kv[0], kv[1]); err != nil {
			return err
		}
	}
	s.Success("git now signs your commits with " + key)
	if useGH && s.Run("gh", "ssh-key", "add", key+".pub", "--type", "signing", "--title", comment+" signing") == nil {
		s.Success("Added the key to your GitHub account as a signing key")
	} else {
		s.Warn(`Add the public key as a signing key at ` + url + ` (key type "Signing Key")`)
		s.nextSteps = append(s.nextSteps, "Add your SSH key to GitHub as a signing key at "+url+".")
	}
	return nil
}

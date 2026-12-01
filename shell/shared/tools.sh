# shellcheck shell=bash

_envsetup_sh=bash
[[ -n "${ZSH_VERSION:-}" ]] && _envsetup_sh=zsh

if command -v direnv >/dev/null; then eval "$(direnv hook "$_envsetup_sh")"; fi
if command -v zoxide >/dev/null; then eval "$(zoxide init "$_envsetup_sh")"; fi
if command -v mise >/dev/null; then eval "$(mise activate "$_envsetup_sh")"; fi

if command -v fzf >/dev/null && [[ -t 0 ]]; then
	if _envsetup_f=$(fzf "--$_envsetup_sh" 2>/dev/null); then
		eval "$_envsetup_f"
	else
		for _envsetup_f in /usr/share/doc/fzf/examples /usr/share/fzf/shell /usr/share/fzf; do
			if [[ -f "$_envsetup_f/key-bindings.$_envsetup_sh" ]]; then
				# shellcheck source=/dev/null # a file from the distro
				source "$_envsetup_f/key-bindings.$_envsetup_sh"
				break
			fi
		done
	fi
fi

if ! command -v fd >/dev/null && command -v fdfind >/dev/null; then alias fd=fdfind; fi

unset _envsetup_sh _envsetup_f

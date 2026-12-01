# shellcheck shell=bash

export XDG_CACHE_HOME="${XDG_CACHE_HOME:-$HOME/.cache}"
export XDG_CONFIG_HOME="${XDG_CONFIG_HOME:-$HOME/.config}"
export XDG_DATA_HOME="${XDG_DATA_HOME:-$HOME/.local/share}"
export XDG_STATE_HOME="${XDG_STATE_HOME:-$HOME/.local/state}"
if [[ -z "${EDITOR:-}" ]] && command -v vim >/dev/null; then export EDITOR=vim; fi

for _envsetup_bat in bat batcat; do
	[[ -z "${MANPAGER:-}" ]] || break
	[[ "$(command -v "$_envsetup_bat")" == /* ]] || continue
	export MANPAGER="sh -c 'sed -u -e \"s/\\x1B\[[0-9;]*m//g; s/.\\x08//g\" | $_envsetup_bat -p -lman'"
	break
done
unset _envsetup_bat

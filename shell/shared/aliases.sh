# shellcheck shell=bash

alias ls='ls --color=auto'
alias la='ls -a'
alias ll='ls -alh'

alias ..='cd ..'
alias ...='cd ../..'
alias ....='cd ../../..'

for _envsetup_bat in bat batcat; do
	[[ "$(command -v "$_envsetup_bat")" == /* ]] || continue
	[[ "$_envsetup_bat" == batcat ]] && alias bat=batcat
	# shellcheck disable=SC2139 # this expands now on purpose, to the name that exists
	alias cat="$_envsetup_bat" less="$_envsetup_bat --paging=always"
	break
done
unset _envsetup_bat

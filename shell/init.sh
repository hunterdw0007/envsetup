#!/usr/bin/env bash

[[ -n "${ENVSETUP_ROOT:-}" ]] || return 0

# shellcheck source=shell/state.sh
source "$ENVSETUP_ROOT/shell/state.sh"
ENVSETUP_PROFILE="" ENVSETUP_MODE=full
[[ -f "$ENVSETUP_STATE/profile" ]] && ENVSETUP_PROFILE="$(<"$ENVSETUP_STATE/profile")"
[[ "$ENVSETUP_PROFILE" == work && -f "$ENVSETUP_STATE/mode" ]] && ENVSETUP_MODE="$(<"$ENVSETUP_STATE/mode")"

# shellcheck source=shell/shared/exports.sh
[[ "$ENVSETUP_MODE" == lite ]] || source "$ENVSETUP_ROOT/shell/shared/exports.sh"
# shellcheck source=/dev/null # lib/xdg.sh generates this file
[[ -f "$ENVSETUP_STATE/xdg.sh" ]] && source "$ENVSETUP_STATE/xdg.sh"

if [[ $- == *i* ]]; then
	_envsetup_files=(ps1 aliases tools envsetup functions)
	for _envsetup_f in "${_envsetup_files[@]}"; do
		# shellcheck disable=SC1090 # the path is known only at runtime
		source "$ENVSETUP_ROOT/shell/shared/$_envsetup_f.sh"
	done
	if [[ -n "$ENVSETUP_PROFILE" ]]; then
		for _envsetup_f in "$ENVSETUP_ROOT/shell/profiles/$ENVSETUP_PROFILE"/*.sh; do
			# shellcheck disable=SC1090
			[[ -f "$_envsetup_f" ]] && source "$_envsetup_f"
		done
	fi
fi
# shellcheck source=/dev/null # envsetup writes this file
[[ -f "$ENVSETUP_STATE/menu.sh" ]] && source "$ENVSETUP_STATE/menu.sh"
if [[ -f "$ENVSETUP_STATE/config.sh" ]] && ! [[ " ${ENVSETUP_CONFIG_REPO_SKIP[*]:-} " == *" config.sh "* &&
	"$ENVSETUP_STATE/config.sh" -ef "$ENVSETUP_STATE/repo/config.sh" ]]; then
	# shellcheck source=/dev/null # the user's own file
	source "$ENVSETUP_STATE/config.sh"
fi

if [[ $- == *i* ]]; then
	for _envsetup_d in "$ENVSETUP_STATE/repo/shell.d" "$ENVSETUP_STATE/shell.d"; do
		[[ -d "$_envsetup_d" ]] || continue
		_envsetup_ext=bash
		if [[ -n "${ZSH_VERSION:-}" ]]; then
			_envsetup_ext=zsh
			eval '_envsetup_files=("$_envsetup_d"/*(N))'
		else
			_envsetup_files=("$_envsetup_d"/*)
		fi
		for _envsetup_f in "${_envsetup_files[@]}"; do
			if [[ -f "$_envsetup_f" && ("$_envsetup_f" == *.sh || "$_envsetup_f" == *."$_envsetup_ext") &&
				" ${ENVSETUP_CONFIG_REPO_SKIP[*]:-} " != *" ${_envsetup_f#"$ENVSETUP_STATE/repo/"} "* ]]; then
				# shellcheck disable=SC1090 # the user's own files
				source "$_envsetup_f"
			fi
		done
	done
fi

unset _envsetup_files _envsetup_f _envsetup_ext _envsetup_d

#!/usr/bin/env bash
# shellcheck disable=SC2034 # internal/setup/config.go and the user's config read the ENVSETUP_* variables

ENVSETUP_USER_CONFIG="$ENVSETUP_STATE/config.sh"
ENVSETUP_MENU_CONFIG="${ENVSETUP_MENU_CONFIG:-$ENVSETUP_STATE/menu.sh}"
ENVSETUP_CONFIG_CLONE="$ENVSETUP_STATE/repo"
ENVSETUP_REPO_CONFIG="${ENVSETUP_REPO_CONFIG:-$ENVSETUP_CONFIG_CLONE/config.sh}"
ENVSETUP_RENAMED=()

envsetup::load_config() {
	ENVSETUP_PROFILE=$1
	ENVSETUP_MODE=$2

	readarray -t ENVSETUP_PACKAGES < <(envsetup::profile_packages)
	readarray -t ENVSETUP_GIT_CONFIG < <(git config --file "$ENVSETUP_ROOT/git/gitconfig" --list)
	ENVSETUP_INSTALLER_DIRS=("$ENVSETUP_ROOT/installers/common" "$ENVSETUP_ROOT/installers/$ENVSETUP_PROFILE")
	if [[ -d "$ENVSETUP_CONFIG_CLONE/installers" ]]; then
		ENVSETUP_INSTALLER_DIRS+=("$ENVSETUP_CONFIG_CLONE/installers")
	fi
	ENVSETUP_EXTRAS=()
	ENVSETUP_SKIP=()
	ENVSETUP_GIT_SKIP=()
	ENVSETUP_SHELL=bash
	ENVSETUP_XDG_NINJA=0
	ENVSETUP_CONFIG_REPO_SKIP=()
	ENVSETUP_CONFIG_REPO_PUSH=0

	if [[ -f "$ENVSETUP_MENU_CONFIG" ]]; then
		# shellcheck source=/dev/null # envsetup writes this file
		source "$ENVSETUP_MENU_CONFIG"
	fi
	[[ -f "$ENVSETUP_USER_CONFIG" ]] || return 0
	if envsetup::repo_skipped config.sh && [[ "$ENVSETUP_USER_CONFIG" -ef "$ENVSETUP_REPO_CONFIG" ]]; then
		return 0
	fi
	local _envsetup_opts=$- _envsetup_err='' _envsetup_line='' _envsetup_trap
	if ! _envsetup_err=$("$BASH" -n "$ENVSETUP_USER_CONFIG" 2>&1); then
		_envsetup_err=${_envsetup_err%%$'\n'*}
		_envsetup_err="${_envsetup_err#"$ENVSETUP_USER_CONFIG: "}"
	else
		_envsetup_err=
	fi
	_envsetup_trap=$(trap -p ERR)
	local _envsetup_item _envsetup_old
	local -A _envsetup_before=()
	for _envsetup_item in "${ENVSETUP_RENAMED[@]}"; do
		_envsetup_old=${_envsetup_item%%=*}
		envsetup::copy_var "${_envsetup_item#*=}" "$_envsetup_old"
		_envsetup_before[$_envsetup_old]=$(declare -p "$_envsetup_old" 2>/dev/null)
	done
	trap 'if [[ ${BASH_SOURCE[0]} == "$ENVSETUP_USER_CONFIG" ]]; then _envsetup_line=${_envsetup_line:-$LINENO}; fi' ERR
	set +eu
	# shellcheck source=/dev/null # the user's own file
	source "$ENVSETUP_USER_CONFIG"
	trap - ERR
	eval "$_envsetup_trap"
	if [[ $_envsetup_opts == *e* ]]; then set -e; fi
	if [[ $_envsetup_opts == *u* ]]; then set -u; fi
	for _envsetup_item in "${ENVSETUP_RENAMED[@]}"; do
		_envsetup_old=${_envsetup_item%%=*}
		if [[ "$(declare -p "$_envsetup_old" 2>/dev/null)" != "${_envsetup_before[$_envsetup_old]}" ]]; then
			envsetup::copy_var "$_envsetup_old" "${_envsetup_item#*=}"
		fi
	done
	if [[ -n "$_envsetup_err" ]]; then
		envsetup::config_warning "$ENVSETUP_USER_CONFIG did not load completely ($_envsetup_err). envsetup uses the settings before the error."
	elif [[ -n "$_envsetup_line" ]]; then
		envsetup::config_warning "In $ENVSETUP_USER_CONFIG, the command on line $_envsetup_line failed. envsetup continues with the other settings."
	fi
}

envsetup::profile_packages() {
	grep -hvE '^\s*(#|$)' "$ENVSETUP_ROOT/packages/common.txt" "$ENVSETUP_ROOT/packages/$ENVSETUP_PROFILE.txt" 2>/dev/null
}

envsetup::copy_var() {
	local -n _envsetup_from=$1 _envsetup_to=$2
	unset _envsetup_to
	if [[ "$(declare -p "$1" 2>/dev/null)" =~ ^declare\ -[a-zA-Z]*a ]]; then
		_envsetup_to=("${_envsetup_from[@]}")
	elif [[ -v "$1" ]]; then
		# shellcheck disable=SC2178 # this branch copies a plain value, and the branch above copies an array
		_envsetup_to=$_envsetup_from
	fi
}

envsetup::config_warning() {
	if [[ "$1" != "${ENVSETUP_CONFIG_WARNED:-}" ]]; then
		ENVSETUP_CONFIG_WARNED=$1
		printf '%s\n' "$1" >&2
	fi
}

envsetup::lite() { [[ "$ENVSETUP_PROFILE" == work && "$ENVSETUP_MODE" == lite ]]; }

envsetup::skipped() {
	[[ " ${ENVSETUP_SKIP[*]:-} " == *" $1 "* ]]
}

envsetup::repo_skipped() {
	[[ " ${ENVSETUP_CONFIG_REPO_SKIP[*]:-} " == *" $1 "* ]]
}

envsetup::resolved_packages() {
	local pkg
	local -A seen=()
	for pkg in "${ENVSETUP_PACKAGES[@]}"; do
		[[ -z "$pkg" || -n "${seen[$pkg]:-}" ]] && continue
		seen[$pkg]=1
		envsetup::skipped "$pkg" || echo "$pkg"
	done
}

envsetup::resolved_installers() {
	local dir script name scripts=()
	local -A seen=()
	for dir in "${ENVSETUP_INSTALLER_DIRS[@]}"; do
		scripts+=("$dir"/*.sh)
	done
	for name in "${ENVSETUP_EXTRAS[@]}"; do
		script=$ENVSETUP_ROOT/installers/extras/$name.sh
		if [[ -f "$script" ]]; then
			scripts+=("$script")
		else
			echo "ENVSETUP_EXTRAS: no installer for \"$name\" (see installers/extras/)" >&2
		fi
	done
	for script in "${scripts[@]}"; do
		[[ -f "$script" && -z "${seen[$script]:-}" ]] || continue
		seen[$script]=1
		envsetup::repo_skipped "${script#"$ENVSETUP_CONFIG_CLONE/"}" && continue
		name=${script##*/}
		envsetup::skipped "${name%.sh}" || echo "$script"
	done
}

ENVSETUP_SETTINGS=(Packages:PACKAGES Extras:EXTRAS Skip:SKIP Shell:SHELL "XDG ninja:XDG_NINJA"
	"Git config:GIT_CONFIG" "Git skip:GIT_SKIP" "Installer dirs:INSTALLER_DIRS"
	"Config repo skip:CONFIG_REPO_SKIP" "Config repo push:CONFIG_REPO_PUSH")

envsetup::settings_of() {
	(
		ENVSETUP_USER_CONFIG=$1
		envsetup::load_config "${ENVSETUP_PROFILE:-}" "${ENVSETUP_MODE:-full}" >/dev/null 2>&1
		for setting in "${ENVSETUP_SETTINGS[@]}"; do
			var="ENVSETUP_${setting#*:}[@]"
			for value in "${!var}"; do printf '%s|%s\n' "${setting%%:*}" "$value"; done
		done
	) || true
}

# shellcheck shell=bash
#
#
if [[ -z "${ENVSETUP_STATE:-}" || "${ENVSETUP_STATE_HOME:-}" != "$HOME" ]]; then
	if [[ "${XDG_CONFIG_HOME:-}" == /* ]]; then
		ENVSETUP_STATE=$XDG_CONFIG_HOME/envsetup
	else
		ENVSETUP_STATE=$HOME/.config/envsetup
	fi
	if [[ ! -d "$ENVSETUP_STATE" && -d "$HOME/.config/envsetup" ]]; then ENVSETUP_STATE=$HOME/.config/envsetup; fi
	ENVSETUP_STATE_HOME=$HOME
fi

#!/usr/bin/env bash

echo "gum $*" >>"$SMOKE_LOG"
pop() {
	head -n 1 "$1" 2>/dev/null
	tail -n +2 "$1" >"$1.tmp" 2>/dev/null
	mv "$1.tmp" "$1"
}
case $1 in
choose)
	answer=$(pop "$SMOKE_CHOICES")
	if [[ -z $answer || $answer == ESC ]]; then exit 1; fi
	if [[ $answer == SIG* ]]; then kill -s "${answer#SIG}" 0; fi
	echo "$answer"
	;;
confirm)
	answer=$(pop "$SMOKE_CONFIRMS")
	if [[ $answer == ESC ]]; then exit 130; fi
	[[ $answer == yes ]]
	;;
input)
	if [[ ${SMOKE_INPUT-unset} == ESC ]]; then exit 1; fi
	if [[ ${SMOKE_INPUT-unset} != unset ]]; then
		echo "$SMOKE_INPUT"
	elif [[ $* == *@* ]]; then
		echo smoke@example.com
	else
		echo "Smoke Test"
	fi
	;;
write)
	if [[ ${SMOKE_WRITE-ESC} == ESC ]]; then exit 1; fi
	printf '%s\n' "$SMOKE_WRITE"
	;;
pager) printf '%s\n' "${@:2}" ;;
style) echo "${*: -1}" ;;
esac

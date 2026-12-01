# shellcheck shell=bash

resetNode() {
	if [[ ! -f Chart.yaml ]]; then
		echo "resetNode: $PWD has no Chart.yaml, so it is not a helm chart. Nothing was deleted." >&2
		return 1
	fi
	rm -rfv charts/ Chart.lock
	helm dependency build
}

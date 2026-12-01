#!/usr/bin/env bash
#
#
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
images=("$@")
if ((${#images[@]} == 0)); then
	images=(
		ubuntu:26.04 ubuntu:24.04 ubuntu:22.04 debian:13 linuxmintd/mint22-amd64
		fedora:latest almalinux:9 rockylinux/rockylinux:9 amazonlinux:2023
		archlinux:latest
		opensuse/tumbleweed opensuse/leap:16.0 alpine:latest
	)
fi
out=${DISTROS_OUT:-$PWD/distros-report/$(date +%Y%m%d-%H%M%S)}
mkdir -p "$out"
read -ra docker_args <<<"${DISTROS_DOCKER_ARGS:-}"
prehook=()
[[ -n "${DISTROS_PREHOOK:-}" ]] && prehook=(-v "$(realpath "$DISTROS_PREHOOK"):/prehook.sh:ro")
bin=${ENVSETUP_BIN:-}
if [[ -z "$bin" ]]; then
	build=$(mktemp -d)
	trap 'rm -rf "$build"' EXIT
	bin=$build/envsetup
	(cd "$root" && CGO_ENABLED=0 go build -trimpath -o "$bin" ./cmd/envsetup)
fi
bin=$(realpath "$bin")

run_one() {
	local image=$1 slug=${1//[\/:]/-} rc=0 err
	mkdir -p "$out/$slug"
	rm -f "$out/$slug/summary.tsv" "$out/$slug/host.tsv" "$out/$slug/container.log"
	for try in 1 2 3; do
		docker image inspect "$image" >/dev/null 2>&1 || docker pull -q "$image" >"$out/$slug/pull.log" 2>&1 && break
		((try < 3)) && sleep 30
	done
	if ! docker image inspect "$image" >/dev/null 2>&1; then
		err=$(tail -n 1 "$out/$slug/pull.log")
		[[ "$err" =~ https?://[^\ ]{60,} ]] && err=${err//"${BASH_REMATCH[0]}"/<url>}
		printf '%s\tcontainer\tWARN\tcouldn'"'"'t pull the image, so nothing ran: %s\n' "$slug" "${err:0:200}" >"$out/$slug/host.tsv"
		echo "skipped  $image (pull failed)"
		return
	fi
	echo "started  $image"
	timeout "${DISTROS_TIMEOUT:-3600}" docker run --rm -t "${docker_args[@]}" "${prehook[@]}" \
		-e "DISTRO_SLUG=$slug" -e "DISTROS_SKIP=${DISTROS_SKIP:-}" \
		-v "$root:/src:ro" -v "$out:/report" -v "$bin:/envsetup-bin/envsetup:ro" \
		"$image" sh /src/tests/distros/inside.sh >"$out/$slug/container.log" 2>&1 || rc=$?
	if [[ ! -s "$out/$slug/summary.tsv" ]]; then
		printf '%s\tcontainer\tFAIL\texited %s before any test ran; see %s/container.log\n' \
			"$slug" "$rc" "$slug" >>"$out/$slug/host.tsv"
	elif ((rc)); then
		printf '%s\tcontainer\tFAIL\texited %s; see %s/container.log\n' "$slug" "$rc" "$slug" >>"$out/$slug/host.tsv"
	fi
	echo "finished $image"
}

pids=() bad=0
for image in "${images[@]}"; do
	while (($(jobs -rp | wc -l) >= ${JOBS:-3})); do wait -n || true; done
	run_one "$image" &
	pids+=("$!")
done
for pid in "${pids[@]}"; do wait "$pid" || bad=1; done

cols=(bootstrap home work-full work-lite)
rows() { cat "$out/$1/summary.tsv" "$out/$1/host.tsv" 2>/dev/null || true; }
in_col() { [[ "$1" == "$2" || "$1" == "$2: "* || ("$1" == container && "$2" == bootstrap) ]]; }
fail_row() {
	printf '%s\t%s\tFAIL\t%s; see %s/container.log\n' "$1" "$2" "$3" "$1" >>"$out/$1/host.tsv" || bad=1
}

ran=0
for image in "${images[@]}"; do
	slug=${image//[\/:]/-}
	[[ -e "$out/$slug/container.log" ]] && ran=1
	if [[ -e "$out/$slug/summary.tsv" && ! -r "$out/$slug/summary.tsv" ]]; then
		fail_row "$slug" container "couldn't read summary.tsv"
	elif [[ -z "$(rows "$slug")" ]]; then
		fail_row "$slug" container "no results"
	elif [[ -e "$out/$slug/container.log" && "$(rows "$slug")" != *$'\tFAIL\t'* ]]; then
		for col in "${cols[@]}"; do
			while IFS=$'\t' read -r _ phase _; do
				in_col "$phase" "$col" && continue 2
			done < <(rows "$slug")
			fail_row "$slug" "$col" "no result"
		done
	fi
done

icon() { case $1 in PASS) echo "✅" ;; WARN) echo "⚠️" ;; FAIL) echo "❌" ;; *) echo "–" ;; esac }
{
	echo "# envsetup on other distros"
	echo
	echo "Commit \`$(git -C "$root" rev-parse --short HEAD)\`, $(date -u '+%Y-%m-%d %H:%M UTC'). Logs are next to this file."
	echo
	printf '| distro |'
	printf ' %s |' "${cols[@]}"
	printf '\n|---|'
	printf -- '---|%.0s' "${cols[@]}"
	echo
	for image in "${images[@]}"; do
		slug=${image//[\/:]/-}
		printf "| \`%s\` |" "$image"
		for col in "${cols[@]}"; do
			worst=
			while IFS=$'\t' read -r _ phase status _; do
				in_col "$phase" "$col" || continue
				case "$status:$worst" in FAIL:* | WARN:PASS | WARN: | PASS:) worst=$status ;; esac
			done < <(rows "$slug")
			printf ' %s |' "$(icon "$worst")"
		done
		echo
	done
	echo
	echo "## Problems"
	echo
	found=0
	for image in "${images[@]}"; do
		slug=${image//[\/:]/-}
		while IFS=$'\t' read -r _ phase status detail; do
			[[ "$status" == PASS ]] && continue
			echo "- \`$image\` **$phase** ($status): $detail"
			found=1
		done < <(rows "$slug")
	done
	if ((! ran)); then
		echo "- No image ran, so this run tested nothing. See each pull.log."
		found=1
	fi
	if ((bad)); then
		echo "- run.sh hit an error, so some results may be missing or old. See the output of run.sh."
		found=1
	fi
	((found)) || echo "None."
} >"$out/report.md"

echo
cat "$out/report.md"
echo
echo "Report: $out/report.md"
if ((bad || ! ran)); then exit 1; fi
all=$(for image in "${images[@]}"; do rows "${image//[\/:]/-}"; done)
[[ "$all" != *$'\tFAIL\t'* ]]

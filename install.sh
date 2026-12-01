#!/usr/bin/env bash
#
#
set -euo pipefail

if [[ "$OSTYPE" == darwin* ]]; then
	cat >&2 <<'EOF'
envsetup supports Linux only.
v0.3.0 is the last release that supports macOS.
To install v0.3.0, run:

  curl -fsSL https://raw.githubusercontent.com/hunterdw0007/envsetup/v0.3.0/install.sh | ENVSETUP_VERSION=v0.3.0 bash

To uninstall envsetup, run:

  curl -fsSL https://raw.githubusercontent.com/hunterdw0007/envsetup/v0.3.0/install.sh | ENVSETUP_VERSION=v0.3.0 bash -s -- --uninstall
EOF
	exit 1
fi

REPO_URL="${ENVSETUP_REPO_URL:-https://github.com/hunterdw0007/envsetup.git}"
ENVSETUP_VERSION="${ENVSETUP_VERSION:-latest}"

envsetup::require_git() {
	command -v git &>/dev/null && return 0

	local pm cmd as='' how='To install git, run:'
	for pm in brew apt-get dnf zypper pacman apk nix-env; do
		if command -v "$pm" &>/dev/null; then break; fi
		pm=
	done
	if [[ -n "$pm" && "$pm" != brew && "$pm" != nix-env ]] && ((EUID != 0)); then
		if command -v sudo &>/dev/null; then
			as='sudo '
		elif command -v doas &>/dev/null; then
			as='doas '
		else
			how='As root, run:'
		fi
	fi
	case $pm in
	brew) cmd='brew install git' ;;
	apt-get) cmd="${as}apt-get update && ${as}apt-get install git" ;;
	dnf | zypper) cmd="$as$pm install git" ;;
	pacman) cmd="${as}pacman -Syu git" ;;
	apk) cmd="${as}apk add git" ;;
	nix-env) cmd="nix-env -f '<nixpkgs>' -iA git" ;;
	esac

	echo "envsetup needs git, but this machine has no git." >&2
	if [[ -n "$pm" ]]; then
		printf 'This machine has %s. %s\n\n  %s\n\n' "$pm" "$how" "$cmd" >&2
	else
		echo "Download git from https://git-scm.com/downloads." >&2
	fi
	echo "Then run the curl command again." >&2
	exit 1
}

envsetup::git_local() {
	GIT_CONFIG_GLOBAL=/dev/null git -C "$download" "$@"
}

envsetup::releases() {
	local tag
	while read -r tag; do
		if [[ "$tag" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then echo "$tag"; fi
	done < <(envsetup::git_local tag --list 'v*' --sort=-v:refname)
}

envsetup::use_version() {
	local ref=$1 releases target
	if [[ "$ref" == latest ]]; then
		read -r ref < <(envsetup::releases) || true
		if [[ -z "$ref" ]]; then
			ref=$(envsetup::git_local symbolic-ref -q --short refs/remotes/origin/HEAD || true)
			ref=${ref#origin/}
		fi
		if [[ -z "$ref" ]]; then
			echo "envsetup has no releases and no default branch yet. Using the checked-out commit."
			return 0
		fi
	fi
	if [[ "$ref" =~ ^[0-9]+\.[0-9]+\.[0-9]+ ]]; then ref=v$ref; fi

	if envsetup::git_local show-ref -q --verify "refs/tags/$ref"; then
		target=refs/tags/$ref
	elif envsetup::git_local show-ref -q --verify "refs/remotes/origin/$ref"; then
		target=origin/$ref
	elif envsetup::git_local rev-parse -q --verify "$ref^{commit}" >/dev/null; then
		target=$ref
	else
		echo "envsetup has no release, branch or commit called \"$1\"." >&2
		releases=$(envsetup::releases)
		if [[ -n "$releases" ]]; then
			printf 'Releases, newest first:\n  %s\n' "${releases//$'\n'/$'\n'  }" >&2
		fi
		exit 1
	fi
	envsetup::git_local checkout -q --detach "$target"
}

envsetup::fetch() {
	local rc=0
	if command -v curl &>/dev/null; then
		curl -fsSL -o "$2" "$1" || rc=$?
	elif command -v wget &>/dev/null; then
		wget -qO "$2" "$1" || rc=$?
	else
		echo "envsetup needs curl or wget to download its release. Install one, then run the curl command again." >&2
		exit 1
	fi
	if ((rc != 0)); then
		echo "envsetup could not download $1. Check the network, then run the curl command again." >&2
		exit 1
	fi
}

envsetup::download_release() {
	local tag=$1 arch base name sum file want='' got
	case $(uname -m) in
	x86_64 | amd64) arch=amd64 ;;
	aarch64 | arm64) arch=arm64 ;;
	*)
		echo "envsetup has release binaries for amd64 and arm64 only. This machine is $(uname -m), so setup.sh builds envsetup with Go." >&2
		return 0
		;;
	esac
	base=${ENVSETUP_DOWNLOAD_URL:-}
	if [[ -z "$base" ]]; then
		if [[ "$REPO_URL" =~ ^(https://github\.com/|git@github\.com:|ssh://git@github\.com/)([^/]+)/([^/]+)$ ]]; then
			base=https://github.com/${BASH_REMATCH[2]}/${BASH_REMATCH[3]%.git}/releases/download
		else
			echo "envsetup cannot tell where $REPO_URL keeps its release binaries." >&2
			echo "Set ENVSETUP_DOWNLOAD_URL to the URL that holds <tag>/envsetup-linux-$arch, then run the curl command again." >&2
			exit 1
		fi
	fi
	name=envsetup-linux-$arch
	mkdir -p "$download/bin"
	envsetup::fetch "$base/$tag/$name" "$download/bin/envsetup"
	envsetup::fetch "$base/$tag/SHA256SUMS" "$download/bin/SHA256SUMS"
	while read -r sum file; do
		if [[ "${file#\*}" == "$name" ]]; then want=$sum; fi
	done <"$download/bin/SHA256SUMS"
	got=$(sha256sum "$download/bin/envsetup")
	got=${got%% *}
	if [[ -z "$want" || "$got" != "$want" ]]; then
		echo "The download of $name for $tag does not match its sha256 in SHA256SUMS, so envsetup does not run it." >&2
		echo "Run the curl command again. If it fails again, report it at https://github.com/hunterdw0007/envsetup/issues." >&2
		exit 1
	fi
	chmod +x "$download/bin/envsetup"
	export ENVSETUP_BIN=$download/bin/envsetup
}

envsetup::require_git

download=$(mktemp -d)
trap 'rm -rf "$download"' EXIT
trap 'exit 130' INT TERM HUP
git clone -q "$REPO_URL" "$download"
envsetup::use_version "$ENVSETUP_VERSION"
echo "Downloaded envsetup $(envsetup::git_local describe --tags --always) to $download. envsetup deletes this folder when setup ends."

if [[ -z "${ENVSETUP_BIN:-}" && -d "$download/cmd/envsetup" ]]; then
	while read -r tag; do
		if [[ "$tag" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
			envsetup::download_release "$tag"
			break
		fi
	done < <(envsetup::git_local tag --points-at HEAD)
fi

"$download/setup.sh" "$@" </dev/tty

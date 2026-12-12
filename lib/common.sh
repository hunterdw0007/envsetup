#!/usr/bin/env bash
# shellcheck disable=SC2034 # the other lib files use the ENVSETUP_* constants

# shellcheck source=shell/state.sh
source "$ENVSETUP_ROOT/shell/state.sh"
ENVSETUP_RC_BEGIN="# >>> envsetup >>>"
ENVSETUP_RC_END="# <<< envsetup <<<"
ENVSETUP_CHSH_MARKER="$ENVSETUP_STATE/chsh"
ENVSETUP_SSH_KEY_MARKER="$ENVSETUP_STATE/ssh-key"
ENVSETUP_SHELL_D="$ENVSETUP_STATE/shell.d"
ENVSETUP_DATA=$HOME/.local/share/envsetup
if [[ "${XDG_DATA_HOME:-}" == /* ]]; then ENVSETUP_DATA=$XDG_DATA_HOME/envsetup; fi

envsetup::has_cmd() { command -v "$1" &>/dev/null; }

envsetup::as_root() {
	if ((EUID == 0)); then
		"$@"
	elif envsetup::has_cmd sudo; then
		sudo "$@"
	elif envsetup::has_cmd doas; then
		doas "$@"
	else
		echo "This command needs root, but this machine has no sudo or doas: $*" >&2
		return 1
	fi
}

envsetup::os_release() {
	local key value
	[[ -r /etc/os-release ]] || return 0
	while IFS='=' read -r key value; do
		if [[ "$key" == "$1" ]]; then
			value=${value#[\"\']}
			echo "${value%[\"\']}"
			return 0
		fi
	done </etc/os-release
}

envsetup::arch() {
	case $HOSTTYPE in
	x86_64) echo amd64 ;;
	aarch64) echo arm64 ;;
	*) echo "$HOSTTYPE" ;;
	esac
}

envsetup::immutable() {
	local mnt opts root="" usr=""
	[[ -r /proc/mounts ]] || return 1
	while read -r _ mnt _ opts _; do
		case $mnt in
		/) root=$opts ;;
		/usr) usr=$opts ;;
		esac
	done </proc/mounts
	[[ ",${usr:-$root}," == *,ro,* ]]
}

envsetup::pin() {
	local name version sums
	while read -r name version sums; do
		[[ "$name" == "$1" && -n "$version" ]] || continue
		if [[ -z "${2:-}" ]]; then
			echo "$version"
			return 0
		elif [[ " $sums " =~ \ "$2"=([0-9a-f]{64})\  ]]; then
			echo "${BASH_REMATCH[1]}"
			return 0
		fi
		echo "installers/versions.txt has no checksum of $1 for $2." >&2
		return 1
	done <"$ENVSETUP_ROOT/installers/versions.txt"
	echo "installers/versions.txt has no version of $1." >&2
	return 1
}

ENVSETUP_INSTALLED=$HOME/.local/state/envsetup/installed
if [[ "${XDG_STATE_HOME:-}" == /* ]]; then ENVSETUP_INSTALLED=$XDG_STATE_HOME/envsetup/installed; fi

envsetup::installed_version() {
	local name version
	[[ -r "$ENVSETUP_INSTALLED" ]] || return 0
	while read -r name version; do
		if [[ "$name" == "$1" ]]; then
			echo "$version"
			return 0
		fi
	done <"$ENVSETUP_INSTALLED"
}

envsetup::up_to_date() {
	local had
	envsetup::has_cmd "$2" || return 1
	had=$(envsetup::installed_version "$1")
	[[ -z "$had" || "$had" == "$(envsetup::pin "$1")" ]]
}

envsetup::record_installed() {
	local name version lines=()
	if [[ -f "$ENVSETUP_INSTALLED" ]]; then
		while read -r name version; do
			if [[ "$name" != "$1" ]]; then lines+=("$name $version"); fi
		done <"$ENVSETUP_INSTALLED"
	fi
	version=$(envsetup::pin "$1")
	mkdir -p "${ENVSETUP_INSTALLED%/*}"
	printf '%s\n' "${lines[@]}" "$1 $version" >"$ENVSETUP_INSTALLED"
}

envsetup::release_sha256() {
	local hash file sums
	sums=$(curl -fsSL "$1") || return 1
	while read -r hash file; do
		file=${file#\*}
		file=${file#./}
		if [[ "$file" == "$2" || (-z "$file" && "$hash" =~ ^[0-9a-f]{64}$) ]]; then
			echo "$hash"
			return 0
		fi
	done <<<"$sums"
	echo "No checksum for $2 in $1" >&2
	return 1
}

envsetup::install_release() (
	url=$1 sha=$2 tmp=$(mktemp -d)
	shift 2
	trap 'rm -rf "$tmp"' EXIT
	file=$tmp/download-${url##*/}
	curl -fsSL -o "$file" "$url"
	if ! echo "$sha  $file" | sha256sum -c >/dev/null 2>&1; then
		echo "${url##*/} does not match its published checksum. envsetup does not install it." >&2
		exit 1
	fi
	case $file in
	*.tar.gz) tar -xzf "$file" -C "$tmp" ;;
	*.zip) unzip -q "$file" -d "$tmp" ;;
	*) mv "$file" "$tmp/$1" ;;
	esac
	for member; do
		envsetup::as_root install -m 0755 "$tmp/$member" "/usr/local/bin/${member##*/}"
	done
)

envsetup::gpg_verify() (
	file=$1 sig=$2 key=$3 fpr=$4 tmp=$(mktemp -d) body=false status=
	trap 'rm -rf "$tmp"' EXIT
	while IFS= read -r line; do
		[[ $line == -----END* ]] && break
		if $body; then
			[[ $line == =* ]] || printf '%s\n' "$line"
		elif [[ -z ${line//[[:space:]]/} ]]; then
			body=true
		fi
	done <"$key" | base64 -d >"$tmp/key.gpg"
	if envsetup::has_cmd gpgv; then
		status=$(gpgv --keyring "$tmp/key.gpg" --status-fd 1 "$sig" "$file" 2>/dev/null) || true
	elif envsetup::has_cmd gpg; then
		status=$(gpg --homedir "$tmp" --no-default-keyring --keyring "$tmp/key.gpg" --batch \
			--status-fd 1 --verify "$sig" "$file" 2>/dev/null) || true
	else
		echo "envsetup needs gpgv or gpg to check the signature of ${file##*/}. Install gnupg." >&2
		exit 1
	fi
	if [[ $'\n'"$status" != *$'\n[GNUPG:] VALIDSIG '"$fpr "* ]]; then
		echo "${file##*/} has no valid signature by $fpr. envsetup does not install it." >&2
		exit 1
	fi
)

envsetup::pkg_managers() {
	local cmd cmds=(brew apt-get dnf zypper pacman apk nix-env)
	if envsetup::immutable; then cmds=(brew nix-env); fi
	for cmd in "${cmds[@]}"; do
		if envsetup::has_cmd "$cmd"; then echo "${cmd%-*}"; fi
	done
}

envsetup::pkg_manager() {
	local managers
	managers=$(envsetup::pkg_managers)
	if [[ -n "$managers" ]]; then
		echo "${managers%%$'\n'*}"
		return 0
	fi
	if envsetup::immutable; then
		echo "/usr is read-only on this system (Silverblue, Bazzite, SteamOS, MicroOS, ...). So the system's package manager cannot install anything. Install Homebrew (https://brew.sh), then run envsetup again." >&2
	fi
}

envsetup::pkg_name() {
	local -A col=([apt]=1 [dnf]=2 [zypper]=3 [pacman]=4 [apk]=5 [brew]=6 [nix]=7)
	local fields=() name=$2
	if [[ "$2" == ?*:* && -n "${col[${2%%:*}]:-}" ]]; then
		if [[ "${2%%:*}" == "$1" ]]; then echo "${2#*:}"; fi
		return 0
	fi
	while read -ra fields; do
		if [[ "${fields[0]:-}" == "$2" ]]; then
			name=${fields[${col[$1]:-0}]:-=}
			break
		fi
	done <"$ENVSETUP_ROOT/packages/names.txt"
	case $name in
	-) ;;
	=) echo "$2" ;;
	*) echo "$name" ;;
	esac
}

envsetup::fetch() {
	if envsetup::has_cmd curl; then curl -fsSL -o "$2" "$1"; else wget -qO "$2" "$1"; fi
}

envsetup::pkg_install() {
	local manager=$1 pkg name i prefix="" failed=() install=() pkgs=() names=()
	shift
	(($#)) || return 0
	case "$manager" in
	brew) install=(brew install) ;;
	apt)
		if [[ ! -e "${ENVSETUP_TMP:-}/apt-updated" ]]; then
			envsetup::as_root apt-get update || echo "apt-get update reported errors. Installing anyway." >&2
			if [[ -n "${ENVSETUP_TMP:-}" ]]; then : >"$ENVSETUP_TMP/apt-updated"; fi
		fi
		install=(envsetup::as_root env DEBIAN_FRONTEND=noninteractive apt-get install -y)
		;;
	dnf) install=(envsetup::as_root dnf install -y) ;;
	zypper) install=(envsetup::as_root zypper --non-interactive install) ;;
	pacman)
		compgen -G '/var/lib/pacman/sync/*.db' >/dev/null || envsetup::as_root pacman -Syu --noconfirm
		install=(envsetup::as_root pacman -S --noconfirm --needed)
		;;
	apk) install=(envsetup::as_root apk add) ;;
	nix)
		if nix profile list &>/dev/null; then
			install=(nix profile install) prefix='nixpkgs#'
		else
			install=(nix-env -f '<nixpkgs>' -iA)
		fi
		;;
	*)
		echo "No supported package manager found." >&2
		return 1
		;;
	esac
	for pkg; do
		name=$(envsetup::pkg_name "$manager" "$pkg")
		if [[ -z "$name" && "$pkg" == ?*:* && "${pkg%%:*}" != "$manager" ]]; then
			echo "Skipping $pkg: envsetup installs it only with ${pkg%%:*}." >&2
		elif [[ -z "$name" ]]; then
			echo "Skipping $pkg: $manager needs no package for it." >&2
		else
			pkgs+=("$pkg") names+=("$prefix$name")
		fi
	done
	((${#names[@]})) || return 0
	"${install[@]}" "${names[@]}" && return 0
	echo "Installing them one at a time instead..." >&2
	for i in "${!names[@]}"; do
		"${install[@]}" "${names[i]}" || failed+=("${pkgs[i]}")
	done
	((${#failed[@]} == 0)) && return 0
	echo "Couldn't install: ${failed[*]}" >&2
	if [[ -n "${ENVSETUP_TMP:-}" ]]; then echo "${failed[*]}" >"$ENVSETUP_TMP/pkg-failed"; fi
	return 1
}

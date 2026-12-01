#!/usr/bin/env bash
set -euo pipefail

source "$ENVSETUP_ROOT/lib/common.sh"

envsetup::has_cmd docker && exit 0

manager="$(envsetup::pkg_manager)"
id="$(envsetup::os_release ID)"
case $manager in
apt) pkgs=(docker.io) ;;
dnf)
	case $id in
	fedora) pkgs=(moby-engine) ;;
	amzn) pkgs=(docker) ;;
	*)
		repo=centos
		[[ "$id" == rhel ]] && repo=rhel
		envsetup::as_root rpm --import "$ENVSETUP_ROOT/installers/home/docker.asc"
		# shellcheck disable=SC2016 # dnf, not bash, expands $basearch and $releasever
		printf '[docker-ce-stable]\nname=Docker CE Stable - $basearch\nbaseurl=https://download.docker.com/linux/%s/$releasever/$basearch/stable\nenabled=1\ngpgcheck=1\n' "$repo" |
			envsetup::as_root tee /etc/yum.repos.d/docker-ce.repo >/dev/null
		pkgs=(docker-ce docker-ce-cli containerd.io)
		;;
	esac
	;;
zypper | pacman | apk) pkgs=(docker) ;;
*)
	echo "Not installing Docker with ${manager:-no package manager}. Use Docker Desktop, or virtualisation.docker on NixOS."
	exit 0
	;;
esac
envsetup::pkg_install "$manager" "${pkgs[@]}"
echo "Docker is installed. If it is not running yet, run: sudo systemctl enable --now docker"

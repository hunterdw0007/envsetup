#!/usr/bin/env bash
set -euo pipefail

source "$ENVSETUP_ROOT/lib/common.sh"

envsetup::up_to_date awscli aws && exit 0

if [[ "$OSTYPE" == linux-musl* ]]; then
	envsetup::pkg_install apk aws-cli
	exit 0
fi

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

version=$(envsetup::pin awscli)
url="https://awscli.amazonaws.com/awscli-exe-linux-${HOSTTYPE}-$version.zip"
curl -fsSL -o "$tmp/awscliv2.zip" "$url"
curl -fsSL -o "$tmp/awscliv2.zip.sig" "$url.sig"
envsetup::gpg_verify "$tmp/awscliv2.zip" "$tmp/awscliv2.zip.sig" "$ENVSETUP_ROOT/installers/work/awscli.asc" \
	FB5DB77FD5C118B80511ADA8A6310ACC4672475C
unzip -q "$tmp/awscliv2.zip" -d "$tmp"
envsetup::as_root "$tmp/aws/install" --update
envsetup::record_installed awscli

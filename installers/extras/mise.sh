#!/usr/bin/env bash
set -euo pipefail

source "$ENVSETUP_ROOT/lib/common.sh"

envsetup::up_to_date mise mise && exit 0

version=$(envsetup::pin mise)
sha=$(envsetup::pin mise "linux-$(envsetup::arch)")
arch=x64
[[ "$(envsetup::arch)" == arm64 ]] && arch=arm64
asset="mise-v${version}-linux-${arch}-musl.tar.gz"
envsetup::install_release "https://github.com/jdx/mise/releases/download/v$version/$asset" "$sha" mise/bin/mise
envsetup::record_installed mise

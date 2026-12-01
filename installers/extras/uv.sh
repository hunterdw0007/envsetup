#!/usr/bin/env bash
set -euo pipefail

source "$ENVSETUP_ROOT/lib/common.sh"

envsetup::up_to_date uv uv && exit 0

version=$(envsetup::pin uv)
sha=$(envsetup::pin uv "linux-$(envsetup::arch)")
dir="uv-${HOSTTYPE}-unknown-linux-musl"
envsetup::install_release "https://github.com/astral-sh/uv/releases/download/$version/$dir.tar.gz" "$sha" "$dir/uv" "$dir/uvx"
envsetup::record_installed uv

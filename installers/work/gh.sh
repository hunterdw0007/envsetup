#!/usr/bin/env bash
set -euo pipefail

source "$ENVSETUP_ROOT/lib/common.sh"

envsetup::up_to_date gh gh && exit 0

version=$(envsetup::pin gh)
sha=$(envsetup::pin gh "linux-$(envsetup::arch)")
asset="gh_${version}_linux_$(envsetup::arch)"
envsetup::install_release "https://github.com/cli/cli/releases/download/v$version/$asset.tar.gz" "$sha" "$asset/bin/gh"
envsetup::record_installed gh

#!/usr/bin/env bash
set -euo pipefail

source "$ENVSETUP_ROOT/lib/common.sh"

envsetup::up_to_date starship starship && exit 0

version=$(envsetup::pin starship)
sha=$(envsetup::pin starship "linux-$(envsetup::arch)")
envsetup::install_release \
	"https://github.com/starship/starship/releases/download/v$version/starship-${HOSTTYPE}-unknown-linux-musl.tar.gz" "$sha" starship
envsetup::record_installed starship

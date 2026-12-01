#!/usr/bin/env bash
set -euo pipefail

source "$ENVSETUP_ROOT/lib/common.sh"

envsetup::up_to_date yq yq && exit 0

version=$(envsetup::pin yq)
sha=$(envsetup::pin yq "linux-$(envsetup::arch)")
envsetup::install_release "https://github.com/mikefarah/yq/releases/download/v$version/yq_linux_$(envsetup::arch)" "$sha" yq
envsetup::record_installed yq

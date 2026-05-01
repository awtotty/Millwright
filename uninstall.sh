#!/usr/bin/env bash
set -euo pipefail

install_dir="${1:-${MW_INSTALL_DIR:-$HOME/.local/bin}}"
bin_path="$install_dir/mw"

if [[ -e "$bin_path" ]]; then
  rm -f "$bin_path"
  echo "removed: $bin_path"
else
  echo "not installed: $bin_path"
fi

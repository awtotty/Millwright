#!/usr/bin/env bash
set -euo pipefail

install_dir="${1:-${MW_INSTALL_DIR:-$HOME/.local/bin}}"
primary_bin="$install_dir/millwright"
alias_bin="$install_dir/mw"

remove_path() {
  local path="$1"

  if [[ -L "$path" && -d "$path" ]]; then
    echo "refusing to remove directory symlink: $path" >&2
    exit 1
  fi

  if [[ -d "$path" ]]; then
    echo "refusing to remove directory: $path" >&2
    exit 1
  fi

  if [[ -e "$path" || -L "$path" ]]; then
    rm -f "$path"
    echo "removed: $path"
  else
    echo "not installed: $path"
  fi
}

remove_path "$alias_bin"
remove_path "$primary_bin"

#!/usr/bin/env bash
set -euo pipefail

remove_temporal=0
install_dir="${MW_INSTALL_DIR:-$HOME/.local/bin}"

while [[ $# -gt 0 ]]; do
  case "$1" in
    --temporal)
      remove_temporal=1
      shift
      ;;
    --help|-h)
      cat <<'USAGE'
Usage: ./uninstall.sh [--temporal] [install-dir]

Removes installed millwright binaries. Temporal CLI is not removed by default
because it may be shared by other tools. Pass --temporal to remove
$HOME/.temporalio.
USAGE
      exit 0
      ;;
    --*)
      echo "unknown uninstall flag: $1" >&2
      exit 1
      ;;
    *)
      install_dir="$1"
      shift
      ;;
  esac
done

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

if [[ "$remove_temporal" == "1" ]]; then
  temporal_dir="$HOME/.temporalio"
  if [[ -L "$temporal_dir" ]]; then
    echo "refusing to remove symlink: $temporal_dir" >&2
    exit 1
  fi
  if [[ -d "$temporal_dir" ]]; then
    rm -rf "$temporal_dir"
    echo "removed: $temporal_dir"
  else
    echo "not installed: $temporal_dir"
  fi
else
  echo "Temporal CLI was not removed. To remove it too, run: ./uninstall.sh --temporal"
fi

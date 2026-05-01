#!/usr/bin/env bash
set -euo pipefail

if ! command -v go >/dev/null 2>&1; then
  echo "install.sh requires Go to build mw. Install Go from https://go.dev/dl/ and re-run." >&2
  exit 1
fi

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
install_dir="${1:-${MW_INSTALL_DIR:-$HOME/.local/bin}}"
bin_path="$install_dir/mw"

mkdir -p "$install_dir"

echo "building mw from $repo_root"
go build -o "$bin_path" "$repo_root/cmd/mw"

echo "installed: $bin_path"

case ":$PATH:" in
  *":$install_dir:"*) ;;
  *)
    echo
    echo "warning: $install_dir is not on PATH"
    echo "add this to your shell profile:"
    echo "  export PATH=\"$install_dir:\$PATH\""
    ;;
esac

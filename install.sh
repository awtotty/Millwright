#!/usr/bin/env bash
set -euo pipefail

if ! command -v go >/dev/null 2>&1; then
  echo "install.sh requires Go to build millwright. Install Go from https://go.dev/dl/ and re-run." >&2
  exit 1
fi

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
install_dir="${1:-${MW_INSTALL_DIR:-$HOME/.local/bin}}"
primary_bin="$install_dir/millwright"
alias_bin="$install_dir/mw"

mkdir -p "$install_dir"

echo "building millwright from $repo_root"
go build -o "$primary_bin" "$repo_root/cmd/mw"

existing_mw="$(command -v mw 2>/dev/null || true)"
if [ -n "$existing_mw" ]; then
  echo "warning: existing 'mw' command found at: $existing_mw" >&2
  echo "install will set alias: $alias_bin -> millwright" >&2
  echo "if you want to remove this alias later: rm -f '$alias_bin'" >&2
fi

if [[ -d "$alias_bin" ]]; then
  echo "refusing to replace directory with alias: $alias_bin" >&2
  exit 1
fi
ln -sfn "millwright" "$alias_bin"
echo "alias: $alias_bin -> millwright"

echo "installed: $primary_bin"

case ":$PATH:" in
  *":$install_dir:"*) ;;
  *)
    echo
    echo "warning: $install_dir is not on PATH"
    echo "add this to your shell profile:"
    echo "  export PATH=\"$install_dir:\$PATH\""
    ;;
esac

#!/usr/bin/env bash
set -euo pipefail

install_temporal=1
install_dir="${MW_INSTALL_DIR:-$HOME/.local/bin}"

while [[ $# -gt 0 ]]; do
  case "$1" in
    --no-temporal)
      install_temporal=0
      shift
      ;;
    --help|-h)
      cat <<'USAGE'
Usage: ./install.sh [--no-temporal] [install-dir]

Installs millwright and the mw alias. By default, also installs the Temporal
CLI runtime dependency if temporal is not already on PATH.

Environment:
  MW_INSTALL_DIR    install directory for millwright (default: $HOME/.local/bin)
USAGE
      exit 0
      ;;
    --*)
      echo "unknown install flag: $1" >&2
      exit 1
      ;;
    *)
      install_dir="$1"
      shift
      ;;
  esac
done

if ! command -v go >/dev/null 2>&1; then
  echo "install.sh requires Go to build millwright. Install Go from https://go.dev/dl/ and re-run." >&2
  exit 1
fi

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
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

if [[ "$install_temporal" == "1" ]]; then
  if command -v temporal >/dev/null 2>&1; then
    echo "temporal already installed: $(command -v temporal)"
  else
    if ! command -v curl >/dev/null 2>&1; then
      echo "warning: curl is required to install Temporal CLI; install curl or re-run ./install.sh --no-temporal" >&2
    else
      echo "installing Temporal CLI runtime dependency"
      curl -sSf https://temporal.download/cli.sh | sh
      echo "installed Temporal CLI under: $HOME/.temporalio/bin"
    fi
  fi
else
  echo "skipping Temporal CLI install (--no-temporal)"
fi

case ":$PATH:" in
  *":$install_dir:"*) ;;
  *)
    echo
    echo "warning: $install_dir is not on PATH"
    echo "add this to your shell profile:"
    echo "  export PATH=\"$install_dir:\$PATH\""
    ;;
esac

if [[ "$install_temporal" == "1" ]]; then
  case ":$PATH:" in
    *":$HOME/.temporalio/bin:"*) ;;
    *)
      if [[ -x "$HOME/.temporalio/bin/temporal" ]]; then
        echo
        echo "warning: Temporal CLI was installed but $HOME/.temporalio/bin is not on PATH"
        echo "add this to your shell profile:"
        echo "  export PATH=\"$HOME/.temporalio/bin:\$PATH\""
      fi
      ;;
  esac
fi

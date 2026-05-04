#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$repo_root"

echo "==> test"
go test ./...

echo "==> build"
go build -o ./bin/mw ./cmd/mw

paths=("$@")
if [ ${#paths[@]} -eq 0 ]; then
  paths=("examples")
  if [ -d "/workspace/.millwright/bundles" ]; then
    paths+=("/workspace/.millwright/bundles")
  fi
fi

strict_lint="${MW_STRICT_LINT:-false}"

for base in "${paths[@]}"; do
  if [ ! -d "$base" ]; then
    continue
  fi
  echo "==> lint/validate in $base"
  while IFS= read -r -d '' artifact; do
    ./bin/mw validate "$artifact" >/dev/null
  done < <(find "$base" -type f -name '*.mw.json' -print0)

  while IFS= read -r -d '' target; do
    if ! ./bin/mw lint "$target" >/dev/null 2>/dev/null; then
      echo "lint issues: $target" >&2
      ./bin/mw lint --json "$target" 2>/dev/null || true
      if [ "$strict_lint" = "true" ]; then
        exit 1
      fi
    fi
  done < <(find "$base" -type f \( -name 'factory.mw.json' -o -name 'blueprint.mw.json' \) -print0)
done

echo "==> package check"
./scripts/check-agent-assets-package.sh

echo "ok: agent workflow checks passed"

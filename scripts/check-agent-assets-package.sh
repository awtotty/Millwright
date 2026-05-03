#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
out_dir="$repo_root/dist/agent-assets-check"

"$repo_root/scripts/package-agent-assets.sh" "$out_dir" >/dev/null

required=(
  "$out_dir/manifest.json"
  "$out_dir/protocol/schemas"
  "$out_dir/protocol/conformance"
  "$out_dir/protocol/contracts/capabilities.json"
  "$out_dir/docs/capability-catalog.md"
  "$out_dir/docs/cli.md"
  "$out_dir/docs/providers.md"
  "$out_dir/docs/quickstart.md"
  "$out_dir/docs/lint-rules.md"
  "$out_dir/docs/golden-intents.md"
  "$out_dir/examples/for-each-retry-read-only/blueprint.mw.json"
  "$out_dir/examples/pr-review-latest-gh-cli/blueprint.mw.json"
)

for path in "${required[@]}"; do
  if [ ! -e "$path" ]; then
    echo "missing packaged asset: $path" >&2
    exit 1
  fi
done

rm -rf "$repo_root/dist"
echo "ok: agent assets package shape verified"

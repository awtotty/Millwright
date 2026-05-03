#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
out_dir="${1:-$repo_root/dist/agent-assets}"

rm -rf "$out_dir"
mkdir -p "$out_dir"

copy_dir() {
  local src="$1"
  local dst="$2"
  mkdir -p "$(dirname "$dst")"
  cp -R "$src" "$dst"
}

copy_file() {
  local src="$1"
  local dst="$2"
  mkdir -p "$(dirname "$dst")"
  cp "$src" "$dst"
}

copy_dir "$repo_root/protocol/schemas" "$out_dir/protocol/schemas"
copy_dir "$repo_root/protocol/conformance" "$out_dir/protocol/conformance"
copy_dir "$repo_root/protocol/contracts" "$out_dir/protocol/contracts"

copy_file "$repo_root/docs/capability-catalog.md" "$out_dir/docs/capability-catalog.md"
copy_file "$repo_root/docs/cli.md" "$out_dir/docs/cli.md"
copy_file "$repo_root/docs/providers.md" "$out_dir/docs/providers.md"
copy_file "$repo_root/docs/quickstart.md" "$out_dir/docs/quickstart.md"
copy_file "$repo_root/docs/lint-rules.md" "$out_dir/docs/lint-rules.md"
copy_file "$repo_root/docs/golden-intents.md" "$out_dir/docs/golden-intents.md"

copy_dir "$repo_root/examples/for-each-retry-read-only" "$out_dir/examples/for-each-retry-read-only"
copy_dir "$repo_root/examples/pr-review-latest-gh-cli" "$out_dir/examples/pr-review-latest-gh-cli"

cat > "$out_dir/manifest.json" <<'JSON'
{
  "bundle": "millwright-agent-assets",
  "version": "0.1",
  "includes": {
    "schemas": "protocol/schemas",
    "conformance": "protocol/conformance",
    "contracts": "protocol/contracts",
    "docs": [
      "docs/capability-catalog.md",
      "docs/cli.md",
      "docs/providers.md",
      "docs/quickstart.md",
      "docs/lint-rules.md",
      "docs/golden-intents.md"
    ],
    "examples": [
      "examples/for-each-retry-read-only",
      "examples/pr-review-latest-gh-cli"
    ]
  }
}
JSON

(
  cd "$(dirname "$out_dir")"
  tar -czf "$(basename "$out_dir").tar.gz" "$(basename "$out_dir")"
)

echo "packaged agent assets: $out_dir"
echo "archive: $(dirname "$out_dir")/$(basename "$out_dir").tar.gz"

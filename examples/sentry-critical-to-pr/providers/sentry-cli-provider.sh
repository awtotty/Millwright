#!/usr/bin/env sh
set -eu

req=$(mktemp)
raw=$(mktemp)
trap 'rm -f "$req" "$raw"' EXIT
cat > "$req"

capability=$(jq -r '.capability' "$req")
[ "$capability" = "sentry.issue.critical.list" ] || { echo "unsupported capability: $capability" >&2; exit 1; }

org=$(jq -r '.input.organization // empty' "$req")
max=$(jq -r '.input.max_issues // 10' "$req")
[ -n "$org" ] || { echo "missing input.organization" >&2; exit 1; }

# Build target mapping from input.targets [{repo,project}, ...]
map_file=$(mktemp)
trap 'rm -f "$req" "$raw" "$map_file"' EXIT
jq -c '.input.targets // [] | .[]' "$req" | while IFS= read -r t; do
  repo=$(printf '%s' "$t" | jq -r '.repo')
  project=$(printf '%s' "$t" | jq -r '.project')
  printf '%s\t%s\n' "$project" "$repo" >> "$map_file"
done

# Prefer JSON output if available; fallback to text.
if sentry issue list "$org" --json > "$raw" 2>/dev/null; then
  issues=$(jq --argjson max "$max" --rawfile map "$map_file" '
    def repo_for($project):
      ($map | split("\n") | map(select(length > 0))
        | map(split("\t"))
        | map({project:.[0], repo:.[1]})
        | map(select(.project == $project))
        | (.[0].repo // null));

    def issue_items:
      if type == "array" then
        .[] | if type == "array" then .[] else . end
      else
        .
      end;

    [ issue_items
      | select(type == "object")
      | . as $i
      | {
          id: ($i.id // $i.shortId // ""),
          title: ($i.title // $i.culprit // ""),
          project: ($i.project.slug // $i.project // ""),
          severity: (($i.level // $i.severity // "") | ascii_downcase),
          environment: (($i.environment // ($i.tags // [] | map(select(.key=="environment") | .value) | .[0]) // "unknown")),
          url: ($i.permalink // $i.webUrl // ""),
          repo: repo_for(($i.project.slug // $i.project // ""))
        }
      | select((.severity == "fatal" or .severity == "critical"))
      | select((.environment | ascii_downcase | test("prod|production")))
      | select(.repo != null)
    ][0:$max]
  ' "$raw")
else
  out=$(sentry issue list "$org" 2>&1 || true)
  printf '%s' "$out" > "$raw"
  issues=$(printf '%s\n' "$out" | awk 'BEGIN{IGNORECASE=1} /critical|fatal/ && (/prod|production/) {print}' | head -n "$max" | jq -R -s -c 'split("\n")[:-1] | to_entries | map({id:(.key|tostring), title:., project:"unknown", severity:"critical", environment:"production", url:"", repo:"unknown"})')
fi

count=$(printf '%s' "$issues" | jq 'length')

jq -n --arg org "$org" --argjson issues "$issues" --argjson count "$count" '{outputs:{organization:$org,count:$count,issues:$issues,issues_json:($issues|tojson)},artifacts:{},logs:""}'

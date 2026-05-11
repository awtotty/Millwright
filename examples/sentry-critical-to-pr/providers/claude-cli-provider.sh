#!/usr/bin/env sh
set -u

req=$(mktemp)
prompt=$(mktemp)
errfile=$(mktemp)
outfile=$(mktemp)
trap 'rm -f "$req" "$prompt" "$errfile" "$outfile"' EXIT
cat > "$req"

capability=$(jq -r '.capability' "$req")
if [ "$capability" != "agent.review" ]; then
  echo "unsupported capability $capability" >&2
  exit 1
fi

goal=$(jq -r '.input.goal // "Produce a plan from context."' "$req")

jq -c '.input.skills[]?' "$req" | while IFS= read -r skill; do
  file=$(printf '%s' "$skill" | jq -r '.file // empty')
  text=$(printf '%s' "$skill" | jq -r '.text // empty')
  if [ -n "$text" ]; then
    printf '%s\n\n' "$text" >> "$prompt"
  elif [ -n "$file" ] && [ -f "$file" ]; then
    cat "$file" >> "$prompt"
    printf '\n\n' >> "$prompt"
  fi
done

{
  printf '# Task\n\n%s\n\n' "$goal"
  printf 'This is a DRY RUN. Do not perform actions; produce only a concrete plan/checklist and suggested commands.\n\n'
  printf '# Context\n\n'
  jq -r '.input.context // {} | to_entries | sort_by(.key)[] | "\(.key): \(.value)"' "$req"
} >> "$prompt"

command=$(jq -r '.provider_config.command // "claude"' "$req")
model=$(jq -r '.provider_config.model // empty' "$req")

if [ -n "$model" ]; then
  "$command" -p --model "$model" "$(cat "$prompt")" > "$outfile" 2> "$errfile"
else
  "$command" -p "$(cat "$prompt")" > "$outfile" 2> "$errfile"
fi
code=$?
stdout=$(cat "$outfile")
stderr=$(cat "$errfile")
summary=$(printf '%s\n' "$stdout" | awk 'NF {print; exit}')

jq -n --arg body "$stdout" --arg summary "$summary" --arg stdout "$stdout" --arg stderr "$stderr" --argjson code "$code" '{outputs:{body:$body,summary:$summary,stdout:$stdout,stderr:$stderr,exit_code:$code},artifacts:{},logs:($stdout + $stderr)}'
exit "$code"

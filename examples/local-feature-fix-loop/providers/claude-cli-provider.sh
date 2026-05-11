#!/usr/bin/env sh
set -u

req=$(mktemp)
prompt=$(mktemp)
errfile=$(mktemp)
outfile=$(mktemp)
trap 'rm -f "$req" "$prompt" "$errfile" "$outfile"' EXIT
cat > "$req"

capability=$(jq -r '.capability' "$req")
case "$capability" in
  agent.review|agent.code) ;;
  *)
    echo "unsupported capability $capability" >&2
    exit 1
    ;;
esac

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
  printf '# Context\n\n'
  jq -r '.input.context // {} | to_entries | sort_by(.key)[] | "\(.key): \(.value)"' "$req"
  printf '\n\nIf review is requested, explicitly invoke and use /pr-review in your process.\n'
  printf 'HARD CONSTRAINTS: Do not run git commit. Do not create or push branches. Do not open pull requests. You may only modify local files and run local validation commands.\n'
} >> "$prompt"

command=$(jq -r '.provider_config.command // "claude"' "$req")
model=$(jq -r '.input.model // .provider_config.model // empty' "$req")
repo_path=$(jq -r '.input.context.repo_path // empty' "$req")

if [ -n "$repo_path" ] && [ -d "$repo_path" ]; then
  cd "$repo_path" || exit 1
fi

if [ "$capability" = "agent.code" ]; then
  if [ -n "$model" ]; then
    "$command" -p --dangerously-skip-permissions --model "$model" "$(cat "$prompt")" > "$outfile" 2> "$errfile"
  else
    "$command" -p --dangerously-skip-permissions "$(cat "$prompt")" > "$outfile" 2> "$errfile"
  fi
else
  if [ -n "$model" ]; then
    "$command" -p --model "$model" "$(cat "$prompt")" > "$outfile" 2> "$errfile"
  else
    "$command" -p "$(cat "$prompt")" > "$outfile" 2> "$errfile"
  fi
fi
code=$?
stdout=$(cat "$outfile")
stderr=$(cat "$errfile")
summary=$(printf '%s\n' "$stdout" | awk 'NF {print; exit}')

jq -n --arg body "$stdout" --arg summary "$summary" --arg stdout "$stdout" --arg stderr "$stderr" --argjson code "$code" '{outputs:{body:$body,summary:$summary,stdout:$stdout,stderr:$stderr,exit_code:$code},artifacts:{},logs:($stdout + $stderr)}'
exit "$code"

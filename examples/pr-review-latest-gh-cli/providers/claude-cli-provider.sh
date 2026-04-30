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

goal=$(jq -r '.input.goal // "Review the provided context."' "$req")

jq -c '.input.skills[]?' "$req" | while IFS= read -r skill; do
  text=$(printf '%s' "$skill" | jq -r '.text // empty')
  file=$(printf '%s' "$skill" | jq -r '.file // empty')
  ref=$(printf '%s' "$skill" | jq -r '.ref // empty')
  if [ -n "$text" ]; then
    printf '%s\n\n' "$text" >> "$prompt"
  elif [ -n "$file" ] && [ -f "$file" ]; then
    cat "$file" >> "$prompt"
    printf '\n\n' >> "$prompt"
  elif [ -n "$ref" ]; then
    printf '# Skill: %s\n\n' "$ref" >> "$prompt"
  fi
done

{
  printf '# Task\n\n%s\n\n' "$goal"
  printf 'Return only the review body. Do not post, submit, comment on, approve, request changes on, or otherwise modify the PR.\n\n'
  if jq -e '.input.context // empty' "$req" >/dev/null; then
    printf '# Context\n\n'
    jq -r '.input.context // {} | to_entries | sort_by(.key)[] | select(.key != "diff") | "\(.key): \(.value)"' "$req"
    printf '\n'
    diff=$(jq -r '.input.context.diff // empty' "$req")
    if [ -n "$diff" ]; then
      printf '# Diff\n\n%s\n' "$diff"
    fi
  fi
} >> "$prompt"

command=$(jq -r '.provider_config.command // "claude"' "$req")
set --
args_count=$(jq '.provider_config.args // [] | length' "$req")
if [ "$args_count" -eq 0 ]; then
  set -- "$@" "-p"
else
  jq -r '.provider_config.args[]' "$req" | while IFS= read -r arg; do
    printf '%s\n' "$arg"
  done > "$req.args"
  while IFS= read -r arg; do
    if [ "$arg" = "{prompt}" ]; then
      set -- "$@" "$(cat "$prompt")"
    else
      set -- "$@" "$arg"
    fi
  done < "$req.args"
fi

has_prompt=$(printf '%s\n' "$@" | grep -c '^# Task\|^# Skill:' || true)
if [ "$has_prompt" -eq 0 ]; then
  set -- "$@" "$(cat "$prompt")"
fi
model=$(jq -r '.provider_config.model // empty' "$req")
if [ -n "$model" ]; then
  set -- "$@" "--model" "$model"
fi

"$command" "$@" > "$outfile" 2> "$errfile"
code=$?
stdout=$(cat "$outfile")
stderr=$(cat "$errfile")
summary=$(printf '%s\n' "$stdout" | awk 'NF {print; exit}')

jq -n --arg body "$stdout" --arg summary "$summary" --arg stdout "$stdout" --arg stderr "$stderr" --argjson code "$code" '{outputs:{body:$body,summary:$summary,stdout:$stdout,stderr:$stderr,exit_code:$code},artifacts:{},logs:($stdout + $stderr)}'
exit "$code"

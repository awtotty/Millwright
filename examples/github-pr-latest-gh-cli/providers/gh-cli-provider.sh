#!/usr/bin/env sh
set -u

req=$(mktemp)
errfile=$(mktemp)
trap 'rm -f "$req" "$errfile"' EXIT
cat > "$req"

capability=$(jq -r '.capability' "$req")

json_result() {
  jq -n "$@"
}

required_input() {
  key=$1
  value=$(jq -r --arg key "$key" '.input[$key] // empty' "$req")
  if [ -z "$value" ]; then
    echo "missing required input $key" >&2
    exit 1
  fi
  printf '%s' "$value"
}

emit_list() {
  repo=$(required_input repository)
  state=$(jq -r '.input.state // "open"' "$req")
  limit=$(jq -r '.input.limit // 30' "$req")
  stdout=$(gh pr list --repo "$repo" --state "$state" --limit "$limit" --json number,url,title,author,state 2>"$errfile")
  code=$?
  stderr=$(cat "$errfile")
  if [ "$code" -ne 0 ]; then
    json_result --arg stdout "$stdout" --arg stderr "$stderr" --argjson code "$code" '{outputs:{stdout:$stdout,stderr:$stderr,exit_code:$code},artifacts:{},logs:($stdout + $stderr)}'
    exit "$code"
  fi
  prs=$(printf '%s' "$stdout" | jq '[.[] | {number:.number, url:.url, title:.title, author:.author.login, state:.state}]')
  json_result --arg stdout "$stdout" --arg stderr "$stderr" --argjson prs "$prs" '{outputs:{stdout:$stdout,stderr:$stderr,exit_code:0,pull_requests:$prs,count:($prs|length)},artifacts:{},logs:($stdout + $stderr)}'
}

emit_reviews() {
  repo=$(required_input repository)
  number=$(required_input number)
  stdout=$(gh api "repos/$repo/pulls/$number/reviews" 2>"$errfile")
  code=$?
  stderr=$(cat "$errfile")
  if [ "$code" -ne 0 ]; then
    json_result --arg stdout "$stdout" --arg stderr "$stderr" --argjson code "$code" '{outputs:{stdout:$stdout,stderr:$stderr,exit_code:$code},artifacts:{},logs:($stdout + $stderr)}'
    exit "$code"
  fi
  reviews=$(printf '%s' "$stdout" | jq '[.[] | {id:.id, author:.user.login, state:.state, submitted_at:.submitted_at}]')
  json_result --arg stdout "$stdout" --arg stderr "$stderr" --argjson reviews "$reviews" '{outputs:{stdout:$stdout,stderr:$stderr,exit_code:0,reviews:$reviews,count:($reviews|length)},artifacts:{},logs:($stdout + $stderr)}'
}

emit_diff() {
  repo=$(required_input repository)
  number=$(required_input number)
  stdout=$(gh pr diff "$number" --repo "$repo" 2>"$errfile")
  code=$?
  stderr=$(cat "$errfile")
  if [ "$code" -ne 0 ]; then
    json_result --arg stdout "$stdout" --arg stderr "$stderr" --argjson code "$code" '{outputs:{stdout:$stdout,stderr:$stderr,exit_code:$code},artifacts:{},logs:($stdout + $stderr)}'
    exit "$code"
  fi
  json_result --arg stdout "$stdout" --arg stderr "$stderr" '{outputs:{stdout:$stdout,stderr:$stderr,exit_code:0,diff:$stdout},artifacts:{},logs:($stdout + $stderr)}'
}

emit_review_candidate() {
  repo=$(required_input repository)
  state=$(jq -r '.input.state // "open"' "$req")
  list_stdout=$(gh pr list --repo "$repo" --state "$state" --limit 1 --json number,url,title,author,state 2>"$errfile")
  code=$?
  list_stderr=$(cat "$errfile")
  if [ "$code" -ne 0 ]; then
    json_result --arg stdout "$list_stdout" --arg stderr "$list_stderr" --argjson code "$code" --arg repo "$repo" '{outputs:{stdout:$stdout,stderr:$stderr,exit_code:$code,repository:$repo,found:false,status:"no_open_prs",final_status:"no_open_prs",skipped:true,skip_reason:"no open PRs",pr_number:null,pr_url:null,pr_title:null,pr_author:null,reviews:[],reviews_count:0,diff:""},artifacts:{},logs:($stdout + $stderr)}'
    exit "$code"
  fi
  prs=$(printf '%s' "$list_stdout" | jq '[.[] | {number:.number, url:.url, title:.title, author:.author.login, state:.state}]')
  count=$(printf '%s' "$prs" | jq 'length')
  if [ "$count" -eq 0 ]; then
    json_result --arg repo "$repo" --arg stdout "$list_stdout" --arg stderr "$list_stderr" --argjson prs "$prs" '{outputs:{stdout:$stdout,stderr:$stderr,exit_code:0,repository:$repo,found:false,status:"no_open_prs",final_status:"no_open_prs",skipped:true,skip_reason:"no open PRs",pr_number:null,pr_url:null,pr_title:null,pr_author:null,pull_requests:$prs,reviews:[],reviews_count:0,diff:""},artifacts:{},logs:($stdout + $stderr)}'
    return
  fi
  number=$(printf '%s' "$prs" | jq -r '.[0].number')
  url=$(printf '%s' "$prs" | jq -r '.[0].url')
  title=$(printf '%s' "$prs" | jq -r '.[0].title')
  author=$(printf '%s' "$prs" | jq -r '.[0].author')
  reviews_stdout=$(gh api "repos/$repo/pulls/$number/reviews" 2>"$errfile")
  code=$?
  reviews_stderr=$(cat "$errfile")
  if [ "$code" -ne 0 ]; then
    json_result --arg stdout "$reviews_stdout" --arg stderr "$reviews_stderr" --argjson code "$code" --arg repo "$repo" '{outputs:{stdout:$stdout,stderr:$stderr,exit_code:$code,repository:$repo,found:false,status:"no_open_prs",final_status:"no_open_prs",skipped:true,skip_reason:"failed to list reviews",pr_number:null,pr_url:null,pr_title:null,pr_author:null,reviews:[],reviews_count:0,diff:""},artifacts:{},logs:($stdout + $stderr)}'
    exit "$code"
  fi
  reviews=$(printf '%s' "$reviews_stdout" | jq '[.[] | {id:.id, author:.user.login, state:.state, submitted_at:.submitted_at}]')
  reviews_count=$(printf '%s' "$reviews" | jq 'length')
  if [ "$reviews_count" -gt 0 ]; then
    reason="PR already has $reviews_count review(s)"
    json_result --arg repo "$repo" --argjson number "$number" --arg url "$url" --arg title "$title" --arg author "$author" --argjson reviews "$reviews" --argjson reviews_count "$reviews_count" --arg reason "$reason" '{outputs:{repository:$repo,found:false,status:"already_reviewed",final_status:"already_reviewed",skipped:true,skip_reason:$reason,pr_number:$number,pr_url:$url,pr_title:$title,pr_author:$author,reviews:$reviews,reviews_count:$reviews_count,diff:""},artifacts:{},logs:""}'
    return
  fi
  diff_stdout=$(gh pr diff "$number" --repo "$repo" 2>"$errfile")
  code=$?
  diff_stderr=$(cat "$errfile")
  if [ "$code" -ne 0 ]; then
    json_result --arg stdout "$diff_stdout" --arg stderr "$diff_stderr" --argjson code "$code" '{outputs:{stdout:$stdout,stderr:$stderr,exit_code:$code},artifacts:{},logs:($stdout + $stderr)}'
    exit "$code"
  fi
  json_result --arg repo "$repo" --argjson number "$number" --arg url "$url" --arg title "$title" --arg author "$author" --argjson reviews "$reviews" --argjson reviews_count "$reviews_count" --arg diff "$diff_stdout" '{outputs:{repository:$repo,found:true,status:"review_candidate_found",final_status:"review_generated",skipped:false,skip_reason:"",pr_number:$number,pr_url:$url,pr_title:$title,pr_author:$author,reviews:$reviews,reviews_count:$reviews_count,diff:$diff},artifacts:{},logs:""}'
}

emit_review_create() {
  repo=$(required_input repository)
  number=$(required_input number)
  body=$(required_input body)
  event=$(jq -r '.input.event // "COMMENT" | ascii_upcase' "$req")
  case "$event" in
    COMMENT) flag="--comment" ;;
    APPROVE) flag="--approve" ;;
    REQUEST_CHANGES) flag="--request-changes" ;;
    *) echo "unsupported github.pr.review.create event $event" >&2; exit 1 ;;
  esac
  stdout=$(gh pr review "$number" --repo "$repo" --body "$body" "$flag" 2>"$errfile")
  code=$?
  stderr=$(cat "$errfile")
  if [ "$code" -ne 0 ]; then
    json_result --arg stdout "$stdout" --arg stderr "$stderr" --argjson code "$code" --arg event "$event" '{outputs:{status:"review_post_failed",posted:false,skipped:false,skip_reason:"",stdout:$stdout,stderr:$stderr,exit_code:$code,event:$event},artifacts:{},logs:($stdout + $stderr)}'
    exit "$code"
  fi
  json_result --arg stdout "$stdout" --arg stderr "$stderr" --arg event "$event" '{outputs:{status:"review_posted",posted:true,skipped:false,skip_reason:"",stdout:$stdout,stderr:$stderr,exit_code:0,event:$event},artifacts:{},logs:($stdout + $stderr)}'
}

case "$capability" in
  github.pr.list) emit_list ;;
  github.pr.reviews.list) emit_reviews ;;
  github.pr.diff) emit_diff ;;
  github.pr.review_candidate) emit_review_candidate ;;
  github.pr.review.create) emit_review_create ;;
  *) echo "unsupported capability $capability" >&2; exit 1 ;;
esac

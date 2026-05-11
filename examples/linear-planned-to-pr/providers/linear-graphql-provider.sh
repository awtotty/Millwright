#!/usr/bin/env sh
set -eu

req=$(mktemp)
resp=$(mktemp)
trap 'rm -f "$req" "$resp"' EXIT
cat > "$req"

if [ -z "${LINEAR_API_KEY:-}" ]; then
  echo "LINEAR_API_KEY is required" >&2
  exit 1
fi

capability=$(jq -r '.capability' "$req")
endpoint="https://api.linear.app/graphql"

emit_result() {
  outputs_json="$1"
  logs_text="${2:-}"
  jq -n --argjson outputs "$outputs_json" --arg logs "$logs_text" '{outputs:$outputs,artifacts:{},logs:$logs}'
}

gql() {
  query="$1"
  vars_json="$2"
  payload=$(jq -n --arg q "$query" --argjson v "$vars_json" '{query:$q,variables:$v}')
  curl -fsS "$endpoint" \
    -H "Authorization: $LINEAR_API_KEY" \
    -H "Content-Type: application/json" \
    --data "$payload" > "$resp"
  if jq -e '.errors and (.errors | length > 0)' "$resp" >/dev/null 2>&1; then
    jq -r '.errors[]?.message' "$resp" >&2
    return 1
  fi
  cat "$resp"
}

pick_planned() {
  team_key=$(jq -r '.input.team_key // .provider_config.team_key // empty' "$req")
  planned_state=$(jq -r '.input.planned_state // empty' "$req")
  if [ -z "$team_key" ] || [ -z "$planned_state" ]; then
    echo "team_key and planned_state are required" >&2
    return 1
  fi

  query='query PickIssues($teamKey: String!, $stateName: String!) { issues(first: 50, filter: { team: { key: { eq: $teamKey } }, state: { name: { eq: $stateName } } }) { nodes { id identifier title priority state { name } description url attachments(first: 20) { nodes { id title subtitle url metadata } } } } }'
  vars=$(jq -n --arg teamKey "$team_key" --arg stateName "$planned_state" '{teamKey:$teamKey,stateName:$stateName}')
  data=$(gql "$query" "$vars")

  candidate=$(printf '%s' "$data" | jq -c '
    .data.issues.nodes
    | sort_by((.priority // 0))
    | reverse
    | .[0]
  ')

  if [ -z "$candidate" ] || [ "$candidate" = "null" ]; then
    echo "no eligible planned issue found" >&2
    return 1
  fi

  selected_identifier=$(printf '%s' "$candidate" | jq -r '.identifier // ""')
  selected_title=$(printf '%s' "$candidate" | jq -r '.title // ""')
  attachment_url=$(printf '%s' "$candidate" | jq -r '.attachments.nodes[0].url // empty')
  attachment_title=$(printf '%s' "$candidate" | jq -r '.attachments.nodes[0].title // empty')
  echo "debug: selected_issue=$selected_identifier title=$selected_title" >&2
  echo "debug: attachment_title=$attachment_title" >&2
  echo "debug: attachment_url=$attachment_url" >&2

  plan_doc=""
  plan_source=""
  if [ -n "$attachment_url" ]; then
    if plan_doc=$(curl -fsSL "$attachment_url" 2>/dev/null); then
      plan_source="attachment:url"
    elif plan_doc=$(curl -fsSL -H "Authorization: $LINEAR_API_KEY" "$attachment_url" 2>/dev/null); then
      plan_source="attachment:url+auth"
    fi
  fi
  if [ -z "$plan_doc" ]; then
    description=$(printf '%s' "$candidate" | jq -r '.description // empty')
    desc_url=$(printf '%s\n' "$description" | sed -nE 's/.*\((https?:\/\/[^)]+)\).*/\1/p' | head -n1)
    if [ -n "$desc_url" ]; then
      echo "debug: description_url=$desc_url" >&2
      if plan_doc=$(curl -fsSL "$desc_url" 2>/dev/null); then
        plan_source="issue:description_link"
      elif plan_doc=$(curl -fsSL -H "Authorization: $LINEAR_API_KEY" "$desc_url" 2>/dev/null); then
        plan_source="issue:description_link+auth"
      fi
    fi
    if [ -z "$plan_doc" ]; then
      plan_doc="$description"
      if [ -n "$plan_doc" ]; then
        plan_source="issue:description"
      fi
    fi
  fi
  echo "debug: plan_source=${plan_source:-none}" >&2
  if [ -n "$plan_doc" ]; then
    preview=$(printf '%s' "$plan_doc" | head -n 6 | tr '\n' ' ')
    echo "debug: plan_preview=$preview" >&2
  fi
  if [ -z "$plan_doc" ]; then
    echo "selected issue has no readable attachment content and empty description" >&2
    return 1
  fi
  branch_name=$(printf '%s' "$candidate" | jq -r '.identifier + "-" + (.title | ascii_downcase | gsub("[^a-z0-9]+"; "-") | gsub("(^-|-$)"; ""))')
  repo_path=$(printf '%s\n' "$plan_doc" | awk 'BEGIN{IGNORECASE=1}
    {
      line=$0
      gsub(/^[[:space:]]*[-*][[:space:]]*/, "", line)
      if (line ~ /^[[:space:]]*(repo_path|repo|repository|repo_path_local)[[:space:]]*:/) {
        sub(/^[^:]*:[[:space:]]*/, "", line)
        gsub(/^[`"'\'' ]+|[`"'\'' ]+$/, "", line)
        print line
        exit
      }
    }')
  if [ -z "$repo_path" ]; then
    echo "implementation plan must include one of: repo_path:, repo:, or repository: (for example: repo_path: /workspace/your-repo)" >&2
    echo "debug: repo_path_parse_failed selected_issue=$selected_identifier source=${plan_source:-none}" >&2
    return 1
  fi

  outputs=$(printf '%s' "$candidate" | jq -c --arg plan_doc "$plan_doc" --arg branch_name "$branch_name" --arg repo_path "$repo_path" --arg attachment_url "$attachment_url" '{ticket_id:.id,ticket_identifier:.identifier,ticket_title:.title,ticket_url:.url,plan_doc:$plan_doc,branch_name:$branch_name,repo_path:$repo_path,attachment_url:$attachment_url}')
  emit_result "$outputs" "selected planned ticket"
}

resolve_state_id() {
  team_key="$1"
  state_name="$2"
  q='query TeamStates($teamKey: String!) { teams(filter: { key: { eq: $teamKey } }) { nodes { id key states { nodes { id name } } } } }'
  v=$(jq -n --arg teamKey "$team_key" '{teamKey:$teamKey}')
  data=$(gql "$q" "$v")
  state_id=$(printf '%s' "$data" | jq -r --arg n "$state_name" '.data.teams.nodes[0].states.nodes[]? | select(.name == $n) | .id' | head -n1)
  if [ -z "$state_id" ]; then
    echo "could not find Linear state: $state_name for team $team_key" >&2
    return 1
  fi
  printf '%s' "$state_id"
}

update_state() {
  ticket_id=$(jq -r '.input.ticket_id // empty' "$req")
  state_name=$(jq -r '.input.state_name // empty' "$req")
  team_key=$(jq -r '.input.team_key // .provider_config.team_key // "ENG"' "$req")
  if [ -z "$ticket_id" ] || [ -z "$state_name" ]; then
    echo "ticket_id and state_name are required" >&2
    return 1
  fi
  state_id=$(resolve_state_id "$team_key" "$state_name")
  q='mutation UpdateIssueState($issueId: String!, $stateId: String!) { issueUpdate(id: $issueId, input: { stateId: $stateId }) { success issue { id identifier } } }'
  v=$(jq -n --arg issueId "$ticket_id" --arg stateId "$state_id" '{issueId:$issueId,stateId:$stateId}')
  data=$(gql "$q" "$v")
  success=$(printf '%s' "$data" | jq -r '.data.issueUpdate.success')
  if [ "$success" != "true" ]; then
    echo "issueUpdate returned success=false" >&2
    return 1
  fi
  outputs=$(printf '%s' "$data" | jq -c '{updated:true,ticket_id:.data.issueUpdate.issue.id,ticket_identifier:.data.issueUpdate.issue.identifier}')
  emit_result "$outputs" "updated issue state"
}

comment_pr() {
  ticket_id=$(jq -r '.input.ticket_id // empty' "$req")
  pr_url=$(jq -r '.input.pr_url // empty' "$req")
  if [ -z "$ticket_id" ] || [ -z "$pr_url" ]; then
    echo "ticket_id and pr_url are required" >&2
    return 1
  fi
  body="PR opened: $pr_url"
  q='mutation AddComment($issueId: String!, $body: String!) { commentCreate(input: { issueId: $issueId, body: $body }) { success comment { id } } }'
  v=$(jq -n --arg issueId "$ticket_id" --arg body "$body" '{issueId:$issueId,body:$body}')
  data=$(gql "$q" "$v")
  success=$(printf '%s' "$data" | jq -r '.data.commentCreate.success')
  if [ "$success" != "true" ]; then
    echo "commentCreate returned success=false" >&2
    return 1
  fi
  outputs=$(printf '%s' "$data" | jq -c --arg pr_url "$pr_url" '{commented:true,pr_url:$pr_url,comment_id:.data.commentCreate.comment.id}')
  emit_result "$outputs" "commented PR link"
}

case "$capability" in
  linear.ticket.pick_planned)
    pick_planned
    ;;
  linear.ticket.claim)
    update_state
    ;;
  linear.ticket.mark_in_review)
    update_state
    ;;
  linear.ticket.comment_pr)
    comment_pr
    ;;
  *)
    echo "unsupported capability $capability" >&2
    exit 1
    ;;
esac

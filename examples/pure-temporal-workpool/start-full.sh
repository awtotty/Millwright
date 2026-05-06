#!/usr/bin/env bash
set -euo pipefail

# Convenience launcher for full end-to-end polling mode:
# 1) starts Temporal dev server if needed
# 2) starts worker
# 3) starts poller with dry-run=false

ROOT_DIR="$(cd "$(dirname "$0")/../.." && pwd)"
EXAMPLE_DIR="$ROOT_DIR/examples/pure-temporal-workpool"

TASK_QUEUE="${TASK_QUEUE:-factory-linear-planned-to-pr}"
FACTORY_NAME="${FACTORY_NAME:-linear-planned-to-pr}"
TEAM_KEY="${TEAM_KEY:-ENG}"
PLANNED_STATE="${PLANNED_STATE:-Planned}"
IN_PROGRESS_STATE="${IN_PROGRESS_STATE:-In Progress}"
IN_REVIEW_STATE="${IN_REVIEW_STATE:-In Review}"
BASE_BRANCH="${BASE_BRANCH:-main}"
MODEL="${MODEL:-sonnet}"
INTERVAL="${INTERVAL:-90s}"
TEMPORAL_ADDRESS="${TEMPORAL_ADDRESS:-localhost:7233}"
TEMPORAL_NAMESPACE="${TEMPORAL_NAMESPACE:-default}"

if [[ -z "${LINEAR_API_KEY:-}" ]]; then
  echo "error: LINEAR_API_KEY is required" >&2
  exit 1
fi

if ! command -v temporal >/dev/null 2>&1; then
  echo "error: temporal CLI not found on PATH" >&2
  exit 1
fi

if ! command -v go >/dev/null 2>&1; then
  echo "error: go not found on PATH" >&2
  exit 1
fi

if ! command -v claude >/dev/null 2>&1; then
  echo "error: claude CLI not found on PATH" >&2
  exit 1
fi

if ! command -v gh >/dev/null 2>&1; then
  echo "error: gh CLI not found on PATH" >&2
  exit 1
fi

PIDS=()
cleanup() {
  set +e
  for pid in "${PIDS[@]:-}"; do
    kill "$pid" >/dev/null 2>&1 || true
  done
}
trap cleanup EXIT INT TERM

is_temporal_up() {
  if command -v nc >/dev/null 2>&1; then
    nc -z localhost 7233 >/dev/null 2>&1
    return $?
  fi
  (echo > /dev/tcp/localhost/7233) >/dev/null 2>&1
}

if ! is_temporal_up; then
  echo "[start-full] starting Temporal dev server..."
  temporal server start-dev >/tmp/mw-pure-temporal-server.log 2>&1 &
  PIDS+=("$!")
  for _ in {1..90}; do
    if is_temporal_up; then
      break
    fi
    sleep 1
  done
  if ! is_temporal_up; then
    echo "error: Temporal dev server did not become reachable at ${TEMPORAL_ADDRESS}" >&2
    exit 1
  fi
else
  echo "[start-full] Temporal already reachable at ${TEMPORAL_ADDRESS}"
fi

echo "[start-full] starting worker on queue ${TASK_QUEUE}..."
(
  cd "$ROOT_DIR"
  go run ./examples/pure-temporal-workpool worker \
    --address "$TEMPORAL_ADDRESS" \
    --namespace "$TEMPORAL_NAMESPACE" \
    --task-queue "$TASK_QUEUE"
) >/tmp/mw-pure-temporal-worker.log 2>&1 &
PIDS+=("$!")

sleep 2

echo "[start-full] starting immediate run (dry-run=false)..."
(
  cd "$ROOT_DIR"
  go run ./examples/pure-temporal-workpool run \
    --address "$TEMPORAL_ADDRESS" \
    --namespace "$TEMPORAL_NAMESPACE" \
    --task-queue "$TASK_QUEUE" \
    --factory "$FACTORY_NAME" \
    --team "$TEAM_KEY" \
    --planned-state "$PLANNED_STATE" \
    --in-progress-state "$IN_PROGRESS_STATE" \
    --in-review-state "$IN_REVIEW_STATE" \
    --base-branch "$BASE_BRANCH" \
    --model "$MODEL" \
    --dry-run=false
)

echo "[start-full] starting poller loop (dry-run=false, interval=${INTERVAL})..."
echo "[start-full] logs:"
echo "  Temporal: /tmp/mw-pure-temporal-server.log"
echo "  Worker:   /tmp/mw-pure-temporal-worker.log"

cd "$ROOT_DIR"
exec go run ./examples/pure-temporal-workpool poller \
  --address "$TEMPORAL_ADDRESS" \
  --namespace "$TEMPORAL_NAMESPACE" \
  --task-queue "$TASK_QUEUE" \
  --factory "$FACTORY_NAME" \
  --team "$TEAM_KEY" \
  --planned-state "$PLANNED_STATE" \
  --in-progress-state "$IN_PROGRESS_STATE" \
  --in-review-state "$IN_REVIEW_STATE" \
  --base-branch "$BASE_BRANCH" \
  --model "$MODEL" \
  --interval "$INTERVAL" \
  --dry-run=false

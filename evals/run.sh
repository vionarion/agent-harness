#!/usr/bin/env bash
# Runs a small fixed task set against the harness binary for each configured
# model, grades the resulting workspace deterministically, and writes a
# dated markdown + JSON report under evals/results/.
#
# Usage: evals/run.sh [config1.yaml config2.yaml ...]
#   (defaults to every evals/configs/*.yaml)
# Requires the harness binary built at bin/harness (make build) and the
# API key env vars named in each config's api_key_env already exported.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
HARNESS="$ROOT/bin/harness"
CONFIGS_DIR="$ROOT/evals/configs"
TASKS_DIR="$ROOT/evals/tasks"
RESULTS_DIR="$ROOT/evals/results"
DATE_TAG="$(date +%Y-%m-%d)"

if [ ! -x "$HARNESS" ]; then
  echo "building harness..." >&2
  (cd "$ROOT" && go build -trimpath -o bin/harness ./cmd/harness)
fi

configs=("$@")
if [ ${#configs[@]} -eq 0 ]; then
  configs=("$CONFIGS_DIR"/*.yaml)
fi

json_rows=()
md_rows=()

for cfg in "${configs[@]}"; do
  model_name="$(basename "$cfg" .yaml)"
  for task_file in "$TASKS_DIR"/*.txt; do
    task_name="$(basename "$task_file" .txt)"
    work="$(mktemp -d)"
    trap 'rm -rf "$work"' EXIT

    case "$task_name" in
      02-count-words)
        printf 'alpha beta gamma delta epsilon\n' > "$work/data.txt"
        expect_file="summary.txt"
        expect_grep='^5$'
        ;;
      03-edit-file)
        printf 'debug=false\nother=1\n' > "$work/config.txt"
        expect_file="config.txt"
        expect_grep='^debug=true$'
        ;;
      01-create-file)
        expect_file="hello.txt"
        expect_grep='^OK$'
        ;;
      *)
        expect_file=""
        expect_grep=""
        ;;
    esac

    run_cfg="$work/harness.yaml"
    sed "s|workspace_root: \.|workspace_root: $work|; s|dir: sessions|dir: $work/sessions|" "$cfg" > "$run_cfg"

    start_ts=$(date +%s.%N)
    transcript="$work/transcript.txt"
    set +e
    { cat "$task_file"; echo "/exit"; } \
      | timeout 90 nice -n 10 "$HARNESS" -config "$run_cfg" -yes > "$transcript" 2>&1
    rc=$?
    set -e
    end_ts=$(date +%s.%N)
    elapsed=$(awk -v a="$start_ts" -v b="$end_ts" 'BEGIN{printf "%.1f", b-a}')

    pass="false"
    if [ -n "$expect_file" ] && [ -f "$work/$expect_file" ] && grep -qE "$expect_grep" "$work/$expect_file"; then
      pass="true"
    fi
    if [ "$rc" -ne 0 ]; then
      pass="false"
    fi

    echo "$model_name / $task_name: pass=$pass elapsed=${elapsed}s rc=$rc"
    json_rows+=("{\"model\":\"$model_name\",\"task\":\"$task_name\",\"pass\":$pass,\"elapsed_s\":$elapsed,\"rc\":$rc}")
    md_rows+=("| $model_name | $task_name | $([ "$pass" = true ] && echo yes || echo no) | ${elapsed}s |")

    rm -rf "$work"
    trap - EXIT
  done
done

mkdir -p "$RESULTS_DIR"
json_out="$RESULTS_DIR/${DATE_TAG}.json"
md_out="$RESULTS_DIR/${DATE_TAG}.md"

{
  echo "["
  ( IFS=,; echo "${json_rows[*]}" )
  echo "]"
} > "$json_out"

{
  echo "# agent-harness eval — $DATE_TAG"
  echo
  echo "| model | task | pass | time |"
  echo "|---|---|---|---|"
  printf '%s\n' "${md_rows[@]}"
  echo
  total=${#md_rows[@]}
  passed=$(printf '%s\n' "${md_rows[@]}" | grep -c '| yes |' || true)
  echo "**$passed / $total passed**"
} > "$md_out"

echo "wrote $md_out"

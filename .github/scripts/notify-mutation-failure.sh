#!/usr/bin/env bash
# Tells the Zweigwerk hook that the mutation run failed. Inputs come from env.
set -euo pipefail

if [ -z "${HOOK_URL:-}" ] || [ -z "${HOOK_SECRET:-}" ]; then
  echo "::warning::ZWEIGWERK_HOOK_URL or ZWEIGWERK_HOOK_SECRET is not set, skipping notification"
  exit 0
fi

report="${REPORT_FILE:-dist/mutation/mutation-report-go.json}"
results='[]'
# No report means the run crashed before finishing.
if [ -s "$report" ]; then
  results=$(jq -c '[{suite, score, threshold, survived, report_artifact: "mutation-report-go"}]' "$report")
fi

body=$(mktemp)
jq -n -c \
  --arg repository "$REPOSITORY" \
  --arg ref "$SHA" \
  --argjson run_id "$RUN_ID" \
  --arg run_url "$RUN_URL" \
  --argjson results "$results" \
  '{event: "mutation-testing-failed", repository: $repository, ref: $ref, run_id: $run_id, run_url: $run_url, results: $results}' \
  > "$body"

signature=$(openssl dgst -sha256 -hmac "$HOOK_SECRET" -hex < "$body" | awk '{print $NF}')

curl --fail-with-body --silent --show-error \
  -X POST \
  -H "Content-Type: application/json" \
  -H "X-Signature: sha256=$signature" \
  -H "Idempotency-Key: ${RUN_ID}-${RUN_ATTEMPT}" \
  --data-binary @"$body" \
  "$HOOK_URL"

#!/usr/bin/env bash
# Turns the Stryker report into the shared report shape and a step summary.
set -euo pipefail

dir=frontend/reports/mutation
config=frontend/stryker.config.json

jq --argjson threshold "$(jq .thresholds.break "$config")" '
  [.files | to_entries[] | .key as $f | .value.mutants[]
    | {file: $f, line: .location.start.line, type: .mutatorName, status}] as $m
  | ([$m[] | select(.status == "Killed" or .status == "Timeout")] | length) as $dead
  | ([$m[] | select(.status == "Survived" or .status == "NoCoverage")] | length) as $alive
  | {
      suite: "frontend",
      score: (if $dead + $alive == 0 then 0 else ($dead / ($dead + $alive) * 10000 | round / 100) end),
      threshold: $threshold,
      killed: $dead,
      survived: $alive,
      survivors: [$m[] | select(.status == "Survived" or .status == "NoCoverage") | {file, line, type}]
    }' "$dir/mutation.json" > "$dir/mutation-report-frontend.json"

if [ -n "${GITHUB_STEP_SUMMARY:-}" ]; then
  jq -r '"### Mutation testing (frontend)\n\nEfficacy **\(.score)%**, threshold \(.threshold)%. \(.killed) killed, \(.survived) survived.\n\nSurviving mutants (first 30):\n"
    , (.survivors[:30][] | "- `\(.file):\(.line)` \(.type)")' "$dir/mutation-report-frontend.json" >> "$GITHUB_STEP_SUMMARY"
fi

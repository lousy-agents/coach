#!/bin/sh
# Recomputes every score in decisions.json from its lists. Exits 1 when a recorded score or status differs.
set -eu
file=${1:-$(dirname "$0")/decisions.json}
jq -r '
  def ratio($a; $b): if $b == 0 then 0 else $a / $b end;
  .decisions[] | . as $d
  | ratio([.premises[] | select(.verified)] | length; .premises | length) as $p
  | (.sources_for | length) as $f | (.sources_against | length) as $g
  | (([0, $f - $g] | max) / ([3, $f + $g] | max)) as $s
  | ratio([.requirements[] | select(.met)] | length; .requirements | length) as $r
  | ([.alternatives[] | ratio(.criteria_chosen_at_least_equal; .criteria_total)] | min) as $a
  | (((0.35 * $p + 0.20 * $s + 0.25 * $r + 0.20 * $a) * 1000 | round) / 1000) as $score
  | (if $score >= 0.75 and $p >= 0.6 and $r == 1 and (.alternatives | length) >= 2 then "supported" else "low_confidence" end) as $status
  | [.id, $score, $status, (if .score == $score and .status == $status then "ok" else "MISMATCH recorded \(.score) \(.status)" end), .title] | @tsv
' "$file" | { bad=0; while IFS= read -r line; do printf '%s\n' "$line"; case $line in *MISMATCH*) bad=1 ;; esac; done; exit $bad; }

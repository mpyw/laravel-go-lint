#!/usr/bin/env bash
# Prints a #print axioms line for every theorem under LaravelGoLint/, in
# Core/ and in each area's folder, so verify.sh can check that Axioms.lean
# leaves none out. A file may hold no theorem, as Core/Outcome.lean does.

set -euo pipefail
cd "$(dirname "$0")"

for f in LaravelGoLint/*/*.lean; do
    ns=$(grep -m1 -oE '^namespace [A-Za-z.]+' "$f" | cut -d' ' -f2)
    { grep -oE "^(private )?theorem [A-Za-z_0-9'.]+" "$f" || true; } | awk -v ns="$ns" '$1 == "theorem" {print "#print axioms " ns "." $2}'
done | sort

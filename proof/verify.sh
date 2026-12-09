#!/usr/bin/env bash
# Builds the proofs, and fails when a theorem rests on an axiom beyond
# Lean's standard three, such as sorryAx.

set -euo pipefail
cd "$(dirname "$0")"

lake build
if ! diff <(./theorems.sh) <(grep '^#print axioms' Axioms.lean | sort) >&2; then
    echo "Axioms.lean doesn't list every theorem: rerun ./theorems.sh into it" >&2
    exit 1
fi
printed=$(lake env lean Axioms.lean)
echo "$printed"

theorems=$(grep -c '^#print axioms' Axioms.lean)
if [ "$(grep -c -E "depends on axioms|does not depend on any axioms" <<<"$printed")" -ne "$theorems" ]; then
    echo "not every theorem printed its axioms" >&2
    exit 1
fi
extra=$(grep -o 'axioms: \[[^]]*\]' <<<"$printed" | tr -d '[]' | sed 's/axioms: //' | tr ',' '\n' | tr -d ' ' | grep -v -x -e propext -e Classical.choice -e Quot.sound -e '' || true)
if [ -n "$extra" ]; then
    echo "a theorem rests on more than the standard axioms: $extra" >&2
    exit 1
fi

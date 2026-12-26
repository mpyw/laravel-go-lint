#!/usr/bin/env bash
# Fails unless every statement is covered. With an argument, writes the
# merged profile there too.
#
# LGL_COVERAGE_ONLY, such as ./internal/hint, measures that package alone, against its
# own tests, and leaves out the command. The control of this script uses it.
#
# Every package is measured against every test, so a branch the analyzer's
# fixtures reach counts for the package that holds it. The command itself
# is built with coverage and run over testdata, since its driver ends the
# process.
set -o pipefail

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
profile=$work/profile

# -count=1: analysistest reads the fixtures through go list, which the test
# cache does not see, so a cached result can miss a fixture change.
# internal/leanmodel only runs the Lean model for the leanmodel tests,
# which need Lean, and internal/oddcode, internal/random,
# internal/generated, and internal/program/vetted only serve the tests, so
# they ship nothing and aren't measured.
module=$(go list -m)
packages=$(go list ./... | grep -v -x -e "$module/internal/leanmodel" -e "$module/internal/oddcode.*" -e "$module/internal/random" -e "$module/internal/generated" -e "$module/internal/program/vetted")
if [ -n "$LGL_COVERAGE_ONLY" ]; then
	# It comes from the list, so that the control fails when the list leaves out too much.
	packages=$(grep -x -F -e "$module/${LGL_COVERAGE_ONLY#./}" <<< "$packages") || {
		echo "LGL_COVERAGE_ONLY is $LGL_COVERAGE_ONLY, which is none of the packages that coverage.sh measures"
		exit 1
	}
fi
packages=$(paste -sd, - <<< "$packages")
# -p 2: internal/readme and internal/oddcode take 5 to 6 GB each, and a runner of
# CI has 16. There, internal/oddcode takes more than the 10 minutes that go test
# gives a package.
go test -count=1 -p 2 -timeout 25m -coverpkg="$packages" -coverprofile="$profile" "${LGL_COVERAGE_ONLY:-./...}" > "$work/tests" || {
	# CI runs some packages only here, so this says which test failed.
	cat "$work/tests"
	exit 1
}

if [ -z "$LGL_COVERAGE_ONLY" ]; then
	# The command exits 3 when it reports, as it must on the model column fixtures.
	deps=$(go list -deps ./cmd/laravelgolint | grep "^$module" | paste -sd, -)
	go build -cover -coverpkg="$deps" -o "$work/laravelgolint" ./cmd/laravelgolint || exit 1
	mkdir "$work/counters"
	(cd testdata && GOCOVERDIR="$work/counters" "$work/laravelgolint" ./model/column > /dev/null 2>&1)
	status=$?
	if [ "$status" -ne 3 ]; then
		echo "laravelgolint ./model/column exited $status, want 3"
		exit 1
	fi
	go tool covdata textfmt -i="$work/counters" -o "$work/command" || exit 1
	tail -n +2 "$work/command" >> "$profile"
fi

# The profile lists a block once for each test binary. A block is covered
# when any of them ran it.
uncovered=$(awk 'NR > 1 {
	if (!($1 in count) || $3 > count[$1]) count[$1] = $3
} END {
	for (b in count) if (count[b] == 0) print b
}' "$profile" | sort)
for block in $uncovered; do
	echo "UNCOVERED    ${block#"$module"/}"
done

total=$(go tool cover -func="$profile" | awk '/^total:/ {print $3}')
echo "statement coverage $total"
[ -n "$1" ] && cp "$profile" "$1"
[ -z "$uncovered" ]

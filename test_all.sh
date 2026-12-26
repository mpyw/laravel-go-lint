#!/usr/bin/env bash
# Runs every check CI runs. Use it before committing. Most checks run
# go.laravel.com's code, so run it through scripts/sandboxed.sh, which
# blocks the network.

set -o pipefail

# Each makes a check smaller. Only a control may do that, and it sets its own.
unset LGL_COVERAGE_ONLY LGL_ODD_FIXTURES

RED='\033[0;31m'
GREEN='\033[0;32m'
NC='\033[0m'

declare -a failed_tests=()
declare -a results=()

run_test() {
    local name="$1"
    shift

    echo "=== $name ==="
    if "$@"; then
        echo -e "${GREEN}[$name] OK${NC}"
        results+=("${GREEN}PASS${NC}  $name")
    else
        echo -e "${RED}[$name] FAILED${NC}"
        failed_tests+=("$name")
        results+=("${RED}FAIL${NC}  $name")
    fi
}

run_test "test" go test ./...
run_test "coverage" ./coverage.sh
run_test "lint" golangci-lint run ./...
# shrink goes first: a declaration it would unexport becomes private to its
# file, and the analyzer then judges that narrower scope.
run_test "shrink" declscope shrink ./...
run_test "declscope" declscope ./...
# The oracle runs every case of the analyzer tests against the framework,
# and fails where the framework's panic isn't the analyzer's report.
run_test "oracle" bash -c 'cd testdata && go test -count=1 ./oracle'
run_test "schema oracle" go test -tags schemaoracle -count=1 ./internal/model/schema ./internal/validation/form ./internal/search/declared
run_test "proof" ./proof/verify.sh
# The docs pages link only to site pages and README sections, and the Pages
# workflow's unit tests pass. Neither needs MkDocs.
run_test "docs" bash -c 'python3 -I .github/scripts/check-docs-links.py && python3 -I .github/scripts/test-docs-pipeline.py'
# INVARIANTS.md's Counts table matches its rows, in every family, and its
# rows name only controls that are in mutants.
run_test "invariants" bash -c 'python3 -I scripts/check-invariants.py && python3 -I scripts/test-check-invariants.py'
# The command that moves the rows of SITES.md at a framework upgrade.
run_test "move-sites" python3 -I scripts/test-move-sites.py
# Which code gomutants runs on, and which of its survivors are new.
run_test "gomutants scripts" bash -c 'python3 -I scripts/test-gomutants-areas.py && python3 -I scripts/test-gomutants-survivors.py && python3 -I scripts/gomutants-areas.py > /dev/null'
run_test "lean model" env LGL_LEAN_MODEL="$PWD/proof/.lake/build/bin/lglmodel" go test -tags leanmodel -count=1 ./...
# The framework runs generated factory calls, and must do what the Lean
# model's port of it says. It needs the Lean model built, as above.
run_test "factory oracle" env LGL_LEAN_MODEL="$PWD/proof/.lake/build/bin/lglmodel" go test -tags factoryoracle -count=1 -timeout 45m ./internal/model/check
# The framework runs generated schedule chains and lists of ticks, and
# Check and New must say what the Lean model's ports of them say.
run_test "schedule oracle" env LGL_LEAN_MODEL="$PWD/proof/.lake/build/bin/lglmodel" go test -tags scheduleoracle -count=1 -timeout 30m ./internal/schedule/...
run_test "check-full-run" python3 -I .github/scripts/test-check-full-run.py
# CI runs the tests with -race through this one.
run_test "go-test-race" python3 -I .github/scripts/test-go-test-race.py
# Each seeded bug must make a check fail.
run_test "controls" mutpatch --fail-fast

echo ""
echo "===== Summary ====="
for r in "${results[@]}"; do
    echo -e "$r"
done
[ ${#failed_tests[@]} -eq 0 ]

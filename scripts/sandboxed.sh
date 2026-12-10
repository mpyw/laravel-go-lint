#!/usr/bin/env bash
# Runs test_all.sh with the network blocked, which is how to run the
# checks that execute go.laravel.com's code: the tests, the oracles, the
# Lean model tests, coverage.sh, and controls.sh. Only module downloads,
# which run no code, happen outside the sandbox, first.
#
# macOS only: it uses sandbox-exec with the profile in LGL_SANDBOX_PROFILE,
# by default ~/.claude/hooks/nonet.sb. Environment variables reach the
# checks, so LGL_ORACLE_SEEDS=20 scripts/sandboxed.sh runs more seeds.

set -uo pipefail
cd "$(dirname "$0")/.." || exit 2

profile=${LGL_SANDBOX_PROFILE:-$HOME/.claude/hooks/nonet.sb}

if [ "$(uname -s)" != Darwin ]; then
    echo "sandboxed.sh needs macOS sandbox-exec. Elsewhere, run ./test_all.sh in a container with no network, such as docker run --network none." >&2
    exit 2
fi
if [ ! -f "$profile" ]; then
    echo "sandboxed.sh: no sandbox profile at $profile. Set LGL_SANDBOX_PROFILE to a profile that denies outbound network." >&2
    exit 2
fi
if sandbox-exec -f "$profile" /usr/bin/curl -sS --max-time 5 -o /dev/null https://proxy.golang.org/ 2>/dev/null; then
    echo "sandboxed.sh: $profile let a request out, so it doesn't block the network. Nothing ran." >&2
    exit 2
fi

# These fetch modules and the Lean toolchain, and run none of the modules'
# code.
go mod download || exit 2
(cd testdata && go mod download) || exit 2
(cd proof && lake --version >/dev/null) || exit 2

sandbox-exec -f "$profile" env GOPROXY=off ./test_all.sh

#!/usr/bin/env bash
# Runs test_all.sh with the network blocked, which is how to run the
# checks that execute go.laravel.com's code: the tests, the oracles, the
# Lean model tests, coverage.sh, and controls.sh. Only module downloads,
# which run no code, happen outside the sandbox, first.
#
# macOS only: it uses sandbox-exec with the profile in LGL_SANDBOX_PROFILE,
# by default scripts/nonet.sb. Environment variables reach the
# checks, so LGL_ORACLE_SEEDS=20 scripts/sandboxed.sh runs more seeds.

set -uo pipefail
cd "$(dirname "$0")/.." || exit 2

profile=${LGL_SANDBOX_PROFILE:-$PWD/scripts/nonet.sb}

if [ "$(uname -s)" != Darwin ]; then
    echo "sandboxed.sh needs macOS sandbox-exec. Elsewhere, run ./test_all.sh in a container with no network, such as docker run --network none." >&2
    exit 2
fi
if [ ! -f "$profile" ]; then
    echo "sandboxed.sh: no sandbox profile at $profile. Set LGL_SANDBOX_PROFILE to a profile that denies outbound network." >&2
    exit 2
fi
# The probe must reach the network outside the sandbox and fail to
# connect inside it: curl exits 6 when it can't resolve the host and 7
# when it can't connect. Any other failure, such as the profile not
# applying, proves nothing.
probe=(/usr/bin/curl -sS --max-time 5 -o /dev/null https://proxy.golang.org/)
if ! "${probe[@]}" 2>/dev/null; then
    echo "sandboxed.sh: can't reach proxy.golang.org outside the sandbox, so the sandbox can't be checked. Nothing ran." >&2
    exit 2
fi
sandbox-exec -f "$profile" "${probe[@]}" 2>/dev/null
code=$?
if [ "$code" -ne 6 ] && [ "$code" -ne 7 ]; then
    echo "sandboxed.sh: in $profile the probe exited $code, not 6 or 7, so the profile doesn't block the network. Nothing ran." >&2
    exit 2
fi

# These fetch modules and the Lean toolchain, and run none of the modules'
# code.
go mod download || exit 2
(cd testdata && go mod download) || exit 2
(cd proof && lake --version >/dev/null) || exit 2

sandbox-exec -f "$profile" env GOPROXY=off ./test_all.sh

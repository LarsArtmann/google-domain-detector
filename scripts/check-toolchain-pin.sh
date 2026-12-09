#!/usr/bin/env bash
# Guard: go.mod must carry a toolchain pin at or above go1.27.4.
#
# The pin is the consumer remediation for GO-2026-6859 (net/http, fixed in
# go1.27.4; see SECURITY.md and CHANGELOG [0.1.2]). Out-of-band `go get`-class
# commands strip the directive silently: caught pre-push on 2026-11-20, then a
# second occurrence landed unnoticed in commit 0bf2914 (2026-11-22) and lived
# 17 days. BuildFlow runs this script as step `check-script-toolchain-pin` so
# the next strip trips the gate instead of rotting the security story.
#
# Bump `required` here (and SECURITY.md) when the floor legitimately moves.
set -euo pipefail
cd "$(dirname "$0")/.."

required="1.27.4"
pin="$(sed -n 's/^toolchain go\([0-9][0-9.]*\)$/\1/p' go.mod)"

if [[ -z "$pin" ]]; then
	echo "FAIL: go.mod carries no toolchain pin. GO-2026-6859 remediation needs go>=${required} (SECURITY.md). Re-pin with: go mod edit -toolchain=go${required}" >&2
	exit 1
fi

if [[ "$(printf '%s\n' "$required" "$pin" | sort -V | head -n1)" == "$required" ]]; then
	echo "OK: toolchain pin go${pin} (floor go${required})"
	exit 0
fi

echo "FAIL: toolchain pin go${pin} is below the required go${required} floor (GO-2026-6859 remediation, SECURITY.md). Re-pin with: go mod edit -toolchain=go${required}" >&2
exit 1

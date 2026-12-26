#!/usr/bin/env bash
# Drive a running verification instance: scripts/auto.sh <run-id> <subcommand> [args...]
# Examples: auto.sh r1 snapshot --window 2 ; auto.sh r1 press @e7 ; auto.sh r1 screenshot <file>
set -euo pipefail
if [ $# -lt 2 ]; then echo "usage: $0 <run-id> <subcommand> [args...]" >&2; exit 2; fi
RUN_ID="$1"; shift
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TEMP_ROOT="${OST_VERIFY_ROOT:-$(cygpath -u "${TEMP:-/tmp}")/opensteamtool-gui-mygo-verify}"
RUN_DIR="$TEMP_ROOT/runs/$RUN_ID"
if [ ! -f "$RUN_DIR/state.env" ]; then echo "no run state at $RUN_DIR/state.env" >&2; exit 1; fi
# shellcheck disable=SC1090
. "$RUN_DIR/state.env"
CMD="$1"; shift
if [ "$CMD" = "open" ]; then
  exec "$CLI" open --session "$SESSION" --socket "$SOCK_WIN" "$@"
fi
exec "$CLI" "$CMD" "$@" --session "$SESSION"

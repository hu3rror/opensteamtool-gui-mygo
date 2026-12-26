#!/usr/bin/env bash
# Stop the instance started for a run, close its automation session, delete the
# run directory. Evidence under evidence/<run-id> survives.
set -euo pipefail
if [ $# -ne 1 ]; then echo "usage: $0 <run-id>" >&2; exit 2; fi
RUN_ID="$1"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TEMP_ROOT="${OST_VERIFY_ROOT:-$(cygpath -u "${TEMP:-/tmp}")/opensteamtool-gui-mygo-verify}"
RUN_DIR="$TEMP_ROOT/runs/$RUN_ID"
if [ ! -f "$RUN_DIR/state.env" ]; then echo "no run state at $RUN_DIR/state.env" >&2; exit 1; fi
# shellcheck disable=SC1090
. "$RUN_DIR/state.env"

"$CLI" close --session "$SESSION" >/dev/null 2>&1 || true

kill_owned() {
  powershell -NoProfile -ExecutionPolicy Bypass -File "$SCRIPT_DIR/pid.ps1" -ExePath "$EXE_WIN" | tr -d '\r' | while read -r p; do
    [ -n "$p" ] && taskkill //PID "$p" //F >/dev/null 2>&1 || true
  done
}
kill_owned
for _ in $(seq 1 20); do
  LEFT="$(powershell -NoProfile -ExecutionPolicy Bypass -File "$SCRIPT_DIR/pid.ps1" -ExePath "$EXE_WIN" | tr -d '\r' | grep -v '^$' || true)"
  [ -z "$LEFT" ] && break
  sleep 0.25
done
LEFT="$(powershell -NoProfile -ExecutionPolicy Bypass -File "$SCRIPT_DIR/pid.ps1" -ExePath "$EXE_WIN" | tr -d '\r' | grep -v '^$' || true)"
if [ -n "$LEFT" ]; then
  echo "WARNING: process(es) still alive for $EXE_WIN: $LEFT" >&2
fi

rm -rf "$RUN_DIR"
if [ -d "$EVIDENCE_DIR" ]; then
  echo "cleaned run $RUN_ID; evidence kept at $EVIDENCE_DIR"
else
  echo "cleaned run $RUN_ID; WARNING: evidence dir missing: $EVIDENCE_DIR" >&2
  exit 1
fi

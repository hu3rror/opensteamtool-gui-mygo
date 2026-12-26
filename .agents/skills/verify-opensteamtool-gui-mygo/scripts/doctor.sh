#!/usr/bin/env bash
# Read-only health check of a verification run: scripts/doctor.sh <run-id>
set -euo pipefail
if [ $# -ne 1 ]; then echo "usage: $0 <run-id>" >&2; exit 2; fi
RUN_ID="$1"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TEMP_ROOT="${OST_VERIFY_ROOT:-$(cygpath -u "${TEMP:-/tmp}")/opensteamtool-gui-mygo-verify}"
RUN_DIR="$TEMP_ROOT/runs/$RUN_ID"
FAIL=0
fail() { echo "FAIL: $*"; FAIL=1; }
ok() { echo "OK: $*"; }

[ -f "$RUN_DIR/state.env" ] || { echo "FAIL: no state at $RUN_DIR/state.env"; exit 1; }
# shellcheck disable=SC1090
. "$RUN_DIR/state.env"

[ -x "$EXE" ] && ok "app exe present: $EXE" || fail "app exe missing: $EXE"
[ -x "$CLI" ] && ok "automation CLI present: $CLI" || fail "automation CLI missing: $CLI"
[ -d "$EVIDENCE_DIR" ] && ok "evidence dir present: $EVIDENCE_DIR" || fail "evidence dir missing: $EVIDENCE_DIR"
if [ -f "$RUN_DIR/tool/config.json" ]; then
  ok "config.json present"
else
  ok "config.json absent (first-run wizard expected)"
fi

LIVE_PIDS="$(powershell -NoProfile -ExecutionPolicy Bypass -File "$SCRIPT_DIR/pid.ps1" -ExePath "$EXE_WIN" | tr -d '\r' | grep -v '^$' || true)"
if echo "$LIVE_PIDS" | grep -qx "$PID"; then
  ok "process $PID alive and owned by this run"
else
  fail "recorded PID $PID not running for $EXE_WIN (live: ${LIVE_PIDS:-none})"
fi

if [ -S "$SOCK" ] || [ -f "$SOCK" ]; then ok "automation socket present"; else fail "automation socket missing: $SOCK"; fi

if OUT="$("$CLI" windows --session "$SESSION" 2>&1)"; then
  if echo "$OUT" | grep -q "OpenSteamTool Manager MyGo"; then
    ok "automation attached; windows:"
    echo "$OUT"
  else
    fail "automation answered but main window missing: $OUT"
  fi
else
  fail "automation not answering: $OUT"
fi

if [ "$FAIL" = 1 ]; then echo "DOCTOR: NOT READY"; exit 1; fi
echo "DOCTOR: READY"

#!/usr/bin/env bash
# Build the e2e app + automation CLI, seed an isolated run directory, start the app.
# Usage: scripts/launch.sh <run-id> [--empty | --config <file>] [--seed-patch]
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/../../../.." && pwd)"

if [ $# -lt 1 ]; then
  echo "usage: $0 <run-id> [--empty | --config <file>] [--seed-patch]" >&2
  exit 2
fi
RUN_ID="$1"; shift
case "$RUN_ID" in
  *[!A-Za-z0-9._-]*|"") echo "run-id must be [A-Za-z0-9._-]+" >&2; exit 2 ;;
esac
MODE="seeded"; CONFIG_SRC=""; SEED_PATCH=0
while [ $# -gt 0 ]; do
  case "$1" in
    --empty) MODE="empty"; shift ;;
    --config) MODE="config"; CONFIG_SRC="${2:-}"; shift 2 ;;
    --seed-patch) SEED_PATCH=1; shift ;;
    *) echo "unknown argument: $1" >&2; exit 2 ;;
  esac
done
if [ "$MODE" = "config" ] && [ -z "$CONFIG_SRC" ]; then echo "--config needs a file" >&2; exit 2; fi
if [ "$MODE" = "config" ] && [ ! -f "$CONFIG_SRC" ]; then echo "config file not found: $CONFIG_SRC" >&2; exit 2; fi

# Git Bash resolves the Windows %TEMP% here; fall back to /tmp only if unset.
TEMP_ROOT="${OST_VERIFY_ROOT:-}"
if [ -z "$TEMP_ROOT" ]; then
  TMP_BASE="$(cygpath -u "${TEMP:-/tmp}")"
  TEMP_ROOT="$TMP_BASE/opensteamtool-gui-mygo-verify"
fi
mkdir -p "$TEMP_ROOT"
TEMP_ROOT="$(cd "$TEMP_ROOT" && pwd)"
RUN_DIR="$TEMP_ROOT/runs/$RUN_ID"
EVIDENCE_DIR="$TEMP_ROOT/evidence/$RUN_ID"
BIN_DIR="$TEMP_ROOT/bin"

if [ -d "$RUN_DIR" ]; then
  echo "run directory already exists: $RUN_DIR" >&2
  echo "run scripts/cleanup.sh $RUN_ID first, or pick another run-id" >&2
  exit 1
fi

mkdir -p "$RUN_DIR/tool" "$RUN_DIR/tmp" "$RUN_DIR/steam" "$EVIDENCE_DIR" "$BIN_DIR"

echo "==> building mygo-automation CLI"
(cd "$REPO_ROOT" && go build -o "$BIN_DIR/mygo-automation.exe" github.com/egoist/mygo/plugins/automation/cmd/mygo-automation)
CLI="$BIN_DIR/mygo-automation.exe"

echo "==> building app with e2e tag"
EXE="$RUN_DIR/tool/opensteamtool-gui-mygo.exe"
(cd "$REPO_ROOT" && go build -tags e2e -o "$EXE" .)

# Fake Steam dir: only steam.exe is needed for the path to be valid and for the
# health row to report missing core files.
: > "$RUN_DIR/steam/steam.exe"

STEAM_WIN="$(cygpath -m "$RUN_DIR/steam")"
if [ "$MODE" = "config" ]; then
  cp "$CONFIG_SRC" "$RUN_DIR/tool/config.json"
elif [ "$MODE" = "seeded" ]; then
  cat > "$RUN_DIR/tool/config.json" <<EOF
{
  "version": 1,
  "steam_path": "$STEAM_WIN",
  "language": "en",
  "theme": "system",
  "patch_source": "community",
  "entry": "default",
  "deployment_snapshot": null,
  "tray_notice_shown": true
}
EOF
fi

if [ "$SEED_PATCH" = 1 ]; then
  PATCH_DIR="$RUN_DIR/tool/patches/community"
  mkdir -p "$PATCH_DIR"
  printf 'seed-1\n' > "$PATCH_DIR/version.txt"
  printf 'seed OpenSteamTool payload' > "$PATCH_DIR/OpenSteamTool.dll"
  printf 'seed dwmapi entry' > "$PATCH_DIR/dwmapi.dll"
fi

EXE_WIN="$(cygpath -w "$EXE")"
SOCK="$RUN_DIR/app.sock"
SOCK_WIN="$(cygpath -w "$SOCK")"
TMP_WIN="$(cygpath -w "$RUN_DIR/tmp")"
SESSION="ost-$RUN_ID"

echo "==> starting app"
TEMP="$TMP_WIN" TMP="$TMP_WIN" MYGO_AUTOMATION="$SOCK_WIN" \
  "$EXE" >"$RUN_DIR/app.out" 2>"$RUN_DIR/app.err" &
APP_BG_PID=$!

PID=""
for _ in $(seq 1 40); do
  PID="$(powershell -NoProfile -ExecutionPolicy Bypass -File "$SCRIPT_DIR/pid.ps1" -ExePath "$EXE_WIN" | tr -d '\r' | head -1 || true)"
  [ -n "$PID" ] && break
  sleep 0.25
done
if [ -z "$PID" ]; then
  echo "app process did not start; stderr:" >&2
  cat "$RUN_DIR/app.err" >&2 || true
  rm -rf "$RUN_DIR"
  exit 1
fi

READY=0
for _ in $(seq 1 60); do
  if OUT="$("$CLI" open --session "$SESSION" --socket "$SOCK_WIN" 2>&1)"; then
    if echo "$OUT" | grep -q "OpenSteamTool Manager MyGo"; then READY=1; break; fi
  fi
  sleep 0.5
done
if [ "$READY" != 1 ]; then
  echo "app did not become ready; app.err:" >&2
  cat "$RUN_DIR/app.err" >&2 || true
  powershell -NoProfile -ExecutionPolicy Bypass -File "$SCRIPT_DIR/pid.ps1" -ExePath "$EXE_WIN" | while read -r p; do [ -n "$p" ] && taskkill //PID "$p" //F >/dev/null 2>&1 || true; done
  rm -rf "$RUN_DIR"
  exit 1
fi

cat > "$RUN_DIR/state.env" <<EOF
RUN_ID="$RUN_ID"
RUN_DIR="$RUN_DIR"
EVIDENCE_DIR="$EVIDENCE_DIR"
EXE="$EXE"
EXE_WIN="$EXE_WIN"
CLI="$CLI"
SOCK="$SOCK"
SOCK_WIN="$SOCK_WIN"
SESSION="$SESSION"
PID="$PID"
EOF

echo "RUN_DIR=$RUN_DIR"
echo "EVIDENCE_DIR=$EVIDENCE_DIR"
echo "SESSION=$SESSION"
echo "PID=$PID"
echo "windows:"
echo "$OUT"

---
name: verify-opensteamtool-gui-mygo
description: Drive the real OpenSteamTool Manager MyGo native Windows desktop app (MyGo + Breeze UI) through its e2e automation socket to prove a user-facing feature end to end. Use when changing the app's UI, settings, wizard, patch source, apply/uninstall or compatibility flows and you need evidence from the built app instead of the headless ui.NewTester tests.
---

# Verify OpenSteamTool Manager MyGo

Surface: one native Windows desktop app (Go + MyGo + Breeze UI), no web view, no frontend. Primary drive path: build with `-tags e2e` (the repo's `automation_e2e.go`) and drive the real window through the MyGo automation CLI. The repo's `go test ./...` headless `ui.NewTester` tests are not a substitute: they never create a real window, tray, or native services.

All commands below assume the repository root and Git Bash on Windows. `$TEMP` is resolved with `cygpath`; paths print as MSYS `/tmp/...` which is Windows `%TEMP%\\...`.

## Launch

```bash
bash .agents/skills/verify-opensteamtool-gui-mygo/scripts/launch.sh <run-id> [--empty | --config <file>] [--seed-patch]
```

- `<run-id>` must match `[A-Za-z0-9._-]+`. Each run gets its own directory `%TEMP%/opensteamtool-gui-mygo-verify/runs/<run-id>/`, its own copy of the app exe (`tool/opensteamtool-gui-mygo.exe`), its own automation socket (`app.sock`), its own `tmp/` and its own fake Steam dir (`steam/`, containing an empty `steam.exe`).
- The helper builds the local `mygo-automation.exe` once into `%TEMP%/opensteamtool-gui-mygo-verify/bin/` (no global install), builds the app with `go build -tags e2e`, and starts it with `TEMP`, `TMP` and `MYGO_AUTOMATION` set for that run. The per-run `TEMP`/`TMP` override is what isolates MyGo's single-instance lock; without it a second instance (including the user's own running app) exits immediately. Keep the override. Updater preferences and window state (`updater.json`) still live in the real user data dir, so they are shared with the user's app.
- Config modes: default seeds `tool/config.json` with `language: en`, `patch_source: community`, `steam_path` pointing at the run's fake Steam dir, not applied. `--empty` writes no config, so the first-run wizard opens. `--config <file>` copies your own config over `tool/config.json`. `--seed-patch` seeds a complete offline community patch cache in `tool/patches/community/` (`version.txt`, `OpenSteamTool.dll`, `dwmapi.dll`) before launch, so Apply is enabled without touching the network.
- Ready means the automation CLI `open` succeeds and lists window `w1 [content] "OpenSteamTool Manager MyGo"`. `launch.sh` waits for that and prints `RUN_DIR`, `EVIDENCE_DIR`, `SESSION=ost-<run-id>`, `PID` and the window list.
- Teardown is `bash .agents/skills/verify-opensteamtool-gui-mygo/scripts/cleanup.sh <run-id>` (see Cleanup).

## Doctor

```bash
bash .agents/skills/verify-opensteamtool-gui-mygo/scripts/doctor.sh <run-id>
```

Read-only. Checks the run state file, exe and CLI presence, evidence dir, config presence, that the recorded PID is alive and whose `ExecutablePath` equals this run's exe, that the socket exists, and that `windows` answers with the main window. Prints `DOCTOR: READY` or `DOCTOR: NOT READY` and exits non-zero. Run it first whenever a command stops answering.

## Drive

```bash
bash .agents/skills/verify-opensteamtool-gui-mygo/scripts/auto.sh <run-id> <subcommand> [args...]
```

Wraps `mygo-automation` with the run's session. Real subcommands (from `mygo-automation help`):

| Command | Use |
|---|---|
| `windows` / `window <n>` | list windows / pick the window commands target |
| `snapshot` (`--window <n>` `-i` `--full` `--json`) | element tree with `@eN` refs and roles/states (`disabled`, `checked`, `offscreen`, `value="..."`) |
| `diff` | what changed since the last snapshot or diff |
| `press <ref>` / `focus <ref>` | press a button/radio/switch/listItem/popUpButton/disclosure |
| `fill <ref> <text>` | set a text field |
| `key <key>...`, `type <text>`, `menu <label>` | keyboard, text, menu |
| `screenshot <file.png>` | save a PNG of the app window |
| `wait [<sel>] [--text s] [--gone]` | wait for state |
| `open` / `close` | attach a session / end it (app keeps running) |

Driving rules that were verified on this repo:

- Selectors are only `@eN` refs (or `key=...`/`id=<digits>`). Text labels are not selectors; passing a label returns `error: selector "Settings": write a ref (@e7), key=<key> or id=<digits>`. The app's widgets set no explicit keys, so always read the ref from a fresh `snapshot`.
- Session window target persists: after `snapshot --window 2` on the Settings window, a plain `snapshot` still targets window 2. Pass `--window 1` explicitly to capture the main window again.
- A pop-up button opens an overlay at the end of the snapshot: `press <popUpButton ref>`, take a new snapshot, then `press <listItem ref>`. Example: Settings Language popUpButton `@e39` → list items “Follow system”, “简体中文”, “English”; pressing the “简体中文” listItem switches the whole UI live and persists `"language": "zh"`.
- The main window title is `OpenSteamTool Manager MyGo`; the Settings window title is `Settings` (English) or `设置` (Chinese) and only updates the next time the window is shown.
- Buttons marked `disabled` in the snapshot do nothing; check the snapshot instead of forcing them.
- `fill` updates the field text but fields that commit on submit/blur (wizard Steam path, Settings custom repository) only apply the value after `key Enter` (or focus loss). Wizard step 3 Next stays disabled until the path is committed.
- Main window refs change after every state change; re-snapshot before each click. Snapshot refs are only valid for the session and current element tree.
- Offline behavior: only UI actions that do not hit GitHub are safe for routine proofs. “Check for patch updates”, “Check for app updates”, “Check for updates”, wizard step 4 download and tray “Restart Steam” are real network/Steam actions.

## Evidence

Proof artifacts go to `%TEMP%/opensteamtool-gui-mygo-verify/evidence/<run-id>/` (the `EVIDENCE_DIR` printed by `launch.sh`). That directory is outside `runs/<run-id>`, so `cleanup.sh` never removes it.

Proof standards for this app:

- Drive the built e2e app through user-visible controls (refs from `snapshot`); do not claim behavior from headless tests.
- Capture the action and the result: the snapshot before the action, the new snapshot after, and any screenshot of the resulting window. Save `screenshot <EVIDENCE_DIR>/<name>.png`.
- Verify side effects on disk as well as on screen: copy `runs/<run-id>/tool/config.json` (and `patches/` or `<steam>/bin` when the journey touches them) into `EVIDENCE_DIR` before cleanup. For example, changing Settings → Language must show a Chinese snapshot **and** `"language": "zh"` in the copied config.
- Seeding preconditions through `launch.sh --config` or the fake Steam dir is allowed; editing config after the action, or calling internal setters, is not proof.
- `-tags e2e` only adds the automation plugin; the rest of the app is production code and network/Steam calls are real. The app has no dry-run mode. Avoid “Check for patch updates” unless the test is specifically about network behavior and network access is acceptable.
- Note in the report which feature files in `features/` the run covered.

## Cleanup

```bash
bash .agents/skills/verify-opensteamtool-gui-mygo/scripts/cleanup.sh <run-id>
```

Closes the run's automation session, kills only processes whose `ExecutablePath` equals this run's `runs/<run-id>/tool/opensteamtool-gui-mygo.exe` (never by process name), waits for them to exit, removes `runs/<run-id>`, and prints the surviving evidence path. Run cleanup after every failed or partial attempt too. If you launched anything outside these helpers, close its session with `mygo-automation close --session <name>` and stop only that process by its own PID/path.

## Helpers

All helpers live in `.agents/skills/verify-opensteamtool-gui-mygo/scripts/` and are executable:

- `launch.sh <run-id> [--empty | --config <file>] [--seed-patch]` — build, seed (config, fake Steam dir, optional cached patch), start, wait for readiness; prints run/evidence paths.
- `doctor.sh <run-id>` — read-only instance health check.
- `auto.sh <run-id> <subcommand> [args...]` — drive the run's automation session.
- `cleanup.sh <run-id>` — stop the run's process, close session, delete run dir, keep evidence.
- `pid.ps1 -ExePath <windows path>` — PowerShell helper used by the above to list PIDs by exact executable path.

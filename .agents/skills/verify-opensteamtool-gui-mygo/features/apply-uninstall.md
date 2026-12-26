# Apply and uninstall patch

## Sub-features

- Apply validates that the selected source's cached patch is present and complete, deploys its files into the Steam dir, and starts Steam. A `deployment_snapshot` is recorded in `config.json` only after Steam starts successfully.
- Layout A (OpenSteamTool sources) deploys `bin/OpenSteamTool.dll` + `bin/dwmapi.dll` (default entry) and optional `bin/xinput1_4.dll` (ADR-0014). The early entry (`bin/version.dll`) is not selectable in this build.
- Layout B (SteamDaddy) deploys `SteamDaddy.dll`, `xinput1_4.dll` and `version.dll` to the Steam root; optional `cloud_redirect.dll` and user-owned `steamdaddy.toml` are kept, and `dwmapi.dll` is forbidden.
- Removal is offered when the layout's patch files exist in the Steam dir: “Remove the patch” (Steam not running), “Remove the patch and restart Steam” (Steam not running), or “Exit Steam and remove the patch” (Steam running replaces plain removal); the tray menu gains the Exit variant. Removal deletes the layout's files and layout-A legacy root copies, and does not write `config.json` (a recorded `deployment_snapshot` stays in the file).
- Closing the window while applied hides to the tray instead of exiting; a Yes/No confirm dialog appears for non-destructive exit while applied and for destructive actions when Steam is running.

## How to get to it (user POV)

Main screen → “Apply patch and start Steam” (enabled only when the selected source's patch is downloaded and complete). Removal actions are on the main screen once patch files are deployed.

## Driving it with mygo-automation

```bash
S=.agents/skills/verify-opensteamtool-gui-mygo/scripts
bash $S/launch.sh apply1 --seed-patch
EV=/tmp/opensteamtool-gui-mygo-verify/evidence/apply1
bash $S/auto.sh apply1 snapshot --window 1 > "$EV/01-main-before.txt"
# seeded baseline: Apply patch and start Steam is enabled (@e5)
bash $S/auto.sh apply1 press @e5
sleep 3
bash $S/auto.sh apply1 snapshot --window 1 > "$EV/02-after-apply.txt"
ls /tmp/opensteamtool-gui-mygo-verify/runs/apply1/steam/bin > "$EV/03-steam-bin.txt" 2>&1
cp /tmp/opensteamtool-gui-mygo-verify/runs/apply1/tool/config.json "$EV/04-config.json"
# press “Remove the patch” from 02-after-apply.txt (@e6)
bash $S/auto.sh apply1 press @e6
bash $S/auto.sh apply1 snapshot --window 1 > "$EV/05-after-remove.txt"
ls /tmp/opensteamtool-gui-mygo-verify/runs/apply1/steam/bin > "$EV/06-steam-bin-after.txt" 2>&1
cp /tmp/opensteamtool-gui-mygo-verify/runs/apply1/tool/config.json "$EV/07-config-after.json"
bash $S/cleanup.sh apply1
```

Observable end state with the empty fake `steam.exe` stub: apply fails with status “Patch failed to apply”, result label “Failed to start Steam”, `<run>/steam/bin/` contains `OpenSteamTool.dll` and `dwmapi.dll`, `config.json` still has `"deployment_snapshot": null`, and the removal buttons are visible. After “Remove the patch”, status returns to “Not applied”, result label “Patch removed”, `<run>/steam/bin/` is empty, and `deployment_snapshot` stays `null`. Verified in run `app1` (a successful apply with a real Steam start is not covered with a fake Steam dir; when it succeeds, `deployment_snapshot` is recorded and stays after removal).

## Gotchas

- `--seed-patch` writes a complete offline community cache before launch. Missing any required member (`OpenSteamTool.dll`, `dwmapi.dll` for default entry) leaves the patch incomplete and Apply disabled.
- Cache state is recomputed only at startup and on config writes (`settings.go`), not by polling; seeding the cache into a running instance needs a config write (for example a Theme/Language change) or a relaunch.
- Apply spawns `<fake steam>/steam.exe`, which is an empty file in the verification Steam dir, so Steam start always fails there and the launch-failure state above is the expected result. Confirm-dialog and tray behavior tied to a running Steam cannot be exercised with the empty stub.
- The “Found <name>, which must be removed first” conflict gate and “Remove it and deploy” button are source-confirmed but not reached with a clean fake Steam dir.
- Do not test apply against a real Steam directory. Keep the seeded fake Steam dir inside the run directory.

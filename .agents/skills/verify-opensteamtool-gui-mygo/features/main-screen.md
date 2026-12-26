# Main screen and patch updates

## Sub-features

- Main content state: applied / not applied / patch failed, shown as an info bar and title copy, with explanatory text and progress while busy.
- Apply button gating: disabled until the selected source's patch is downloaded and complete and the Steam path is valid.
- “Check for patch updates” fetches the selected source's latest release metadata and decides whether an update exists; the separate “Download and extract the new version” button pulls the release zip into `patches/<source-slug>/` (with `version.txt` and required members), after which Apply becomes enabled once complete.
- Health risk row: “Steam core files not found” or an unsupported-build message with “Open settings”.
- Steam status row: “Steam is not running” / running, plus a busy stage and result label (for example “Patch removed”).
- Secondary removal actions appear when the selected layout's patch files are present on disk (they also appeared after a failed apply that left files deployed).

## How to get to it (user POV)

Launch the app with a saved config: the main window is “OpenSteamTool Manager MyGo” with the Settings gear at the top-right and the primary actions in the center.

## Driving it with mygo-automation

```bash
S=.agents/skills/verify-opensteamtool-gui-mygo/scripts
bash $S/launch.sh main
EV=/tmp/opensteamtool-gui-mygo-verify/evidence/main
bash $S/auto.sh main snapshot --window 1 > "$EV/01-main.txt"
bash $S/auto.sh main screenshot "$EV/02-main.png"
bash $S/auto.sh main press @e3        # ref of the Settings button in 01-main.txt
bash $S/auto.sh main windows          # expect w2 Settings
bash $S/auto.sh main snapshot --window 1 > "$EV/03-main-still.txt"
bash $S/cleanup.sh main
```

Observable end state for the seeded baseline: “Not applied”, “The patch is not downloaded.”, Apply disabled, “Check for patch updates” enabled, health “Steam core files not found”, Steam “Steam is not running”. With `launch.sh main --seed-patch`, Apply is enabled (“Apply patch and start Steam”) and the not-downloaded copy is gone. After opening Settings, `windows` lists both `w1` (main) and `w2` (Settings).

## Gotchas

- “Check for patch updates” and the download require network and are not covered by the local proof; network outcomes vary by GitHub state. The cached patch location is `<tool>/patches/<Slug(source.Key)>/`: community → `patches/community/`, custom source → slug of the repository key (for example `https://github.com/foo/bar` → `patches/foo-bar/`).
- The health row on the main screen reports “Steam core files not found” (or “The current Steam build is not supported yet”); the “Core DLL not found” badge belongs to Settings → Steam core compatibility.
- Apply actually starts `<steam>/steam.exe`. In the verification fake Steam dir that exe is empty, so applying is only for the apply/uninstall feature and should expect Steam launch to fail.
- Closing the main window exits the app when not applied; when applied (or while the wizard is open) it hides to the tray, so use `cleanup.sh`, not window close, to end a run.
- Language changes from Settings re-render the main screen live, so button text/labels in snapshots follow the selected language; refs are renumbered, re-snapshot.

# First-run wizard

## Sub-features

- Opens automatically when `config.json` is missing/unreadable or needs setup (for example an invalid language or an unusable Steam path), and from Settings → About → “Run the setup wizard again”.
- 4 steps: Language → Theme → Steam path + patch source → Download patch.
- Live language/theme preview; finishing or skipping commits language, theme, patch source and Steam path to `config.json`.
- Step 4 offers download or skip; Skip stays available only while the patch is not downloaded, and skipping still finishes the wizard.

## How to get to it (user POV)

1. Start the app with no saved config → the main window becomes the wizard (“首次运行向导 / 第 1 / 4 步” on a zh-CN system).
2. Or in Settings, press “Run the setup wizard again” (“重新运行向导” in Chinese); the wizard replaces the main window content at step 1 with the current settings.

## Driving it with mygo-automation

```bash
S=.agents/skills/verify-opensteamtool-gui-mygo/scripts
bash $S/launch.sh wiz --empty
EV=/tmp/opensteamtool-gui-mygo-verify/evidence/wiz
bash $S/auto.sh wiz snapshot --window 1 > "$EV/01-wizard-step1.txt"
# press the Language popUpButton ref from the snapshot, snapshot again, press the
# listItem for “English”, then press the Next button.
# Next → step 2 Theme (Follow system / Dark / Light, Back / Next)
# Next → step 3 Steam path: focus the textField, fill the run's fake Steam dir,
#   then key Enter to commit the path; Next becomes enabled for the committed path.
#   Observed: committing the path resets the live wizard UI to the config language.
# Step 4: press the Skip button (“跳过” / “Skip”) to close the wizard without network.
bash $S/auto.sh wiz snapshot --window 1 > "$EV/02-after-wizard.txt"
cp /tmp/opensteamtool-gui-mygo-verify/runs/wiz/tool/config.json "$EV/03-config.json"
bash $S/cleanup.sh wiz
```

Observable end state: wizard closes, main window shows the normal main screen in the chosen language; copied `config.json` has `language`, `theme`, `steam_path` (fake Steam dir) and `patch_source` (default community source unless changed in step 3), plus `version: 1`, `entry: "default"`, `deployment_snapshot: null`, and `tray_notice_shown: false` when the wizard created the file. In step 3 the Steam path is prefilled from registry/env detection when a real Steam exists on the machine; overwrite it with the run's fake dir. Opening the wizard immediately commits a detected real Steam path to disk.

## Gotchas

- On a zh-CN machine the first step is Chinese because `language` starts as `auto`; the wizard's live language picks only persist to `config.json` when the wizard finishes or is skipped. Committing the Steam path in step 3 was observed to switch the remaining wizard labels back to Chinese while `config.json` still had `language: "auto"` until Skip, after which `language: "en"` was written.
- `fill` alone does not commit the Steam path and Next stays disabled for an invalid/uncommitted path; send `key Enter` after filling the textField.
- Step 4's download button (“下载并解压”) is a real GitHub download. Use Skip unless the journey under test is the download itself.
- Rerun wizard from Settings does not reset the app language until the wizard finishes; the step-3 path commit still applies.
- Button and radio labels follow the live wizard language; read them from the snapshot instead of hard-coding English labels.

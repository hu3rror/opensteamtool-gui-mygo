# Settings window

## Sub-features

- Steam path field with “Browse…” and “Detect automatically”; “Steam core compatibility” badge and “Details” disclosure. “Details” expands component rows: `steamclient64.dll (Pattern)`, `steamui.dll (Pattern)`, `steamclient64.dll (IPC)`.
- Injection entry: Default / Early isolation. Default is always the checked value; Early isolation is disabled (not selectable) for every source in this build, and the entry card is hidden when the applied patch source is SteamDaddy (still visible while a different source is only a draft).
- Patch source radios: OpenSteam001/OpenSteamTool, huanyuejue/OpenSteamTool (default), madoiscool/BetterSteamTools, Contrary-v2/SteamDaddy-Dll, Custom repository with an address field. Selection is a draft until “Apply patch source” is pressed.
- General: Language pop-up (Follow system / 简体中文 / English), Theme pop-up (Follow system / Dark / Light; Chinese 跟随系统 / 深色 / 浅色) — persisted to `config.json` immediately and applied live.
- Lua folder group: layout folder and full path, `config/lua` for OpenSteamTool layouts and `config/stplug-in` for SteamDaddy (the group follows the drafted source), plus “Open Lua folder”; empty state when no manifest.lua exists yet.
- About: App update group (“Check for app updates”, optional “Version %s is available”), “Open the download page”, “Project page”, Program folder / User data folder, “Run the setup wizard again”.
- Switches: “Automatic app update checks”, “Automatic app update installs”.

## How to get to it (user POV)

Main window → Settings button (gear at the top-right). It opens a second window titled `Settings` / `设置`.

## Driving it with mygo-automation

```bash
S=.agents/skills/verify-opensteamtool-gui-mygo/scripts
bash $S/launch.sh set1
EV=/tmp/opensteamtool-gui-mygo-verify/evidence/set1
bash $S/auto.sh set1 snapshot --window 1 > "$EV/01-main.txt"
# press the Settings button ref from 01-main.txt (seeded EN: @e3)
bash $S/auto.sh set1 press @e3
bash $S/auto.sh set1 windows
bash $S/auto.sh set1 snapshot --window 2 > "$EV/02-settings-en.txt"
# press the Language popUpButton ref (seeded EN: @e39), snapshot again
bash $S/auto.sh set1 snapshot --window 2 > "$EV/03-language-list.txt"
# press the listItem for “简体中文” (seeded EN: @e77)
bash $S/auto.sh set1 press @e77
bash $S/auto.sh set1 snapshot --window 2 > "$EV/04-settings-zh.txt"
bash $S/auto.sh set1 screenshot "$EV/05-settings-zh.png"
bash $S/auto.sh set1 snapshot --window 1 > "$EV/06-main-zh.txt"
cp /tmp/opensteamtool-gui-mygo-verify/runs/set1/tool/config.json "$EV/07-config.json"
bash $S/cleanup.sh set1
```

Observable end state: Settings snapshot switches to Chinese labels (“Steam”, “安装路径”, “语言”, “主题” …), Language pop-up value becomes “简体中文”, main window snapshot (`--window 1`) is Chinese, and `config.json` has `"language": "zh"`. Verified in the maintain pass run `m-set`; pressing “重新运行向导” there replaced the main window with wizard step 1 in Chinese.

## Gotchas

- The Settings window title does not retitle while open; it updates the next time Settings is shown after a language change.
- Refs differ by run/language/state; the @e numbers above are only the seeded-English baseline. Re-snapshot before every press.
- The pop-up overlay lives at the end of the snapshot; after pressing a popUpButton take a fresh snapshot to find the listItem.
- “Browse…”, “Detect automatically”, “Open Lua folder”, “Program folder”, “User data folder”, “Open the download page”, “Project page”, “Check for app updates” open native dialogs/shell/network and are not part of the local proof path.
- Theme pop-up applies the theme immediately (`applyTheme`); label/color changes need a visual check via screenshot.
- The final “Automatic app update installs” switch can be reported `offscreen` in snapshots even though the window is 1120x864; scroll or use `--full` if a journey needs it.
- Patch source radios are a draft: pressing a radio alone does not change `config.json`; press “Apply patch source” to persist (see `patch-source-compatibility.md`).

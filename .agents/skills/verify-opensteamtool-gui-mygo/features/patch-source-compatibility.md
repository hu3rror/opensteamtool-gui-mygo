# Patch source and compatibility

## Sub-features

- Patch source radios in Settings: Official OpenSteam001/OpenSteamTool, Community huanyuejue/OpenSteamTool (default), BetterSteamTools madoiscool/BetterSteamTools, SteamDaddy Contrary-v2/SteamDaddy-Dll, and Custom repository. Picking a radio only edits the draft; “Apply patch source” appears when the draft resolves and differs from the committed source, and only pressing it persists `patch_source` in `config.json` (the wizard Finish/Skip also commits its step-3 choice).
- Choosing Official shows an inline warning under the radios (“The official source is long unmaintained; prefer a community-maintained one”); no dialog. Choosing SteamDaddy hides the Injection entry card after the source is applied and switches the Lua folder to `config/stplug-in`.
- Injection entry availability: Default is always selected; Early isolation is disabled for every source (and hidden when the committed layout has no early entry, for example SteamDaddy).
- Custom repository accepts a github.com repository address, optionally with `/releases`, `/releases/latest` or `/releases/tag/<tag>` suffix, and normalizes to `https://github.com/owner/repo`. Invalid input (for example http or a non-GitHub host) marks the field invalid with “Invalid address: a github.com repository address is required” and offers no Apply button.
- Compatibility: reads `steamclient64.dll` / `steamui.dll` fingerprints in the Steam dir; missing DLLs show badge “Core DLL not found”. “Details” expands component rows (`steamclient64.dll (Pattern)`, `steamui.dll (Pattern)`, `steamclient64.dll (IPC)`). A positive verdict needs matching DLL fingerprints, not the build manifest; the manifest build is only used for update hints. The cache lives under `<Steam>/opensteamtool/` and verified fingerprints are written to `<tool>/cache/verified.toml` only after a successful prewarm/ensure.

## How to get to it (user POV)

Settings window → “Patch source” radios and “Steam core compatibility” badge/“Details”. Patch source also appears on wizard step 3.

## Driving it with mygo-automation

```bash
S=.agents/skills/verify-opensteamtool-gui-mygo/scripts
bash $S/launch.sh src1
EV=/tmp/opensteamtool-gui-mygo-verify/evidence/src1
bash $S/auto.sh src1 snapshot --window 1 > "$EV/01-main.txt"
bash $S/auto.sh src1 press @e3
bash $S/auto.sh src1 snapshot --window 2 > "$EV/02-settings-en.txt"
# press “Details” (@e28 in the seeded baseline) and snapshot: component rows appear
bash $S/auto.sh src1 press @e28
bash $S/auto.sh src1 snapshot --window 2 > "$EV/03-details-open.txt"
# press SteamDaddy radio (@e34), snapshot, press the new “Apply patch source” button
bash $S/auto.sh src1 press @e34
bash $S/auto.sh src1 snapshot --window 2 > "$EV/04-draft-steamdaddy.txt"
# the Apply button ref is in 04-draft-steamdaddy.txt (offscreen is still pressable)
bash $S/auto.sh src1 snapshot --window 2 > "$EV/05-applied-steamdaddy.txt"
# then try Official radio, then Custom repository: focus the field, fill the
# address, key Enter to commit/normalize, then press “Apply patch source”.
cp /tmp/opensteamtool-gui-mygo-verify/runs/src1/tool/config.json "$EV/06-config.json"
bash $S/cleanup.sh src1
```

Observable end state: after applying SteamDaddy, `config.json` has `"patch_source": "steamdaddy"` and the Injection entry card is gone from the Settings snapshot; choosing Official shows the inline warning and `config/lua`→`config/stplug-in` draft Lua folder, and after applying Official `patch_source` is `"official"` with the entry card back (Default checked, Early isolation disabled); a valid custom address after Enter shows “Apply patch source”, and applying persists `"patch_source": "https://github.com/foo/bar"` (suffixes stripped). An invalid custom address shows “Invalid address: a github.com repository address is required” and no Apply button. Verified in run `src1`.

## Gotchas

- Selecting a radio does not write `config.json`; copy or check the config only after pressing “Apply patch source”. Before applying, the entry card and Lua folder may already reflect the draft while `config.json` still holds the old source.
- For the custom field, `fill` alone does not commit; send `key Enter` (or blur) to normalize and validate. The hint label under the radios (“A custom source needs a github.com repository address (owner/repo)”) stays visible even for a valid address; the error text appears only after an invalid submit.
- On a fake Steam dir with no core DLLs, the badge stays “Core DLL not found” and “Details” lists all three components as missing; `cache/verified.toml` and `<Steam>/opensteamtool/` are not created. Testing a positive compatible verdict needs seeded core DLL fingerprints, which is not covered by the default fake Steam dir.
- Exact refs depend on run, language and expanded sections; the numbers above are the seeded-English baseline. Re-snapshot before every press.

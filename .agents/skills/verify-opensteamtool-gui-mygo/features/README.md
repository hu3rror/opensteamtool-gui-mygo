# Feature map — OpenSteamTool Manager MyGo

Maintained verification source for the app. Each file describes one user-facing feature from the user's point of view, how to drive it with the repo verification skill, and what proves it works.

Driving harness: `.agents/skills/verify-opensteamtool-gui-mygo/SKILL.md` (`scripts/launch.sh`, `doctor.sh`, `auto.sh`, `cleanup.sh`). Harness = `mygo-automation`.

## Baseline preconditions

- Repository root on Windows, Git Bash, Go toolchain from `mise.toml`. The harness builds the e2e app and a local `mygo-automation.exe`; no global install.
- `scripts/launch.sh <run-id>` seeds `tool/config.json` (English, community source, fake Steam path) and a fake Steam dir containing only an empty `steam.exe`. `--empty` leaves no config (first-run wizard); `--seed-patch` also seeds a complete offline community patch cache under `tool/patches/community/` so Apply is enabled without network.
- The fake Steam dir has no `steamclient64.dll`/`steamui.dll` and no `package/steam_client_win64.manifest`, so compatibility shows “Core DLL not found” / “Steam core files not found”.
- Network actions (`Check for patch updates`, `Check for app updates`, wizard download) hit GitHub for real. Routine proofs should stay on local UI/settings journeys unless the feature under test is the network one.

## Driving conventions

- Always `snapshot` first and press `@eN` refs from that snapshot; labels are not selectors.
- Use `--window 1` for the main window after targeting the Settings window (`--window 2`), because the target window persists per session.
- After a popUpButton press, take a new snapshot and press the matching `listItem`.

## Proof standards and reporting

- Proof = real e2e app driven through UI refs; save before/after snapshots, a screenshot, and copies of changed files on disk into `EVIDENCE_DIR` (`%TEMP%/opensteamtool-gui-mygo-verify/evidence/<run-id>/`).
- After `cleanup.sh`, confirm the evidence files still exist.
- Report the feature file covered, the run id, evidence paths, and what remains unverified. If a precondition cannot be seeded, the journey is reported as failed with the reason in that feature's Gotchas; do not weaken the journey.

## Features

| Feature | File | What it covers |
|---|---|---|
| First-run wizard | `first-run-wizard.md` | Empty-config startup, 4 wizard steps, language/theme/path/source commit, skip |
| Main screen and patch updates | `main-screen.md` | Status row, health row, Steam row, apply gating, checking/downloading a patch |
| Apply and uninstall patch | `apply-uninstall.md` | Deploying cached patch files into Steam, applied buttons, tray/close behavior, removal |
| Settings window | `settings.md` | Path, entry, patch source, language, theme, Lua folder, About, app updates |
| Patch source and compatibility | `patch-source-compatibility.md` | Selecting built-in/custom sources, compatibility badge/details, offline cache |

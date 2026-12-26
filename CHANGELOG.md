# Changelog

## [0.14.0] - 2026-12-26

### Changed

- The app icon is now a cloud character with a green check badge. It is sized to fill the icon canvas and centered for the taskbar and tray.

## [0.13.3] - 2026-12-25

### Fixed

- Layout A deploys its patch files under `Steam\bin`, where Steam loads `dwmapi.dll`. Old layout A files left in the Steam root are cleaned on deploy and removal. A root-only deployment reads as not applied and needs a re-apply. The retired early entry is unavailable for every source, including custom sources.
## [0.13.2] - 2026-12-25

### Fixed

- The community patch source accepts its 1.5.9 release, which ships only `OpenSteamTool.dll` and `dwmapi.dll`. `xinput1_4.dll` is optional for layout A, so old packages still land it and new packages install without it. Built-in sources no longer offer the retired `version.dll` early entry.
## [0.13.1] - 2026-12-25

### Fixed

- The main window and setup wizard now open at 480×500 and 480×700 instead of 460 wide, so the title bar shows the full app name and version beside the settings gear.
## [0.13.0] - 2026-12-25

### Changed

- Settings open from a gear button at the end of the custom title bar instead of a button in the main screen. The gear appears on the main screen and in the setup wizard, with its name and tooltip in the app language.
## [0.12.0] - 2026-12-16

### Changed

- The main window goes to the tray only while the patch is applied. Without a patch, its close button ends the program and a started Steam leaves the window open, so nothing waits in the tray to be found again. With the patch applied, the close still hides the window and a stopped Steam still brings it back.

### Fixed

- The deployment state follows the patch files on the disk. The 2-second poll rereads them while no operation runs, so patch files deleted or copied in by hand now reach the main screen, the close rule and the auto-hide within one poll interval. Before, only an apply or a removal changed the state.
## [0.11.0] - 2026-12-07

### Added

- The tray menu offers **Exit Steam and remove the patch** while the patch is applied: it closes Steam, removes the layout files and leaves Steam closed. The entry exists only while the patch is applied, greys out while another operation runs, and follows the files on disk because the menu is rebuilt on each right-click. A hidden window gets the outcome as a tray balloon; a visible one keeps the result line.

### Fixed

- A failed Steam launch no longer drops the removal actions. The deployment is recomputed when the apply fails, so a patch whose files did land still offers **Remove patch** and **Remove patch and restart Steam**.

## [0.10.0] - 2026-12-05

### Added

- The About group offers **App folders**: **Program folder** opens the directory that holds the program, and **User data folder** opens the per-user data directory. The settings window now sizes by its content and grows to 864 DIPs, so the extra row still fits.

### Fixed

- **Fully compatible (cached)** no longer carries a **Cache is ready** line beneath it, which said the same thing in the same column. The line recorded an action rather than a state: a cold start with the cache already in place cleared it and ran no prewarm, so the same state showed it sometimes and not others.
- The compatibility card's details lose a second **Cache for offline use** button. It shared its condition with the button above, so the two always appeared together and named one action twice.
- The patch source rows and the **Default** / **Early isolation** pair no longer fall into separate cards. The radio group's own gap no longer spaces rows that already touch.

## [0.9.2] - 2026-12-04

### Fixed

- **Fully compatible (cached)** holds only while the cached signature file is still the one the selected patch source publishes. 0.9.1 kept a record per source but not the bytes it stored, and two sources publish different documents for one Steam fingerprint, so a source switch could keep the old verdict while the cache held the other source's document; the patch then warned at startup that `YldLoadDepotManifest` was not found.
- Applying the patch rewrites the signature cache for the selected source before Steam starts. Before, Steam could start while the cache still held the document fetched for the source used earlier.
## [0.9.1] - 2026-12-04

### Fixed

- **Fully compatible (cached)** means the cached signature file is the one the selected patch source's mirror publishes. Before, a file cached for another source satisfied the check and the prewarm skipped it, so a BetterSteamTools patch could warn at startup that `YldLoadDepotManifest` was not found while the screen reported full compatibility. A file from another mirror is now fetched again from the selected source.
- The client build number is read from `steam_client_win64.manifest`, falling back to `steam_client_win32.manifest`. Before, a client without the 32-bit manifest showed no build.
## [0.9.0] - 2026-12-03

### Added

- The patch source list offers **BetterSteamTools**, a community fork of OpenSteamTool. Its compatibility checks read the fork's own signature mirror, and its releases ship only the default injection entry.

### Changed

- The settings window packs its column groups slightly closer, so the longer source list still fits without scrolling.
## [0.8.0] - 2026-12-03

### Added

- The main screen shows a progress bar under **Downloading the patch…** while the patch downloads. Before, only the text showed.
- The setup wizard's download step shows the same bar, inside a card that matches the other steps of the wizard.

### Changed

- The patch source button reads **Apply patch source**. It used to read **Apply and download** and downloaded nothing; downloading stays on the main screen.

## [0.7.0] - 2026-12-02

### Changed

- The status line at the bottom of the main screen stays there. It used to move with the content above it.
- The main window opens at 460×500 instead of 460×700, and no longer reopens at a size it was stretched to. The setup wizard keeps 460×700 and reaches it with a short animated resize, skipped when the desktop asks for less motion.

### Fixed

- Quitting from the tray with the settings window open ends the app. Before, the windows closed and the process stayed behind, and the next Exit had no window to confirm in.

## [0.6.0] - 2026-12-02

### Added

- Settings open in a window of their own. Steam, the patch source, general, the Lua folders and About stand side by side in two columns, so every setting is on screen at once instead of behind tabs.
- The settings window opens at 1120×800, remembers the size and position it was left at, and closes without stopping the app.

### Changed

- Settings rows take the full 520-wide column, so a row no longer wraps its control below the title.
- The two automatic app update switches moved from General to About, next to the version, the manual check and the download page. They read **Automatic app update checks** and **Automatic app update installs**.
- The Steam path is a block of its own: title and hint above, the field and its two buttons below, the field taking the row's leftover width.
- The main screen centres its content in the window instead of leaving the space at the bottom.

### Removed

- The settings tab strip and the dropdown that replaced it in narrow windows, the Close button (the window's title bar closes it), and the separate App version row; the version now sits under App update.

## [0.5.2] - 2026-12-01

### Fixed

- **Relaunch Now** in the update window restarts the app instead of leaving it in the tray. Closing the window to the tray no longer cancels the quit that a relaunch starts.
- Quitting from the tray now quits while the setup wizard is open, instead of hiding the window.

## [0.5.1] - 2026-12-01

### Changed

- The app icon is one solid colour instead of a gradient.
- The Chinese interface says 完全兼容 where the English says "Fully compatible", so both make the same claim.
- Chinese labels use full-width punctuation: `（）` around a note and `…` for work in progress.

## [0.5.0] - 2026-11-23

### Added

- The app updates itself. It checks for a new release, shows the release notes, downloads the signed update with a progress bar, and offers to relaunch into it. A bad download leaves the running app usable.
- Settings → General holds **Automatic checks** and **Automatic installs**. Automatic checks start off, so a fresh install checks only when you ask.
- The tray menu gains **Check for Updates…**, and the About tab names the newer version when there is one.
- Releases carry signed update archives, delta updates and a manifest. An installed copy and a portable copy both update in place and keep their caches, their configuration and their archived user edits.
- One CI command builds, signs and uploads the installers and the update files, and the changelog writes the update notes and the release body once.

### Removed

- The hand-made app update check that compared version numbers and opened the download page. The updater replaces it.

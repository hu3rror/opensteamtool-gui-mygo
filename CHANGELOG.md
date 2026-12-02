# Changelog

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

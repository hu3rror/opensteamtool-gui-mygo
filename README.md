<div align="center">
  <img src="resources/icon.png" width="120" alt="OpenSteamTool Manager icon">

  <h1>OpenSteamTool Manager MyGo</h1>

  <p><em>Native Windows app that applies the OpenSteamTool patch to Steam and keeps it in step with your Steam build</em></p>

  <p>
    <a href="https://github.com/hu3rror/opensteamtool-gui-mygo/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/hu3rror/opensteamtool-gui-mygo/ci.yml?style=flat-square&label=CI" alt="CI"></a>
    <img src="https://img.shields.io/badge/platform-Windows?style=flat-square" alt="Windows">
    <img src="https://img.shields.io/badge/license-MIT?style=flat-square" alt="MIT">
  </p>

  <p><a href="README.md">English</a> · <a href="README_zh-CN.md">简体中文</a></p>
</div>

A desktop front end for the [OpenSteamTool](https://github.com/OpenSteam001/OpenSteamTool) patch. Pick a patch source; the app downloads that source's latest release, deploys the files into your Steam directory, and starts Steam. It can also remove the patch, and it checks whether the patch is compatible with your Steam build before deploying.

The UI is native: Go with [MyGo](https://github.com/egoist/mygo), controls drawn by [Breeze UI](https://github.com/yldm-tech/mygo-breeze-ui). No web view, no bundled runtime, and it follows the system's light or dark appearance, accent color, contrast and text size.

## Requirements

| | |
|---|---|
| System | Windows, x64 (the app builds for Windows only) |
| Steam | Installed and started at least once, so the client files exist |
| Network | Needed for the first patch download and for checks; a cached patch and a prewarmed compatibility cache both work offline |

## Install

Download the latest [release](https://github.com/hu3rror/opensteamtool-gui-mygo/releases/latest): run `opensteamtool-gui-mygo-setup-<version>-amd64.exe` to install, or take `opensteamtool-gui-mygo.exe` and run it from any folder. Caches are written next to the executable, so both behave the same.

To build it yourself:

```bash
go tool mygo build
```

The output lands in `build/windows-amd64/`; when NSIS is available, the installer is built alongside it (on Windows `mygo build` fetches NSIS the first time it needs it).

## How it works

**The patch source determines the layout.** Each source is locked to one file layout, and the layout is not a setting. Switching sources never mixes files from two layouts — the app deploys only what the selected source's layout publishes.

| Source | Repository | Layout | Note |
|---|---|---|---|
| Official | [`OpenSteam001/OpenSteamTool`](https://github.com/OpenSteam001/OpenSteamTool) | OpenSteamTool | Upstream is long unmaintained; the app warns when you pick it |
| Community-maintained | [`huanyuejue/OpenSteamTool`](https://github.com/huanyuejue/OpenSteamTool) | OpenSteamTool | The default source |
| BetterSteamTools | [`madoiscool/BetterSteamTools`](https://github.com/madoiscool/BetterSteamTools) | OpenSteamTool | A community fork of OpenSteamTool; its releases ship only the default entry |
| SteamDaddy | [`Contrary-v2/SteamDaddy-Dll`](https://github.com/Contrary-v2/SteamDaddy-Dll) | SteamDaddy | Different layout and injection entry |
| Custom | any `owner/repo` on GitHub | OpenSteamTool | The release should carry a `*-Release.zip` asset; any other `.zip` is taken as well |

**Patch and app update separately.** The patch is checked against the selected source's latest release and cached, one version per source; `v1.2.3` and `1.2.3` count as the same version. The app checks for its own new release, downloads the signed update, and can relaunch into it; a failed install leaves the running version usable.

**Compatibility checks are cached offline.** The app reads the installed Steam build and reports whether the patch supports it. The result is cached, so a later check needs no network once it has been prewarmed.

## Files the app keeps

Configuration and caches live next to the executable; removing that folder removes everything:

| Path | Content |
|---|---|
| `config.json` | Your settings: Steam path, language, theme, patch source, injection entry, last deployment |
| `patches/<source>/` | The cached patch of that source, one version at a time |
| `cache/verified.toml` | Component fingerprints that passed verification, per signature repository |
| `userdata/<source>/` | Optional files you changed by hand, restored on the next deploy |

The updater keeps its preferences and the version you skipped in `updater.json` in the user data directory, next to the window state; an update replaces only the files the app ships, so these survive. The compatibility cache lives in the Steam folder under `opensteamtool/` and is regenerated when missing.

## Development

Go 1.27 or newer, pinned by `go.mod` and `mise.toml`. The MyGo CLI is a tool of the module, so `go tool mygo` always runs the version `go.mod` pins.

```bash
mise install
go tool mygo dev                          # development app, restarts on change
go tool mygo vet .                        # go vet plus MyGo's UI checks
CGO_ENABLED=0 go test ./...               # the test suite
go tool mygo build                        # build/<os>-<arch>/
```

`.github/workflows/ci.yml` runs vet and the tests on `windows-latest`. `.github/workflows/release.yml` signs a build on a `v*` tag with the repository secret `MYGO_UPDATER_PRIVATE_KEY`, builds with `-upload`, checks that the tag matches `version` in `mygo.json` and that the manifest and update archive are present, then publishes the draft release. Release notes come from that version's section in `CHANGELOG.md`, so they are written once for both the notes and the update body. Tag the commit that bumped `version`.

The code is split by concern: `internal/app` holds the state, `internal/view` the window, and `internal/patch`, `internal/deploy`, `internal/source`, `internal/compat`, `internal/steam` the domain. Vocabulary is fixed in `GLOSSARY.md`, decisions in `docs/adr/`.

## Notes

> [!WARNING]
> This is an unofficial tool. It modifies the Steam client and is not affiliated with Valve. Whether that is allowed is between you and Steam's Subscriber Agreement.

> [!IMPORTANT]
> This tool only manages a patch. It ships no Lua scripts, no patch files and no crack or bypass, and it does not search for them. The patch it deploys comes from the source you pick; any Lua script or other extra is yours to find, and whether to use it is your call.

> [!NOTE]
> Updates are signed. The app installs only an update signed with the key matching the public key compiled into it. Keep the private key safe: losing it strands every installed copy, though a copy that cannot update itself still has the download page under **About**.

The patch binaries belong to their own projects and are licensed GPL-3.0; this app downloads them at run time and ships none of them. Its own source is MIT — see [`LICENSE`](LICENSE).

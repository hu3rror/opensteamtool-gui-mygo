# opensteamtool-gui-mygo

Project conventions for agents working in this repository.

## Toolchain and commands

The app is native UI: Go 1.27 from `mise.toml` (`go.mod` requires 1.27.4), no frontend, no Bun.

The MyGo CLI is a tool of `go.mod`, so `go tool mygo` runs the version the module pins and prints its own command list with `-h`.

- Check: `go tool mygo vet .` — Go vet plus MyGo's type-aware checks for UI build values kept in structs, package variables or goroutines. Then `CGO_ENABLED=0 go test ./...`.
- Run: `go tool mygo dev` — builds a development app and restarts it when a Go file, the configuration, the icon or a resource changes.
- Package: `go tool mygo build` — writes the apps to `build/<os>-<arch>`, the `out` of `mygo.json`.
- Refresh MyGo's own skills: `go tool mygo install-skills` — overwrites `mygo-maintenance` and `mygo-native-modules` in `.agents/skills` and keeps the others.

## Releases

A release is a `v<version>` tag that matches `version` in `mygo.json`; the tag starts the release workflow, which builds, signs, uploads and publishes. Tag from the commit that bumped the version.

`tag.gpgSign` is on and `gpg.format` is `ssh`, so `git tag v0.6.0` alone opens an editor and waits for a message. Pass the message inline and it signs without one:

```
git tag -m "v0.6.0" v0.6.0
git push origin main --follow-tags
```

Agents never leave an editor waiting: every command in this repository runs to completion on its own.

## Widgets and layout

Controls come from `breeze`, `github.com/yldm-tech/mygo-breeze-ui/ui/breeze`; MyGo's `github.com/egoist/mygo/ui` supplies the layout — `Row`, `Column`, `Box`, `Spacer`, `Scroll` and the style chains — plus the drawing atoms `breeze` also uses (`ui.Icon`, `ui.MustParseSVG`), the theme scope `ui.Themed` and the look-less `ui.RadioBase` that makes a selectable card. No screen draws itself with `ui`'s controls, and no control is drawn by hand. See `docs/adr/0007-widget-layer.md`.

## Agent skills

### Issue tracker

Issues live in this repo's GitHub Issues, via the `gh` CLI. See `docs/agents/issue-tracker.md`.

### Triage labels

The five canonical roles use the default label strings. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: `GLOSSARY.md` and `docs/adr/` at the repo root. See `docs/agents/domain.md`.

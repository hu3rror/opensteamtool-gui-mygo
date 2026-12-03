<div align="center">
  <img src="resources/icon.png" width="120" alt="OpenSteamTool Manager 图标">

  <h1>OpenSteamTool Manager MyGo</h1>

  <p><em>给 Steam 应用 OpenSteamTool 补丁，并让补丁跟上 Steam 版本的原生 Windows 应用</em></p>

  <p>
    <a href="https://github.com/hu3rror/opensteamtool-gui-mygo/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/hu3rror/opensteamtool-gui-mygo/ci.yml?style=flat-square&label=CI" alt="CI"></a>
    <img src="https://img.shields.io/badge/platform-Windows?style=flat-square" alt="Windows">
    <img src="https://img.shields.io/badge/license-MIT?style=flat-square" alt="MIT">
  </p>

  <p><a href="README.md">English</a> · <a href="README_zh-CN.md">简体中文</a></p>
</div>

这是一个原生 Windows 程序，用来给 Steam 应用 [OpenSteamTool](https://github.com/OpenSteam001/OpenSteamTool) 补丁：选一个补丁源，它下载该源的最新发布，把文件放进 Steam 目录，再启动 Steam；也能卸载；部署前会先判断补丁与当前 Steam 版本是否兼容。

界面是纯原生的：Go 加 [MyGo](https://github.com/egoist/mygo)，控件由 [Breeze UI](https://github.com/yldm-tech/mygo-breeze-ui) 绘制。不用 WebView，不依赖运行时，自动跟随系统的深浅色、强调色、对比度和文字大小。
## 运行环境

| | |
|---|---|
| 系统 | Windows，x64（本项目只出 Windows 版） |
| Steam | 已安装并至少启动过一次，客户端文件齐全 |
| 网络 | 首次下载补丁和各项检查需要联网；补丁已缓存、兼容性结果已预热时，可以完全离线使用 |

## 安装

从[最新 release](https://github.com/hu3rror/opensteamtool-gui-mygo/releases/latest) 下载：运行 `opensteamtool-gui-mygo-setup-<版本>-amd64.exe` 安装，或者取 `opensteamtool-gui-mygo.exe` 放到任意目录直接运行。缓存都写在程序目录下，两种方式效果一样。

自行构建：

```bash
go tool mygo build
```

构建产物在 `build/windows-amd64/`；如果本机有 NSIS，还会一并生成安装包（Windows 上 `mygo build` 第一次需要时会自动下载）。

## 工作方式

**补丁源决定布局。** 每个源对应一套固定的文件布局，布局不是设置项。换源时程序只部署该源那套布局的文件，两套布局不会混在一起。

| 源 | 仓库 | 布局 | 备注 |
|---|---|---|---|
| 官方源 | [`OpenSteam001/OpenSteamTool`](https://github.com/OpenSteam001/OpenSteamTool) | OpenSteamTool | 上游已长期停更，选中时程序会提示 |
| 社区维护源 | [`huanyuejue/OpenSteamTool`](https://github.com/huanyuejue/OpenSteamTool) | OpenSteamTool | 默认源 |
| BetterSteamTools 源 | [`madoiscool/BetterSteamTools`](https://github.com/madoiscool/BetterSteamTools) | OpenSteamTool | OpenSteamTool 的社区分支，发布只带默认入口 |
| SteamDaddy 源 | [`Contrary-v2/SteamDaddy-Dll`](https://github.com/Contrary-v2/SteamDaddy-Dll) | SteamDaddy | 布局和注入入口都不同 |
| 自定义源 | 任意 GitHub `owner/repo` | OpenSteamTool | 发布里最好带 `*-Release.zip`，其他 `.zip` 也能接受 |
**补丁和程序各自更新。** 补丁按所选源查最新发布并缓存，每个源只留一份，`v1.2.3` 和 `1.2.3` 算同一版。程序自己也会检查新版本，下载签名过的更新并重启到新版；安装失败时，正在运行的版本照常可用。

**兼容性判断有离线缓存。** 程序会读出已安装的 Steam 构建号，判断补丁支不支持它；结果会缓存，预热一次之后断网也能查。

## 文件位置

配置和缓存都存在程序目录下，删掉整个目录就清干净了：

| 路径 | 内容 |
|---|---|
| `config.json` | 设置：Steam 路径、语言、主题、补丁源、注入入口、上次部署 |
| `patches/<源>/` | 该源的补丁缓存，同一时间只留一个版本 |
| `cache/verified.toml` | 通过校验的组件指纹，按签名仓库记录 |
| `userdata/<源>/` | 你手动改过的可选文件，下次部署时还原 |

更新插件的偏好和跳过的版本存在用户数据目录的 `updater.json` 里，和窗口状态放在一起。更新只替换程序自带的文件，所以这两项不会丢。兼容性缓存在 Steam 目录下的 `opensteamtool/`，丢了会自动重建。

## 开发

需要 Go 1.27 或更高版本，由 `go.mod` 和 `mise.toml` 固定。MyGo 命令行是本模块自带的工具，`go tool mygo` 用的就是 `go.mod` 指定的那个版本。

```bash
mise install
go tool mygo dev                          # 开发版应用，文件变更即重启
go tool mygo vet .                        # go vet 加 MyGo 的 UI 检查
CGO_ENABLED=0 go test ./...               # 测试套件
go tool mygo build                        # 输出到 build/<os>-<arch>/
```

`.github/workflows/ci.yml` 在 `windows-latest` 上跑 go vet 和测试。`.github/workflows/release.yml` 在 `v*` 标签上用仓库密钥 `MYGO_UPDATER_PRIVATE_KEY` 签名，带 `-upload` 构建，确认标签和 `mygo.json` 里的 `version` 一致、清单和更新包都在，之后发布草稿 release。更新说明取自 `CHANGELOG.md` 里对应版本的段落，发布说明和更新正文因此只写一次。标签要打在改了版本号的那个提交上。

代码按职责划分：`internal/app` 管状态，`internal/view` 管窗口，`internal/patch`、`internal/deploy`、`internal/source`、`internal/compat`、`internal/steam` 管各自那块业务。术语见 `GLOSSARY.md`，设计决策见 `docs/adr/`。

## 说明

> [!WARNING]
> 这是非官方工具，会修改 Steam 客户端，与 Valve 没有任何关系。这样做是否违规，要看 Steam 订阅协议怎么规定。

> [!IMPORTANT]
> 本工具只负责管理补丁：不附带 Lua 脚本、补丁文件，也不附带任何破解或绕过手段，更不会替你去找。它部署的补丁来自你选的源；Lua 脚本和其他扩展要你自己准备，用不用由你决定。

> [!NOTE]
> 更新经过签名。程序只安装能用内置公钥对应的私钥验签的更新。私钥要自己保管好，一旦丢失，已经装上的副本就再也没法更新了；这样的副本仍可以从「关于」页的下载链接手动安装。

补丁的二进制文件属于各自的项目，按 GPL-3.0 授权；本工具只在运行时下载它们，自己不带。工具本身的源码采用 MIT，见 [`LICENSE`](LICENSE)。

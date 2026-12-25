# ADR-0013：布局 A 跟随上游 1.5.9 的发布成员

状态：已接受

修订：ADR-0004 第 1、2、3 条里布局 A 的成员与入口可用性

## 上下文

社区维护源 1.5.9 的发布说明写明退役 `version` 与 `xinput1_4` 两个注入口，不再构建使用。发布包只剩 `OpenSteamTool.dll` 与 `dwmapi.dll`。安装说明要求把这两个文件复制到 Steam 根目录；`dwmapi.dll` 是 `steamui.dll` 与 `bin\vgui2_s.dll` 静态导入的入口。

旧清单把 `xinput1_4.dll` 列为布局 A 的必备成员，因此新发布包被 `Extract` 拒绝：缺少 `xinput1_4.dll`。官方源与 BetterSteamTools 源的最新发布包仍带 `xinput1_4.dll`，旧社区维护源发布包也带。

## 决定

1. 布局 A 不再有必备的 `xinput1_4.dll`；它改为可选成员。发布包带它时照常提取、部署与卸载，不带它时部署照常通过。
2. `Manifest.Required` 与 `Manifest.RootFiles` 跳过空 `Loader`；`app.DeploymentOf` 在 `SecondaryLoader` 为空时不要求该文件存在。
3. 布局 A 保留早期隔离入口 `version.dll` 的清单项，用于冲突检测与卸载，但所有内置源都不再提供该入口；只有自定义源仍可选择它。默认入口仍是 `dwmapi.dll`。
4. 旧下载包或旧缓存里的 `xinput1_4.dll` 不主动删除；按 ADR-0003 第 3 条，同布局旧文件保留。

## 后果

- 社区维护源 1.5.9 及之后只含 payload 与默认入口的发布包可以下载、部署与卸载。
- 官方源、BetterSteamTools 源与旧社区维护源发布包里的 `xinput1_4.dll` 仍会落地。
- 设置页的注入入口控件对内置源不可用，只保留自定义源可切换。
- 布局 A 的卸载与换源清理仍覆盖 `version.dll` 与 `xinput1_4.dll`。

## 备选与排除

- 给社区维护源单独建布局。排除：三个源共用布局 A 的成员与清理规则；只为发布包成员差异再复制一套布局会扩大测试矩阵。
- 把 `xinput1_4.dll` 直接从清单删除。排除：官方源、BetterSteamTools 源与旧社区维护源发布包仍带它，删除会让它们在部署后留下不受管的文件，卸载也不会清理。
- 继续把 `xinput1_4.dll` 当必备成员并在发布包缺失时跳过。排除：会把缺文件的坏发布包当作合格，掩盖上游错误。

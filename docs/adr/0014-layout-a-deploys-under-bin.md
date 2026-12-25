# ADR-0014：布局 A 部署到 Steam 的 `bin` 子目录

状态：已接受

修订：ADR-0004 第 3、4 条，ADR-0013 第 3、4 条

## 上下文

上游 1.5.9 的安装说明要求把 `dwmapi.dll` 与 `OpenSteamTool.dll` 复制到 Steam 根目录。但实测 Steam 客户端构建号 1794536281 只从 `Steam\bin\dwmapi.dll` 加载 `dwmapi.dll`，不会加载根目录的同名文件：`bin\vgui2_s.dll` 静态导入 `dwmapi.dll`，加载器从该 DLL 所在目录解析依赖。`dwmapi.dll` 代理按自身所在目录加载同目录下的 `OpenSteamTool.dll`。把两者放进根目录时 Steam 仍从 `System32` 加载系统 `dwmapi.dll`，补丁不生效；把两者放进 `Steam\bin` 后，日志确认 `FirstLoadRedirect` 接管、Diversion 启用，补丁生效。

旧版本部署到根目录的布局 A 文件（`OpenSteamTool.dll`、`dwmapi.dll`、`xinput1_4.dll`、`version.dll`）在升级后仍可能留在根目录，与 `bin` 下的新文件重复。

## 决定

1. `source.Member` 增加 `Dir` 字段，成员路径由 `Member.Path()` 给出。布局 A 的 payload、入口与可选成员全部部署到 Steam 根目录下的 `bin`；布局 B 保持不变，仍部署到根目录。
2. 部署状态按成员的部署路径判断；只在根目录存在旧布局 A 文件的部署读作未应用，需要重新应用。
3. 布局 A 的清单记录旧根目录文件名。部署时清掉这些旧文件；卸载与换源清理同时覆盖当前 `bin` 下的文件与旧根目录文件。这是对 ADR-0003 第 3 条「同布局旧文件不清理」的例外，用于布局目录迁移。
4. 布局 A 的早期隔离入口 `version.dll` 对所有源都不可选择，包括自定义源；清单仍保留它用于冲突检测与卸载。这修订 ADR-0013 第 3 条里「自定义源仍可选择」。
5. 缓存仍按成员基础文件名保存一份，部署时按布局决定目标路径。

## 后果

- 布局 A 的补丁文件落地到 `Steam\bin`，`dwmapi.dll` 代理能找到同目录的 payload。
- 从旧版本升级并重新应用后，根目录遗留的布局 A 文件会被清除。
- 自定义源也不能再选择早期隔离入口；设置页的入口控件保持只显示不可用的早期入口。
- 卸载布局 A 时同时删除 `bin` 下当前文件与根目录旧文件，不删除 Lua 目录与用户文件。

## 备选与排除

- 继续按上游说明部署到根目录。排除：实测根目录 `dwmapi.dll` 不会被加载，补丁不生效。
- 只把 `dwmapi.dll` 放到 `bin`，把 `OpenSteamTool.dll` 留在根目录。排除：代理只从自身目录加载 payload，实测未加载。
- 只改部署不动旧根目录文件。排除：旧根目录的 `xinput1_4.dll` 等代理仍可能注入旧 payload，留下重复与冲突。

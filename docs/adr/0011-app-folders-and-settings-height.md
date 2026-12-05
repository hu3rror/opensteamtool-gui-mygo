# ADR-0011：「关于」给出软件所在的两个目录，设置窗口默认高度改到 864

状态：已接受

取代：ADR-0009 第 1 条的默认高度 1120×800

## 上下文

「关于」里已有版本、下载页、项目主页与重新运行向导，用户要求在同一个分组里直接打开软件所在的目录。软件自带的两处目录不是同一类东西：程序目录是 `os.Executable()` 所在处，`config.json` 也读自那里（`main.go` 的 `toolDir`、`internal/config/config.go`）；用户数据目录是 `%AppData%` 下以应用名命名的目录，窗口状态由 MyGo 写在那里。两者都要，所以是两个按钮，不是一行文字。

ADR-0009 定下设置窗口默认 1120×800，并实测「内容底边 780」。此后补丁源与「关于」陆续加行，这个前提已经变了：用一个 2000 高的视口渲染同一页（绕开 `Scroll` 的裁剪）量两列内容底边，zh-CN 左列 811、右列 772。而 800 是外框高度、内容区只有约 768 时，左列超出 43，只是被 `Scroll` 裁到看不见。

一条行高 52 的新行加在「关于」第一张卡后，实测底边变成 zh-CN 左 811、右 824，en-US 左 811、右 839（en-US 的「自动下载并安装应用更新」提示折成两行，多出 15）。`Scroll` 把超出的内容裁在 800，`TestEverySettingsGroupFitsTheSettingsWindow` 随即报出 `Downloads in the background and applies at the next launch.` 结束于 815。

## 决定

1. **「关于」第一张卡加第 4 行「软件所在目录」，尾随两个按钮「程序目录」与「用户数据目录」**，都走 `breeze.ActionRow` + `breeze.Button`，与同卡其它行同一个组件。行标题是名词短语，因为这一行管两个去处，不能像「打开 Lua 目录」那样标题即动作。
2. **两个目录都经 `rt.Runtime`**：`OpenPath` 已有；新增 `UserDataDir()`，`OS` 取 `mygo.App.Path(mygo.PathUserData)`，`Fake` 用字段回答，于是两个按钮在无头测试里也能断言打开的是哪个目录。
3. **默认高度 1120×800 → 1120×864，并给设置窗口加 `UseContentSize: true`**，`MinHeight` 640 不变。864 是 en-US 右列 839 加底部内边距 24（`t.Space(6)`）向上取到 8 的倍数；864 从此是内容区高度，不是外框高度。

   `UseContentSize` 是必须的：`mygo.WindowOptions.Width/Height` 默认描述整窗（`internal/windows/window.go` 只在 `UseContentSize` 为真时把内容尺寸换算成外框），所以 ADR-0009 的 1120×800 实际只有约 768 的内容区，它实测的「内容底边 780」当时就已经被裁。只把外框抬到 864 仍只有约 830 的内容区，`TestEverySettingsGroupFitsTheSettingsWindow` 会量着 864 通过，而真实窗口照旧滚动——这正是改动后第一版在真机上的样子。`internal/view` 的 `settingsTestHeight` 等于 864，与内容区一致。
4. **打开失败照「打开 Lua 目录」的老规矩**：记日志并把 `facts.Result` 置为 `LocalIOFailed`，由状态行说明。三处打开目录（Lua、程序、用户数据）共用一个 `openFolder`/`folderFailed`。

## 后果

- 1120×864 下五组一次可见；扣掉底部内边距 24，zh-CN 右列还剩 16 的余量，en-US 只剩 1——en-US 再长一句提示就会越过 864，由 `TestEverySettingsGroupFitsTheSettingsWindow` 报出来。
- 768 高的笔记本屏幕（可用约 728）比 ADR-0009 时更明显地要滚，那类屏幕本来就属于要滚的一类；`MinHeight` 640 之下仍靠 `Scroll`。
- `settingsTestHeight` 是 `main.settingsHeight` 的镜像，二者要一起改，否则「放得下」测试量的不是真实窗口。
- 托盘菜单不加同类条目：用户要的是设置页里的按钮。

## 备选与排除

- **保持 800，压缩组间距与内边距省出 52**。0.9.0 已经压过一次（组间从 ADR-0009 写的 24 落到现在的 20，见 `internal/view/view.go` 的 `Gap(t.Space(5))`）；再压既超出那份记录更多，也只够这一行。
- **把「项目主页」与「打开下载页」并成一行两个按钮，腾出 52 给目录行**。高度上够用（按实测 839 减 52 推算为 787），但把两个不相干的动作并进一行是另一处改版，不属于这次要求。
- **不新增行，把两个按钮塞进已有行**。行内两个语义不同的动作读起来像同一条，且 52 的余量并不能省下。
- **用 `Shell.ShowItemInFolder` 选中程序本身而不是打开目录**。要在 `rt.Runtime` 再加一个方法并实现两处，收益只是资源管理器高亮一个文件。
- **只在托盘加「打开软件目录」条目**。用户明确要的是设置页「关于」里的按钮。

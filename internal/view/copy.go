package view

import (
	"strconv"
	"strings"

	"opensteamtool-gui-mygo/internal/app"
	"opensteamtool-gui-mygo/internal/source"
)

type key string

const (
	applied                  key = "已应用"
	notApplied               key = "未应用"
	patchFailed              key = "补丁应用失败"
	applying                 key = "正在应用补丁…"
	removing                 key = "正在卸载补丁…"
	startingSteam            key = "正在启动 Steam…"
	stoppingSteam            key = "正在关闭 Steam…"
	invalidPath              key = "Steam 路径无效"
	invalidPathHint          key = "请在设置中指定有效的 Steam 安装路径"
	patchNotDownloaded       key = "补丁未下载"
	downloadHint             key = "请点击「检查补丁更新」下载新版本"
	steamRunning             key = "Steam 正在运行"
	steamStopped             key = "Steam 未运行"
	restartSteam             key = "重启 Steam"
	showWindow               key = "显示"
	exitApp                  key = "退出"
	openLuaFolder            key = "打开 Lua 目录"
	trayRunning              key = "仍在托盘运行，点击图标可显示窗口"
	quitQuestion             key = "确定退出？进行中的操作会中止。"
	applyAndStart            key = "应用补丁并启动 Steam"
	removeAndDeploy          key = "移除并部署"
	uninstall                key = "卸载补丁"
	uninstallAndRestart      key = "卸载补丁并重启 Steam"
	exitAndUninstall         key = "退出 Steam 并卸载补丁"
	confirmTitle             key = "确认"
	runningQuestion          key = "Steam 正在运行。是否自动关闭 Steam 并继续？"
	yes                      key = "是"
	no                       key = "否"
	conflictFound            key = "检测到 %s，需先移除"
	steamStarted             key = "Steam 已启动"
	steamRestarted           key = "Steam 已重启"
	patchApplied             key = "补丁已应用"
	patchRemoved             key = "已卸载补丁"
	removalFailed            key = "卸载失败"
	steamMissing             key = "未找到 steam.exe"
	pathUnset                key = "请先指定有效的 Steam 安装路径"
	closeSteamFailed         key = "关闭 Steam 失败"
	startSteamFailed         key = "启动 Steam 失败"
	deploymentFailed         key = "部署失败"
	settings                 key = "设置"
	tabGeneral               key = "通用"
	tabPatchSource           key = "补丁源"
	tabSteam                 key = "Steam 设置"
	tabLua                   key = "Lua 目录"
	luaLayoutRow             key = "布局目录"
	luaPathRow               key = "完整路径"
	luaManifestReady         key = "manifest.lua 已就位"
	luaManifestMissing       key = "尚无 manifest.lua（可选）"
	luaHint                  key = "补丁从本目录加载 .lua 脚本；改动立即生效"
	tabAbout                 key = "关于"
	languageRow              key = "语言"
	followSystem             key = "跟随系统"
	languageChinese          key = "简体中文"
	languageEnglish          key = "English"
	themeRow                 key = "主题"
	themeDark                key = "深色"
	themeLight               key = "浅色"
	appUpdateRow             key = "应用更新"
	projectPage              key = "项目主页"
	checkToolUpdate          key = "检查应用更新"
	updateAvailable          key = "发现新版本 %s"
	automaticChecksRow       key = "自动检查应用更新"
	automaticChecksHint      key = "启动后自动检查，此后每天一次"
	automaticDownloadsRow    key = "自动下载并安装应用更新"
	automaticDownloadsHint   key = "后台下载，下次启动时生效"
	openDownloadPage         key = "打开下载页"
	runWizard                key = "重新运行向导"
	runWizardHint            key = "沿用当前语言、主题与路径"
	foldersRow               key = "软件所在目录"
	programFolder            key = "程序目录"
	userDataFolder           key = "用户数据目录"
	steamPathRow             key = "Steam 安装路径"
	steamPathHint            key = "含 steam.exe 的目录"
	steamPathError           key = "目录不存在或无法读取"
	browse                   key = "浏览…"
	steamCfgNote             key = "steam.cfg 已锁定 Steam 客户端自动更新"
	steamDialogTitle         key = "选择 Steam 目录"
	officialRole             key = "官方源"
	communityRole            key = "社区维护"
	longUnmaintained         key = "长期未更新"
	officialStale            key = "官方源长期未更新，建议使用社区维护源"
	customRepository         key = "自定义仓库"
	customSourceHint         key = "自定义源需 github.com 仓库地址（owner/repo）"
	steamNotFound            key = "未找到 Steam 安装目录，请手动选择"
	autoDetect               key = "自动检测"
	openSteamToolLayoutLabel key = "OpenSteamTool 布局"
	steamDaddyLayoutLabel    key = "SteamDaddy 布局"
	entryRow                 key = "注入入口"
	entryChoiceHint          key = "默认入口：布局 A 用 dwmapi.dll，布局 B 用 version.dll。\n早期隔离入口：布局 A 的 version.dll，默认不启用。"
	entryDefault             key = "默认"
	entryEarly               key = "早期隔离"
	applySource              key = "应用补丁源"
	checkUpdate              key = "检查补丁更新"
	downloadNewVersion       key = "下载并解压新版本"
	checking                 key = "检查中…"
	downloadingPatch         key = "正在下载补丁…"
	downloadProgress         key = "补丁下载进度"
	upToDate                 key = "补丁已是最新"
	newPatch                 key = "发现新补丁"
	checkFailed              key = "检查失败"
	clientUpdated            key = "Steam 客户端已更新，补丁可能不适配"
	downloaded               key = "新版本下载并解压完成"
	networkFailed            key = "网络请求失败"
	noAsset                  key = "发布包中没有符合 *-Release.zip 的资产"
	archivesOnly             key = "发布包只有非 zip 归档（.7z/.rar 等）"
	missingMember            key = "发布包缺少该源布局要求的文件"
	parseFailed              key = "解析线上版本失败"
	localIOFailed            key = "本地文件操作失败"
	writeFailed              key = "写入本地文件失败"
	compatSection            key = "Steam 核心兼容性"
	compatChecking           key = "正在检查兼容性…"
	compatCached             key = "完全兼容（已缓存）"
	compatAdapted            key = "上游已适配（未缓存）"
	compatOffline            key = "离线可用（使用本地缓存）"
	compatNotAdapted         key = "上游尚未适配此版本"
	compatNoCore             key = "未找到核心 DLL"
	compatDown               key = "网络不可用"
	prewarmOffline           key = "预热离线缓存"
	compatDetails            key = "详细信息"
	prewarmRunning           key = "正在缓存…"
	cacheFailed              key = "缓存预热失败：%s"
	compatTipUpdated         key = "上游签名尚未覆盖此版本"
	compatTipCached          key = "特征码与 IPC 已缓存，可离线运行"
	compatTipAdapted         key = "上游已适配，可缓存离线"
	compatTipMissing         key = "未找到 steamclient64.dll 或 steamui.dll"
	compatTipOffline         key = "网络不可用，结果未知。已缓存项可离线使用。"
	riskNotAdapted           key = "当前 Steam 尚未适配"
	riskMissingCore          key = "未找到 Steam 核心文件"
	riskSettings             key = "打开设置"
	componentRow             key = "%s（%s）"
	addressError             key = "地址无效：需要 github.com 仓库地址"
	wizardTitle              key = "首次运行向导"
	wizardStep               key = "第 %s / 4 步"
	wizardStepLanguage       key = "界面语言"
	wizardStepPath           key = "Steam 路径"
	wizardStepDownload       key = "下载补丁"
	wizardHintLanguage       key = "影响窗口、对话框和托盘菜单里的全部文字。"
	wizardHintTheme          key = "影响整个窗口的配色。"
	wizardHintPath           key = "补丁部署到此处"
	wizardHintDownload       key = "获取匹配当前版本的补丁"
	wizardPathError          key = "路径无效：请选择有效的 Steam 安装目录"
	nextStep                 key = "下一步"
	backStep                 key = "上一步"
	wizardDownloaded         key = "补丁已下载，无需再下载。"
	wizardDownloading        key = "正在下载并解压补丁…"
	wizardDownloadFailed     key = "补丁下载失败：%s"
	wizardDownload           key = "下载并解压"
	wizardRetry              key = "重试"
	wizardFinish             key = "完成"
	wizardSkip               key = "跳过"
)

var copyTable = map[key]string{
	applied:                  "Applied",
	notApplied:               "Not applied",
	patchFailed:              "Patch failed to apply",
	applying:                 "Applying the patch…",
	removing:                 "Removing the patch…",
	startingSteam:            "Starting Steam…",
	stoppingSteam:            "Closing Steam…",
	invalidPath:              "Steam path is invalid",
	invalidPathHint:          "Set a valid Steam installation path in settings",
	patchNotDownloaded:       "The patch is not downloaded.",
	downloadHint:             "Click Check for patch updates to download a new version",
	steamRunning:             "Steam is running",
	steamStopped:             "Steam is not running",
	restartSteam:             "Restart Steam",
	showWindow:               "Show",
	exitApp:                  "Exit",
	openLuaFolder:            "Open Lua folder",
	trayRunning:              "Still running in the tray. Click the icon to show the window.",
	quitQuestion:             "Quit? Running operations will be aborted.",
	steamStarted:             "Steam started",
	steamRestarted:           "Steam restarted",
	patchApplied:             "Patch applied",
	patchRemoved:             "Patch removed",
	removalFailed:            "Removal failed",
	pathUnset:                "Set a valid Steam installation path first",
	deploymentFailed:         "Deployment failed",
	applyAndStart:            "Apply patch and start Steam",
	removeAndDeploy:          "Remove it and deploy",
	uninstall:                "Remove the patch",
	uninstallAndRestart:      "Remove the patch and restart Steam",
	exitAndUninstall:         "Exit Steam and remove the patch",
	confirmTitle:             "Confirm",
	runningQuestion:          "Steam is running. Close Steam and continue?",
	yes:                      "Yes",
	no:                       "No",
	conflictFound:            "Found %s, which must be removed first",
	steamMissing:             "steam.exe not found",
	closeSteamFailed:         "Failed to close Steam",
	startSteamFailed:         "Failed to start Steam",
	settings:                 "Settings",
	tabGeneral:               "General",
	tabPatchSource:           "Patch source",
	tabSteam:                 "Steam",
	tabLua:                   "Lua folder",
	tabAbout:                 "About",
	languageRow:              "Language",
	followSystem:             "Follow system",
	languageChinese:          "简体中文",
	languageEnglish:          "English",
	themeRow:                 "Theme",
	themeDark:                "Dark",
	themeLight:               "Light",
	appUpdateRow:             "App update",
	projectPage:              "Project page",
	checkToolUpdate:          "Check for app updates",
	updateAvailable:          "Version %s is available",
	automaticChecksRow:       "Automatic app update checks",
	automaticChecksHint:      "Checks at launch, then once a day.",
	automaticDownloadsRow:    "Automatic app update installs",
	automaticDownloadsHint:   "Downloads in the background and applies at the next launch.",
	openDownloadPage:         "Open the download page",
	runWizard:                "Run the setup wizard again",
	runWizardHint:            "The wizard uses the current language, theme and path.",
	foldersRow:               "App folders",
	programFolder:            "Program folder",
	userDataFolder:           "User data folder",
	steamPathRow:             "Steam installation path",
	steamPathHint:            "Folder with steam.exe",
	steamPathError:           "The directory does not exist or cannot be read",
	browse:                   "Browse…",
	steamCfgNote:             "steam.cfg already locks the Steam client's automatic updates",
	steamDialogTitle:         "Choose the Steam directory",
	officialRole:             "Official",
	communityRole:            "Community-maintained",
	longUnmaintained:         "Not updated for a long time",
	officialStale:            "The official source is long unmaintained; prefer a community-maintained one",
	customRepository:         "Custom repository",
	customSourceHint:         "A custom source needs a github.com repository address (owner/repo)",
	steamNotFound:            "Steam is not installed here; choose its folder",
	autoDetect:               "Detect automatically",
	luaLayoutRow:             "Layout folder",
	luaPathRow:               "Full path",
	luaManifestReady:         "manifest.lua is in place",
	luaManifestMissing:       "No manifest.lua yet (optional)",
	luaHint:                  "The patch loads .lua files from this folder. Changes apply immediately.",
	openSteamToolLayoutLabel: "OpenSteamTool layout",
	steamDaddyLayoutLabel:    "SteamDaddy layout",
	entryRow:                 "Injection entry",
	entryChoiceHint:          "Default entry: layout A uses dwmapi.dll, layout B uses version.dll.\nEarly isolation entry: layout A's version.dll, disabled by default.",
	entryDefault:             "Default",
	entryEarly:               "Early isolation",
	applySource:              "Apply patch source",
	checkUpdate:              "Check for patch updates",
	downloadNewVersion:       "Download and extract the new version",
	checking:                 "Checking…",
	downloadingPatch:         "Downloading the patch…",
	downloadProgress:         "Patch download progress",
	upToDate:                 "Patch is up to date",
	newPatch:                 "New patch found",
	checkFailed:              "Check failed",
	clientUpdated:            "Steam updated; the patch may not fit yet",
	downloaded:               "New version downloaded and extracted",
	networkFailed:            "Network request failed",
	noAsset:                  "The release has no *-Release.zip asset",
	archivesOnly:             "The release only contains non-zip archives (.7z, .rar)",
	missingMember:            "The release is missing files this layout requires",
	parseFailed:              "Failed to parse the online version",
	localIOFailed:            "Local file operation failed",
	writeFailed:              "Failed to write local files",
	compatSection:            "Steam core compatibility",
	compatChecking:           "Checking compatibility...",
	compatCached:             "Fully compatible (cached)",
	compatAdapted:            "Upstream has adapted (not cached)",
	compatOffline:            "Offline ready (using the local cache)",
	compatNotAdapted:         "Upstream has not adapted this build",
	compatNoCore:             "Core DLL not found",
	compatDown:               "Network unavailable",
	prewarmOffline:           "Cache for offline use",
	compatDetails:            "Details",
	prewarmRunning:           "Caching...",
	cacheFailed:              "Caching failed: %s",
	compatTipUpdated:         "The upstream signatures do not cover this build yet.",
	compatTipCached:          "The signature and IPC are in the cache. The component works offline.",
	compatTipAdapted:         "Upstream adapted. You can cache it for offline use.",
	compatTipMissing:         "steamclient64.dll or steamui.dll is missing.",
	compatTipOffline:         "The network is unavailable. The result is unknown. Cached items still work offline.",
	riskNotAdapted:           "The current Steam build is not supported yet",
	riskMissingCore:          "Steam core files not found",
	riskSettings:             "Open settings",
	componentRow:             "%s (%s)",
	addressError:             "Invalid address: a github.com repository address is required",
	wizardTitle:              "First-run wizard",
	wizardStep:               "Step %s of 4",
	wizardStepLanguage:       "Interface language",
	wizardStepPath:           "Steam path",
	wizardStepDownload:       "Download the patch",
	wizardHintLanguage:       "Changes every word in the window, the dialogs and the tray menu.",
	wizardHintTheme:          "Changes the colors of the whole window.",
	wizardHintPath:           "The app deploys the patch here.",
	wizardHintDownload:       "The app downloads the patch that matches this version.",
	wizardPathError:          "Invalid path: choose a valid Steam installation folder",
	nextStep:                 "Next",
	backStep:                 "Back",
	wizardDownloaded:         "The patch is already downloaded.",
	wizardDownloading:        "Downloading and extracting the patch...",
	wizardDownloadFailed:     "Patch download failed: %s",
	wizardDownload:           "Download and extract",
	wizardRetry:              "Retry",
	wizardFinish:             "Finish",
	wizardSkip:               "Skip",
}

var wizardStepNames = map[app.WizardStep]key{
	app.WizardLanguage: wizardStepLanguage,
	app.WizardTheme:    themeRow,
	app.WizardPath:     wizardStepPath,
	app.WizardDownload: wizardStepDownload,
}

var wizardStepHints = map[app.WizardStep]key{
	app.WizardLanguage: wizardHintLanguage,
	app.WizardTheme:    wizardHintTheme,
	app.WizardPath:     wizardHintPath,
	app.WizardDownload: wizardHintDownload,
}

var mainStateKeys = map[app.MainState]key{
	app.MainApplied:       applied,
	app.MainNotApplied:    notApplied,
	app.MainPatchFailed:   patchFailed,
	app.MainApplying:      applying,
	app.MainRemoving:      removing,
	app.MainStartingSteam: startingSteam,
	app.MainStoppingSteam: stoppingSteam,
}

// groupLabels orders the groups so the ones the main screen sends the user to come first.
func groupLabels(l app.Lang) []string {
	return []string{
		text(l, tabSteam),
		text(l, tabPatchSource),
		text(l, tabGeneral),
		text(l, tabLua),
		text(l, tabAbout),
	}
}

type explanation struct{ title, body key }

var explanationCopies = map[app.Explanation]explanation{
	app.InvalidSteamPath:   {invalidPath, invalidPathHint},
	app.PatchNotDownloaded: {patchNotDownloaded, downloadHint},
}

func steamWord(running bool) key {
	if running {
		return steamRunning
	}
	return steamStopped
}

func sourceTooltip(l app.Lang, s source.Source) string {
	parts := []string{text(l, sourceRole(s))}
	if name, ok := layoutLabels[s.Layout]; ok {
		parts = append(parts, text(l, name))
	}
	if s.Key == source.KeyOfficial {
		parts = append(parts, text(l, longUnmaintained))
	}
	sep := ", "
	if l == app.Chinese {
		sep = "，"
	}
	return strings.Join(parts, sep)
}

func sourceRole(s source.Source) key {
	if s.Key == source.KeyOfficial {
		return officialRole
	}
	return communityRole
}

var layoutLabels = map[source.Layout]key{
	source.LayoutOpenSteamTool: openSteamToolLayoutLabel,
	source.LayoutSteamDaddy:    steamDaddyLayoutLabel,
}

var entryLabels = map[source.Entry]key{
	source.EntryDefault: entryDefault,
	source.EntryEarly:   entryEarly,
}

var resultCopies = map[app.Result]key{
	app.SteamStarted:        steamStarted,
	app.SteamRestarted:      steamRestarted,
	app.PatchApplied:        patchApplied,
	app.PatchRemoved:        patchRemoved,
	app.RemovalFailed:       removalFailed,
	app.PathUnset:           pathUnset,
	app.DeploymentFailed:    deploymentFailed,
	app.MissingSteamProgram: steamMissing,
	app.CloseSteamFailed:    closeSteamFailed,
	app.StartSteamFailed:    startSteamFailed,
	app.Downloaded:          downloaded,
	app.NetworkFailed:       networkFailed,
	app.NoAsset:             noAsset,
	app.ArchivesOnly:        archivesOnly,
	app.MissingMember:       missingMember,
	app.ParseFailed:         parseFailed,
	app.LocalIOFailed:       localIOFailed,
	app.WriteFailed:         writeFailed,
}

var conclusionCopies = map[app.Conclusion]key{
	app.UpToDate:      upToDate,
	app.NewPatch:      newPatch,
	app.CheckFailed:   checkFailed,
	app.ClientUpdated: clientUpdated,
}

func text(l app.Lang, k key) string {
	if l == app.English {
		if s, ok := copyTable[k]; ok && s != "" {
			return s
		}
	}
	return string(k)
}

func conflictText(l app.Lang, name string) string {
	return strings.Replace(text(l, conflictFound), "%s", name, 1)
}

func updateAvailableText(l app.Lang, version string) string {
	return strings.Replace(text(l, updateAvailable), "%s", version, 1)
}

func Title() string                   { return "OpenSteamTool Manager MyGo" }
func SettingsTitle(l app.Lang) string { return text(l, settings) }

func WizardStepLabel(l app.Lang, step app.WizardStep) string {
	return strings.Replace(text(l, wizardStep), "%s", strconv.Itoa(int(step)+1), 1)
}

func WizardDownloadFailure(l app.Lang, result app.Result) string {
	return strings.Replace(text(l, wizardDownloadFailed), "%s", text(l, resultCopies[result]), 1)
}

func RestartSteam(l app.Lang) string   { return text(l, restartSteam) }
func SteamDirectory(l app.Lang) string { return text(l, steamDialogTitle) }

func Show(l app.Lang) string             { return text(l, showWindow) }
func Exit(l app.Lang) string             { return text(l, exitApp) }
func OpenLuaFolder(l app.Lang) string    { return text(l, openLuaFolder) }
func TrayRunning(l app.Lang) string      { return text(l, trayRunning) }
func ExitAndUninstall(l app.Lang) string { return text(l, exitAndUninstall) }

func ResultLabel(l app.Lang, result app.Result) (string, bool) {
	k, ok := resultCopies[result]
	if !ok {
		return "", false
	}
	return text(l, k), true
}

var healthCopies = map[app.Health]key{
	app.HealthChecking:           compatChecking,
	app.HealthCompatibleCached:   compatCached,
	app.HealthAdaptedNotCached:   compatAdapted,
	app.HealthOfflineReady:       compatOffline,
	app.HealthNotAdapted:         compatNotAdapted,
	app.HealthMissing:            compatNoCore,
	app.HealthNetworkUnavailable: compatDown,
}

var healthTips = map[app.Health]key{
	app.HealthCompatibleCached:   compatTipCached,
	app.HealthAdaptedNotCached:   compatTipAdapted,
	app.HealthNotAdapted:         compatTipUpdated,
	app.HealthMissing:            compatTipMissing,
	app.HealthNetworkUnavailable: compatTipOffline,
}

var riskCopies = map[app.Health]key{
	app.HealthNotAdapted: riskNotAdapted,
	app.HealthMissing:    riskMissingCore,
}

func HealthLabel(l app.Lang, health app.Health) string { return text(l, healthCopies[health]) }

func HealthTip(l app.Lang, health app.Health) (string, bool) {
	tip, ok := healthTips[health]
	if !ok {
		return "", false
	}
	return text(l, tip), true
}

func LuaNote(l app.Lang, manifest bool) string {
	state := luaManifestMissing
	if manifest {
		state = luaManifestReady
	}
	return text(l, state) + "\n" + text(l, luaHint)
}

func RiskLabel(l app.Lang, health app.Health) (string, bool) {
	risk, ok := riskCopies[health]
	if !ok {
		return "", false
	}
	return text(l, risk), true
}

func CacheFailure(l app.Lang, result app.Result) string {
	return strings.Replace(text(l, cacheFailed), "%s", text(l, resultCopies[result]), 1)
}

func ComponentLabel(l app.Lang, component app.Component) string {
	row := strings.Replace(text(l, componentRow), "%s", component.DLL, 1)
	return strings.Replace(row, "%s", component.Kind, 1)
}

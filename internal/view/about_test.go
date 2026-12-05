package view_test

import (
	"slices"
	"testing"

	"opensteamtool-gui-mygo/internal/app"
	"opensteamtool-gui-mygo/internal/view"

	"github.com/egoist/mygo/ui"
)

func aboutTab(t *testing.T, facts app.Facts) (*ui.Tester, *int) {
	t.Helper()
	if facts.Locale == "" {
		facts.Locale = "zh-CN"
	}
	opened := new(int)
	s := &screen{facts: facts}
	s.actions = view.Actions{
		SetLanguage:    func(app.Language) {},
		CommitPath:     func(string) bool { return true },
		Browse:         func() {},
		CheckAppUpdate: func() { *opened = *opened + 1 },
		OpenProject:    func() { *opened = *opened + 1 },
		OpenDownload:   func() { *opened = *opened + 1 },
		WizardRerun:    func() { *opened = *opened + 1 },
	}
	return ui.NewTester(s.settings, settingsTestWidth, settingsTestHeight), opened
}

func TestTheAboutGroupShowsTheVersionAndTheProjectPage(t *testing.T) {
	tt, opened := aboutTab(t, app.Facts{AppVersion: "0.1.0"})

	if got := tt.Texts(); !slices.Contains(got, "应用更新") || !slices.Contains(got, "0.1.0") {
		t.Fatalf("texts = %q, want the running version", got)
	}
	clickButton(t, tt, "项目主页")
	if *opened != 1 {
		t.Errorf("the project page opened %d times, want once", *opened)
	}
}

func TestTheAboutGroupChecksTheToolOnlyWhenClicked(t *testing.T) {
	tt, opened := aboutTab(t, app.Facts{AppVersion: "0.1.0"})
	if *opened != 0 {
		t.Fatalf("the check ran %d times before a click", *opened)
	}

	clickButton(t, tt, "检查应用更新")
	if *opened != 1 {
		t.Errorf("the check ran %d times, want once", *opened)
	}
}

func TestTheAboutGroupNamesTheNewerVersionWhenOneIsKnown(t *testing.T) {
	tests := []struct {
		name  string
		facts app.Facts
		says  string
	}{
		{name: "before a check"},
		{name: "a version is available", facts: app.Facts{UpdateAvailable: "0.6.0"}, says: "发现新版本 0.6.0"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			test.facts.AppVersion = "0.5.0"
			tt, _ := aboutTab(t, test.facts)
			got := tt.Texts()
			if test.says == "" {
				for _, said := range []string{"发现新版本 0.5.0", "发现新版本 0.6.0"} {
					if slices.Contains(got, said) {
						t.Fatalf("texts = %q, no version is named before a check", got)
					}
				}
				return
			}
			if !slices.Contains(got, test.says) {
				t.Fatalf("texts = %q, want %q", got, test.says)
			}
		})
	}
}

func TestTheAboutGroupAlwaysOffersTheCheckAndTheDownloadPage(t *testing.T) {
	for _, busy := range []app.Busy{app.Idle, app.BusyCheckUpdate, app.BusyApplyPatch} {
		tt, opened := aboutTab(t, app.Facts{AppVersion: "0.5.0", Busy: busy})
		check, found := tt.Access("检查应用更新")
		if !found {
			t.Fatalf("busy %v: the check is not on the tab", busy)
		}
		if check.Disabled {
			t.Errorf("busy %v: the check is disabled, want it live", busy)
		}
		clickButton(t, tt, "打开下载页")
		if *opened != 1 {
			t.Errorf("busy %v: the download page opened %d times, want once", busy, *opened)
		}
	}
}

func TestTheAboutGroupRerunsTheWizard(t *testing.T) {
	tt, opened := aboutTab(t, app.Facts{AppVersion: "0.1.0"})

	rerun, found := tt.Access("重新运行向导")
	if !found {
		t.Fatal("the wizard rerun is not on the tab")
	}
	if rerun.Disabled {
		t.Error("the wizard rerun is held while nothing blocks it")
	}
	clickButton(t, tt, "重新运行向导")
	if *opened != 1 {
		t.Errorf("the rerun ran %d times, want once", *opened)
	}
	if got := tt.Texts(); !slices.Contains(got, "沿用当前语言、主题与路径") {
		t.Errorf("texts = %q, want what the rerun starts from", got)
	}
}

func TestTheAboutGroupOpensTheProgramFolderAndTheUserDataFolder(t *testing.T) {
	program, data := new(int), new(int)
	s := &screen{facts: app.Facts{Locale: "zh-CN", AppVersion: "0.1.0"}}
	s.actions = view.Actions{
		OpenProgram:  func() { *program = *program + 1 },
		OpenUserData: func() { *data = *data + 1 },
	}
	tt := ui.NewTester(s.settings, settingsTestWidth, settingsTestHeight)

	clickButton(t, tt, "程序目录")
	clickButton(t, tt, "用户数据目录")

	if *program != 1 || *data != 1 {
		t.Fatalf("the program folder opened %d times and the user data folder %d times, want once each", *program, *data)
	}
}

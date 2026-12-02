package view_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"opensteamtool-gui-mygo/internal/app"
)

func TestTheLuaTabNamesTheLayoutFolderAndItsState(t *testing.T) {
	s, tt := settingsWindow(t, app.Facts{})
	s.facts.LuaRelative = "config/lua"
	s.facts.LuaDir = `D:\Steam\config\lua`
	s.facts.LuaManifest = true
	opened := 0
	s.actions.OpenLua = func() { opened++ }
	tt.Frame()
	for _, want := range []string{"布局目录", "config/lua", `D:\Steam\config\lua`} {
		if !tt.HasText(want) {
			t.Errorf("the Lua group misses %q", want)
		}
	}
	note := "manifest.lua 已就位\n补丁从本目录加载 .lua 脚本；改动立即生效"
	if tipShown(tt, note) {
		t.Error("the Lua note shows before its icon is reached")
	}
	icon := bounds(t, tt, ui.RoleImage, note)
	tt.Move(icon.X+icon.W/2, icon.Y+icon.H/2)
	tt.Advance(700 * time.Millisecond)
	tt.Frame()
	if !tipShown(tt, note) {
		t.Error("the Lua icon says nothing about manifest.lua")
	}
	reached := false
	for range 40 {
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if tt.Focused(note) {
			reached = true
			break
		}
	}
	if !reached {
		t.Error("no tab stop reaches the Lua icon")
	}
	clickButton(t, tt, "打开 Lua 目录")
	if opened != 1 {
		t.Errorf("the folder was opened %d times, want once", opened)
	}
}

func TestTheLuaTabSaysWhenTheManifestScriptIsAbsent(t *testing.T) {
	s, tt := settingsWindow(t, app.Facts{})
	s.facts.LuaRelative = "config/stplug-in"
	s.facts.LuaDir = `D:\Steam\config\stplug-in`
	tt.Frame()
	note := "尚无 manifest.lua（可选）\n补丁从本目录加载 .lua 脚本；改动立即生效"
	if tipShown(tt, note) {
		t.Error("the missing manifest note shows before its icon is reached")
	}
	icon := bounds(t, tt, ui.RoleImage, note)
	tt.Move(icon.X+icon.W/2, icon.Y+icon.H/2)
	tt.Advance(700 * time.Millisecond)
	tt.Frame()
	if !tipShown(tt, note) {
		t.Error("the Lua group hides that manifest.lua is missing")
	}
}

func TestTheLuaGroupAsksForASteamPathFirst(t *testing.T) {
	_, tt := settingsWindow(t, app.Facts{})
	if !tt.HasText("请先指定有效的 Steam 安装路径") {
		t.Error("the Lua group says nothing without a Steam path")
	}
	if tt.HasText("布局目录") {
		t.Error("the Lua group names a layout folder without a Steam path")
	}
}

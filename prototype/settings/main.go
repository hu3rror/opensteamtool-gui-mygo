// PROTOTYPE — not production code.
//
// Three variants of where the Settings button lives on the 460×500 main screen,
// switched with ← / → or the bottom pill:
//
//	A: icon button in the title bar (end slot of breeze.HeaderBar)
//	B: text button at the right end of the status row
//	C: current layout — text button at the right of the status title row
//
// Run: go run ./prototype/settings
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/yldm-tech/mygo-breeze-ui/ui/breeze"
)

const gearSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z"/></svg>`

var gearIcon = ui.MustParseSVG([]byte(gearSVG))

var variants = []struct {
	key  string
	name string
}{
	{"A", "标题栏齿轮（推荐）"},
	{"B", "状态行右侧"},
	{"C", "现状：标题行右侧"},
}

type proto struct {
	variant int
}

func main() {
	mygo.App.SetName("Settings Placement Prototype")
	p := &proto{}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:          "Prototype: settings placement",
			Width:          460,
			Height:         556,
			UseContentSize: true,
			Content:        ui.View(func(c *ui.Context) { p.view(c) }),
			TitleBarStyle:  mygo.TitleBarHidden,
			TitleBarHeight: 48,
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func (p *proto) view(c *ui.Context) {
	breeze.Use(c)
	if c.Shortcut(0, ui.KeyLeft) {
		p.variant = (p.variant - 1 + len(variants)) % len(variants)
	}
	if c.Shortcut(0, ui.KeyRight) {
		p.variant = (p.variant + 1) % len(variants)
	}

	t := c.Theme()
	ui.Column(c).Fill().Children(func() {
		// The mock main screen: the real 460×500 content area, title bar included.
		ui.Box(c).FillWidth().Height(500).Children(func() {
			p.mockScreen(c)
		})
		// Prototype switcher strip, deliberately outside the mock screen.
		ui.Row(c).FillWidth().Grow(1).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
			ui.Row(c).Gap(t.Space(2)).AlignItems(ui.Center).Padding(t.Space(1), t.Space(3)).
				Background(ui.Hex("#1f1f1f")).Radius(t.Radius).Children(func() {
				if breeze.Button(c, "←").Clicked() {
					p.variant = (p.variant - 1 + len(variants)) % len(variants)
				}
				ui.Text(c, "PROTOTYPE  "+variants[p.variant].key+" · "+variants[p.variant].name).
					TextColor(ui.Hex("#ffffff")).FontSize(13)
				if breeze.Button(c, "→").Clicked() {
					p.variant = (p.variant + 1) % len(variants)
				}
			})
		})
	})
}

func (p *proto) mockScreen(c *ui.Context) {
	breeze.Use(c)
	t := c.Theme()
	variant := variants[p.variant].key
	ui.Column(c).Fill().Children(func() {
		end := func() {}
		if variant == "A" {
			end = func() {
				if breeze.IconButton(c, gearIcon, "设置").Clicked() {
				}
			}
		}
		breeze.HeaderBar(c, "OpenSteamTool Manager MyGo", "v0.12.0", nil, end)

		ui.Column(c).FillWidth().Grow(1).Padding(t.Space(6)).Gap(t.Space(2)).Children(func() {
			ui.Column(c).FillWidth().Grow(1).Gap(t.Space(2)).Justify(ui.Center).Children(func() {
				ui.Row(c).Gap(t.Space(4)).Children(func() {
					breeze.Text(c, "已应用", breeze.TextTitle).Role(ui.RoleStatus)
					if variant == "C" {
						ui.Spacer(c)
						if breeze.Button(c, "设置").Clicked() {
						}
					}
				})
				ui.Column(c).Gap(t.Space(2)).Margin(t.Space(2), 0, 0, 0).Children(func() {
					ui.Row(c).Gap(t.Space(4)).Children(func() {
						if breeze.PrimaryButton(c, "应用补丁并启动 Steam").Clicked() {
						}
					})
					ui.Row(c).Gap(t.Space(4)).Wrap().Children(func() {
						if breeze.Button(c, "检查补丁更新").Clicked() {
						}
						breeze.Text(c, "补丁已是最新").Role(ui.RoleStatus)
					})
				})
			})

			statusRow(c, t, variant)
		})
	})
}

func statusRow(c *ui.Context, t *ui.Theme, variant string) {
	if variant != "B" {
		ui.Row(c).Gap(t.Space(3)).Wrap().Children(func() {
			breeze.Text(c, "Steam 未运行", breeze.TextCaption).Role(ui.RoleStatus).TextColor(t.TextMuted)
		})
		return
	}
	ui.Row(c).Gap(t.Space(3)).Children(func() {
		breeze.Text(c, "Steam 未运行", breeze.TextCaption).Role(ui.RoleStatus).TextColor(t.TextMuted)
		ui.Spacer(c)
		if breeze.Button(c, "设置").Clicked() {
		}
	})
}

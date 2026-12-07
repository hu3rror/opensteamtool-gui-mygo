package main

import (
	_ "embed"
	"log"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/plugins/updater/native"
	"github.com/egoist/mygo/ui"

	"opensteamtool-gui-mygo/internal/app"
	"opensteamtool-gui-mygo/internal/config"
	"opensteamtool-gui-mygo/internal/rt"
	"opensteamtool-gui-mygo/internal/steam"
	"opensteamtool-gui-mygo/internal/view"
)

//go:embed resources/icon.png
var trayIcon []byte

const (
	minContentWidth  = 460
	minContentHeight = 500
	wizardHeight     = 700
)

const (
	settingsWidth     = 1120
	settingsHeight    = 864
	settingsMinHeight = 640
)

func locale() string {
	langs := mygo.App.PreferredLanguages()
	if len(langs) == 0 {
		return ""
	}
	return langs[0]
}
func updaterLanguage(cfg config.Config, locale string) string {
	switch cfg.Language {
	case app.LanguageChinese:
		return "zh-Hans"
	case app.LanguageEnglish:
		return "en"
	}
	return locale
}

func toolDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(exe)
}

func main() {
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	dir := toolDir()
	cfg, readable, err := config.Load(dir, rt.OS{})
	if err != nil {
		log.Printf("read config: %v", err)
	}
	preferred := locale()
	mygo.Use(native.New(updater.Options{Language: updaterLanguage(cfg, preferred), DisableAutomaticChecks: true}))
	s := newSession(rt.OS{}, time.Sleep, preferred, cfg, readable, dir)
	s.persist = func(cfg config.Config) error { return config.Save(dir, cfg) }
	s.setAppVersion(mygo.App.Version())
	s.applyTheme()

	mygo.App.WhenReady(func() {
		s.updateCheck = updater.CheckForUpdates
		s.updateAvailable = updater.AvailableVersion
		s.checksOn = updater.AutomaticChecks
		s.downloadsOn = updater.AutomaticDownloads
		s.setChecks = updater.SetAutomaticChecks
		s.setDownloads = updater.SetAutomaticDownloads
		s.watchUpdates = updater.OnChange
		s.followUpdater()
		height := minContentHeight
		if s.wizardOpen() {
			height = wizardHeight
		}
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:          view.Title(),
			Width:          minContentWidth,
			Height:         height,
			Content:        ui.View(s.view),
			TitleBarStyle:  mygo.TitleBarHidden,
			TitleBarHeight: 48,
		})
		s.frame = win.Invalidate
		resize := &resizer{win: win}
		s.resize = func(wizard bool) {
			if wizard {
				resize.to(wizardHeight)
				return
			}
			resize.to(minContentHeight)
		}
		s.windowWidth = func() float32 { return float32(win.ContentBounds().Width) }
		s.onUI = win.Update
		s.visible = func() bool { return win.IsVisible() && !win.IsMinimized() }
		var settings *mygo.Window
		s.hide = func() {
			if settings != nil {
				settings.Hide()
			}
			win.Hide()
		}
		s.show = func() {
			win.Restore()
			win.Show()
			win.Focus()
		}
		s.quit = mygo.App.Quit
		s.settingsOpen = func() bool { return settings != nil && settings.IsVisible() }
		s.showSettings = func() {
			if settings == nil {
				settings = mygo.NewWindow(mygo.WindowOptions{
					Title:          view.SettingsTitle(s.resolvedLanguage()),
					Width:          settingsWidth,
					Height:         settingsHeight,
					UseContentSize: true,
					StateKey:       "settings",
					Content:        ui.View(s.settingsView),
				})
				settings.OnReadyToShow(func() {
					bounds := settings.ContentBounds()
					if bounds.Width < settingsWidth || bounds.Height < settingsMinHeight {
						settings.SetContentSize(max(bounds.Width, settingsWidth), max(bounds.Height, settingsMinHeight))
					}
					width, height := settings.Size()
					settings.SetMinimumSize(settingsWidth+width-bounds.Width, settingsMinHeight+height-bounds.Height)
				})
				settings.OnClose(func(e *mygo.CloseEvent) {
					s.closeSettings(e, settings.Hide)
				})
			} else {
				settings.SetTitle(view.SettingsTitle(s.resolvedLanguage()))
			}
			settings.Show()
			settings.Focus()
		}
		// The update's relaunch quits the app first, and a window that cancels that quit cancels the relaunch with it.
		mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { s.beginQuit() })
		mygo.App.OnQuitCanceled(s.cancelQuit)
		win.OnClose(func(e *mygo.CloseEvent) {
			if !s.closeWindow() {
				e.PreventDefault()
			}
		})
		win.OnReadyToShow(func() {
			bounds := win.ContentBounds()
			if bounds.Width < minContentWidth || bounds.Height < minContentHeight {
				win.SetContentSize(max(bounds.Width, minContentWidth), max(bounds.Height, minContentHeight))
			}
			width, height := win.Size()
			win.SetMinimumSize(minContentWidth+width-bounds.Width, minContentHeight+height-bounds.Height)
		})
		mygo.App.OnSecondInstance(func([]string, string) { s.wake() })
		s.notify = func(body string) {
			if err := mygo.NewNotification(mygo.NotificationOptions{Title: view.Title(), Body: body}).Show(); err != nil {
				log.Printf("show the tray balloon: %v", err)
			}
		}
		tray, err := mygo.NewTray(mygo.TrayOptions{
			Icon:    trayIcon,
			ToolTip: view.Title(),
			Menu:    trayMenu(s, updater.MenuItem()),
		})
		if err != nil {
			log.Printf("no tray icon: %v", err)
		} else {
			s.tray = true
			tray.OnClick(func() { s.toggle() })
			// The menu pops right after this listener, so the rebuild lands in the menu the user sees.
			tray.OnRightClick(func() { s.refreshTray() })
			s.retray = func() {
				tray.SetToolTip(view.Title())
				tray.SetMenu(trayMenu(s, updater.MenuItem()))
			}
		}
		s.followSystem()
		s.startCompat()
		go s.watch(steam.PollInterval)
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

type resizer struct {
	win *mygo.Window
	gen atomic.Int64
}

func (r *resizer) to(height int) {
	gen := r.gen.Add(1)
	bounds := r.win.ContentBounds()
	width, from := int(max(bounds.Width, minContentWidth)), int(bounds.Height)
	if from == height || mygo.Theme.Preferences().ReduceMotion {
		r.win.SetContentSize(width, height)
		return
	}
	go func() {
		const steps, step = 12, 14 * time.Millisecond
		for i := 1; i <= steps; i++ {
			time.Sleep(step)
			if r.gen.Load() != gen {
				return
			}
			p := ui.EaseOut(float32(i) / steps)
			r.win.SetContentSize(width, int(float32(from)+(float32(height)-float32(from))*p))
		}
	}()
}

func trayMenu(s *session, update *mygo.MenuItem) *mygo.Menu {
	lang := s.resolvedLanguage()
	facts := s.factsWithoutGate()
	items := []*mygo.MenuItem{
		{Label: view.Show(lang), Click: func(*mygo.MenuItem, *mygo.Window) { s.wake() }},
		{Label: view.RestartSteam(lang), Click: func(*mygo.MenuItem, *mygo.Window) { go s.restartSteam() }},
		{Label: view.OpenLuaFolder(lang), Disabled: !facts.SteamPathValid, Click: func(*mygo.MenuItem, *mygo.Window) { go s.openLuaFolder() }},
		update,
	}
	if facts.Deployment == app.Applied {
		items = append(items, &mygo.MenuItem{
			Label:    view.ExitAndUninstall(lang),
			Disabled: !s.idle(),
			Click:    func(*mygo.MenuItem, *mygo.Window) { s.exitSteamAndUninstall() },
		})
	}
	items = append(items, &mygo.MenuItem{Label: view.Exit(lang), Click: func(*mygo.MenuItem, *mygo.Window) { s.requestExit() }})
	return mygo.NewMenu(items)
}

package main

import (
	"log"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"

	"opensteamtool-gui-mygo/internal/app"
	"opensteamtool-gui-mygo/internal/deploy"
	"opensteamtool-gui-mygo/internal/view"
)

const (
	hiddenRepaint = time.Minute
	quitGrace     = 50 * time.Millisecond
)

func (s *session) closeWindow() bool {
	if s.quitting {
		return true
	}
	if s.wizardOpen() {
		s.finishWizard()
		if !s.tray {
			return true
		}
		s.hideToTray()
		return false
	}
	if !s.tray {
		return true
	}
	if s.factsWithoutGate().Deployment != app.Applied {
		s.exit()
		return false
	}
	s.hideToTray()
	return false
}

func (s *session) beginQuit() {
	s.quitting = true
}

func (s *session) cancelQuit() {
	s.quitting = false
}

func (s *session) closeSettings(e *mygo.CloseEvent, hide func()) {
	if s.quitting {
		return
	}
	e.PreventDefault()
	hide()
}

func (s *session) toggle() {
	if s.visible() {
		s.hideToTray()
		return
	}
	s.wake()
}

func (s *session) hideToTray() {
	if !s.visible() {
		return
	}
	s.hide()
	if s.trayNoticeShown {
		return
	}
	s.trayNoticeShown = true
	s.recordTrayNotice()
	s.notify(view.TrayRunning(s.resolvedLanguage()))
}

func (s *session) recordTrayNotice() {
	s.onUI(func() {
		s.mu.Lock()
		s.cfg.TrayNoticeShown = true
		cfg := s.cfg
		s.mu.Unlock()
		s.save(cfg)
	})
}

func (s *session) wake() {
	if s.visible() {
		return
	}
	s.show()
	s.draw()
}

func (s *session) refreshTray() {
	s.refresh()
	deployment := s.deploymentOnDisk()
	s.mu.Lock()
	s.facts.Deployment = deployment
	s.mu.Unlock()
	s.retray()
}

func (s *session) deploymentOnDisk() app.Deployment {
	if !s.factsWithoutGate().SteamPathValid {
		return app.NotApplied
	}
	return deploymentOf(s.config(), s.host)
}

func (s *session) requestExit() {
	if s.factsWithoutGate().Deployment != app.Applied {
		s.exit()
		return
	}
	s.wake()
	s.setPending(app.ConfirmExit)
}

func (s *session) exit() {
	s.quitting = true
	for i := 0; i < int(quitGrace/time.Millisecond) && s.steps.Load() > 0; i++ {
		s.sleep(time.Millisecond)
	}
	s.stopTheme()
	s.stopUpdates()
	s.quit()
}

func (s *session) poll() {
	s.startCompat()
	was := s.factsWithoutGate().SteamRunning
	steamChanged := s.refresh()
	deploymentChanged := s.followDeployment()
	if !steamChanged && !deploymentChanged {
		return
	}
	s.followSteam(was)
	s.paint()
}

// followDeployment rereads the patch files and returns whether the deployment fact changed. An
// operation in flight owns the fact: its half-written layout would read as not applied.
func (s *session) followDeployment() bool {
	s.mu.Lock()
	busy := s.gate.Busy() != app.Idle
	s.mu.Unlock()
	if busy {
		return false
	}
	deployment := s.deploymentOnDisk()
	s.mu.Lock()
	defer s.mu.Unlock()
	changed := s.facts.Deployment != deployment
	s.facts.Deployment = deployment
	return changed
}

func (s *session) followSteam(wasRunning bool) {
	facts := s.factsWithoutGate()
	switch {
	case facts.SteamRunning && !wasRunning:
		if facts.Deployment != app.Applied {
			return
		}
		s.hideToTray()
	case wasRunning && !facts.SteamRunning:
		s.wake()
	}
}

func (s *session) paint() {
	if s.visible() || s.now().Sub(s.painted) >= hiddenRepaint {
		s.draw()
	}
}

func (s *session) luaDir() (string, bool) {
	facts := s.factsWithoutGate()
	if !facts.SteamPathValid {
		return "", false
	}
	_, dir := luaFolder(s.config())
	return dir, dir != ""
}

func (s *session) openLuaFolder() {
	dir, ok := s.luaDir()
	if !ok {
		return
	}
	if err := s.host.MkdirAll(dir); err != nil {
		s.folderFailed(err)
		return
	}
	s.openFolder(dir)
}

func (s *session) openProgramFolder() { s.openFolder(s.dir) }

func (s *session) openUserDataFolder() {
	dir, err := s.host.UserDataDir()
	if err != nil {
		s.folderFailed(err)
		return
	}
	s.openFolder(dir)
}

func (s *session) openFolder(dir string) {
	if err := s.host.OpenPath(dir); err != nil {
		s.folderFailed(err)
	}
}

func (s *session) folderFailed(err error) {
	log.Printf("open the folder: %v", err)
	s.mu.Lock()
	s.facts.Result = app.LocalIOFailed
	s.mu.Unlock()
	s.draw()
}

type fileSteps struct {
	deploy.Files
	steps *atomic.Int32
}

func (f fileSteps) WriteFile(path string, data []byte) error {
	f.steps.Add(1)
	defer f.steps.Add(-1)
	return f.Files.WriteFile(path, data)
}

func (f fileSteps) Rename(from string, to string) error {
	f.steps.Add(1)
	defer f.steps.Add(-1)
	return f.Files.Rename(from, to)
}

func (f fileSteps) Remove(path string) error {
	f.steps.Add(1)
	defer f.steps.Add(-1)
	return f.Files.Remove(path)
}

func (s *session) files() deploy.Files {
	return fileSteps{Files: s.host, steps: &s.steps}
}

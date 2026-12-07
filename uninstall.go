package main

import (
	"log"

	"opensteamtool-gui-mygo/internal/app"
	"opensteamtool-gui-mygo/internal/deploy"
	"opensteamtool-gui-mygo/internal/source"
	"opensteamtool-gui-mygo/internal/view"
)

type uninstallRun struct {
	stop    bool
	restart bool
}

func (s *session) uninstall() bool {
	return s.beginUninstall(uninstallRun{})
}

func (s *session) exitSteamAndUninstall() bool {
	return s.request(app.ConfirmExitRemove, uninstallRun{stop: true})
}

// trayExitAndRemove is the exit-and-remove entry of the tray: the confirmation
// lives in the window, so the window comes back before the question is set.
func (s *session) trayExitAndRemove() bool {
	if !s.idle() {
		return false
	}
	if s.factsWithoutGate().SteamRunning {
		s.wake()
	}
	return s.exitSteamAndUninstall()
}

func (s *session) uninstallAndRestart() bool {
	return s.request(app.ConfirmRemoveAndRestart, uninstallRun{restart: true})
}

func (s *session) request(pending app.Confirmation, run uninstallRun) bool {
	if !s.idle() {
		return false
	}
	if s.factsWithoutGate().SteamRunning {
		s.setPending(pending)
		return true
	}
	run.stop = false
	return s.beginUninstall(run)
}

func (s *session) idle() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.gate.Busy() == app.Idle
}

func (s *session) setPending(pending app.Confirmation) {
	s.mu.Lock()
	s.facts.Pending = pending
	s.mu.Unlock()
	s.draw()
}

func (s *session) declinePending() {
	s.setPending(app.NoConfirmation)
}

func (s *session) confirmPending() {
	s.mu.Lock()
	pending := s.facts.Pending
	s.facts.Pending = app.NoConfirmation
	s.mu.Unlock()
	switch pending {
	case app.ConfirmExitRemove:
		s.beginUninstall(uninstallRun{stop: true})
	case app.ConfirmRemoveAndRestart:
		s.beginUninstall(uninstallRun{stop: true, restart: true})
	case app.ConfirmExit:
		s.exit()
	}
}

func (s *session) beginUninstall(run uninstallRun) bool {
	if !s.take(app.BusyUninstall) {
		return false
	}
	go s.runUninstall(run)
	return true
}

func (s *session) runUninstall(run uninstallRun) {
	facts := s.factsWithoutGate()
	root := facts.SteamPath
	if !facts.SteamPathValid {
		s.finishUninstall(app.PathUnset)
		return
	}
	if run.stop {
		s.advance(app.BusyStopSteam)
		if err := s.client.Stop(root); err != nil {
			log.Printf("close Steam for the removal: %v", err)
			s.finishUninstall(app.CloseSteamFailed)
			return
		}
		s.advance(app.BusyUninstall)
	}
	src := source.OrDefault(s.config().Source)
	if err := deploy.Uninstall(s.files(), deploy.Removal{Root: root, Layout: src.Layout, ToolDir: s.dir, Source: src}); err != nil {
		log.Printf("remove the patch: %v", err)
		s.finishUninstall(app.RemovalFailed)
		return
	}
	if run.restart {
		s.advance(app.BusyStartSteam)
		if err := s.client.Start(root); err != nil {
			log.Printf("start Steam after the removal: %v", err)
			s.finishUninstall(startResult(err, app.NoResult))
			return
		}
	}
	s.finishUninstall(app.PatchRemoved)
}

func (s *session) finishUninstall(result app.Result) {
	s.onUI(func() {
		next := withConfig(s.factsWithoutGate(), s.config(), s.host, s.dir)
		s.mu.Lock()
		s.facts = next
		s.mu.Unlock()
		s.reportTray(result)
		s.done(result)
		s.retray()
	})
}

// reportTray names the outcome of a removal that ran without a visible window,
// whose in-window result line nobody reads.
func (s *session) reportTray(result app.Result) {
	if s.visible() || !s.tray {
		return
	}
	if body, ok := view.ResultLabel(s.resolvedLanguage(), result); ok {
		s.notify(body)
	}
}

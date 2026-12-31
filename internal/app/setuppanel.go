package app

// Putting things right before match day (2026-12-31): the pre-match check on the match-day
// screen said what was wrong, but most of it is put right in the control panel, and that
// only opened with match day. "Fix this" opens the panel on its own (the launcher's
// OpenSetupPanel: no OBS, no graphics), and YouTube's login is a button here.

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"time"

	"cricketstream/internal/browser"
	"cricketstream/internal/launcher"
	"cricketstream/internal/server"
)

// Test seams.
var (
	openSetupPanel = launcher.OpenSetupPanel
	youTubeSignIn  = func() error {
		prepareServerState()
		return server.SignInYouTube()
	}
)

// prepareServerState gives the server package, used from the window's own process, its
// settings: config.ini's keys as match day would seed them.
func prepareServerState() {
	server.LoadAuthConfig()
	if _, err := os.Stat(server.StateFile); err != nil {
		server.SaveState(server.DefaultState())
	}
	server.SeedStateFromConfig()
}

// openPanelEarly shows the control panel before match day, at the place that puts right the
// check named fix ("" = wherever it was last). It returns at once; the page follows
// panel_opening and panel_error in the status.
func (a *App) openPanelEarly(fix string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	switch {
	case a.phase != phHome && a.phase != phStopped && a.phase != phPanel:
		return errors.New("The control panel opens here before match day, or after it.")
	case a.panelOpening:
		return nil
	}
	a.panelOpening, a.panelError = true, ""
	go func() {
		defer crashed()
		err := a.startSetupPanel(fix)
		a.mu.Lock()
		a.panelOpening = false
		if err != nil {
			a.panelError = err.Error()
			fmt.Println("  ✗  " + a.panelError)
		}
		a.mu.Unlock()
	}()
	return nil
}

func (a *App) startSetupPanel(fix string) error {
	a.setupMu.Lock()
	defer a.setupMu.Unlock()
	a.mu.Lock()
	p, phase := a.setupPanel, a.phase
	a.mu.Unlock()
	if p == nil {
		if phase != phHome && phase != phStopped {
			return nil // match day started while this waited its turn
		}
		fmt.Println("  Opening the control panel to change settings (match day hasn't started)...")
		np, err := openSetupPanel()
		if err != nil {
			return err
		}
		p = np
		a.mu.Lock()
		a.setupPanel, a.phase = p, phPanel
		a.mu.Unlock()
		go a.watchSetupPanel(p)
	}
	u := p.URL
	if fix != "" {
		u += "?fix=" + url.QueryEscape(fix)
	}
	a.mu.Lock()
	w := a.win
	a.mu.Unlock()
	switch {
	case w != nil:
		w.AddScript(panelLoginScript(p.URL, p.Token))
		w.Navigate(u)
	case !a.opts.Headless:
		browser.Open(u)
	}
	return nil
}

// watchSetupPanel brings the match-day screen back if the panel's server goes by itself.
func (a *App) watchSetupPanel(p *launcher.SetupPanel) {
	<-p.Done
	a.mu.Lock()
	mine := a.setupPanel == p
	if mine {
		a.setupPanel, a.phase = nil, phHome
		a.panelError = "The control panel stopped by itself. The reason is in the activity log."
	}
	a.mu.Unlock()
	if mine {
		a.showOwnPage()
	}
}

// closeSetupPanel ends it and returns once its server has gone. Nothing to do without one.
func (a *App) closeSetupPanel() {
	a.setupMu.Lock()
	defer a.setupMu.Unlock()
	a.closeSetupPanelLocked()
}

// closeSetupPanelLocked is closeSetupPanel with setupMu held.
func (a *App) closeSetupPanelLocked() {
	a.mu.Lock()
	p := a.setupPanel
	a.setupPanel = nil // first: watchSetupPanel mustn't take this for a crash
	a.mu.Unlock()
	if p == nil {
		return
	}
	p.Stop()
	a.mu.Lock()
	if a.phase == phPanel {
		a.phase = phHome
	}
	a.mu.Unlock()
	a.showOwnPage() // the panel's page has no server behind it now
}

// startYouTubeSignIn opens Google's login in the browser. Pressed again (the tab was closed
// by mistake), a new login takes over from the first.
func (a *App) startYouTubeSignIn() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.phase != phHome && a.phase != phStopped {
		return errors.New("Once match day is on, sign in from the control panel: YouTube & sharing → Sign in to YouTube.")
	}
	a.ytTry++
	try := a.ytTry
	a.ytWaiting, a.ytError = true, ""
	go func() {
		defer crashed()
		err := youTubeSignIn()
		a.mu.Lock()
		if a.ytTry != try {
			a.mu.Unlock()
			return // a later press has it
		}
		a.ytWaiting = false
		if err != nil {
			a.ytError = err.Error()
		}
		running := a.precheckRunning
		a.mu.Unlock()
		if err != nil {
			fmt.Println("  ⚠  YouTube sign-in: " + err.Error())
			return
		}
		fmt.Println("  ✓ Signed in to YouTube")
		for i := 0; running && i < 60; i++ { // a check already going has the old answer
			time.Sleep(500 * time.Millisecond)
			a.mu.Lock()
			running = a.precheckRunning
			a.mu.Unlock()
		}
		a.startPrecheck()
	}()
	return nil
}

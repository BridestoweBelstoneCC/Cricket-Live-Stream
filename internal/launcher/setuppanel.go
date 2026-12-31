package launcher

// The control panel before match day: the server on its own, so what the pre-match check
// found can be put right without starting OBS or the graphics (server/settingup.go).

import (
	"errors"
	"sync"
	"time"

	"cricketstream/internal/assets"
	"cricketstream/internal/server"
)

// SetupPanel is the server running for its control panel only.
type SetupPanel struct {
	URL, Token string
	Done       <-chan struct{} // closed when the server has gone, however it went
	Stop       func()          // returns once it's gone: match day needs its port
}

// OpenSetupPanel starts it, on this laptop only, and waits until it answers.
func OpenSetupPanel() (*SetupPanel, error) {
	if AlreadyRunning() {
		return nil, errors.New("CricketStream is already running on this laptop in another window. Close that one first.")
	}
	sessionEpoch = newSessionEpoch()
	p, err := startServer("127.0.0.1", false, server.SettingUpEnv+"=1")
	if err != nil {
		return nil, err
	}
	done := make(chan struct{})
	go func() { p.Wait(); close(done) }()
	var once sync.Once
	stop := func() {
		once.Do(func() {
			p.Terminate()
			select {
			case <-done:
			case <-time.After(5 * time.Second):
				p.Kill()
			}
		})
		<-done
	}
	up := make(chan bool, 1)
	go func() { up <- WaitForServer(20 * time.Second) }()
	select {
	case ok := <-up:
		if !ok {
			stop()
			return nil, errors.New("The control panel didn't open in time. Try again.")
		}
	case <-done:
		return nil, errors.New("The control panel couldn't start. The reason is in the activity log.")
	}
	return &SetupPanel{URL: base() + "/control", Token: SessionToken(assets.Join("config.ini")), Done: done, Stop: stop}, nil
}

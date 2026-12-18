package obs

import (
	"fmt"
	"time"

	"cricketstream/internal/ini"
	"cricketstream/internal/obsws"
)

// Finish closes OBS at the end of match day, when the operator asked for that — but never
// on air. OBS asks "exit anyway?" while any output runs, and the replay buffer always does
// during match day, so a plain Close was always refused: the replay buffer is stopped
// first. A stream or a recording still running means someone may be using it, so OBS is
// left open and why is returned. ok is true once OBS has gone (or was never open).
//
// Once OBS has gone, its update check goes back on too. Nothing else would do it: this
// runs after match day has stopped, so the server's OBS guard isn't watching any more,
// and the launcher's own last look found OBS still open (seen from the clubhouse
// screen's Finish, 2026-11-01: the check stayed off until the next match).
func Finish(configPath string) (ok bool, why string) {
	defer func() {
		if ok {
			resumeAfterFinish()
		}
	}()
	if !Running() {
		return true, ""
	}
	target := finishTarget(configPath)
	st := obsws.Call(target, []obsws.Req{{Type: "GetStreamStatus"}, {Type: "GetRecordStatus"}}, 5*time.Second)
	if len(st) == 2 {
		if st[0] != nil && st[0]["outputActive"] == true {
			return false, "OBS is still streaming — stop the stream in OBS, then close it"
		}
		if st[1] != nil && st[1]["outputActive"] == true {
			return false, "OBS is still recording — stop the recording in OBS, then close it"
		}
		obsws.Call(target, []obsws.Req{{Type: "StopReplayBuffer"}}, 5*time.Second)
		sleep(time.Second) // the buffer winding down, before OBS is asked to close
	}
	// Unreachable (a password changed by hand, say): try anyway — with an output running
	// Close cancels OBS's question rather than answer it.
	if Close(20 * time.Second) {
		return true, ""
	}
	return false, "OBS didn't close (it may be asking something) — close it yourself"
}

// resumeAfterFinish: a test seam (tests must never touch the real OBS folder).
var resumeAfterFinish = func() {
	defer func() { recover() }()
	if ResumeUpdateCheck(ConfigDir()) {
		fmt.Println("  OBS's update check is back on.")
	}
}

func finishTarget(configPath string) obsws.Target {
	target := obsws.Target{Host: "localhost", Port: WSPort}
	if cfg, _ := ini.Load(configPath); cfg != nil {
		target.Password = cfg.Get("OBS", "obs_password", "")
	}
	return target
}

// Outputs is whether OBS is streaming and recording. known is false when OBS didn't
// answer. The window asks it once match day has stopped: the graphics stop then, but a
// stream someone forgot carries on, camera only, for as long as nobody notices.
func Outputs(configPath string) (streaming, recording, known bool) {
	st := obsws.Call(finishTarget(configPath), []obsws.Req{{Type: "GetStreamStatus"}, {Type: "GetRecordStatus"}}, 3*time.Second)
	if len(st) != 2 || st[0] == nil || st[1] == nil {
		return false, false, false
	}
	return st[0]["outputActive"] == true, st[1]["outputActive"] == true, true
}

// EndOutputs stops the stream, then the recording (the backup recording is left running
// at the end of match day while the stream is live, so the two end together).
func EndOutputs(configPath string) error {
	target := finishTarget(configPath)
	st := obsws.Call(target, []obsws.Req{{Type: "GetStreamStatus"}, {Type: "GetRecordStatus"}}, 5*time.Second)
	if len(st) != 2 || st[0] == nil || st[1] == nil {
		return fmt.Errorf("OBS didn't answer — stop the stream in OBS itself (Stop Streaming, bottom right)")
	}
	if st[0]["outputActive"] == true {
		if r := obsws.Call(target, []obsws.Req{{Type: "StopStream"}}, 8*time.Second); len(r) == 0 || r[0] == nil {
			return fmt.Errorf("OBS wouldn't stop the stream — stop it in OBS itself (Stop Streaming, bottom right)")
		}
	}
	if st[1]["outputActive"] == true {
		if r := obsws.Call(target, []obsws.Req{{Type: "StopRecord"}}, 10*time.Second); len(r) == 0 || r[0] == nil {
			return fmt.Errorf("the stream has ended, but OBS wouldn't stop recording — stop it in OBS itself")
		}
	}
	return nil
}

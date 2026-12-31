package server

// The control panel before match day (2026-12-31). The match-day screen's pre-match check
// lists what's wrong days before a match, and most of it is put right in the control panel,
// which only existed once match day had started. So the window can run this server on its
// own to change settings: the panel, and nothing that touches OBS, the cameras or the
// stream. Starting match day replaces it.

import "os"

// SettingUpEnv=1 (set by the launcher's OpenSetupPanel) runs the server for its panel only.
const SettingUpEnv = "CRICKETSTREAM_SETTING_UP"

func settingUp() bool { return os.Getenv(SettingUpEnv) == "1" }

// matchDayOnly are the requests that act on OBS or go on air. Nothing's watching OBS while
// setting up (no guard, no dropout watch, no way back from a replay), so they're refused.
var matchDayOnly = map[string]bool{
	"/checklist/action": true, "/rehearsal": true, "/talk/control": true, "/stream/quality": true,
	"/camera/cut_test": true, "/camera/scene": true, "/replay": true, "/replay/test": true, "/break/start": true,
}

const settingUpRefusal = "Match day hasn't started yet. Go back to the match-day screen and press Start match day first."

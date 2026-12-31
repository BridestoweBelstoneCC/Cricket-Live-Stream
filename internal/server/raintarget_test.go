package server

import (
	"database/sql"
	"strings"
	"testing"

	"cricketstream/internal/scoring"
)

func rainFrame(innings, score, wkts int, overs float64, target, left int) M {
	bat, bowl := "Home CC", "Away CC"
	if innings == 2 {
		bat, bowl = bowl, bat
	}
	return M{"innings": innings, "battingTeamName": bat, "bowlingTeamName": bowl, "score": score, "wickets": wkts,
		"overs": overs, "targetRuns": target, "ballsRemaining": left}
}

// Rain: the result card and the report go by the scorer's target, not the first innings.
func TestTheResultFollowsARevisedTarget(t *testing.T) {
	for _, c := range []struct {
		name                          string
		target, score, wkts           int
		overs                         float64
		outcome, margin, winner, tell string
	}{
		{"reached, short of the first innings", 101, 103, 3, 17.2, "loss", "by 7 wickets", "Away CC", "needed 101 to win (not 181)"},
		{"not reached", 101, 90, 6, 20, "win", "by 10 runs", "Home CC", "needed 101"},
		{"one short is a tie", 101, 100, 6, 20, "tie", "", "", "needed 101"},
		{"raised, and passing the first innings isn't enough", 201, 190, 6, 20, "win", "by 10 runs", "Home CC", "needed 201"},
		{"no rain", 181, 181, 4, 19, "loss", "by 6 wickets", "Away CC", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			sandbox(t, "")
			DBInit()
			UpdateState(func(st M) { st["home_team"], st["away_team"] = "Home CC", "Away CC" })
			LogLiveFigures(rainFrame(1, 180, 6, 40, 0, 0))
			LogLiveFigures(rainFrame(2, 50, 2, 10, c.target, 60))
			LogLiveFigures(rainFrame(2, c.score, c.wkts, c.overs, c.target, 120-oversToBalls(c.overs)))
			f := GenerateSocialGraphicFacts()
			if f["outcome"] != c.outcome || f["margin"] != c.margin {
				t.Errorf("%v %q, want %s %q", f["outcome"], f["margin"], c.outcome, c.margin)
			}
			for _, s := range toMs(gl(f, "sides")) {
				if gb(s, "won", false) != (gs(s, "club", "") == c.winner) {
					t.Errorf("%v won=%v", s["club"], s["won"])
				}
			}
			sum, _ := buildMatchSummary(LoadState())
			if strings.Contains(sum, "Rain-affected") != (c.tell != "") || !strings.Contains(sum, c.tell) {
				t.Errorf("summary: %s", sum)
			}
		})
	}
}

// A database from before the target column gets it, keeping what's there; twice does no harm.
func TestOldDatabaseGetsTheTargetColumn(t *testing.T) {
	sandbox(t, "")
	withDBExec(t, "DROP TABLE IF EXISTS live_innings")
	withDBExec(t, "CREATE TABLE live_innings (match_id TEXT, innings INTEGER, batting_team TEXT, score INTEGER, "+
		"wickets INTEGER, overs TEXT, limit_balls INTEGER, ts TEXT, PRIMARY KEY (match_id, innings))")
	withDBExec(t, "INSERT INTO live_innings VALUES('old',1,'Home CC',180,6,'40.0',240,'')")
	DBInit()
	DBInit()
	if in := MatchFactsFromDB("old")["innings"].(M); gi(in["1"].(M), "score", 0) != 180 {
		t.Errorf("%v", in)
	}
	if err := withDB(func(tx *sql.Tx) error {
		_, err := tx.Exec("UPDATE live_innings SET target=101 WHERE match_id='old'")
		return err
	}); err != nil {
		t.Error(err)
	}
}

// Scoring by hand: the revised target reaches the overlay's frame, over HTTP.
func TestScoringPageRevisesOversAndTarget(t *testing.T) {
	sandbox(t, "")
	t.Cleanup(func() { ResetManual(true) })
	s := scoring.NewSession(scoring.Config{"home": "Home CC", "away": "Away CC", "batting_first": "home", "max_overs": 20}, "")
	for _, e := range []scoring.Event{{"event": "ball", "kind": "4", "runs": 0}, {"event": "end_innings"}, {"event": "start_innings"}} {
		if err := s.Apply(e); err != nil {
			t.Fatal(err)
		}
	}
	manualMu.Lock()
	manualSession, manualLoadAttempt = s, true
	manualMu.Unlock()
	if err := s.Apply(scoring.Event{"event": "revise", "overs": 10.0, "target": 61.0}); err != nil {
		t.Fatal(err)
	}
	st := ManualLiveState()
	if gi(st, "targetRuns", 0) != 61 || gi(st, "runsRequired", 0) != 61 || gi(st, "ballsRemaining", 0) != 60 || gi(st, "innings", 0) != 2 {
		t.Errorf("%v %v %v %v", st["targetRuns"], st["runsRequired"], st["ballsRemaining"], st["innings"])
	}
	if ui := ManualUIState(); ui["target"] != 61 || ui["max_overs"] != 10 {
		t.Errorf("%v %v", ui["target"], ui["max_overs"])
	}
}

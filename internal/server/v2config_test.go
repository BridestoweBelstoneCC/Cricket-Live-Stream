package server

import (
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"cricketstream/internal/ini"
	"cricketstream/internal/passhash"
)

// A club moving from the Python edition drops CricketStream.exe into its old folder, so
// the server starts on a v2 config.ini as v2 left it: no [App] role (setup's own test
// covers that), no control_token, and the club password as typed. The fixture is the
// python branch's v2.12 config.example.ini, filled in the way a club fills it.
func TestAV2ConfigCarriesOver(t *testing.T) {
	sandbox(t, "")
	savedBind, savedTunnel, savedHosts := BindHost, CloudflareTunnel, ExtraHosts
	t.Cleanup(func() { BindHost, CloudflareTunnel, ExtraHosts = savedBind, savedTunnel, savedHosts })
	v2, err := os.ReadFile("testdata/config-v2.12.ini")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ConfigFile, v2, 0o644); err != nil {
		t.Fatal(err)
	}

	// Start()'s own order.
	LoadAuthConfig()
	SeedStateFromConfig()
	EnsureControlToken()
	HashClubPassword()

	// Every value the club filled in reaches the panel. Walked from the v2 file, not from
	// v3's table, so a key v3 renames or drops fails here instead of being skipped.
	f, err := ini.Load("testdata/config-v2.12.ini")
	if err != nil {
		t.Fatal(err)
	}
	// Read straight from config.ini, never seeded: [Auth] and [Network] by
	// LoadAuthConfig (checked below), manage_obs by OBS's own code.
	direct := map[string]bool{"Auth": true, "Network": true, "OBS.manage_obs": true}
	st := LoadState()
	seeded := 0
	for _, sec := range f.Sections() {
		for _, key := range f.Keys(sec) {
			raw, _ := f.Lookup(sec, key)
			if raw = strings.TrimSpace(raw); raw == "" || direct[sec] || direct[sec+"."+key] {
				continue
			}
			i := slices.IndexFunc(configStateMap, func(m configMapping) bool { return m.section == sec && m.key == key })
			if i < 0 {
				t.Errorf("[%s] %s = %s in a v2 config.ini: v3 doesn't seed it any more", sec, key, raw)
				continue
			}
			m := configStateMap[i]
			var want any = raw
			if m.isInt {
				n, _ := strconv.Atoi(raw)
				want = n
			}
			if !jsonEqual(st[m.field], want) {
				t.Errorf("[%s] %s: the panel's %s is %v, want %v", sec, key, m.field, st[m.field], want)
			}
			seeded++
		}
	}
	if seeded < 15 {
		t.Fatalf("only %d settings in the fixture were checked: is it still filled in?", seeded)
	}

	// The password as typed still logs in, and the file now holds its hash and a token.
	got, err := ini.Load(ConfigFile)
	if err != nil {
		t.Fatal(err)
	}
	if pw := got.Get("Auth", "club_password", ""); !passhash.IsHash(pw) {
		t.Errorf("club_password is still as typed: %q", pw)
	}
	if got.Get("Auth", "control_token", "") == "" || ControlToken == "" {
		t.Error("no control_token was made")
	}
	if got.Get("Club", "name", "") != "Testford CC" {
		t.Error("rewriting [Auth] lost the rest of config.ini")
	}
	s := serve(t)
	s.bearer("v2-plain-password")
	if st, _ := s.postJSON("/login", M{"password": "wrong"}); st == 200 {
		t.Error("a wrong password logged in")
	}
}

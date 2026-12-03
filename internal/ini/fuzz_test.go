package ini

import (
	"strings"
	"testing"
)

// config.ini is edited by hand, so the parser meets anything a text editor can save. It
// must never panic, and a file it writes back must read the same: the server rewrites
// config.ini itself (the club password's hash, the control token), and a value that came
// back different would change a club's settings behind its back.
func FuzzParseAndWriteBack(f *testing.F) {
	for _, s := range []string{
		"[Club]\nname = Home CC\n", "[Auth]\nclub_password = a%%b\n", "; comment\n[A]\nk=v\n  continued\n",
		"[A]\nk: v\n[A]\nj = w\n", "k = no section\n", "[\n", "[A]\n=v\n", string([]byte{0xEF, 0xBB, 0xBF}) + "[A]\nk = v\r\n", "[A]\nK = 1\nk = 2\n",
	} {
		f.Add(s, "Auth", "club_password", "pbkdf2-sha256$600000$x$y")
	}
	f.Fuzz(func(t *testing.T, text, sec, key, val string) {
		a, err := Parse([]byte(text))
		if err != nil {
			return
		}
		same := func(b *File, what string) {
			t.Helper()
			for _, s := range a.Sections() {
				for _, k := range a.Keys(s) {
					va, _ := a.Lookup(s, k)
					if vb, ok := b.Lookup(s, k); !ok || vb != va {
						t.Fatalf("%s: [%s] %s was %q, reads back %q (%v)\n%q", what, s, k, va, vb, ok, text)
					}
				}
			}
		}
		b, err := Parse(a.Bytes())
		if err != nil {
			t.Fatalf("its own output doesn't parse: %v\n%q", err, text)
		}
		same(b, "written back")

		// Setting one value (what the server does) changes that value and nothing else.
		clean := func(s string) bool {
			return s != "" && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\r\n[]=:;#%\x00")
		}
		if !clean(sec) || !clean(key) || strings.ContainsAny(val, "\r\n%\x00") || strings.TrimSpace(val) != val {
			return
		}
		a.Set(sec, key, val)
		c, err := Parse(a.Bytes())
		if err != nil {
			t.Fatalf("after Set it doesn't parse: %v", err)
		}
		if got, _ := c.Lookup(sec, key); got != val {
			t.Fatalf("Set [%s] %s = %q reads back %q\n%q", sec, key, val, got, text)
		}
		same(c, "after Set")
	})
}

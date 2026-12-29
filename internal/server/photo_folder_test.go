package server

import (
	"os"
	"path/filepath"
	"testing"
)

// ?team= picks a folder inside socials/. Any path at all used to be joined on, so
// team=../.. listed the pictures in other folders on the laptop, with no login.
func TestTeamPhotosStayInTheSocialsFolder(t *testing.T) {
	dir := sandbox(t, "")
	private := filepath.Join(dir, "private")
	seconds := filepath.Join(dir, "socials", "2nd")
	for _, d := range []string{private, seconds} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	os.WriteFile(filepath.Join(private, "family.jpg"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(seconds, "seconds.jpg"), []byte("x"), 0o644)
	for _, team := range []string{"../private", `..\private`, "2nd/../../private", private} {
		if got := listSocialPhotos(team); len(got) != 0 {
			t.Errorf("team=%q listed %v", team, got)
		}
	}
	if got := listSocialPhotos("2nd"); len(got) != 1 || got[0] != "seconds.jpg" {
		t.Errorf("2nd: %v", got)
	}
}

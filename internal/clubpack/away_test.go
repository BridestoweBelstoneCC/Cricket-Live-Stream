package clubpack

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"cricketstream/internal/assets"
	"cricketstream/internal/server"
)

// What goes to a cloud folder or a USB stick holds no password, key or token.
func TestSecondCopyHasNoSecrets(t *testing.T) {
	restore(t)
	laptop(t)
	os.WriteFile(assets.Join("config.ini"), []byte("[Club]\nname = Test CC\n\n[API]\nplaycricket_key = SECRET1\n\n[Scoring]\npcs_bridge_token = SECRET2\n\n[Auth]\nclub_password = SECRET3\n"), 0o600)
	os.WriteFile(server.StateFile, []byte(`{"home_team":"Test CC","camera_rtsp_url":"rtsp://u:SECRET4@cam","pcs_bridge_token":"SECRET5"}`), 0o600)
	os.WriteFile(assets.Join("yt_token.json"), []byte(`{"token":"SECRET6"}`), 0o600)
	var b bytes.Buffer
	if err := server.ExportClub(&b); err != nil {
		t.Fatal(err)
	}
	all := ""
	for name, body := range entries(t, b.Bytes()) {
		all += name + "\n" + body + "\n"
	}
	if !strings.Contains(all, "Test CC") || strings.Contains(all, "SECRET") {
		t.Errorf("%s", all)
	}
}

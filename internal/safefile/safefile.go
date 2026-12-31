// Package safefile writes the files a club can't do without (its settings, logins and
// pairings) so that a power cut leaves the old one or the new one, never half of one: a
// laptop's battery runs out at the ground, and the clubhouse screen is switched off at
// the plug.
package safefile

import (
	"os"
	"time"
)

// Write puts data at path: beside it, forced to the disk, then renamed over it. Windows
// won't replace a file another program has open for a moment (a virus scanner), so the
// rename is tried for about a second.
func Write(path string, data []byte, perm os.FileMode) error {
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, perm)
	if err != nil {
		return err
	}
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	for i := 0; err == nil; i++ {
		if err = os.Rename(tmp, path); err == nil {
			return nil
		}
		if i >= 10 {
			break
		}
		time.Sleep(time.Duration(20*(i+1)) * time.Millisecond)
		err = nil
	}
	os.Remove(tmp)
	return err
}

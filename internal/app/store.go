package app

import (
	"os"
	"path/filepath"
	"runtime"
)

// storePublicDir is the folder of a phone's Download that the app keeps what
// the listener may want to look at, "" where the phone keeps it from writing
// there, as it does without all-files access.
const storePublicDir = "/storage/emulated/0/Download/MyGo Music"

// storeRoot is where the app keeps what the listener may want to look at: a
// folder in the phone's Download, where a file manager shows it, or the
// app's own storage where the phone does not let it write there.
func storeRoot() string {
	if runtime.GOOS == "android" {
		if err := os.MkdirAll(storePublicDir, 0o755); err == nil {
			if f, err := os.CreateTemp(storePublicDir, ".probe"); err == nil {
				f.Close()
				os.Remove(f.Name())
				return storePublicDir
			}
		}
	}
	dir := userDataDir("")
	if dir == "" {
		dir = filepath.Join(os.TempDir(), "mygo-music")
	}
	return dir
}

// storeDir is where the app keeps sub, as the listener finds it: plugins,
// imported songs and the cache of songs played.
func storeDir(sub string) string {
	dir := filepath.Join(storeRoot(), sub)
	os.MkdirAll(dir, 0o755)
	return dir
}

// storeVisible reports whether what the app keeps under storeDir is in the
// phone's Download, where a file manager lists it.
func storeVisible() bool {
	return runtime.GOOS == "android" && storeRoot() == storePublicDir
}

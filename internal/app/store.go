package app

import (
	"os"
	"path/filepath"
	"runtime"
	"sync"
)

// storeRoot is where the app keeps what the listener may want to look at: a
// folder in the phone's Download, where a file manager shows it, or the
// app's own storage where the phone does not let it write there (a phone
// without all-files access keeps its public folders shut).
var (
	storeOnce sync.Once
	storePath string
)

func storeRoot() string {
	storeOnce.Do(func() {
		if runtime.GOOS == "android" {
			const dir = "/storage/emulated/0/Download/MyGo Music"
			if err := os.MkdirAll(dir, 0o755); err == nil {
				if f, err := os.CreateTemp(dir, ".probe"); err == nil {
					f.Close()
					os.Remove(f.Name())
					storePath = dir
					return
				}
			}
		}
		dir := userDataDir("")
		if dir == "" {
			dir = filepath.Join(os.TempDir(), "mygo-music")
		}
		storePath = dir
	})
	return storePath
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
	return runtime.GOOS == "android" && storeRoot() == "/storage/emulated/0/Download/MyGo Music"
}

package app

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// songPath is the path of the song a link names, if it names one: the system
// opens the app with a file:// link to a song, or with its path.
func songPath(raw string) (string, bool) {
	path := raw
	switch {
	case strings.HasPrefix(raw, "file://"):
		u, err := url.Parse(raw)
		if err != nil {
			return "", false
		}
		path = filepath.FromSlash(u.Path)
		// A file link of a Windows drive names it as a host, or after a
		// leading slash.
		if h := u.Host; len(h) == 2 && h[1] == ':' {
			path = filepath.FromSlash(h + u.Path)
		}
		if len(path) > 2 && os.IsPathSeparator(path[0]) && path[2] == ':' {
			path = path[1:]
		}
	case strings.Contains(raw, "://"):
		return "", false
	}
	if !audioName(path) {
		return "", false
	}
	if _, err := os.Stat(path); err != nil {
		return "", false
	}
	return path, true
}

// openSong takes a song the system opened the app with into the library, which
// plays it from there: a phone hands over a copy of the song, in its cache,
// and the library reads what it keeps of its own.
func (a *app) openSong(path string) {
	dir := importedMusicDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		a.post(func() { a.toast = err.Error() })
		return
	}
	if err := copySongInto(dir, path); err != nil {
		a.post(func() { a.toast = err.Error() })
		return
	}
	if a.local != nil {
		a.local.AddFolders(dir)
	}
	name := filepath.Base(path)
	a.post(func() { a.toast = Tf("Added %s to the library", name) })
}

package app

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// mobileMusicFolders lists the folders of music a phone's app can read.
//
// Android gives apps no path of another app's folder: its picker copies what
// is picked into the app's own storage, which a library of music overflows,
// and a folder of it cannot be picked at all. With all-files access granted
// (MANAGE_EXTERNAL_STORAGE, which mygo.config.ts declares), the public
// folders of the phone read as a desktop's do.
func mobileMusicFolders() ([]string, error) {
	vols := storageVolumes()
	if len(vols) == 0 {
		// Nothing to read is a phone's answer to every folder while the
		// switch is off, which only the listener can flip.
		return nil, errNoStorageAccess
	}
	names := []string{
		"Music", "Download", "Documents", "Podcasts", "Recordings",
		filepath.Join("netease", "cloudmusic", "Music"),
		filepath.Join("kgmusic", "download"),
		filepath.Join("qqmusic", "download"),
		filepath.Join("MIUI", "sound_recorder"),
		filepath.Join("MIUI", "music"),
		filepath.Join("Sounds"),
	}
	seen := map[string]bool{}
	var dirs []string
	for _, root := range vols {
		for _, name := range names {
			dir := filepath.Join(root, name)
			if seen[dir] {
				continue
			}
			seen[dir] = true
			if readableDir(dir) != nil {
				continue
			}
			dirs = append(dirs, dir)
		}
		// A folder named for an app's own music, under a vendor's, or the
		// phone's own name, is where a phone's music often is: look a few
		// levels down for the folders that hold songs.
		dirs = append(dirs, walkedMusicFolders(root, dirs)...)
	}
	if len(dirs) == 0 {
		return nil, errors.New("no readable music folder")
	}
	return dirs, nil
}

// walkedMusicFolders finds the folders under root, a few levels down, that
// hold songs: what a phone's folders of music are, whatever they are named.
// It skips what cannot hold any, and stops before a walk of storage owes a
// scan its whole time.
func walkedMusicFolders(root string, known []string) []string {
	const depth, budget = 3, 12000
	have := map[string]bool{}
	for _, dir := range known {
		have[dir] = true
	}
	var found []string
	visited := 0
	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // what can't be read is as good as gone
		}
		if visited++; visited > budget {
			return filepath.SkipAll
		}
		if !d.IsDir() {
			return nil
		}
		if path != root {
			switch d.Name() {
			case "Android", "DCIM", ".thumbnails", "LOST.DIR", "TWRP":
				return filepath.SkipDir
			}
		}
		if strings.Count(path[len(root):], string(filepath.Separator)) > depth {
			return filepath.SkipDir
		}
		if !have[path] && countSongs(path) > 0 {
			found = append(found, path)
		}
		return nil
	})
	return found
}

// readableDir is nil when dir lists: the app may open it.
func readableDir(dir string) error {
	f, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.ReadDir(1); err != nil && err != io.EOF {
		return err
	}
	return nil
}

// errNoStorageAccess is what a phone says while all-files access is off:
// every public folder of it stays shut.
var errNoStorageAccess = errors.New("no all-files access")


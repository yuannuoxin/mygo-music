package app

import (
	"errors"
	"io"
	"os"
	"path/filepath"
)

// mobileMusicFolders lists the folders of music a phone's app can read.
//
// Android gives apps no path of another app's folder: its picker copies what
// is picked into the app's own storage, which a library of music overflows,
// and a folder of it cannot be picked at all. With all-files access granted
// (MANAGE_EXTERNAL_STORAGE, which mygo.config.ts declares), the public
// folders of the phone read as a desktop's do.
func mobileMusicFolders() ([]string, error) {
	roots := []string{os.Getenv("EXTERNAL_STORAGE"), "/storage/emulated/0", "/sdcard"}
	names := []string{
		"Music", "Download", "Documents", "Podcasts", "Recordings",
		filepath.Join("netease", "cloudmusic", "Music"),
		filepath.Join("kgmusic", "download"),
		filepath.Join("qqmusic", "download"),
		filepath.Join("MIUI", "sound_recorder"),
	}
	seen := map[string]bool{}
	var dirs []string
	for _, root := range roots {
		if root == "" {
			continue
		}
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
	}
	if len(dirs) == 0 {
		return nil, errors.New("no readable music folder")
	}
	return dirs, nil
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

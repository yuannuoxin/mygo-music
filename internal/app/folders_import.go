package app

import (
	"io"
	"os"
	"path/filepath"
	"strconv"

	"github.com/egoist/mygo"
)

// importedMusicDir is where songs a phone's picker handed over are kept: the
// app's own storage, which it always reads.
func importedMusicDir() string { return userDataDir("music") }

// importMusicFiles asks the system for songs, which a phone's picker hands
// over as copies, and keeps them in the app's storage, which is what a phone
// without all-files access can still do. got takes the folder they are in.
func importMusicFiles(a *app, got func([]string)) {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:       T("Add Music Files"),
			ButtonLabel: T("Add"),
			Multiple:    true,
			Filters: []mygo.FileFilter{{
				Name:       T("Music"),
				Extensions: []string{"mp3", "flac", "ogg", "wav", "m4a", "aac"},
			}},
		})
		if err != nil {
			a.post(func() { a.toast = err.Error() })
			return
		}
		if len(paths) == 0 {
			return // put away
		}
		dir := importedMusicDir()
		if err := os.MkdirAll(dir, 0o755); err != nil {
			a.post(func() { a.toast = err.Error() })
			return
		}
		added, failed := 0, 0
		for _, src := range paths {
			if err := copySongInto(dir, src); err != nil {
				failed++
				continue
			}
			added++
		}
		a.post(func() {
			switch {
			case added == 0:
				a.toast = T("None of the files could be added.")
			case failed > 0:
				a.toast = Tf("%d songs added, %d could not be.", added, failed)
			}
			if added == 0 {
				return
			}
			got([]string{dir})
		})
	}()
}

// copySongInto copies src into dir, by its name, keeping a copy that is there
// already, of the same size, as the same song added again.
func copySongInto(dir, src string) error {
	name := filepath.Base(src)
	dst := filepath.Join(dir, name)
	if info, err := os.Stat(dst); err == nil {
		if from, err := os.Stat(src); err == nil && info.Size() == from.Size() {
			return nil // already there
		}
		dst = filepath.Join(dir, uniqueName(dir, name))
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(dst)
		return err
	}
	return out.Close()
}

// uniqueName is name, with a number before its extension, that dir lacks.
func uniqueName(dir, name string) string {
	ext := filepath.Ext(name)
	stem := name[:len(name)-len(ext)]
	for i := 2; i < 1000; i++ {
		candidate := stem + " " + strconv.Itoa(i) + ext
		if _, err := os.Stat(filepath.Join(dir, candidate)); os.IsNotExist(err) {
			return candidate
		}
	}
	return stem + " 1000" + ext
}

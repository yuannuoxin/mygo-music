package app

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"
)

// folderPick is the picker of folders behind "Add Folder" on a phone, where
// the system has no dialog that gives a folder of another app's.
type folderPick struct {
	open bool
	path string      // the folder the list shows, "" for the volumes
	dirs []pickEntry // what the folder holds
	busy bool
	note string
	gen  int // drops the listings of folders left behind
	got  func([]string)
}

// pickEntry is a folder the picker lists.
type pickEntry struct {
	name  string
	path  string
	songs int
}

// audioName reports whether name is a file the player plays.
func audioName(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".mp3", ".flac", ".ogg", ".wav", ".m4a", ".aac":
		return true
	}
	return false
}

// countSongs counts the files of dir the player plays, which is what tells a
// folder of albums from one of ringtones.
func countSongs(dir string) int {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	n := 0
	for _, e := range entries {
		if !e.IsDir() && audioName(e.Name()) {
			n++
		}
	}
	return n
}

// storageVolumes are the roots the picker starts from: the phone's shared
// storage and the cards it mounts.
func storageVolumes() []string {
	var vols []string
	seen := map[string]bool{}
	add := func(dir string) {
		if dir == "" || seen[dir] {
			return
		}
		seen[dir] = true
		if readableDir(dir) == nil {
			vols = append(vols, dir)
		}
	}
	add(os.Getenv("EXTERNAL_STORAGE"))
	add("/storage/emulated/0")
	add("/sdcard")
	f, err := os.Open("/storage")
	if err == nil {
		if entries, err := f.ReadDir(-1); err == nil {
			for _, e := range entries {
				if e.IsDir() && e.Name() != "emulated" && e.Name() != "self" {
					add(filepath.Join("/storage", e.Name()))
				}
			}
		}
		f.Close()
	}
	return vols
}

// readPickDir lists the folders of path, the ones with music first.
const pickLimit = 200

func readPickDir(path string) ([]pickEntry, error) {
	if path == "" {
		var dirs []pickEntry
		for _, v := range storageVolumes() {
			dirs = append(dirs, pickEntry{name: strings.TrimPrefix(v, "/storage/"), path: v, songs: countSongs(v)})
		}
		sortPick(dirs)
		return dirs, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	entries, err := f.ReadDir(-1)
	f.Close()
	if err != nil {
		return nil, err
	}
	dirs := make([]pickEntry, 0, min(len(entries), pickLimit))
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		sub := filepath.Join(path, e.Name())
		dirs = append(dirs, pickEntry{name: e.Name(), path: sub, songs: countSongs(sub)})
	}
	sortPick(dirs)
	if len(dirs) > pickLimit {
		dirs = dirs[:pickLimit]
	}
	return dirs, nil
}

// sortPick puts the folders of music first, and the picker's own folders of
// nothing last.
func sortPick(dirs []pickEntry) {
	rank := func(e pickEntry) int {
		switch e.name {
		case "Android":
			return 2 // no music of another app's in there
		case "DCIM", "Pictures", "Movies", "Alarms", "Ringtones", "Notifications":
			return 1
		}
		if e.songs > 0 {
			return 0
		}
		return 1
	}
	sort.Slice(dirs, func(i, j int) bool {
		ri, rj := rank(dirs[i]), rank(dirs[j])
		if ri != rj {
			return ri < rj
		}
		if dirs[i].songs != dirs[j].songs {
			return dirs[i].songs > dirs[j].songs
		}
		return strings.ToLower(dirs[i].name) < strings.ToLower(dirs[j].name)
	})
}

// openFolderPicker asks which folder of the phone holds the music, and calls
// got with it once it is chosen.
func (a *app) openFolderPicker(got func([]string)) {
	d := &a.picking
	d.got, d.open, d.path, d.note = got, true, "", ""
	a.loadPickDir("")
}

// loadPickDir shows path in the picker, reading it off the main thread, which
// a folder of a card that is being mounted would hold.
func (a *app) loadPickDir(path string) {
	d := &a.picking
	d.path, d.busy, d.note, d.dirs = path, true, "", nil
	d.gen++
	gen := d.gen
	go func() {
		dirs, err := readPickDir(path)
		a.post(func() {
			if d.gen != gen { // another folder was picked since
				return
			}
			d.busy = false
			if err != nil {
				d.note = T("This folder can't be read. Allow “All files access” for this app in Settings, then try again.")
				return
			}
			if len(dirs) == 0 {
				d.note = T("No folders here.")
			}
			d.dirs = dirs
		})
	}()
}

// addPickDir takes the folder the picker shows, and closes it.
func (a *app) addPickDir() {
	d := &a.picking
	if d.path == "" {
		return
	}
	got := d.got
	d.open, d.got = false, nil
	if got != nil {
		got([]string{d.path})
	}
}

// scanPhoneFolders adds the folders of music, or the songs, the app finds by
// itself. A phone answers the scan on its own time, the permission dialog
// first, so it runs off the UI thread, and the picker says so.
func (a *app) scanPhoneFolders() {
	d := &a.picking
	d.busy, d.note = true, T("Scanning the phone's music…")
	go func() {
		dirs, err := a.mobileScan()
		a.post(func() {
			d.busy, d.note = false, ""
			if err != nil {
				if errors.Is(err, errNoStorageAccess) {
					a.folderAlert = T("Android only lets this app read your music once you allow “Music and audio”, which the scan asks for, or “All files access” for it in Settings.")
				} else {
					a.folderAlert = T("No songs were found. Put your music in Download, Music or a folder of it, then scan again.")
				}
				a.folderAlertOpen = true
				return
			}
			got := d.got
			d.open, d.got = false, nil
			if got != nil {
				got(dirs)
			}
		})
	}()
}

// folderPickerDialog is the picker: the volumes, the folders inside the one
// chosen, and the ways to go up a folder, take it, or scan for music.
func (a *app) folderPickerDialog(c *ui.Context) {
	p := a.pal
	d := &a.picking
	ui.DialogBase(c.Key("folder-pick"), &d.open, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, 0.35))
		w, h := c.Size()
		panel.Width(min(w-32, 460)).Padding(20).Radius(18).Gap(10).
			Background(p.bg).Border(1, p.hairline).Shadow(0, 24, 60, -12, ui.RGBA(0, 0, 0, 0.4))
		ui.Text(c, T("Choose a Music Folder")).FontSize(17).FontWeight(700)
		where := d.path
		if where == "" {
			where = T("This phone")
		}
		ui.Text(c, where).FontSize(12.5).TextColor(p.muted).SingleLine()

		ui.Scroll(c.Key("pick-list")).Width(float32(-1)).Height(min(h-300, 360)).Gap(2).Children(func() {
			if d.busy {
				ui.Text(c, T("Reading…")).FontSize(13).TextColor(p.muted).Margin(4, 4, 0, 4)
				return
			}
			if d.note != "" {
				ui.Text(c, d.note).FontSize(12.5).TextColor(p.muted).LineHeight(1.4).Margin(0, 2, 6, 2)
			}
			if len(d.dirs) == 0 && !d.busy && d.path == "" {
				// Nothing to browse: browsing folders takes all-files access,
				// which is a switch only the listener can flip, while Scan for
				// Music reads the songs the phone's library lists.
				ui.Text(c, T("Scan for Music asks the phone to list its songs, which takes one dialog. Browsing folders takes “All files access” in Settings › Apps › MyGo Music › Permissions.")).
					FontSize(12.5).TextColor(p.muted).LineHeight(1.5).Margin(0, 4, 4, 4)
			}
			for _, e := range d.dirs {
				row := ui.ButtonBase(c.Key("pick-" + e.path)).Height(40).PaddingX(12).Radius(8).AlignItems(ui.Center).Gap(10).FocusRing(false)
				bg := ui.Transparent
				if row.Hovered() {
					bg = p.hover
				}
				row.Background(bg).Children(func() {
					ui.Text(c, e.name).FontSize(13.5).SingleLine().Shrink(1).MinWidth(0)
					if e.songs > 0 {
						ui.Text(c, Tf("%d songs", e.songs)).FontSize(12).TextColor(p.muted).Shrink(0)
					}
				})
				if row.Clicked() {
					a.loadPickDir(e.path)
				}
			}
		})

		ui.Column(c).Gap(8).Children(func() {
			ui.Row(c).Gap(8).Justify(ui.SpaceBetween).Children(func() {
				if d.path != "" {
					if pillButton(c.Key("pick-up"), nil, T("Up"), p.hover.Over(p.bg), p.text).Clicked() {
						// The phone's roots are where up ends: /storage, which
						// holds the volumes, is as high as the picker goes.
						parent := filepath.Dir(d.path)
						if parent == d.path || parent == string(filepath.Separator) || parent == "/storage" || parent == "/storage/emulated" {
							parent = ""
						}
						a.loadPickDir(parent)
					}
				}
				if pillButton(c.Key("pick-scan"), nil, T("Scan for Music"), p.hover.Over(p.bg), p.text).Clicked() {
					a.scanPhoneFolders()
				}
				// What a phone's picker hands over are copies, which the app
				// keeps in its own storage: no folder access asked for.
				if pillButton(c.Key("pick-files"), nil, T("Choose Music Files"), p.hover.Over(p.bg), p.text).Clicked() {
					got := d.got
					importMusicFiles(a, func(paths []string) {
						a.picking.open, a.picking.got = false, nil
						if got != nil {
							got(paths)
						}
					})
				}
			})
			ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
				add := pillButton(c.Key("pick-add"), nil, T("Add This Folder"), p.accent, p.onAccent)
				if d.path == "" || d.busy {
					add.Disabled(true).Opacity(0.5)
				}
				if add.Clicked() {
					a.addPickDir()
				}
				if pillButton(c.Key("pick-cancel"), nil, T("Cancel"), p.hover.Over(p.bg), p.text).Clicked() {
					d.open, d.got = false, nil
				}
			})
		})
	})
}



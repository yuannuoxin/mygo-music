package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestFolderPickerListsAndPicks: the picker lists the folders of a phone's
// storage with the folders of songs first, and takes the one it shows.
func TestFolderPickerListsAndPicks(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"Albums", "Android", "Ringtones"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// Two songs in Albums, none elsewhere: it comes first.
	for _, name := range []string{"one.mp3", "two.flac"} {
		if err := os.WriteFile(filepath.Join(root, "Albums", name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	a := newTestApp()
	ch := make(chan func(), 4)
	a.postFn = func(fn func()) { ch <- fn }
	var got []string
	a.openFolderPicker(func(paths []string) { got = paths })
	runPost(t, ch)
	a.loadPickDir(root)
	runPost(t, ch)

	tt := ui.NewTester(a.view, 390, 844)
	settled(tt)
	for _, want := range []string{"Albums", "Android", "Choose a Music Folder"} {
		if _, ok := tt.Find(want); !ok {
			t.Fatalf("picker: %q not found", want)
		}
	}
	albums, _ := tt.Find("Albums")
	android, _ := tt.Find("Android")
	if !(albums.Y < android.Y) {
		t.Errorf("Albums at y=%v, Android at y=%v: the folder of songs should come first", albums.Y, android.Y)
	}

	if err := tt.Click("Add This Folder"); err != nil {
		t.Fatalf("picker: Add This Folder: %v", err)
	}
	if len(got) != 1 || got[0] != root {
		t.Errorf("added %v, want %q", got, root)
	}
	if a.picking.open {
		t.Error("picker stays open after adding a folder")
	}
}

// TestFolderPickerWalksUp: a folder inside another can be left again.
func TestFolderPickerWalksUp(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "Music")
	if err := os.MkdirAll(filepath.Join(sub, "Artist"), 0o755); err != nil {
		t.Fatal(err)
	}

	a := newTestApp()
	ch := make(chan func(), 4)
	a.postFn = func(fn func()) { ch <- fn }
	a.openFolderPicker(func([]string) {})
	runPost(t, ch)
	a.loadPickDir(sub)
	runPost(t, ch)

	tt := ui.NewTester(a.view, 390, 844)
	settled(tt)
	if _, ok := tt.Find("Artist"); !ok {
		t.Fatal("picker: the folder inside Music not found")
	}
	if err := tt.Click("Up"); err != nil {
		t.Fatalf("picker: Up: %v", err)
	}
	runPost(t, ch)
	if a.picking.path != root {
		t.Errorf("after Up the picker shows %q, want %q", a.picking.path, root)
	}
}

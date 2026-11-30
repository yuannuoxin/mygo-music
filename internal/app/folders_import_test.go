package app

import (
	"os"
	"path/filepath"
	"testing"
)

// TestCopySongInto: importing a song copies it under its name, and the same
// song picked again is not copied twice.
func TestCopySongInto(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(t.TempDir(), "song.mp3")
	if err := os.WriteFile(src, []byte("music"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := copySongInto(dir, src); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(dir, "song.mp3")
	if data, err := os.ReadFile(dst); err != nil || string(data) != "music" {
		t.Fatalf("copied %q: %v", data, err)
	}

	// The same song again: one copy.
	if err := copySongInto(dir, src); err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Errorf("the same song copied %d times", len(entries))
	}

	// Another song of the same name: its own name.
	other := filepath.Join(t.TempDir(), "song.mp3")
	if err := os.WriteFile(other, []byte("other music"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := copySongInto(dir, other); err != nil {
		t.Fatal(err)
	}
	entries, _ = os.ReadDir(dir)
	if len(entries) != 2 {
		t.Fatalf("%d files after a second song of the same name", len(entries))
	}
	if _, err := os.Stat(filepath.Join(dir, "song 2.mp3")); err != nil {
		t.Errorf("the second song is not song 2.mp3: %v", err)
	}
}

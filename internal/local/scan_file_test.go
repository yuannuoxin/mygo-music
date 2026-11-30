package local

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// A phone's media library names songs, never the folders that hold them.
func TestWalkReadsAFileAsARoot(t *testing.T) {
	dir := t.TempDir()
	song := filepath.Join(dir, "song.mp3")
	if err := os.WriteFile(song, []byte("id3"), 0o644); err != nil {
		t.Fatal(err)
	}
	notes := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(notes, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	files := walk(context.Background(), []string{song, notes, song})
	if len(files) != 1 {
		t.Fatalf("walk found %d files, want 1: %v", len(files), files)
	}
	if files[0].path != song {
		t.Errorf("walk found %q, want %q", files[0].path, song)
	}
	if files[0].size != 3 {
		t.Errorf("size = %d, want 3", files[0].size)
	}
}

// A song as a root survives the index as a folder does: the index keeps what
// is within a root.
func TestWithinAFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "song.mp3")
	if !within(path, path) {
		t.Errorf("a song is not within itself")
	}
}

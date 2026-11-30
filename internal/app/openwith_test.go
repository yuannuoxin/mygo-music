package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSongPath(t *testing.T) {
	dir := t.TempDir()
	song := filepath.Join(dir, "song.mp3")
	if err := os.WriteFile(song, []byte("id3"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := "file://" + filepath.ToSlash(song)
	if link == "file://C:/" {
		t.Skip("a path on Windows")
	}
	cases := []struct {
		raw   string
		path  string
		found bool
	}{
		{link, song, true},
		{song, song, true},
		{filepath.Join(dir, "notes.txt"), "", false},
		{filepath.Join(dir, "gone.mp3"), "", false},
		{"mygo-music://install-plugin?repo=x", "", false},
	}
	for _, c := range cases {
		path, ok := songPath(c.raw)
		if ok != c.found || path != c.path {
			t.Errorf("songPath(%q) = %q, %v; want %q, %v", c.raw, path, ok, c.path, c.found)
		}
	}
}

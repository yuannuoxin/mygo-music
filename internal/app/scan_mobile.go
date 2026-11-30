package app

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/egoist/mygo"

	"mygo-music/internal/openwith"
)

// scanPhoneSongs asks the phone's media library for its songs. A phone tells
// every app allowed to read music what it holds, with the path of each song:
// songs read as paths although the folders that hold them do not, so this
// takes the dialog's permission, never all-files access.
func (a *app) scanPhoneSongs() ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var reply struct {
		Paths []string `json:"paths"`
	}
	if err := mygo.Native(openwith.ID).Call(ctx, "scan-audio", nil, &reply); err != nil {
		return nil, err
	}
	var songs []string
	for _, p := range reply.Paths {
		if !audioName(p) {
			continue
		}
		info, err := os.Stat(p)
		if err != nil || info.Size() == 0 { // a song the phone may not read
			continue
		}
		songs = append(songs, p)
	}
	if len(songs) == 0 {
		return nil, errors.New("the media library has no song")
	}
	return songs, nil
}

// mobileScan lists what the app can play on a phone: its songs, which the
// media library gives, or else the folders of music, which take all-files
// access.
func (a *app) mobileScan() ([]string, error) {
	if songs, err := a.scanPhoneSongs(); err == nil {
		return songs, nil
	}
	dirs, err := mobileMusicFolders()
	if err == nil {
		return dirs, nil
	}
	return nil, err
}

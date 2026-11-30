package app

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"mygo-music/internal/music"
)

// A phone screen, in DIP, as the Android host reports it.
const (
	phoneW = 390
	phoneH = 844
)

func within(t *testing.T, name string, el ui.Rect) {
	t.Helper()
	if el.X < -0.5 || el.X+el.W > phoneW+0.5 {
		t.Errorf("%s overflows the phone: x=%v w=%v", name, el.X, el.W)
	}
}

// TestCompactPlayerBar: the player bar has to fit a phone with the title
// still readable, and the menu button is the only way to the pages there.
func TestCompactPlayerBar(t *testing.T) {
	a := newTestApp()
	tt := ui.NewTester(a.view, phoneW, phoneH)
	settled(tt)
	settled(tt)

	menu, ok := tt.Find("Menu")
	if !ok {
		t.Fatal("compact layout: menu button not found")
	}
	within(t, "Menu", menu)

	for _, want := range []string{"Not Playing", "Progress"} {
		el, ok := tt.Find(want)
		if !ok {
			t.Fatalf("compact layout: %q not found", want)
		}
		within(t, want, el)
	}
	if el, ok := tt.Find("Progress"); ok && el.W < phoneW-40 {
		t.Errorf("Progress is %v wide, want the bar's width", el.W)
	}

	// Wide enough for the sidebar, the menu button goes away and the pages
	// are in the column as they are on a desktop.
	wide := newTestApp()
	wt := ui.NewTester(wide.view, 1200, 800)
	settled(wt)
	settled(wt)
	if _, ok := wt.Find("Menu"); ok {
		t.Error("desktop layout: menu button should not be there")
	}
	if _, ok := wt.Find("Plugins"); !ok {
		t.Error("desktop layout: sidebar row not found")
	}
}

// TestCompactDrawer: the pages of the sidebar are behind the menu button,
// over the page, and the row closes it.
func TestCompactDrawer(t *testing.T) {
	a := newTestApp()
	if _, ok := ui.NewTester(a.view, phoneW, phoneH).Find("Plugins"); ok {
		t.Fatal("drawer should start closed")
	}

	a.drawer = true
	tt := ui.NewTester(a.view, phoneW, phoneH)
	settled(tt)
	settled(tt)
	row, ok := tt.Find("Plugins")
	if !ok {
		t.Fatal("drawer: page row not found")
	}
	if row.X < 0 || row.X+row.W > float32(drawerWidth)+0.5 {
		t.Errorf("drawer row at x=%v w=%v, outside %v", row.X, row.W, drawerWidth)
	}
	if err := tt.Click("Plugins"); err != nil {
		t.Fatalf("drawer: row does not take the click: %v", err)
	}
	if a.drawer {
		t.Error("drawer stays open after a page is picked")
	}
}

// TestCompactNowPlaying: the cover, the close button and the title have to
// fit the phone, and the close button cannot wait for a hover to show.
func TestCompactNowPlaying(t *testing.T) {
	a := newTestApp()
	a.pl.Cue([]music.Track{song("1", "改变", "与非门")})
	a.pl.Hold(10_000_000_000)
	a.nowPlaying = true
	tt := ui.NewTester(a.view, phoneW, phoneH)
	settled(tt)
	settled(tt)

	for _, want := range []string{"Album Cover", "Close", "改变"} {
		el, ok := tt.Find(want)
		if !ok {
			t.Fatalf("now playing on a phone: %q not found", want)
		}
		within(t, want, el)
	}
	if cover, ok := tt.Find("Album Cover"); ok {
		if cover.W != cover.H {
			t.Errorf("cover is %vx%v, want a square", cover.W, cover.H)
		}
		if cover.W > phoneW-32 {
			t.Errorf("cover is %v wide, wider than the page", cover.W)
		}
	}
}

// TestCompactSettings: the pages of the settings scroll along the top
// instead of taking a column the phone cannot spare.
func TestCompactSettings(t *testing.T) {
	a := newTestApp()
	tt := ui.NewTester(a.settingsView, phoneW, phoneH)
	settled(tt)
	settled(tt)

	// The tabs are keys of their own; the page below is the first one's
	// title and its rows.
	for _, want := range []string{"General", "Playback"} {
		if _, ok := tt.Find(want); !ok {
			t.Fatalf("compact settings: %q not found", want)
		}
	}
	// Side by side on one row: that is the strip, not the column.
	g, ok := tt.Find("General")
	if !ok {
		t.Fatal("compact settings: no row for the first page")
	}
	pl, ok := tt.Find("Playback")
	if !ok {
		t.Fatal("compact settings: no row for the next page")
	}
	if g.Y != pl.Y {
		t.Errorf("tabs are stacked: General y=%v, Playback y=%v", g.Y, pl.Y)
	}
	within(t, "Playback tab", pl)

	wide := newTestApp()
	wt := ui.NewTester(wide.settingsView, 900, 700)
	settled(wt)
	settled(wt)
	// The column instead: the pages go top to bottom in the sidebar.
	if wg, ok := wt.Find("General"); ok {
		if wp, ok := wt.Find("Playback"); ok && wg.Y == wp.Y {
			t.Error("wide settings: pages are on one row, want the column")
		}
	}
	if _, ok := wt.Find("General"); !ok {
		t.Error("wide settings: page not found")
	}
}

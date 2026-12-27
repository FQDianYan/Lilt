package app

import (
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Release notices open without shifting tracks, and changes reset the popover.
func TestAlbumReleaseInfoHover(t *testing.T) {
	switch runtime.GOOS {
	case "windows", "darwin", "linux":
	default:
		t.Skip("desktop album page")
	}
	const notice = "(P) 2020(5,7),2021(2-4,11),2022(1,6,8,10,12,14) Sony Music Labels Inc. / 2019(9,13) Sony Music Entertainment (Japan) Inc."
	a := descriptionApp(pageAlbum, "")
	album := a.albums[8].album
	album.Songs = album.Songs[:1]
	tt := ui.NewTester(a.view, 900, 650)
	setNotice := func(notice string) {
		updated := *album
		updated.Company = notice
		a.albums[8].album = &updated
		a.refreshView()
		tt.Frame()
	}
	tt.Frame()
	if _, ok := tt.Find("发行信息"); ok {
		t.Fatal("button visible without release information")
	}
	setNotice(notice)
	button := descriptionBox(t, tt, "发行信息")
	song := descriptionBox(t, tt, "春日影")
	open := func() bool { _, shown := tt.Find("发行信息详情"); return shown }
	x, y := button.X+button.W/2, button.Y+button.H/2
	tt.MoveTo(ui.Point{X: x, Y: y})
	tt.Advance(300 * time.Millisecond)
	if open() {
		t.Fatal("brief hover opened the panel")
	}
	tt.Advance(250 * time.Millisecond)
	card := descriptionBox(t, tt, "发行信息详情")
	if _, ok := tt.Find(notice); !ok || card.X < 0 || card.Y < 0 || card.X+card.W > 900 || card.Y+card.H > 650 {
		t.Fatalf("notice is missing or extends outside the window: %+v", card)
	}
	if got := descriptionBox(t, tt, "春日影"); got != song {
		t.Fatalf("opening the panel moved the track from %+v to %+v", song, got)
	}
	tt.MoveTo(ui.Point{X: x, Y: button.Y + button.H + 4})
	tt.Advance(60 * time.Millisecond)
	tt.MoveTo(ui.Point{X: card.X + 20, Y: card.Y + 20})
	tt.Advance(time.Second)
	if !open() {
		t.Fatal("panel closed while the pointer moved into it")
	}
	tt.MoveTo(ui.Point{X: 20, Y: 500})
	tt.Advance(300 * time.Millisecond)
	if open() {
		t.Fatal("hover preview stayed open after pointer left")
	}
	tt.MoveTo(ui.Point{X: x, Y: y})
	tt.Advance(time.Second)
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if open() {
		t.Fatal("Escape did not keep the hover preview closed")
	}
	if err := tt.Click("发行信息"); err != nil {
		t.Fatal(err)
	}
	card = descriptionBox(t, tt, "发行信息详情")
	tt.ClickAt(ui.Point{X: card.X + 20, Y: card.Y + 24})
	if !open() {
		t.Fatal("click inside the panel dismissed it")
	}
	// Changing the notice closes the previous popover without moving the button.
	setNotice("独立发行")
	if open() {
		t.Fatal("changing album release info left the previous popover open")
	}
	if got := descriptionBox(t, tt, "发行信息"); got != button {
		t.Fatalf("the button moved when release information changed: %+v -> %+v", button, got)
	}
	if tt.HasText("独立发行") {
		t.Fatal("closed album page displayed the company inline")
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Fatal("release notice kept requesting idle frames")
	}
	// Short multi-line notices still use a compact popover on demand.
	setNotice("独立发行\n版权所有")
	if err := tt.Click("发行信息"); err != nil {
		t.Fatal(err)
	}
	shortCard := descriptionBox(t, tt, "发行信息详情")
	if shortCard.W >= 200 {
		t.Fatalf("short release notice stretched popover to %.1fpx", shortCard.W)
	}
	tt.MoveTo(ui.Point{X: 20, Y: 500})
	tt.Advance(time.Second)
	if open() {
		t.Fatal("mouse clicks kept the panel open after the pointer left")
	}
	if err := tt.Click("发行信息"); err != nil {
		t.Fatal(err)
	}
	descriptionBox(t, tt, "发行信息详情")
	tt.ClickAt(ui.Point{X: 650, Y: 520})
	if open() {
		t.Fatal("outside click did not dismiss the panel")
	}
	setNotice("  \r\n ")
	if _, ok := tt.Find("发行信息"); ok {
		t.Fatal("blank release information kept the button visible")
	}
}

// The four actions stay on one line, ending with release information beside the heart.
func TestAlbumReleaseInfoActionLayout(t *testing.T) {
	switch runtime.GOOS {
	case "windows", "darwin", "linux":
	default:
		t.Skip("desktop album page")
	}
	const company = "Sony Music Entertainment (Japan) Inc."
	for _, tc := range []struct {
		name, description string
		width             float32
	}{
		{"wide", "每一首歌，都记录着一段旅程。", 1200},
		{"desktop-minimum", "", 880},
		{"narrow", "", 760},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const height = 650
			a := descriptionApp(pageAlbum, tc.description)
			a.albums[8].album.MID = "test-album"
			a.albums[8].album.Company = company
			a.albums[8].album.PublishTime = time.Date(2024, 5, 1, 0, 0, 0, 0, time.UTC).UnixMilli()
			tt := ui.NewTester(a.view, tc.width, height)
			defer tt.Close()
			tt.Frame()
			play := descriptionBox(t, tt, "播放")
			batch := descriptionBox(t, tt, "批量")
			favorite := descriptionBox(t, tt, "收藏专辑")
			info := descriptionBox(t, tt, "发行信息")
			saveTransitionFrame(t, tt, "album-actions-"+tc.name)
			if play.X+play.W > batch.X || batch.X+batch.W > favorite.X || info.X+info.W > tc.width ||
				play.Y < batch.Y || play.Y+play.H > batch.Y+batch.H || batch.Center().Y != info.Center().Y {
				t.Fatalf("album actions out of order or wrapped: play=%+v batch=%+v heart=%+v info=%+v", play, batch, favorite, info)
			}
			if info.W != favorite.W || info.H != favorite.H || info.Y != favorite.Y ||
				info.W < 40 || info.H < 44 || info.X != favorite.X+favorite.W {
				t.Fatalf("info action did not align next to the heart: info=%+v heart=%+v", info, favorite)
			}
			if tt.HasText(company) {
				t.Fatal("closed album page displayed the company inline")
			}
			if err := tt.Click("发行信息"); err != nil {
				t.Fatal(err)
			}
			panel := descriptionBox(t, tt, "发行信息详情")
			if panel.Y < info.Y+info.H || panel.X < 0 || panel.X+panel.W > tc.width || panel.Y+panel.H > height {
				t.Fatalf("release info popover should open below the button, within the window: %+v", panel)
			}
			if !tt.HasText(company) {
				t.Fatal("opening release information did not reveal the company")
			}
			tt.Advance(time.Second)
			if tt.FrameRequested() {
				t.Fatal("album page kept requesting idle frames")
			}
		})
	}
}

func TestAlbumReleaseInfoTouch(t *testing.T) {
	switch runtime.GOOS {
	case "windows", "darwin", "linux":
	default:
		t.Skip("desktop album page")
	}
	a := descriptionApp(pageAlbum, "")
	a.albums[8].album.MID = "test-album"
	a.albums[8].album.Company = "Sony Music Entertainment (Japan) Inc."
	tt := ui.NewTester(a.view, 900, 650)
	tt.Frame()
	button := descriptionBox(t, tt, "发行信息")
	open := func() bool { _, shown := tt.Find("发行信息详情"); return shown }
	// UsePointer supplies the desktop pointer kind; FingerDown only sets the
	// gesture flag. Move off the button after a tap to leave no hover behind.
	tt.UsePointer(ui.PointerTouch, 0.5)
	tap := func(x, y float32) {
		tt.ClickAt(ui.Point{X: x, Y: y})
		tt.MoveTo(ui.Point{X: -1, Y: -1})
	}

	// Tap the edge nearest the heart, inside the info action but outside the glyph.
	x, y := button.X+2, button.Y+button.H/2
	tap(x, y)
	tt.Advance(2 * time.Second)
	if !open() {
		t.Fatal("touch release closed the popover before it could be read")
	}
	tap(x, y)
	if open() {
		t.Fatal("tapping the open info action did not dismiss it")
	}
	tap(x, y)
	clear := descriptionBox(t, tt, "发行信息详情")
	tap(clear.X+clear.W/2, clear.Y+16)
	if !open() {
		t.Fatal("tapping inside the popover dismissed it")
	}
	tap(20, 500)
	if open() {
		t.Fatal("tapping outside the popover did not dismiss it")
	}
}

// Pressing Enter opens the release notice for keyboard reading, Tab moves into its scroll area, and leaving or pressing Escape closes it.
func TestReleaseInfoKeyboard(t *testing.T) {
	if runtime.GOOS != "windows" && runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		t.Skip("desktop release information")
	}
	a := newTestApp()
	tt := ui.NewTester(func() {
		c := ui.Current()
		a.pal = paletteFor(c.Theme())
		ui.Row().Style(s.Padding(24)).Children(func() {
			a.releaseInfoButton("独立发行")
			ui.Button("下一项").Key("next")
		})
	}, 640, 480)
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
	if _, ok := tt.Find("独立发行"); !ok {
		t.Fatal("Enter did not keep the panel open for keyboard reading")
	}
	tt.Key(0, ui.KeyEscape)
	if _, ok := tt.Find("独立发行"); ok || !tt.Focused("发行信息") {
		t.Fatal("Escape did not dismiss the panel and keep focus on its button")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyTab)
	tt.Advance(time.Second)
	if _, ok := tt.Find("独立发行"); !ok || !tt.Focused("发行信息内容") {
		t.Fatal("moving keyboard focus into the panel did not keep it open")
	}
	tt.Key(0, ui.KeyTab)
	tt.Advance(time.Second)
	if _, ok := tt.Find("独立发行"); ok || !tt.Focused("下一项") {
		t.Fatal("moving keyboard focus outside did not dismiss the panel")
	}
}

// With NM_FRAMES set, saves the album info button and popover in both light and dark appearances.
func TestAlbumReleaseInfoFrames(t *testing.T) {
	dir := os.Getenv("NM_FRAMES")
	if dir == "" {
		t.Skip()
	}
	if runtime.GOOS != "windows" && runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		t.Skip("desktop album page")
	}
	const longNotice = "(P) 2020(5,7),2021(2-4,11),2022(1,6,8,10,12,14) Sony Music Labels Inc. / 2019(9,13) Sony Music Entertainment (Japan) Inc."
	for _, scene := range []struct {
		name, company string
		open          bool
	}{
		{"short-closed", "环球唱片", false},
		{"closed", longNotice, false},
		{"short-open", "独立发行\n版权所有", true},
		{"long-open", longNotice, true},
	} {
		for _, dark := range []bool{false, true} {
			a := descriptionApp(pageAlbum, "每一首歌，都记录着一段旅程。")
			a.albums[8].album.PublishTime = time.Date(2024, 5, 1, 0, 0, 0, 0, time.UTC).UnixMilli()
			a.albums[8].album.Company = scene.company
			tt := ui.NewTester(a.view, 960, 620)
			tt.SetDark(dark)
			tt.Frame()
			if scene.open {
				if err := tt.Click("发行信息"); err != nil {
					t.Fatal(err)
				}
				tt.Advance(200 * time.Millisecond)
			}
			theme := "light"
			if dark {
				theme = "dark"
			}
			f, err := os.Create(filepath.Join(dir, "release-info-"+scene.name+"-"+theme+".png"))
			if err != nil {
				t.Fatal(err)
			}
			if err := png.Encode(f, tt.Image()); err != nil {
				f.Close()
				t.Fatal(err)
			}
			f.Close()
		}
	}
}

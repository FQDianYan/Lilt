package app

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/audio"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"lilt/internal/lyrics"
	"lilt/internal/player"
	"lilt/internal/qqmusic"
)

// Scroll hover wakes once under a stationary pointer and stays idle after it settles or when scrolling off-pointer.
func TestQuietHoverFrameBudget(t *testing.T) {
	state := ui.NewScrollState()
	var allowed func() bool
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			scroll := ui.ScrollView().Style(style.Width(200), style.Height(150)).TrackScroll(state)
			allowed = scrollHoverAllowed(scroll, state.Y)
			scroll.Children(func() { ui.Box().Style(style.Height(500)) })
		})
	}, 300, 240)

	tt.MoveTo(ui.Point{X: 40, Y: 40})
	tt.Scroll(ui.Point{X: 40, Y: 40}, 0, 80)
	if allowed() {
		t.Fatal("hover remained enabled during scrolling")
	}
	tt.Advance(2 * scrollHoverQuiet)
	if !allowed() || tt.FrameRequested() {
		t.Fatal("hover did not return to idle after scrolling")
	}

	tt.MoveTo(ui.Point{X: 240, Y: 200})
	state.ScrollTo(0, 100)
	tt.Frame()
	tt.Advance(2 * scrollHoverQuiet)
	if tt.FrameRequested() {
		t.Fatal("scrolling off-pointer scheduled another frame")
	}
}

// The turning daily record used to stay cached because only its backdrop requested frames.
func TestDailyRecordFrameBudget(t *testing.T) {
	a := newTestApp()
	a.dailySpin.speed = 1
	songs := []qqmusic.Track{{ID: 7}}
	tt := ui.NewTester(func() {
		a.dailyStack(songs, func() bool { return false }, ui.NewAnimated(1, ui.Animation{}))
	}, float32(stackWidth), float32(sleeveSize))
	tt.Frame()
	tt.Advance(time.Second)
	if _, scheduled := tt.NextTimer(); !tt.FrameRequested() && !scheduled {
		t.Fatal("turning record does not request its own animation frames")
	}
	a.dailySpin.speed = 0
	a.refreshView()
	tt.Frame()
	tt.Advance(time.Second)
	if _, scheduled := tt.NextTimer(); tt.FrameRequested() || scheduled {
		t.Fatal("stopped record keeps requesting animation frames")
	}
}

// The daily card settles to zero idle frames in both light and dark modes.
func TestDailyCardFrameBudget(t *testing.T) {
	dir := os.Getenv("NM_FRAMES")
	makeGradientImg := func(c1, c2 color.RGBA) *image.RGBA {
		img := image.NewRGBA(image.Rect(0, 0, backdropBlurSize, backdropBlurSize))
		for y := range backdropBlurSize {
			for x := range backdropBlurSize {
				fx := float64(x) / float64(backdropBlurSize-1)
				fy := float64(y) / float64(backdropBlurSize-1)
				k := 0.5*fx + 0.5*fy
				img.SetRGBA(x, y, color.RGBA{
					R: uint8(float64(c1.R)*(1-k) + float64(c2.R)*k),
					G: uint8(float64(c1.G)*(1-k) + float64(c2.G)*k),
					B: uint8(float64(c1.B)*(1-k) + float64(c2.B)*k),
					A: 255,
				})
			}
		}
		return img
	}
	tracks := []qqmusic.Track{
		{ID: 101, Name: "晴天", Artists: []qqmusic.Artist{{Name: "周杰伦"}}, Album: qqmusic.Album{Name: "叶惠美", PicURL: "https://y.gtimg.cn/music/photo_new/T002R500x500M000daily0.jpg"}},
		{ID: 102, Name: "春日影", Artists: []qqmusic.Artist{{Name: "MyGO!!!!!"}}, Album: qqmusic.Album{Name: "迷星叫", PicURL: "https://y.gtimg.cn/music/photo_new/T002R500x500M000daily1.jpg"}},
		{ID: 103, Name: "夏夜", Artists: []qqmusic.Artist{{Name: "落日飞车"}}, Album: qqmusic.Album{Name: "JINJI KIKKO", PicURL: "https://y.gtimg.cn/music/photo_new/T002R500x500M000daily2.jpg"}},
	}
	for _, dark := range []bool{false, true} {
		mode := "light"
		if dark {
			mode = "dark"
		}
		t.Run(mode, func(t *testing.T) {
			a := newTestApp()
			a.settings = defaultSettings()
			a.profile = &qqmusic.Profile{UserID: 1, Nickname: "听众"}
			a.daily = tracks
			a.featured = []qqmusic.Playlist{{ID: 1, Name: "精选歌单"}}
			a.charts = []qqmusic.Playlist{{ID: 2, Name: "飙升榜"}}

			now := time.Unix(1700000000, 0)
			a.art.now = func() time.Time { return now }
			cover0 := makeGradientImg(color.RGBA{36, 118, 168, 255}, color.RGBA{222, 110, 86, 255})
			cover1 := makeGradientImg(color.RGBA{196, 82, 134, 255}, color.RGBA{92, 64, 158, 255})
			cover2 := makeGradientImg(color.RGBA{228, 168, 72, 255}, color.RGBA{56, 138, 108, 255})
			a.art.add(qqmusic.Sized(tracks[0].Album.PicURL, 600), &artwork{
				bmp:      ui.NewBitmap(cover0),
				backdrop: ui.NewBitmap(cover0),
				tint:     style.RGB(44, 132, 186),
				ready:    artBackdrop,
			})
			a.art.add(qqmusic.Sized(tracks[0].Album.PicURL, 400), &artwork{bmp: ui.NewBitmap(cover0)})
			a.art.add(qqmusic.Sized(tracks[0].Album.PicURL, 120), &artwork{bmp: ui.NewBitmap(cover0)})
			a.art.add(qqmusic.Sized(tracks[1].Album.PicURL, 240), &artwork{
				bmp:   ui.NewBitmap(cover1),
				tint:  style.RGB(196, 82, 134),
				ready: artTint,
			})
			a.art.add(qqmusic.Sized(tracks[2].Album.PicURL, 240), &artwork{
				bmp:   ui.NewBitmap(cover2),
				tint:  style.RGB(228, 168, 72),
				ready: artTint,
			})

			tt := ui.NewTester(a.view, 1380, 800)
			tt.SetDark(dark)
			tt.Frame()
			tt.Advance(time.Second)
			tt.Frame()
			tt.Advance(time.Second)
			if tt.FrameRequested() {
				t.Fatalf("daily card (%s) keeps requesting frames while idle", mode)
			}
			if dir != "" {
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
				f, err := os.Create(filepath.Join(dir, "daily-"+mode+".png"))
				if err != nil {
					t.Fatal(err)
				}
				err = png.Encode(f, tt.Image())
				closeErr := f.Close()
				if err != nil {
					t.Fatal(err)
				}
				if closeErr != nil {
					t.Fatal(closeErr)
				}
			}
		})
	}
}

// Hovering a paused player control stops requesting frames once its feedback settles.
func TestPlayerBarHoverFrameBudget(t *testing.T) {
	for _, label := range []string{"打开正在播放", "上一首", "播放/暂停", "播放列表", "音量"} {
		t.Run(label, func(t *testing.T) {
			a := newTestApp()
			a.settings = defaultSettings()
			a.pl.Cue([]qqmusic.Track{{ID: 7, Name: "春日影", Duration: 200000}})
			a.pl.Seek(30 * time.Second)
			tt := ui.NewTester(a.view, 1180, 700)
			tt.Frame()
			r, ok := tt.Find(label)
			if !ok {
				t.Fatalf("cannot hover %s", label)
			}
			tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			tt.Advance(time.Second)
			tt.Frame()
			tt.Advance(time.Second)
			if tt.FrameRequested() {
				t.Fatal("settled player hover keeps requesting frames")
			}
		})
	}
}

// The paused floating queue stops requesting frames after opening and hovering.
func TestPlayerQueuePopoverFrameBudget(t *testing.T) {
	a := queuePopupApp(30)
	tt := ui.NewTester(a.view, 1180, 700)
	if err := tt.Click("播放列表"); err != nil {
		t.Fatal(err)
	}
	r, ok := tt.Find(a.pl.Queue()[2].Name)
	if !ok {
		t.Fatal("cannot hover a queue entry")
	}
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Advance(time.Second)
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Fatal("the idle floating queue keeps requesting frames")
	}
}

// Loaded recommendation shelves and their details do not animate while idle.
func TestSongShelfFrameBudget(t *testing.T) {
	for _, detail := range []bool{false, true} {
		a := songShelfApp()
		if detail {
			a.open(route{page: pageSongShelf, shelf: &a.songShelves.shelves[0]})
		}
		tt := ui.NewTester(a.view, 1200, 800)
		tt.Frame()
		if !detail {
			if err := tt.Click("下一组歌曲：" + a.songShelves.shelves[0].Title); err != nil {
				t.Fatal(err)
			}
		}
		tt.Advance(time.Second)
		tt.Frame()
		tt.Advance(time.Second)
		if tt.FrameRequested() {
			t.Errorf("recommendation detail=%t keeps requesting idle frames", detail)
		}
	}
}

// Loaded purchases ask for no frames while their songs and albums are idle.
func TestPurchasedFrameBudget(t *testing.T) {
	for _, tab := range []int{purchasedSongs, purchasedAlbums} {
		a := purchasedApp()
		a.open(route{page: pagePurchased, tab: tab})
		tt := ui.NewTester(a.view, 1200, 800)
		tt.Advance(time.Second)
		tt.Frame()
		tt.Advance(time.Second)
		if tt.FrameRequested() {
			t.Errorf("purchase tab %d asks for frames while idle", tab)
		}
	}
}

// playingApp is an app playing a track with lyrics, at a position the test
// sets with pl.Seek, and the number of times its view was built.
func playingApp() (*app, *ui.Tester, *int) {
	a := newTestApp()
	a.settings = defaultSettings()
	tr := qqmusic.Track{ID: 7, Name: "宝船", Artists: []qqmusic.Artist{{Name: "DOUDOU"}}, Duration: 200000}
	a.pl.Cue([]qqmusic.Track{tr})
	// A line every 10 seconds, sung over the first 5 of them.
	var lrc string
	for i := range 12 {
		lrc += "[0" + string(rune('0'+i*10/60)) + ":" + string(rune('0'+i*10%60/10)) + "0.00]一二三四五六\n"
	}
	lines := lyrics.Build(lrc, "", "")
	for i := range lines {
		l := &lines[i]
		l.End = l.At + 5*time.Second
		l.Words = lyrics.SpreadWords(l.Text, l.At, l.End)
	}
	a.pl.SetLyrics(lines)
	a.pl.Hold(0)
	builds := 0
	tt := ui.NewTester(func() { builds++; a.view() }, 1200, 800)
	return a, tt, &builds
}

// framesAt counts the frames the view asks for over a second, at 60 a
// second, with playback held at pos.
func framesAt(a *app, tt *ui.Tester, pos time.Duration) int {
	a.pl.Seek(pos)
	a.refreshView()
	tt.Advance(time.Second)
	before := tt.Stats().Frames
	tt.Advance(time.Second)
	return tt.Stats().Frames - before
}

// Now Playing asks for frames only as fast as what it shows changes. The
// Tester runs timers as it settles a frame, so this counts only what does
// not change for a while: a frame log of the app (MYGO_FRAME_STATS) measures
// the rest.
func TestNowPlayingFrameBudget(t *testing.T) {
	a, tt, _ := playingApp()
	if n := framesAt(a, tt, 12*time.Second); n > 3 {
		t.Errorf("a page under the player: %d frames a second", n)
	}
	// Its rows still, the wall asks for no more than the lyrics beside it
	// do: it moves only as it is moved.
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	a.nowPlaying, a.npPane = true, paneLyrics
	lyricsFrames := framesAt(a, tt, 12*time.Second)
	a.npPane = paneWall
	if n := framesAt(a, tt, 12*time.Second); n > lyricsFrames+3 {
		t.Errorf("the wall, still: %d frames a second, the lyrics %d", n, lyricsFrames)
	}
	tt.SetPreferences(ui.Preferences{})
	a.npPane = paneStage
	a.settings.StageSparks = true
	for _, s := range stageStyles {
		a.settings.StageStyle = s.id
		if n := framesAt(a, tt, 18*time.Second); n > 12 {
			t.Errorf("the stage between lines, in %s: %d frames a second", s.label, n)
		}
	}
}

// Opening and closing the cover card must stop requesting animation frames once it settles.
func TestNowPlayingTransitionFrameBudget(t *testing.T) {
	a := newTestApp()
	a.pl.Cue([]qqmusic.Track{{ID: 7, Name: "宝船", Duration: 200000}})
	a.pl.SetLyrics(nil)
	a.npPane = paneQueue
	tt := ui.NewTester(a.view, 1200, 800)
	if err := tt.Click("打开正在播放"); err != nil {
		t.Fatal(err)
	}
	// Commit the open pose before settling the paused cover's breathing pose.
	tt.Advance(time.Second)
	tt.Frame()
	if n := framesAt(a, tt, 12*time.Second); n > 3 {
		t.Errorf("the open card at rest: %d frames a second", n)
	}
	tt.Key(0, ui.KeyEscape)
	if n := framesAt(a, tt, 12*time.Second); n > 3 {
		t.Errorf("the closed card at rest: %d frames a second", n)
	}
}

// Expanding and collapsing Now Playing must not rebuild the underlying page, burst
// per-line offscreen layers on lyrics, or reallocate the backdrop canvas during close.
func TestNowPlayingExpandTransitionCost(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.setBackdropStyle(backdropFlow)
	a.profile = &qqmusic.Profile{UserID: 1, Nickname: "听众"}
	a.mine = []qqmusic.Playlist{{ID: 1001, Name: "我喜欢", TrackCount: 60}}
	pic := "https://y.gtimg.cn/music/photo_new/T002R500x500M000expandperf.jpg"
	art := &artwork{
		bmp:      solidBitmap(style.RGB(24, 96, 168)),
		backdrop: solidBitmap(style.RGB(24, 96, 168)),
		tint:     style.RGB(24, 96, 168),
		ready:    artBackdrop,
	}
	for _, sz := range []int{96, 120, 200, 240, 400, 600} {
		a.art.add(qqmusic.Sized(pic, sz), art)
	}
	for i := range 8 {
		a.daily = append(a.daily, qqmusic.Track{ID: int64(100 + i), Name: "推荐歌曲", Album: qqmusic.Album{PicURL: pic}, Duration: 200000})
		a.featured = append(a.featured, qqmusic.Playlist{ID: int64(200 + i), Name: "精选歌单", CoverURL: pic})
	}
	tr := qqmusic.Track{ID: 7, Name: "クラッシュバック", Artists: []qqmusic.Artist{{Name: "Lavt"}}, Album: qqmusic.Album{PicURL: pic}, Duration: 200000}
	a.pl.Cue([]qqmusic.Track{tr})
	lines := make([]lyrics.Line, 60)
	for i := range lines {
		at := time.Duration(i*3) * time.Second
		end := at + 2500*time.Millisecond
		text := "記憶の付箋が剥がれ落ちないよ"
		lines[i] = lyrics.Line{
			At:          at,
			End:         end,
			Text:        text,
			Translation: "记忆的便签也怎么都剥落不掉啊",
			Timed:       true,
			Words:       lyrics.SpreadWords(text, at, end),
		}
	}
	a.pl.SetLyrics(lines)
	a.pl.Hold(90 * time.Second)
	a.comments = commentState{track: tr.ID, loaded: true}
	a.npPane = paneLyrics

	tt := ui.NewTester(a.view, 1200, 800)
	tt.SetDark(true)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()

	viewRev := a.viewChanges.Peek()
	beforeOpenLayers := tt.Stats().Layers
	beforeOpenStatic := len(tt.StaticEffects())
	if err := tt.Click("打开正在播放"); err != nil {
		t.Fatal(err)
	}
	if got := a.viewChanges.Peek(); got != viewRev {
		t.Fatalf("opening Now Playing bumped viewRevision from %d to %d", viewRev, got)
	}
	beforeExpandUntracked := len(tt.Untracked())
	beforeExpandOwned := len(tt.OwnedWrites())
	maxExpandLayers := tt.Stats().Layers - beforeOpenLayers
	sawCoveredMidExpand := false
	coveredArrangedMax := 0
	for range 32 {
		before := tt.Stats()
		wasCovered := a.npCovered()
		tt.Frame()
		after := tt.Stats()
		if d := after.Layers - before.Layers; d > maxExpandLayers {
			maxExpandLayers = d
		}
		if a.npT >= npCardFullProgress && a.npT < 1 {
			if !a.npCovered() {
				t.Fatalf("expected npCovered() once npT=%v >= %v", a.npT, npCardFullProgress)
			}
			sawCoveredMidExpand = true
			if wasCovered {
				if arranged := after.Arranged - before.Arranged; arranged > coveredArrangedMax {
					coveredArrangedMax = arranged
				}
			}
		}
	}
	totalExpandLayers := tt.Stats().Layers - beforeOpenLayers
	if !sawCoveredMidExpand {
		t.Fatalf("expand transition never sampled covered tail [%v, 1): final t=%v", npCardFullProgress, a.npT)
	}
	if maxExpandLayers > 6 || totalExpandLayers > 18 {
		t.Fatalf("expanding 60-line lyrics burst offscreen layers: max=%d total=%d (want max<=6, total<=18)", maxExpandLayers, totalExpandLayers)
	}
	if coveredArrangedMax > 0 {
		t.Fatalf("covered expand tail rearranged %d nodes (want 0)", coveredArrangedMax)
	}
	if got := tt.Untracked()[beforeExpandUntracked:]; len(got) > 0 {
		t.Fatalf("untracked reactive reads during expand animation: %v", got)
	}
	if got := tt.OwnedWrites()[beforeExpandOwned:]; len(got) > 0 {
		t.Fatalf("owned writes during expand animation: %v", got)
	}
	tt.Advance(time.Second)
	tt.Frame()
	if a.npT < 1 {
		t.Fatalf("Now Playing did not settle open: t=%v", a.npT)
	}
	canvas := a.backdropCache.canvas
	if canvas == nil {
		t.Fatal("backdrop canvas was not created while Now Playing was open")
	}
	if cw, ch := canvas.Size(); cw != 1200 || ch != 800 {
		t.Fatalf("backdrop canvas size is %dx%d, want 1200x800", cw, ch)
	}

	beforeClose := tt.Stats()
	tt.Key(0, ui.KeyEscape)
	afterClose := tt.Stats()
	if got := a.viewChanges.Peek(); got != viewRev {
		t.Fatalf("closing Now Playing bumped viewRevision from %d to %d", viewRev, got)
	}
	if made := afterClose.Made - beforeClose.Made; made != 0 {
		t.Fatalf("closing Now Playing rebuilt %d nodes on the underlying page, want 0", made)
	}
	beforeCloseUntracked := len(tt.Untracked())
	beforeCloseOwned := len(tt.OwnedWrites())
	for range 24 {
		tt.Frame()
		if a.npT > 0 && a.backdropCache.canvas != canvas {
			t.Fatalf("backdrop canvas was reallocated mid-close at t=%v", a.npT)
		}
	}
	if got := tt.Untracked()[beforeCloseUntracked:]; len(got) > 0 {
		t.Fatalf("untracked reactive reads during close animation: %v", got)
	}
	if got := tt.OwnedWrites()[beforeCloseOwned:]; len(got) > 0 {
		t.Fatalf("owned writes during close animation: %v", got)
	}
	tt.Advance(time.Second)
	tt.Frame()
	if a.npT > 0 {
		t.Fatalf("Now Playing did not settle closed: t=%v", a.npT)
	}
	if a.backdropCache.canvas != canvas || !a.backdropCache.closed {
		t.Fatalf("backdrop canvas was not retained cleanly on close: same=%v closed=%v", a.backdropCache.canvas == canvas, a.backdropCache.closed)
	}

	// Reopening the same song reuses the retained backdrop canvas without reallocation or trails.
	if err := tt.Click("打开正在播放"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	tt.Frame()
	if a.backdropCache.canvas != canvas {
		t.Fatal("reopening the same song reallocated the backdrop canvas")
	}
	if len(a.backdropCache.trails) != 0 {
		t.Fatalf("reopening the same song started %d fade trails", len(a.backdropCache.trails))
	}

	// Switching to a different track while closed reuses the canvas allocation in place without fading from the old closed song.
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	tt.Frame()
	pic2 := "https://y.gtimg.cn/music/photo_new/T002R500x500M000expandperf2.jpg"
	art2 := &artwork{
		bmp:      solidBitmap(style.RGB(200, 48, 36)),
		backdrop: solidBitmap(style.RGB(200, 48, 36)),
		tint:     style.RGB(200, 48, 36),
		ready:    artBackdrop,
	}
	for _, sz := range []int{120, 600} {
		a.art.add(qqmusic.Sized(pic2, sz), art2)
	}
	a.pl.Cue([]qqmusic.Track{{ID: 8, Name: "新歌", Album: qqmusic.Album{PicURL: pic2}, Duration: 200000}})
	a.comments = commentState{track: 8, loaded: true}
	a.refreshView()
	tt.Frame()
	if err := tt.Click("打开正在播放"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	tt.Frame()
	if a.backdropCache.canvas != canvas {
		t.Fatal("reopening a new song reallocated the backdrop canvas instead of redrawing in place")
	}
	if len(a.backdropCache.trails) != 0 {
		t.Fatalf("reopening a different song after close started %d stale fade trails", len(a.backdropCache.trails))
	}
	if a.backdropCache.art != art2 || a.backdropCache.tint != art2.tint {
		t.Fatalf("reopened backdrop did not redraw for the new song: art=%v tint=%v", a.backdropCache.art == art2, a.backdropCache.tint)
	}
	if got := tt.StaticEffects()[beforeOpenStatic:]; len(got) > 0 {
		t.Fatalf("static effects during expand/reopen: %v", got)
	}
}

// Fading the 60-line lyrics pane via per-line text alpha and fade-strip opacity
// must allocate zero offscreen compositing layers across the entire 0 -> 1 rise.
func TestNowPlayingLyricsPaneRiseUsesZeroOffscreenLayers(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	tr := qqmusic.Track{ID: 7, Name: "クラッシュバック", Duration: 200000}
	a.pl.Cue([]qqmusic.Track{tr})
	lines := make([]lyrics.Line, 60)
	for i := range lines {
		at := time.Duration(i*3) * time.Second
		end := at + 2500*time.Millisecond
		text := "記憶の付箋が剥がれ落ちないよ"
		lines[i] = lyrics.Line{
			At:          at,
			End:         end,
			Text:        text,
			Translation: "记忆的便签也怎么都剥落不掉啊",
			Timed:       true,
			Words:       lyrics.SpreadWords(text, at, end),
		}
	}
	a.pl.SetLyrics(lines)
	a.pl.Hold(90 * time.Second)
	a.comments = commentState{track: tr.ID, loaded: true}

	rise := ui.NewSignal(float32(0))
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(600), style.Height(700),
			style.Y(func() float32 { return 24 * (1 - rise.Get()) }),
			ui.LiveOpacity(func() float32 {
				if rise.Get() <= 0 {
					return 0
				}
				return 1
			})).Children(func() {
			a.lyricsPaneIn(&tr, 1200, 800, nil, nil, rise.Get)
		})
	}, 600, 700)
	tt.Frame()
	before := tt.Stats()
	for step := 1; step <= 20; step++ {
		rise.Set(float32(step) / 20)
		tt.Frame()
	}
	after := tt.Stats()
	if added := after.Layers - before.Layers; added != 0 {
		t.Fatalf("60-line lyrics pane rise created %d offscreen layers across 20 steps (want 0)", added)
	}
	if arranged := after.Arranged - before.Arranged; arranged != 0 {
		t.Fatalf("60-line lyrics pane rise rearranged %d nodes across 20 steps (want 0)", arranged)
	}
	if shaped := after.Shaped - before.Shaped; shaped != 0 {
		t.Fatalf("60-line lyrics pane rise reshaped %d nodes across 20 steps (want 0)", shaped)
	}
}

// Expanding Now Playing defers comment fetches until settled, delivers comment results
// via commentsChanges without bumping viewRevision, and prevents mid-expand background
// view refreshes from rebuilding the covered home page until settled.
func TestNowPlayingExpandDefersCommentsAndBlocksHomeRebuild(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.profile = &qqmusic.Profile{UserID: 1, Nickname: "听众"}
	for i := range 8 {
		a.featured = append(a.featured, qqmusic.Playlist{ID: int64(200 + i), Name: "初始歌单"})
	}
	tr := qqmusic.Track{ID: 77, Name: "宝船", Duration: 200000}
	a.pl.Cue([]qqmusic.Track{tr})
	a.pl.SetLyrics(lyrics.Build("[00:01.00]第一句\n[00:05.00]第二句", "", ""))
	a.npPane = paneLyrics

	var commentCalls atomic.Int32
	posted := make(chan func(), 4)
	a.postFn = func(fn func()) { posted <- fn }
	old := threadComments
	t.Cleanup(func() { threadComments = old })
	threadComments = func(_ string, _, _ int) (*qqmusic.Comments, error) {
		commentCalls.Add(1)
		return &qqmusic.Comments{
			Latest: []qqmusic.Comment{{ID: 1, Content: "好听"}},
			Total:  15000,
		}, nil
	}

	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()

	viewRev := a.viewChanges.Peek()
	if err := tt.Click("打开正在播放"); err != nil {
		t.Fatal(err)
	}
	// Step into the middle of expansion (0 < npT < 1).
	for range 6 {
		tt.Frame()
	}
	if a.npT <= 0 || a.npT >= 1 {
		t.Fatalf("expected mid-expand progress in (0, 1), got %v", a.npT)
	}
	if got := commentCalls.Load(); got != 0 {
		t.Fatalf("commentsFor triggered %d fetch(es) before expand settled (npT=%v)", got, a.npT)
	}
	if got := a.viewChanges.Peek(); got != viewRev {
		t.Fatalf("opening bumped viewRevision from %d to %d", viewRev, got)
	}

	// Simulate an unrelated background refresh arriving mid-expand: the covered home page must not rebuild mid-transition.
	a.featured[0].Name = "后台更新歌单"
	beforeRefresh := tt.Stats()
	a.refreshView()
	tt.Frame()
	afterRefresh := tt.Stats()
	if shaped := afterRefresh.Shaped - beforeRefresh.Shaped; shaped > 10 {
		t.Fatalf("mid-expand refreshView rebuilt the covered home page (%d shaped texts, want <= 10)", shaped)
	}
	if made := afterRefresh.Made - beforeRefresh.Made; made > 20 {
		t.Fatalf("mid-expand refreshView recreated %d nodes on the covered page (want <= 20)", made)
	}

	// Once settled open, commentsFor fires and its completion updates the tab without bumping viewRevision.
	tt.Advance(time.Second)
	tt.Frame()
	if a.npT < 1 {
		t.Fatalf("Now Playing did not settle open: t=%v", a.npT)
	}
	select {
	case done := <-posted:
		viewRevBeforeComment := a.viewChanges.Peek()
		done()
		if got := a.viewChanges.Peek(); got != viewRevBeforeComment {
			t.Fatalf("comment load completion bumped viewRevision from %d to %d", viewRevBeforeComment, got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("deferred commentsFor did not fire after Now Playing settled")
	}
	if got := commentCalls.Load(); got != 1 {
		t.Fatalf("expected 1 comment fetch after settle, got %d", got)
	}
	tt.MoveTo(ui.Point{X: 600, Y: 400})
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("评论 1.5万") {
		t.Fatalf("comments tab did not update via commentsChanges: %v", tt.Texts())
	}

	// Closing Now Playing reveals the home page update that arrived mid-expand.
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	tt.Frame()
	if !tt.HasText("后台更新歌单") {
		t.Fatalf("deferred home page refresh did not catch up after closing Now Playing")
	}
}

// Only real word timing needs periodic highlight builds; the old estimated
// LRC highlighting kept repainting even though its timing was invented.
func TestLyricsWordFrameBudget(t *testing.T) {
	for _, timed := range []bool{false, true} {
		a := newTestApp()
		a.pl.Cue([]qqmusic.Track{{ID: 7, Duration: 20000}})
		qrc := ""
		if timed {
			qrc = "[1000,6000]慢(1000,3000)唱(5000,2000)"
		}
		a.pl.SetLyrics(lyrics.Build("[00:01.00]慢唱", "", qrc))
		a.pl.Hold(2 * time.Second)
		tt := ui.NewTester(func() {
			ui.Column().Style(style.Width(600), style.Height(400)).Children(func() { a.lyricsPane(a.pl.Current(), 400) })
		}, 600, 400)
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		tt.Advance(time.Second)
		before := tt.Stats().Frames
		for step := range 12 {
			a.pl.Hold(2*time.Second + time.Duration(step+1)*40*time.Millisecond)
			tt.Advance(40 * time.Millisecond)
		}
		n := tt.Stats().Frames - before
		if timed && (n < 10 || n > 15) {
			t.Errorf("word highlighting painted %d frames over 480ms, want about 12", n)
		}
		if !timed && n != 0 {
			t.Errorf("plain lyrics painted %d frames while the line was unchanged", n)
		}
	}
}

// Word-timed main lyrics used to rebuild at 25 Hz through gaps, interludes and the outro.
func TestLyricsIdleFrameBudget(t *testing.T) {
	for _, tc := range []struct {
		name string
		pos  time.Duration
	}{{"gap", 5 * time.Second}, {"interlude", 12 * time.Second}, {"outro", 23 * time.Second}} {
		t.Run(tc.name, func(t *testing.T) {
			a := newTestApp()
			a.pl.Cue([]qqmusic.Track{{ID: 7, Duration: 30000}})
			a.pl.SetLyrics(lyrics.Build("", "", "[1000,9000]慢(1000,3000)唱(8000,2000)\n[20000,2000]后句(20000,2000)"))
			a.pl.Hold(tc.pos)
			tt := ui.NewTester(func() {
				ui.Column().Style(style.Width(600), style.Height(400)).Children(func() { a.lyricsPane(a.pl.Current(), 400) })
			}, 600, 400)
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Frame()
			tt.Advance(time.Second)
			before := tt.Stats().Frames
			tt.Advance(500 * time.Millisecond)
			if frames := tt.Stats().Frames - before; frames != 0 {
				t.Fatalf("%s lyrics painted %d frames while unchanged", tc.name, frames)
			}
		})
	}
}

// Sleeping main lyrics still wake for the next word and the next line using the Tester's clock.
func TestLyricsWakeAfterGap(t *testing.T) {
	a := newTestApp()
	a.pl.Cue([]qqmusic.Track{{ID: 7, Duration: 30000}})
	a.pl.SetLyrics(lyrics.Build("", "", "[1000,9000]慢(1000,3000)唱(8000,2000)\n[20000,2000]后句(20000,2000)"))
	a.pl.Hold(5 * time.Second)
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(600), style.Height(400)).Children(func() { a.lyricsPane(a.pl.Current(), 400) })
	}, 600, 400)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	tt.Advance(time.Second)
	before := tt.Stats().Frames
	a.pl.Hold(7900 * time.Millisecond)
	tt.Advance(1900 * time.Millisecond)
	if frames := tt.Stats().Frames - before; frames != 0 {
		t.Fatalf("lyrics woke before the next word: %d frames", frames)
	}
	a.pl.Hold(8100 * time.Millisecond)
	tt.Advance(200 * time.Millisecond)
	if tt.Stats().Frames == before || a.lyricAt != 0 {
		t.Fatalf("next word did not wake: position=%v line=%d", a.pl.Position(), a.lyricAt)
	}
	a.pl.Hold(20 * time.Second)
	tt.Advance(12 * time.Second)
	if a.lyricAt != 1 {
		t.Fatalf("next line did not wake after the interlude: line=%d", a.lyricAt)
	}
}

// Another song's backdrop fades in over the last one's, which is then let
// go, so that the backdrop stops asking for frames.
func TestBackdropFadeEnds(t *testing.T) {
	a, tt, _ := coverApp(t)
	a.art.art[qqmusic.Sized("a", 600)] = &artwork{tint: style.RGB(200, 40, 40), ready: artBackdrop}
	a.art.art[qqmusic.Sized("b", 600)] = &artwork{tint: style.RGB(40, 40, 200), ready: artBackdrop}
	q := a.pl.Queue()
	q[1].Album.PicURL, q[2].Album.PicURL = "a", "b"
	tt.Frame()
	a.pl.Next()
	tt.Frame()
	if a.backdropCache.before == nil {
		t.Fatal("the backdrop changed songs without fading")
	}
	tt.Advance(backdropFade + 100*time.Millisecond)
	tt.Frame()
	if a.backdropCache.before != nil {
		t.Error("the last song's backdrop still fades after the fade")
	}
}

// Flow requests frames through the pause glide and stops on rest or when motion is disabled.
func TestBackdropFlowFrameBudget(t *testing.T) {
	var bd backdropCache
	now := time.Unix(10, 0)
	if bd.stepFlow(now, false, true) {
		t.Fatal("paused flow requested a frame")
	}
	now = now.Add(backdropFrame)
	if !bd.stepFlow(now, true, true) || bd.speed <= 0 || bd.speed >= 1 {
		t.Fatalf("playing flow did not ease in, speed = %g", bd.speed)
	}
	now = now.Add(backdropFrame)
	if !bd.stepFlow(now, false, true) {
		t.Fatal("flow stopped without gliding")
	}
	for range 120 {
		now = now.Add(backdropFrame)
		bd.stepFlow(now, false, true)
	}
	drift := bd.drift
	if bd.stepFlow(now.Add(backdropFrame), false, true) || bd.speed != 0 || bd.drift != drift {
		t.Fatal("flow kept moving after the pause glide")
	}
	now = now.Add(2 * backdropFrame)
	bd.stepFlow(now, true, true)
	drift = bd.drift
	if bd.stepFlow(now.Add(backdropFrame), true, false) || bd.speed != 0 || bd.drift != drift {
		t.Fatal("flow kept moving with motion disabled")
	}
}

// The squiggly seekbar stops continuous frames after pausing or when reduced motion is requested.
func TestSquigglyFrameBudget(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.setProgressEffect(progressSquiggly)
	a.pl.Cue([]qqmusic.Track{{ID: 7, Name: "宝船", Duration: 200000}})
	out := audio.NewPlayer(&silence{})
	defer out.Close()
	out.Seek(70 * time.Second)
	a.pl.Attach(out)
	tt := ui.NewTester(func() {
		a.scrubber(&a.barScrub, radixSage(false, 5), radixSage(false, 12), 16, style.Color{}).Style(style.Width(400))
	}, 400, 40)
	tt.Advance(time.Second)
	playing := tt.Stats().Frames
	tt.Advance(100 * time.Millisecond)
	if tt.Stats().Frames-playing < 2 {
		t.Fatal("playing squiggle does not request another animation frame")
	}
	a.pl.TogglePlay()
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	if !tt.FrameRequested() {
		t.Fatal("paused squiggle stopped frames before its amplitude settled")
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Fatal("paused squiggle still requests continuous frames after settling")
	}
	a.pl.Attach(out)
	a.refreshView()
	tt.Frame()
	tt.Advance(time.Second)
	resumed := tt.Stats().Frames
	tt.Advance(100 * time.Millisecond)
	if tt.Stats().Frames-resumed < 2 {
		t.Fatal("resumed squiggle does not request animation frames")
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	// Playback may still schedule occasional progress updates through After;
	// FrameRequested checks that the continuous wave loop has stopped.
	if tt.FrameRequested() {
		t.Fatal("reduced motion keeps the squiggle animation running")
	}
	a.pl.TogglePlay()
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Fatal("paused reduced-motion seekbar does not settle")
	}
}

// skeletonScenes are the views that load, as they show while they do.
var skeletonScenes = []struct {
	name string
	set  func(a *app)
}{
	{"home", func(a *app) {}},
	{"charts", func(a *app) { a.route = route{page: pageCharts} }},
	{"daily", func(a *app) { a.route = route{page: pageDaily} }},
	{"playlist", func(a *app) {
		a.route = route{page: pagePlaylist, id: 7}
		a.loadingPl[7] = true
	}},
	{"search", func(a *app) {
		a.route = route{page: pageSearch, query: "春日影", kind: qqmusic.SearchSongs}
		a.searches[a.route] = &searchData{page: paged{loading: true}}
	}},
	{"artists", func(a *app) {
		a.route = route{page: pageSearch, query: "春日影", kind: qqmusic.SearchArtists}
		a.searches[a.route] = &searchData{page: paged{loading: true}}
	}},
	{"login", func(a *app) { a.login = loginState{open: true} }},
	{"comments", func(a *app) {
		a.nowPlaying, a.npPane = true, paneComments
		a.comments = commentState{track: 1, loading: true}
	}},
	{"more-comments", func(a *app) {
		a.nowPlaying, a.npPane = true, paneComments
		a.comments = commentState{track: 1, loading: true, loaded: true, total: 1, latest: []qqmusic.Comment{{ID: 1, Content: "好听"}}}
	}},
	{"lyrics", func(a *app) { a.nowPlaying, a.npPane = true, paneLyrics }},
	{"stage", func(a *app) { a.nowPlaying, a.npPane = true, paneStage }},
}

func skeletonApp(set func(a *app)) *app {
	a := newTestApp()
	a.settings = defaultSettings()
	a.homeLoading = true
	a.pl.Cue([]qqmusic.Track{{ID: 1, Name: "春日影"}})
	set(a)
	return a
}

// With NM_FRAMES set, saves each skeleton in the light and the dark, the
// shimmer partway across.
func TestSkeletonFrames(t *testing.T) {
	dir := os.Getenv("NM_FRAMES")
	if dir == "" {
		t.Skip()
	}
	for _, s := range skeletonScenes {
		for _, dark := range []bool{false, true} {
			a := skeletonApp(s.set)
			tt := ui.NewTester(a.view, 1200, 800)
			tt.SetDark(dark)
			tt.Advance(450 * time.Millisecond)
			tt.Frame()
			name := s.name
			if dark {
				name += "-dark"
			}
			f, _ := os.Create(filepath.Join(dir, "skeleton-"+name+".png"))
			png.Encode(f, tt.Image())
			f.Close()
		}
	}
}

func TestClockAndPlays(t *testing.T) {
	if s := clock(185 * time.Second); s != "3:05" {
		t.Error(s)
	}
	if s := plays(123456789); s != "1.2亿" {
		t.Error(s)
	}
	if s := plays(56789); s != "6万" {
		t.Error(s)
	}
}

func newTestApp() *app {
	a := &app{
		playlists: map[int64]*qqmusic.Playlist{}, loadingPl: map[int64]bool{}, plErr: map[int64]string{},
		artists: map[int64]*artistData{}, albums: map[int64]*albumData{}, users: map[int64]*userData{},
		podcasts: map[int64]*podcastData{}, podcastTab: &podcastTab{}, searches: map[route]*searchData{},
		lyricAt: -1, queueAt: -1,
	}
	a.art = newArtCache(func(func()) {})
	a.pl = player.New(func(func()) {})
	a.pl.Changed = a.refreshView
	a.pl.SetVolume(0.5)
	return a
}

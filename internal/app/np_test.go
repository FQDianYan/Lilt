package app

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/egoist/mygo/audio"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"lilt/internal/qqmusic"
)

// Clicking the collapse control dismisses Now Playing as one layer over the page.
func TestNowPlayingClosesAsOneLayer(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	tr := qqmusic.Track{ID: 1, Name: "宝船", Artists: []qqmusic.Artist{{Name: "DOUDOU"}}, Duration: 200000}
	a.pl.Cue([]qqmusic.Track{tr})
	a.pl.SetLyrics(nil)
	tt := ui.NewTester(a.view, 1200, 800)
	tt.SetDark(false)
	a.nowPlaying = true
	a.refreshView()
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if !tt.HasText("收起播放页") {
		t.Fatal("now playing did not open")
	}
	// Mid-way out, it still covers the page and the sidebar alike.
	tt.MoveTo(ui.Point{X: 600, Y: 400})
	tt.Advance(250 * time.Millisecond)
	if err := tt.Click("收起播放页"); err != nil {
		t.Fatal(err)
	}
	if a.nowPlaying {
		t.Fatal("the collapse control did not dismiss Now Playing")
	}
	tt.Frame()
	tt.Advance(12 * time.Millisecond)
	img := tt.Image()
	sx, sy := img.Bounds().Dx(), img.Bounds().Dy()
	dark := func(x, y float32) bool {
		r, g, b, _ := img.At(int(x*float32(sx)/1200), int(y*float32(sy)/800)).RGBA()
		return (r+g+b)/3 < 0x9000
	}
	if !dark(900, 400) || !dark(100, 400) {
		t.Errorf("page %v, sidebar %v: the closing layer should cover both", dark(900, 400), dark(100, 400))
	}
	tt.Advance(2 * time.Second)
	tt.Frame()
	if tt.HasText("收起播放页") {
		t.Error("now playing still shows after closing")
	}
}

func TestQueueStaysAsATrackIsPlayed(t *testing.T) {
	a := newTestApp()
	var tracks []qqmusic.Track
	for i := range 12 {
		tracks = append(tracks, qqmusic.Track{ID: int64(i + 1), Name: fmt.Sprintf("歌%02d", i), Duration: 200000})
	}
	a.pl.Cue(tracks)
	a.nowPlaying, a.npPane = true, paneQueue
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	tt.Frame()
	if err := tt.Click("歌05"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if got := a.pl.Current().Name; got != "歌05" {
		t.Fatalf("playing %q, want 歌05", got)
	}
	// The tracks before it are still listed, as they were.
	for _, s := range []string{"歌01", "歌04", "歌06", "歌09"} {
		if !tt.HasText(s) {
			t.Errorf("missing %q in %q", s, tt.Texts())
		}
	}
}

// Reaching the bottom asks for the next page, and the results join the comments already loaded.
func TestNowPlayingCommentPagination(t *testing.T) {
	a := newTestApp()
	tr := qqmusic.Track{ID: 7}
	posted := make(chan func(), 2)
	a.postFn = func(fn func()) { posted <- fn }
	old := threadComments
	t.Cleanup(func() { threadComments = old })
	threadComments = func(_ string, offset, _ int) (*qqmusic.Comments, error) {
		if offset != 0 {
			return &qqmusic.Comments{Latest: []qqmusic.Comment{{ID: 31, Content: "下一页的评论"}}, Total: 31}, nil
		}
		first := make([]qqmusic.Comment, 30)
		for i := range first {
			first[i] = qqmusic.Comment{ID: int64(i + 1), Content: fmt.Sprintf("第 %d 条评论", i+1)}
		}
		return &qqmusic.Comments{Latest: first, Total: 31, More: true}, nil
	}
	apply := func() {
		t.Helper()
		select {
		case done := <-posted:
			done()
		case <-time.After(2 * time.Second):
			t.Fatal("评论分页请求未完成")
		}
	}
	tt := ui.NewTester(func() { a.commentsPane(&tr) }, 640, 420)
	apply()
	tt.Frame()
	if a.comments.loading || len(a.comments.latest) != 30 || !tt.HasText("第 1 条评论") {
		t.Fatal("the first page did not appear before scrolling")
	}
	tt.Scroll(ui.Point{X: 300, Y: 200}, 0, 10000)
	tt.Frame()
	apply()
	tt.Frame()
	if len(a.comments.latest) != 31 || a.comments.more || !tt.HasText("下一页的评论") {
		t.Fatal("the next page did not append to the current comments")
	}
}

// The app chooses Now Playing's pane before it makes the player: it
// crashed on start when the choice asked the player what played.
func TestLyricsPaneBeforePlayer(t *testing.T) {
	a := &app{settings: settings{LyricsStage: true}}
	if pane := a.lyricsPaneChosen(); pane != paneStage {
		t.Errorf("pane %d", pane)
	}
}

// 上一首 plays the song before, however far this one has played: a few
// seconds in, it went back to this one's start, and took a second click.
func TestPrevGoesBackASong(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.pl.Cue([]qqmusic.Track{{ID: 1, Name: "一", Duration: 200000}, {ID: 2, Name: "二", Duration: 200000}})
	a.pl.SetLyrics(nil)
	a.pl.Hold(30 * time.Second)
	a.nowPlaying = true
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if err := tt.Click("上一首"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if id := a.pl.Current().ID; id != 2 {
		t.Errorf("playing %d, want the one before, 2", id)
	}
}

// Now Playing holds still as the quality's badge goes, while the next song
// loads, and comes back: the row of times grew with it, moving the column.
func TestNowPlayingHoldsStillWithoutBadge(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.pl.Cue([]qqmusic.Track{{ID: 1, Name: "一", Duration: 200000}})
	a.pl.SetLyrics(nil)
	a.nowPlaying = true
	tt := ui.NewTester(a.view, 1200, 800)
	var at []float32
	for _, st := range []*qqmusic.Stream{{Level: "lossless"}, nil} {
		a.pl.SetStream(st)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		r, ok := tt.Find("专辑封面")
		if !ok {
			t.Fatal("no cover")
		}
		at = append(at, r.Y)
	}
	if at[0] != at[1] {
		t.Errorf("the cover moved from %v to %v as the badge went", at[0], at[1])
	}
}

// ⌘ and a number choose Now Playing's tab in that place, for a song and
// for an episode, whose tabs are others: its last is the comments, wherever
// the captions it may have put it.
func TestCmdNumberChoosesTab(t *testing.T) {
	for _, c := range []struct {
		track qqmusic.Track
		keys  []int // from 1, 0 for the last tab
		panes []int
	}{
		{qqmusic.Track{ID: 1, Name: "宝船", Duration: 200000}, []int{4, 2, 1}, []int{paneWall, paneStage, paneLyrics}},
		{qqmusic.Track{ID: 2, Name: "节目", ProgramID: 9, Duration: 200000}, []int{0, 1}, []int{paneComments, paneProgram}},
	} {
		a := newTestApp()
		a.settings = defaultSettings()
		a.pl.Cue([]qqmusic.Track{c.track})
		a.pl.SetLyrics(nil)
		a.nowPlaying = true
		tt := ui.NewTester(a.view, 1200, 800)
		tt.Frame()
		for i, n := range c.keys {
			if n == 0 {
				n = len(a.npTabs())
			}
			tt.Key(ui.Cmd, ui.Key1+ui.Key(n-1))
			tt.Frame()
			if a.npPane != c.panes[i] {
				t.Errorf("%s: ⌘%d chose pane %d, want %d", c.track.Name, n, a.npPane, c.panes[i])
			}
		}
	}
}

// Now Playing's tabs used to jump between panes and shift as the comments' count grew; they stay in place after either change.
func TestNowPlayingTabsStayPut(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.pl.Cue([]qqmusic.Track{{ID: 1, Name: "一", Duration: 200000}})
	a.pl.SetLyrics(nil)
	a.comments = commentState{track: 1, loaded: true}
	a.nowPlaying = true
	tt := ui.NewTester(a.view, 1200, 800)
	settle := func() {
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
	}
	settle()
	first, ok := tt.Find("歌词")
	if !ok {
		t.Fatal("no 歌词 tab")
	}
	checkPosition := func() {
		t.Helper()
		r, ok := tt.Find("歌词")
		if !ok {
			t.Fatal("no 歌词 tab")
		}
		if r.X != first.X || r.Y != first.Y {
			t.Errorf("in pane %d, with %d comments, the 歌词 tab is at %v,%v, was at %v,%v", a.npPane, a.comments.total, r.X, r.Y, first.X, first.Y)
		}
	}
	for _, tab := range []struct {
		label string
		pane  int
	}{{"律动", paneStage}, {"播放列表", paneQueue}, {"选歌", paneWall}, {"评论", paneComments}, {"歌词", paneLyrics}} {
		if err := tt.Click(tab.label); err != nil {
			t.Fatal(err)
		}
		settle()
		if a.npPane != tab.pane {
			t.Fatalf("%s chose pane %d, want %d", tab.label, a.npPane, tab.pane)
		}
		checkPosition()
	}
	for _, pane := range []int{paneStage, paneLyrics} {
		a.npPane = pane
		a.comments.total = 0
		settle()
		a.comments.total = 12345678
		settle()
		checkPosition()
	}
}

// With NM_FRAMES set, saves Now Playing's layouts and control states to inspect alignment and media contrast in both appearances.
func TestNowPlayingFrames(t *testing.T) {
	dir := os.Getenv("NM_FRAMES")
	if dir == "" {
		t.Skip()
	}
	for _, scene := range []struct {
		name    string
		w, h    int
		pane    int
		hover   string
		pressed bool
		dark    bool
	}{
		{name: "short", w: 860, h: 560},
		{name: "regular", w: 1200, h: 800},
		{name: "collapse-hover-light", w: 1200, h: 800, hover: "收起播放页"},
		{name: "collapse-hover-dark", w: 1200, h: 800, hover: "收起播放页", dark: true},
		{name: "collapse-pressed", w: 1200, h: 800, hover: "收起播放页", pressed: true},
		{name: "play-hover-light", w: 1200, h: 800, hover: "播放/暂停"},
		{name: "play-hover-dark", w: 1200, h: 800, hover: "播放/暂停", dark: true},
		{name: "play-pressed", w: 1200, h: 800, hover: "播放/暂停", pressed: true},
		{name: "previous-hover", w: 1200, h: 800, hover: "上一首"},
		{name: "next-hover", w: 1200, h: 800, hover: "下一首"},
		{name: "shuffle-hover", w: 1200, h: 800, hover: "随机播放"},
		{name: "shuffle-on-hover", w: 1200, h: 800, hover: "随机播放"},
		{name: "repeat-hover", w: 1200, h: 800, hover: "循环"},
		{name: "like-hover", w: 1200, h: 800, hover: "喜欢"},
		{name: "liked-hover", w: 1200, h: 800, hover: "取消喜欢"},
		{name: "more-hover", w: 1200, h: 800, hover: "更多"},
		{name: "mute-hover", w: 1200, h: 800, hover: "静音"},
		{name: "volume-hover", w: 1200, h: 800, hover: "音量"},
		{name: "tab-hover", w: 1200, h: 800, hover: "播放列表"},
		{name: "wide", w: 1920, h: 1080},
		{name: "stage", w: 1200, h: 800, pane: paneStage},
		{name: "stage-play-hover", w: 1200, h: 800, pane: paneStage, hover: "播放/暂停"},
		{name: "wall", w: 1200, h: 800, pane: paneWall},
		{name: "wall-play-hover", w: 1200, h: 800, pane: paneWall, hover: "播放/暂停"},
		{name: "queue", w: 1200, h: 800, pane: paneQueue},
		{name: "queue-dark", w: 1200, h: 800, pane: paneQueue, dark: true},
	} {
		t.Run(scene.name, func(t *testing.T) {
			a := newTestApp()
			a.settings = defaultSettings()
			tr := qqmusic.Track{ID: 1, Name: "宝船", Artists: []qqmusic.Artist{{Name: "DOUDOU"}}, Album: qqmusic.Album{PicURL: "layout-cover"}, Duration: 200000}
			tracks := []qqmusic.Track{tr}
			if scene.pane == paneQueue {
				for idx, name := range []string{"春日影", "迷星叫", "碧天伴走", "影色舞"} {
					tracks = append(tracks, qqmusic.Track{
						ID:       int64(idx + 2),
						Name:     name,
						Artists:  []qqmusic.Artist{{Name: "MyGO!!!!!"}},
						Album:    qqmusic.Album{PicURL: "layout-cover"},
						Duration: 200000,
					})
				}
			}
			a.pl.Cue(tracks)
			a.pl.SetLyrics(nil)
			a.volume = 0.72
			a.pl.SetVolume(a.volume)
			if scene.hover == "取消喜欢" {
				a.liked = map[int64]bool{tr.ID: true}
			}
			if scene.name == "shuffle-on-hover" {
				a.pl.ToggleShuffle()
			}
			a.comments = commentState{track: tr.ID, loaded: true, total: 12345678}
			a.nowPlaying, a.npPane = true, scene.pane
			art := &artwork{bmp: solidBitmap(radixSage(true, 9)), tint: radixSage(true, 9), ready: artBackdrop}
			for _, size := range []int{96, 120, 240, 600} {
				a.art.art[qqmusic.Sized(tr.Album.PicURL, size)] = art
			}
			tt := ui.NewTester(a.view, float32(scene.w), float32(scene.h))
			tt.SetDark(scene.dark)
			tt.Frame()
			tt.MoveTo(ui.Point{X: float32(scene.w) / 2, Y: float32(scene.h) / 2})
			tt.Advance(time.Second)
			tt.Frame()
			if scene.hover != "" {
				b, ok := tt.Find(scene.hover)
				if !ok {
					t.Fatalf("no %s control", scene.hover)
				}
				tt.MoveTo(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
				if scene.pressed {
					tt.Press(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}, 0)
				}
				tt.Advance(200 * time.Millisecond)
				tt.Frame()
			}
			f, err := os.Create(filepath.Join(dir, "now-playing-"+scene.name+".png"))
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			if err := png.Encode(f, tt.Image()); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// transitionApp opens Now Playing by clicking the player bar, as a listener does.
func transitionApp(t *testing.T, reduceMotion bool) (*app, *ui.Tester) {
	t.Helper()
	a := newTestApp()
	a.settings = defaultSettings()
	a.pl.Cue([]qqmusic.Track{{ID: 7, Name: "宝船", Duration: 200000}})
	a.pl.SetLyrics(nil)
	a.npPane = paneQueue
	tt := ui.NewTester(a.view, 1200, 800)
	tt.SetPreferences(ui.Preferences{ReduceMotion: reduceMotion})
	if err := tt.Click("打开正在播放"); err != nil {
		t.Fatal(err)
	}
	return a, tt
}

// Escape during opening and another bar click during closing leave the new opening usable.
func TestNowPlayingReopensDuringTransition(t *testing.T) {
	a, tt := transitionApp(t, false)
	tt.Advance(80 * time.Millisecond)
	tt.Key(0, ui.KeyEscape)
	if a.nowPlaying {
		t.Fatal("Escape did not close the opening view")
	}
	tt.Advance(60 * time.Millisecond)
	if err := tt.Click("打开正在播放"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !a.nowPlaying {
		t.Fatal("the bar click did not reopen Now Playing")
	}
	if _, visible := tt.Find("打开正在播放"); visible {
		t.Fatal("the reopened view did not cover the player bar")
	}
	if err := tt.Click("收起播放页"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if a.nowPlaying {
		t.Fatal("the reopened view could not be closed")
	}
	if _, visible := tt.Find("打开正在播放"); !visible {
		t.Fatal("closing did not restore the player bar")
	}
}

// pullTransition drags the blank gap beside the cover, avoiding its own fling gesture.
func pullTransition(t *testing.T, dy float32, steps int, rest time.Duration) (*app, *ui.Tester, ui.Rect) {
	t.Helper()
	a, tt := transitionApp(t, false)
	tt.Advance(time.Second)
	cover, ok := tt.Find("专辑封面")
	if !ok {
		t.Fatal("Now Playing did not show its cover")
	}
	x, y := float32(450), float32(300)
	tt.Press(ui.Point{X: x, Y: y}, 0)
	for i := 1; i <= steps; i++ {
		tt.MoveTo(ui.Point{X: x, Y: y + dy*float32(i)/float32(steps)})
	}
	tt.Advance(rest)
	tt.Release(ui.Point{X: x, Y: y + dy})
	tt.Advance(time.Second)
	return a, tt, cover
}

// A long downward pull closes the page and returns input to the player bar.
func TestNowPlayingPullDownCloses(t *testing.T) {
	a, tt, _ := pullTransition(t, 320, 12, 300*time.Millisecond)
	if a.nowPlaying {
		t.Fatal("Now Playing stayed open after a long pull")
	}
	if err := tt.Click("打开正在播放"); err != nil {
		t.Fatal(err)
	}
	if !a.nowPlaying {
		t.Fatal("the player bar did not receive input after the pull")
	}
}

// A short pull released at rest returns the cover to its place and keeps the page open.
func TestNowPlayingShortPullSpringsBack(t *testing.T) {
	a, tt, before := pullTransition(t, 60, 6, 300*time.Millisecond)
	if !a.nowPlaying {
		t.Fatal("a short pull closed Now Playing")
	}
	after, ok := tt.Find("专辑封面")
	if !ok || math.Abs(float64(after.X-before.X))+math.Abs(float64(after.Y-before.Y)) > 1 {
		t.Fatalf("the cover did not return to its place: before %v, after %v", before, after)
	}
	if err := tt.Click("收起播放页"); err != nil {
		t.Fatal(err)
	}
	if a.nowPlaying {
		t.Fatal("the returned page did not receive its collapse click")
	}
}

// A quick downward flick closes the page before it travels the long-pull distance.
func TestNowPlayingFlickDownCloses(t *testing.T) {
	a, tt, _ := pullTransition(t, 80, 3, 0)
	if a.nowPlaying {
		t.Fatal("Now Playing stayed open after a downward flick")
	}
	if _, visible := tt.Find("打开正在播放"); !visible {
		t.Fatal("the flick did not restore the player bar")
	}
}

func encodeSolidPNG(t *testing.T, col style.Color) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	c := color.RGBA{R: col.R, G: col.G, B: col.B, A: col.A}
	for y := range 16 {
		for x := range 16 {
			img.SetRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// Opening used to hide the bar cover on the first frame while cover-morph still had
// an unmeasured zero size, or blank out when only the bar's 120px thumbnail was cached
// and the 600px artwork was still loading. The handoff must stay covered in both cases.
func TestNowPlayingOpeningCoverDoesNotBlink(t *testing.T) {
	run := func(t *testing.T, preload600 bool) {
		a := newTestApp()
		a.settings = defaultSettings()
		pic := "https://y.gtimg.cn/music/photo_new/T002R500x500M000handoff.jpg"
		tr := qqmusic.Track{ID: 7, Name: "宝船", Album: qqmusic.Album{PicURL: pic}, Duration: 200000}
		thumb := &artwork{bmp: solidBitmap(radixAmber(false, 9)), tint: radixAmber(false, 9), ready: artCover}
		a.art.art[qqmusic.Sized(tr.Album.PicURL, 120)] = thumb

		release600 := make(chan struct{})
		released := false
		t.Cleanup(func() {
			if !released {
				close(release600)
			}
		})
		posted := make(chan func(), 4)
		blue600 := style.RGB(20, 110, 235)
		if preload600 {
			full := &artwork{bmp: solidBitmap(radixAmber(false, 9)), tint: radixAmber(false, 9), ready: artBackdrop}
			a.art.art[qqmusic.Sized(tr.Album.PicURL, 600)] = full
		} else {
			fullPNG := encodeSolidPNG(t, blue600)
			a.art.fetch = func(url string) ([]byte, error) {
				<-release600
				return fullPNG, nil
			}
			a.art.post = func(fn func()) { posted <- fn }
		}

		a.pl.Cue([]qqmusic.Track{tr})
		a.pl.SetLyrics(nil)
		a.npPane = paneQueue
		tt := ui.NewTester(a.view, 1200, 800)
		bar, ok := tt.Find("打开正在播放")
		if !ok {
			t.Fatal("the bar did not show its track")
		}
		x, y := bar.X+24, bar.Y+bar.H/2
		checkCovered := func(stage string) {
			t.Helper()
			img := tt.Image()
			scale := float32(img.Bounds().Dx()) / 1200
			c := img.RGBAAt(int(x*scale), int(y*scale))
			if int(c.R)-int(c.B) < 60 {
				saveTransitionFrame(t, tt, "opening-missing-cover")
				t.Fatalf("%s, the bar's cover was missing at (%v,%v): t=%v, from=%v, pixel=%+v", stage, x, y, a.npT, a.npFrom, c)
			}
		}
		if err := tt.Click("打开正在播放"); err != nil {
			t.Fatal(err)
		}
		// The mount frame holds the spring at 0 so the bar cover stays visible while layout runs.
		checkCovered("on mount frame after opening click")
		sawHandoff := false
		for frame := 1; frame <= 10; frame++ {
			tt.Frame()
			if a.npT > 0 && a.npT <= 0.05 {
				sawHandoff = true
				checkCovered(fmt.Sprintf("on frame %d after opening", frame))
			}
		}
		if !sawHandoff {
			t.Fatalf("opening transition never passed through handoff range (0, 0.05]: final t=%v", a.npT)
		}
		tt.Advance(time.Second)
		tt.Frame()
		if a.npT < 1 {
			t.Fatalf("opening did not settle to 1: t=%v", a.npT)
		}
		if !preload600 {
			// While 600px still has not returned, the settled big cover shows the cached 120px fallback.
			cover, ok := tt.Find("专辑封面")
			if !ok {
				t.Fatal("missing big cover after settling with slow 600px load")
			}
			center := tt.Image().RGBAAt(int(cover.X+cover.W/2), int(cover.Y+cover.H/2))
			if int(center.R)-int(center.B) < 60 {
				t.Fatalf("big cover dropped cached thumbnail fallback before 600px arrived: pixel=%+v", center)
			}
			// Once the 600px artwork arrives, the big cover swaps it in place.
			close(release600)
			released = true
			select {
			case done := <-posted:
				done()
				a.refreshArt()
			case <-time.After(2 * time.Second):
				t.Fatal("slow 600px cover fetch did not post completion")
			}
			tt.Frame()
			updated := tt.Image().RGBAAt(int(cover.X+cover.W/2), int(cover.Y+cover.H/2))
			if int(updated.B)-int(updated.R) < 60 {
				t.Fatalf("big cover did not replace thumbnail with loaded 600px artwork: pixel=%+v", updated)
			}
		}
	}
	t.Run("600px cached", func(t *testing.T) { run(t, true) })
	t.Run("only 120px cached while 600px never returns during expand", func(t *testing.T) { run(t, false) })
}

// Closing used to hide both covers in the landing frame; the bar must stay covered by artwork throughout the handoff.
func TestNowPlayingClosingCoverDoesNotBlink(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	tr := qqmusic.Track{ID: 7, Name: "宝船", Album: qqmusic.Album{PicURL: "transition-cover"}, Duration: 200000}
	art := &artwork{bmp: solidBitmap(radixAmber(false, 9)), tint: radixAmber(false, 9), ready: artBackdrop}
	for _, size := range []int{120, 600} {
		a.art.art[qqmusic.Sized(tr.Album.PicURL, size)] = art
	}
	a.pl.Cue([]qqmusic.Track{tr})
	a.pl.SetLyrics(nil)
	a.npPane = paneQueue
	tt := ui.NewTester(a.view, 1200, 800)
	bar, ok := tt.Find("打开正在播放")
	if !ok {
		t.Fatal("the bar did not show its track")
	}
	x, y := bar.X+24, bar.Y+bar.H/2
	saveTransitionFrame(t, tt, "bar")
	if err := tt.Click("打开正在播放"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	saveTransitionFrame(t, tt, "open")
	tt.Key(0, ui.KeyEscape)
	for ms := range 1000 {
		tt.Advance(time.Millisecond)
		if a.npT > 0.05 {
			continue // The moving cover has not reached the bar yet.
		}
		img := tt.Image()
		scale := float32(img.Bounds().Dx()) / 1200
		r, g, b, _ := img.At(int(x*scale), int(y*scale)).RGBA()
		if max(r, g, b)-min(r, g, b) < 0x2000 {
			saveTransitionFrame(t, tt, "missing-cover")
			t.Fatalf("at %d ms after closing, the bar's cover was missing at (%v,%v): t=%v, from=%v, pixel=%x/%x/%x", ms+1, x, y, a.npT, a.npFrom, r, g, b)
		}
	}
}

// Reduced motion keeps opening and closing operable while the view fades in place.
func TestNowPlayingReducedMotionInput(t *testing.T) {
	a, tt := transitionApp(t, true)
	tt.Advance(time.Second)
	if !a.nowPlaying {
		t.Fatal("the bar did not open Now Playing with reduced motion")
	}
	if err := tt.Click("收起播放页"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(80 * time.Millisecond)
	if err := tt.Click("打开正在播放"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !a.nowPlaying {
		t.Fatal("the fading view blocked the bar's reopen click")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if a.nowPlaying {
		t.Fatal("Escape did not close Now Playing with reduced motion")
	}
}

// With NM_FRAMES set, saves the actual bar-to-page transition to inspect its cover and clipping.
func TestNowPlayingTransitionFrames(t *testing.T) {
	if os.Getenv("NM_FRAMES") == "" {
		t.Skip()
	}
	for _, scene := range []struct {
		name string
		pane int
		w, h int
	}{
		{"queue", paneQueue, 1200, 800},
		{"stage", paneStage, 1200, 800},
		{"wall", paneWall, 1200, 800},
		{"short", paneQueue, 860, 560},
	} {
		t.Run(scene.name, func(t *testing.T) {
			a := newTestApp()
			a.settings = defaultSettings()
			tr := qqmusic.Track{ID: 7, Name: "宝船", Album: qqmusic.Album{PicURL: "transition-frames"}, Duration: 200000}
			art := &artwork{bmp: solidBitmap(radixAmber(false, 9)), tint: radixAmber(false, 9), ready: artBackdrop}
			for _, size := range []int{120, 600} {
				a.art.art[qqmusic.Sized(tr.Album.PicURL, size)] = art
			}
			a.pl.Cue([]qqmusic.Track{tr})
			a.pl.SetLyrics(nil)
			a.npPane = scene.pane
			tt := ui.NewTester(a.view, float32(scene.w), float32(scene.h))
			if err := tt.Click("打开正在播放"); err != nil {
				t.Fatal(err)
			}
			for i, advance := range []time.Duration{80 * time.Millisecond, 100 * time.Millisecond, time.Second} {
				tt.Advance(advance)
				saveTransitionFrame(t, tt, scene.name+"-"+[]string{"opening-80ms", "opening-180ms", "opened"}[i])
			}
			tt.Key(0, ui.KeyEscape)
			for i, advance := range []time.Duration{80 * time.Millisecond, 100 * time.Millisecond, time.Second} {
				tt.Advance(advance)
				saveTransitionFrame(t, tt, scene.name+"-"+[]string{"closing-80ms", "closing-180ms", "closed"}[i])
			}
		})
	}
}

func saveTransitionFrame(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	dir := os.Getenv("NM_FRAMES")
	if dir == "" {
		return
	}
	f, err := os.Create(filepath.Join(dir, "transition-"+name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, tt.Image()); err != nil {
		t.Fatal(err)
	}
}

// Now Playing keeps its clock updating after it covers the player bar,
// without input or notifications from the player.
func TestNowPlayingTimesWithoutInput(t *testing.T) {
	for name, pane := range map[string]int{"lyrics": paneLyrics, "queue": paneQueue, "stage": paneStage, "wall": paneWall} {
		t.Run(name, func(t *testing.T) {
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.setProgressEffect(progressStandard)
			a.pl.Cue([]qqmusic.Track{{ID: 7, Name: "测试歌曲", Duration: 200000}})
			a.pl.SetLyrics(nil)
			out := audio.NewPlayer(&silence{})
			defer out.Close()
			out.Seek(10 * time.Second)
			a.pl.Attach(out)
			a.nowPlaying, a.npPane = true, pane
			tt := ui.NewTester(a.view, 1200, 800)
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Advance(2 * time.Second)
			_, barVisible := tt.Find("打开正在播放")
			if !a.npOpen || barVisible {
				t.Fatal("Now Playing did not cover the page")
			}
			for _, sec := range []int{11, 12, 13} {
				// Move only the audio clock, as playback does; do not force a
				// build through pl.Seek, pointer input, or Tester.Frame.
				out.Seek(time.Duration(sec) * time.Second)
				tt.Advance(1100 * time.Millisecond)
				elapsed := clock(time.Duration(sec) * time.Second)
				if pane == paneStage {
					elapsed += " / " + clock(200*time.Second)
				}
				if !tt.HasText(elapsed) {
					t.Fatalf("elapsed time did not update at %ds", sec)
				}
				if pane != paneStage && !tt.HasText("-"+clock(time.Duration(200-sec)*time.Second)) {
					t.Fatalf("remaining time did not update at %ds", sec)
				}
			}
		})
	}
}

// silence is a song of silence, to play without a stream.
type silence struct{ pos int64 }

func (s *silence) SampleRate() int           { return 48000 }
func (s *silence) Channels() int             { return 2 }
func (s *silence) Len() int64                { return 48000 * 200 }
func (s *silence) SetPosition(f int64) error { s.pos = f; return nil }
func (s *silence) Read(buf []float32) (int, error) {
	clear(buf)
	s.pos += int64(len(buf) / 2)
	return len(buf), nil
}

// Space pauses right after a click opened Now Playing: the button clicked
// has the focus then, and would take Space as another click.
func TestSpaceAfterOpeningNowPlaying(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	tr := qqmusic.Track{ID: 7, Name: "宝船", Artists: []qqmusic.Artist{{Name: "DOUDOU"}}, Duration: 200000}
	a.pl.Cue([]qqmusic.Track{tr})
	a.pl.SetLyrics(nil)
	out := audio.NewPlayer(&silence{})
	out.SetVolume(0)
	out.Play()
	a.pl.Attach(out)
	defer out.Close()

	tt := ui.NewTester(a.view, 1200, 800)
	if err := tt.Click("打开正在播放"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	tt.Frame()
	if !a.nowPlaying {
		t.Fatal("now playing did not open")
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if a.pl.Playing() {
		t.Error("Space did not pause")
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if !a.pl.Playing() {
		t.Error("Space did not play again")
	}
}

// Now Playing places its single-row header controls clear of platform window
// buttons across lyrics and stage panes.
func TestNowPlayingHeaderLayoutWithTitleBar(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.pl.Cue([]qqmusic.Track{{ID: 7, Name: "宝船", Duration: 200000}})
	a.pl.SetLyrics(nil)
	a.comments = commentState{track: 7, loaded: true, total: 15000}
	a.nowPlaying, a.npPane = true, paneLyrics

	tt := ui.NewTester(a.view, 1200, 800)
	tt.SetTitleBar(ui.TitleBar{Height: 46, Right: 138})
	tt.MoveTo(ui.Point{X: 600, Y: 400})
	tt.Advance(time.Second)
	tt.Frame()

	collapse, ok := tt.Find("收起播放页")
	if !ok {
		t.Fatal("missing collapse button")
	}
	lyricsTab, ok := tt.Find("歌词")
	if !ok {
		t.Fatal("missing 歌词 tab")
	}
	commentsTab, ok := tt.Find("评论 1.5万")
	if !ok {
		t.Fatal("missing comments tab")
	}
	sizeBtn, ok := tt.Find("歌词字号")
	if !ok {
		t.Fatal("missing 歌词字号 button")
	}
	if collapse.X+collapse.W > lyricsTab.X {
		t.Fatalf("collapse button %+v overlaps tabs starting at %+v", collapse, lyricsTab)
	}
	if sizeBtn.X <= commentsTab.X+commentsTab.W {
		t.Fatalf("Aa button %+v is not to the right of comments tab %+v", sizeBtn, commentsTab)
	}
	if sizeBtn.X+sizeBtn.W > 1200-138 {
		t.Fatalf("Aa button %+v overlaps Windows caption buttons", sizeBtn)
	}

	a.choosePane(paneStage)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()

	stageBtn, ok := tt.Find("律动效果")
	if !ok {
		t.Fatal("missing 律动效果 button")
	}
	if stageBtn.X <= commentsTab.X+commentsTab.W {
		t.Fatalf("stage button %+v is not to the right of comments tab %+v", stageBtn, commentsTab)
	}
	if stageBtn.X+stageBtn.W > 1200-138 {
		t.Fatalf("stage button %+v overlaps Windows caption buttons", stageBtn)
	}
}

// The card expansion curve reaches full-window coverage smoothly before the spring tail
// while always staying >= t so it never clips the flying cover, and clears npCovered
// immediately on pull-down or during reduced-motion fades.
func TestNowPlayingCardCoverProgressAndOcclusion(t *testing.T) {
	if got := npCardProgress(0); got != 0 {
		t.Fatalf("npCardProgress(0) = %v, want 0", got)
	}
	if got := npCardProgress(npCardFullProgress); got != 1 {
		t.Fatalf("npCardProgress(%v) = %v, want 1", npCardFullProgress, got)
	}
	if got := npCardProgress(1); got != 1 {
		t.Fatalf("npCardProgress(1) = %v, want 1", got)
	}
	var prev float32
	for i := 0; i <= 100; i++ {
		p := float32(i) / 100
		got := npCardProgress(p)
		if got < prev-1e-6 || got < p-1e-6 || got > 1 {
			t.Fatalf("npCardProgress(%v) = %v (prev=%v): must be monotonic in [t, 1]", p, got, prev)
		}
		prev = got
	}

	a := newTestApp()
	a.settings = defaultSettings()
	a.pl.Cue([]qqmusic.Track{{ID: 1, Name: "宝船", Duration: 200000}})
	a.pl.SetLyrics(nil)
	a.comments = commentState{track: 1, loaded: true}
	a.npPane = paneLyrics

	tt := ui.NewTester(a.view, 1200, 800)
	tt.SetDark(false) // light home page contrasts clearly with dark Now Playing corners
	tt.Frame()
	if err := tt.Click("打开正在播放"); err != nil {
		t.Fatal(err)
	}
	sawTail := false
	for range 32 {
		tt.Frame()
		if a.npT >= npCardFullProgress && a.npT < 1 {
			sawTail = true
			if !a.npCovered() {
				t.Fatalf("npCovered() = false at npT=%v", a.npT)
			}
			if a.npSettled() {
				t.Fatalf("npSettled() = true prematurely at npT=%v", a.npT)
			}
			img := tt.Image()
			for _, pt := range [][2]int{{2, 2}, {1197, 2}, {2, 797}, {1197, 797}} {
				r, g, b, _ := img.At(pt[0], pt[1]).RGBA()
				if (r+g+b)/3 >= 0x9000 {
					t.Fatalf("corner %v stayed light (%x/%x/%x) at npT=%v: card did not cover full window", pt, r, g, b, a.npT)
				}
			}
			break
		}
	}
	if !sawTail {
		t.Fatalf("expand did not pass through covered tail [%v, 1): final npT=%v", npCardFullProgress, a.npT)
	}

	// Pulling down must immediately release npCovered so the underlying page and scroll edges return.
	tt.Advance(time.Second)
	tt.Frame()
	if !a.npCovered() || !a.npSettled() {
		t.Fatalf("settled open state unexpected: covered=%v settled=%v", a.npCovered(), a.npSettled())
	}
	tt.Press(ui.Point{X: 450, Y: 300}, 0)
	tt.MoveTo(ui.Point{X: 450, Y: 360})
	tt.Frame()
	if a.npShift <= 0 || a.npCovered() {
		t.Fatalf("pulling down did not release npCovered: shift=%v covered=%v", a.npShift, a.npCovered())
	}
	// Rest before release so the short pull springs back rather than flicking closed.
	tt.Advance(300 * time.Millisecond)
	tt.Release(ui.Point{X: 450, Y: 360})
	tt.Advance(time.Second)
	tt.Frame()
	if !a.nowPlaying || !a.npCovered() {
		t.Fatalf("npCovered did not recover after short pull sprang back: open=%v shift=%v covered=%v", a.nowPlaying, a.npShift, a.npCovered())
	}

	// Reduced motion fades in place, so npCovered must wait until opacity reaches 1.
	a2, tt2 := transitionApp(t, true)
	tt2.Advance(80 * time.Millisecond)
	tt2.Frame()
	if a2.npT <= 0 || a2.npT >= 1 {
		t.Fatalf("expected mid-fade reduced-motion progress, got %v", a2.npT)
	}
	if a2.npCovered() {
		t.Fatalf("reduced-motion fade claimed npCovered at npT=%v", a2.npT)
	}
	tt2.Advance(time.Second)
	tt2.Frame()
	if !a2.npCovered() {
		t.Fatal("reduced-motion settled open did not set npCovered")
	}
}

type sceneClipOp struct {
	rect        ui.Rect
	radii       [4]float32
	transformed bool
	perspective bool
}

func probeClipAndImageKinds(t *testing.T) (pushClipKind, imageKind uint64) {
	t.Helper()
	probe := ui.NewTester(func() {
		bmp := solidBitmap(radixAmber(false, 9))
		ui.Box().Style(style.Width(40), style.Height(40), style.Radius(8), style.Overflow(style.Clip)).Children(func() {
			ui.Image(bmp).Style(style.Width(40), style.Height(40), style.Radius(8))
		})
	}, 60, 60)
	probe.Frame()
	ops := testerSceneOps(t, probe)
	foundClip, foundImg := false, false
	for i := range ops.Len() {
		op := ops.Index(i)
		kind := op.FieldByName("Kind").Uint()
		imgField := op.FieldByName("Image")
		if imgField.IsValid() && !imgField.IsNil() {
			imageKind = kind
			foundImg = true
			continue
		}
		radii := op.FieldByName("Radii")
		hasRadius := false
		for k := range 4 {
			if radii.Index(k).Float() > 0 {
				hasRadius = true
				break
			}
		}
		// OpFill has Color.A > 0 or Border > 0; our transparent clip box emits only OpPushClip with Radii > 0 and Color.A == 0.
		colA := op.FieldByName("Color").FieldByName("A").Uint()
		bv := op.FieldByName("Border")
		hasBorder := false
		for k := range 4 {
			if bv.Index(k).Float() > 0 {
				hasBorder = true
				break
			}
		}
		if hasRadius && colA == 0 && !hasBorder {
			pushClipKind = kind
			foundClip = true
		}
	}
	if !foundClip || !foundImg {
		t.Fatalf("failed to probe scene op kinds: foundClip=%v foundImg=%v", foundClip, foundImg)
	}
	return pushClipKind, imageKind
}

func testerSceneOps(t *testing.T, tt *ui.Tester) reflect.Value {
	t.Helper()
	h := reflect.ValueOf(tt).Elem().FieldByName("h")
	if !h.IsValid() || h.IsNil() {
		t.Fatal("tester host is nil")
	}
	last := h.Elem().FieldByName("last")
	if !last.IsValid() || last.IsNil() {
		t.Fatal("tester has no rendered scene")
	}
	ops := last.Elem().FieldByName("Ops")
	if !ops.IsValid() {
		t.Fatal("scene has no Ops field")
	}
	return ops
}

func inspectSceneOps(t *testing.T, tt *ui.Tester, pushClipKind, imageKind uint64) (roundedClips []sceneClipOp, perspectiveImages int) {
	t.Helper()
	ops := testerSceneOps(t, tt)
	for i := range ops.Len() {
		op := ops.Index(i)
		kind := op.FieldByName("Kind").Uint()
		tf := op.FieldByName("Transform")
		set := tf.FieldByName("Set").Bool()
		persp := set && (tf.FieldByName("G").Float() != 0 || tf.FieldByName("H").Float() != 0)
		if kind == imageKind && persp {
			perspectiveImages++
		}
		if kind != pushClipKind {
			continue
		}
		rv := op.FieldByName("Radii")
		radii := [4]float32{
			float32(rv.Index(0).Float()),
			float32(rv.Index(1).Float()),
			float32(rv.Index(2).Float()),
			float32(rv.Index(3).Float()),
		}
		if radii[0] > 0 || radii[1] > 0 || radii[2] > 0 || radii[3] > 0 {
			r := op.FieldByName("Rect")
			roundedClips = append(roundedClips, sceneClipOp{
				rect: ui.Rect{
					X: float32(r.FieldByName("X").Float()),
					Y: float32(r.FieldByName("Y").Float()),
					W: float32(r.FieldByName("W").Float()),
					H: float32(r.FieldByName("H").Float()),
				},
				radii:       radii,
				transformed: set,
				perspective: persp,
			})
		}
	}
	return roundedClips, perspectiveImages
}

// Removing inner Overflow(Clip) from the cover keeps rounded corners rendered by the image
// shader across both expand morphing and 3D perspective hover tilt without rounded OpPushClip
// operations (which trigger per-frame CPU ClipMask rasterization) or offscreen layers.
func TestNowPlayingCoverHover3DTiltRoundedAndZeroLayers(t *testing.T) {
	pushClipKind, imageKind := probeClipAndImageKinds(t)

	a := newTestApp()
	a.settings = defaultSettings()
	tr := qqmusic.Track{ID: 7, Name: "宝船", Album: qqmusic.Album{PicURL: "tilt-cover"}, Duration: 200000}
	art := &artwork{
		bmp:      solidBitmap(radixAmber(false, 9)),
		backdrop: solidBitmap(radixSage(true, 1)),
		tint:     radixSage(true, 1),
		ready:    artBackdrop,
	}
	for _, size := range []int{120, 600} {
		a.art.art[qqmusic.Sized(tr.Album.PicURL, size)] = art
	}
	a.pl.Cue([]qqmusic.Track{tr})
	a.pl.SetLyrics(nil)
	a.comments = commentState{track: tr.ID, loaded: true}
	a.npPane = paneQueue

	tt := ui.NewTester(a.view, 1200, 800)
	tt.SetScale(1.5)
	tt.Frame()
	if err := tt.Click("打开正在播放"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	tt.Frame()

	cover, ok := tt.Find("专辑封面")
	if !ok {
		t.Fatal("missing cover after Now Playing opened")
	}
	isAmber := func(c color.RGBA) bool { return int(c.R)-int(c.B) >= 60 }
	// Locate the actual drawn edges of the amber cover quad inside cover's bounds
	// (independent of paused 0.88x breathing scale, hover 1.02x scale, or 3D tilt),
	// intersect the straight top and left edges to find the exact projected corner,
	// and assert the edge midpoints are amber while 2px inside the projected corner is rounded off.
	checkActualImageRounded := func(stage string) {
		t.Helper()
		img := tt.Image()
		scale := float32(img.Bounds().Dx()) / 1200
		x0 := max(0, int(cover.X*scale)-12)
		y0 := max(0, int(cover.Y*scale)-12)
		x1 := min(img.Bounds().Dx()-1, int((cover.X+cover.W)*scale)+12)
		y1 := min(img.Bounds().Dy()-1, int((cover.Y+cover.H)*scale)+12)
		cx, cy := (x0+x1)/2, (y0+y1)/2
		if center := img.RGBAAt(cx, cy); !isAmber(center) {
			t.Fatalf("%s: cover center pixel %+v does not show amber artwork", stage, center)
		}
		firstAmberY := func(x int) int {
			for y := y0; y <= cy; y++ {
				if isAmber(img.RGBAAt(x, y)) {
					return y
				}
			}
			t.Fatalf("%s: no amber pixel found along vertical scan x=%d", stage, x)
			return 0
		}
		lastAmberY := func(x int) int {
			for y := y1; y >= cy; y-- {
				if isAmber(img.RGBAAt(x, y)) {
					return y
				}
			}
			t.Fatalf("%s: no amber pixel found along bottom vertical scan x=%d", stage, x)
			return 0
		}
		firstAmberX := func(y int) int {
			for x := x0; x <= cx; x++ {
				if isAmber(img.RGBAAt(x, y)) {
					return x
				}
			}
			t.Fatalf("%s: no amber pixel found along horizontal scan y=%d", stage, y)
			return 0
		}
		lastAmberX := func(y int) int {
			for x := x1; x >= cx; x-- {
				if isAmber(img.RGBAAt(x, y)) {
					return x
				}
			}
			t.Fatalf("%s: no amber pixel found along right horizontal scan y=%d", stage, y)
			return 0
		}
		leftMid, rightMid := firstAmberX(cy), lastAmberX(cy)
		topMid, botMid := firstAmberY(cx), lastAmberY(cx)
		drawnW, drawnH := rightMid-leftMid, botMid-topMid
		if float32(drawnW) < cover.W*scale*0.75 || float32(drawnH) < cover.H*scale*0.75 {
			t.Fatalf("%s: drawn amber cover %dx%d unexpectedly small for box %.0fx%.0f", stage, drawnW, drawnH, cover.W*scale, cover.H*scale)
		}
		// Sample two points well inside the straight top edge and left edge, then intersect them
		// to get the true unrounded top-left corner even under 3D perspective tilt.
		tx1, tx2 := leftMid+drawnW*35/100, leftMid+drawnW*65/100
		ty1, ty2 := float64(firstAmberY(tx1)), float64(firstAmberY(tx2))
		topSlope := (ty2 - ty1) / float64(tx2-tx1)

		ly1, ly2 := topMid+drawnH*35/100, topMid+drawnH*65/100
		lx1, lx2 := float64(firstAmberX(ly1)), float64(firstAmberX(ly2))
		leftSlope := (lx2 - lx1) / float64(ly2-ly1) // dx/dy

		// Solve y = ty1 + topSlope*(x - tx1) and x = lx1 + leftSlope*(y - ly1).
		denom := 1 - topSlope*leftSlope
		cornerY := (ty1 + topSlope*(lx1-leftSlope*float64(ly1)-float64(tx1))) / denom
		cornerX := lx1 + leftSlope*(cornerY-float64(ly1))

		// Verify edge midpoints just inside the image are amber (confirms real edges).
		if p := img.RGBAAt(cx, topMid+3); !isAmber(p) {
			t.Fatalf("%s: top edge interior pixel %+v is not amber", stage, p)
		}
		if p := img.RGBAAt(leftMid+3, cy); !isAmber(p) {
			t.Fatalf("%s: left edge interior pixel %+v is not amber", stage, p)
		}
		// 2px inward from the projected corner lies inside an unrounded quad,
		// but outside a 16dp (~21px) rounded corner arc (~6px diagonal inset).
		px, py := int(math.Round(cornerX+2)), int(math.Round(cornerY+2))
		if corner := img.RGBAAt(px, py); isAmber(corner) {
			t.Fatalf("%s: actual cover corner (%d,%d) near projected corner (%.1f,%.1f) leaked unrounded amber pixel %+v",
				stage, px, py, cornerX, cornerY, corner)
		}
		// Also verify bottom-right corner using the same straight-edge intersection.
		bx1, bx2 := leftMid+drawnW*35/100, leftMid+drawnW*65/100
		by1, by2 := float64(lastAmberY(bx1)), float64(lastAmberY(bx2))
		botSlope := (by2 - by1) / float64(bx2-bx1)
		ry1, ry2 := topMid+drawnH*35/100, topMid+drawnH*65/100
		rx1, rx2 := float64(lastAmberX(ry1)), float64(lastAmberX(ry2))
		rightSlope := (rx2 - rx1) / float64(ry2-ry1)
		denomBR := 1 - botSlope*rightSlope
		brY := (by1 + botSlope*(rx1-rightSlope*float64(ry1)-float64(bx1))) / denomBR
		brX := rx1 + rightSlope*(brY-float64(ry1))
		brPx, brPy := int(math.Round(brX-2)), int(math.Round(brY-2))
		if corner := img.RGBAAt(brPx, brPy); isAmber(corner) {
			t.Fatalf("%s: actual cover bottom-right corner (%d,%d) near projected (%.1f,%.1f) leaked unrounded amber pixel %+v",
				stage, brPx, brPy, brX, brY, corner)
		}
	}
	checkNoCoverRoundedClip := func(stage string) int {
		t.Helper()
		clips, perspImages := inspectSceneOps(t, tt, pushClipKind, imageKind)
		const scale float32 = 1.5
		cx0, cy0 := cover.X*scale, cover.Y*scale
		cx1, cy1 := (cover.X+cover.W)*scale, (cover.Y+cover.H)*scale
		for _, cl := range clips {
			// Any rounded OpPushClip overlapping the cover box (or carrying a 3D perspective transform)
			// would force CPU raster.ClipMask on every hover tilt frame.
			overlapsCover := cl.rect.X < cx1 && cl.rect.X+cl.rect.W > cx0 &&
				cl.rect.Y < cy1 && cl.rect.Y+cl.rect.H > cy0
			if cl.perspective || overlapsCover {
				t.Fatalf("%s: emitted rounded OpPushClip %+v for cover %+v (reintroduces CPU ClipMask)", stage, cl, cover)
			}
		}
		return perspImages
	}

	checkActualImageRounded("at rest")
	checkNoCoverRoundedClip("at rest")

	// Sweep pointer across the cover to drive RotateX / RotateY / Perspective(900) + glareShader.
	beforeLayers := tt.Stats().Layers
	beforeUntracked := len(tt.Untracked())
	beforeOwned := len(tt.OwnedWrites())
	beforeStatic := len(tt.StaticEffects())
	sawPerspectiveImage := false
	for _, pt := range []ui.Point{
		{X: cover.X + cover.W*0.18, Y: cover.Y + cover.H*0.18},
		{X: cover.X + cover.W*0.82, Y: cover.Y + cover.H*0.22},
		{X: cover.X + cover.W*0.78, Y: cover.Y + cover.H*0.80},
		{X: cover.X + cover.W*0.20, Y: cover.Y + cover.H*0.76},
	} {
		tt.MoveTo(pt)
		for range 4 {
			tt.Frame()
			if checkNoCoverRoundedClip("under 3D hover tilt") > 0 {
				sawPerspectiveImage = true
			}
		}
	}
	if !sawPerspectiveImage {
		t.Fatal("hover sweep never produced a 3D perspective-transformed cover image")
	}
	if added := tt.Stats().Layers - beforeLayers; added != 0 {
		t.Fatalf("3D cover hover created %d offscreen layers (want 0)", added)
	}
	checkActualImageRounded("under 3D hover tilt")
	if got := tt.Untracked()[beforeUntracked:]; len(got) > 0 {
		t.Fatalf("untracked reactive reads during cover hover: %v", got)
	}
	if got := tt.OwnedWrites()[beforeOwned:]; len(got) > 0 {
		t.Fatalf("owned writes during cover hover: %v", got)
	}
	if got := tt.StaticEffects()[beforeStatic:]; len(got) > 0 {
		t.Fatalf("static effects during cover hover: %v", got)
	}
}

package app

import (
	"fmt"
	"math"
	"runtime"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"lilt/internal/qqmusic"
)

func normalizeReleaseNotice(notice string) string {
	return strings.TrimSpace(strings.ReplaceAll(notice, "\r\n", "\n"))
}

func (a *app) albumMetaRow(al *qqmusic.AlbumProfile) {
	p := a.pal
	var meta string
	if al.PublishTime > 0 {
		meta = time.UnixMilli(al.PublishTime).Format("2006-01-02") + " · "
	}
	meta += fmt.Sprintf("%d 首", len(al.Songs))
	if len(al.Artists) > 0 {
		meta = " · " + meta
	}
	ui.RichText(func() {
		for i, artist := range al.Artists {
			if i > 0 {
				ui.Text(", ")
			}
			a.link(artist.Name, p.muted, p.text, route{page: pageArtist, id: artist.ID})
		}
		ui.Text(meta)
	}).Key("album-meta").Style(style.Shrink(1), style.MinWidth(0), style.FontSize(13), style.TextColor(p.muted))
}

func (a *app) releaseInfoButton(notice string) {
	c := ui.Current()
	switch runtime.GOOS {
	case "windows", "darwin", "linux":
	default:
		return
	}
	notice = normalizeReleaseNotice(notice)
	if notice == "" {
		return
	}
	p := a.pal
	b := albumIconButton("release-info", iconInfo, p.muted, "发行信息", 0)
	pinned := ui.NewSignal(false)
	open := a.readingPopover(b, nil, readingHoverDelay, false, pinned, func(panel ui.Element) {
		const textSize, leading, gutter, chrome = 13, 1.6, 12, 34
		font := func() style.Attr {
			return style.Of(style.Font(c.Theme().Font), style.FontSize(textSize), style.LineHeight(leading))
		}
		measure := ui.NewMemo(func() ui.Size {
			maxWidth := min(float32(480), max(64, c.Size().Get().Width-32))
			text := ui.ShapeText(notice, font(), maxWidth-chrome)
			return ui.Size{
				Width:  min(maxWidth, max(64, float32(math.Ceil(float64(text.Width)))+chrome+2)),
				Height: float32(math.Ceil(float64(text.Height))),
			}
		})
		a.styleReadingPopover(panel, func() float32 { return measure.Get().Width }).Label("发行信息详情")
		ui.ScrollView().Key("release-info-scroll").Style(style.Height(func() style.Length {
			height := min(measure.Get().Height, max(textSize*leading, min(float32(320), c.Size().Get().Height*0.45)-32))
			return style.Px(height)
		}), style.Padding(0, gutter, 0, 0)).Focusable().Label("发行信息内容").Children(func() {
			ui.Text(notice).Style(font(), style.TextColor(p.text)).Selectable()
		})
	})
	var touch bool
	b.OnPointer(func(e ui.PointerEvent) {
		switch e.Kind {
		case ui.PointerPress:
			touch = e.Pointer == ui.PointerTouch
		case ui.PointerCancel:
			touch = false
		}
	}).OnClick(func() {
		if touch && !b.FocusVisible() {
			keep := !pinned.Peek()
			pinned.Set(keep)
			open.Set(keep)
		} else {
			pinned.Set(false)
			open.Set(true)
		}
		touch = false
	})
}

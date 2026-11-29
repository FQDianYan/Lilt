package app

import (
	"math"
	"runtime"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

func normalizeReleaseNotice(notice string) string {
	return strings.TrimSpace(strings.ReplaceAll(notice, "\r\n", "\n"))
}

type releaseInfoHover struct {
	notice                    string
	font                      ui.Font
	maxWidth                  float32
	popupWidth                float32
	popupHeight               float32
	entered, left             time.Time
	open, keyboard, dismissed bool
	touchRelease, touchOpen   bool
}

func (a *app) releaseInfoButton(c *ui.Context, notice string) {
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
	b := albumIconButton(c.Key("release-info"), iconInfo, p.muted, "发行信息", 0)
	s := ui.Local(b, "hover", func() releaseInfoHover { return releaseInfoHover{} })
	if s.notice != notice {
		*s = releaseInfoHover{notice: notice}
	}
	b.HandleInput(func(ev ui.InputEvent) bool {
		if ev.Kind == ui.InputPointerUp && ev.Button == 0 {
			s.touchRelease = !ev.Canceled && ev.Pointer == ui.PointerTouch
		}
		return false
	})
	hovered, now := b.Hovered(), c.Now()
	if !hovered {
		s.entered, s.dismissed = time.Time{}, false
	} else if !s.open && !s.dismissed {
		if s.entered.IsZero() {
			s.entered = now
		}
		if wait := readingHoverDelay - now.Sub(s.entered); wait > 0 {
			c.After(wait)
		} else {
			s.open = true
		}
	}
	if b.Clicked() {
		keyboard := b.FocusVisible()
		tapped := s.touchRelease && !keyboard
		// A finger leaves no hover to keep the panel open after a tap.
		s.open = !tapped || !s.touchOpen
		s.keyboard, s.touchOpen = keyboard, tapped && s.open
		s.touchRelease, s.dismissed = false, !s.open && hovered
		s.left = time.Time{}
	}

	panel := ui.PopoverBase(c.Key("release-info-card"), b, &s.open, func(panel ui.Element) {
		w, h := c.Size()
		maxWidth := min(float32(480), max(float32(64), w-32))
		const size, leading, gutter, chrome = 13, 1.6, 12, 34
		font := ui.Font{Family: c.Theme().Font, Size: size, LineHeight: leading, Lang: c.Locale()}
		if s.font != font || s.maxWidth != maxWidth || s.popupWidth == 0 {
			textW, textH := ui.ShapeText(notice, font, maxWidth-chrome).Size()
			s.font, s.maxWidth = font, maxWidth
			s.popupWidth = min(maxWidth, max(float32(64), float32(math.Ceil(float64(textW)))+chrome+2))
			s.popupHeight = float32(math.Ceil(float64(textH)))
		}
		a.styleReadingPopover(panel, s.popupWidth).Label("发行信息详情")
		ui.Scroll(c.Key("release-info-scroll")).Height(min(s.popupHeight, max(size*leading, min(float32(320), h*0.45)-32))).
			Padding(0, gutter, 0, 0).Focusable().Label("发行信息内容").Children(func() {
			ui.Text(c, notice).FontSize(size).LineHeight(leading).TextColor(p.text).Selectable()
		})
	})
	if panel.Dismissed() {
		s.keyboard, s.touchOpen, s.dismissed, s.left = false, false, hovered, time.Time{}
		if panel.FocusWithin() && !panel.PressedOutside() {
			b.Focus()
		}
		return
	}
	// Keep a keyboard-opened panel readable while focus moves into it.
	if s.keyboard && (panel.PressedInside() || !b.Focused() && !panel.FocusWithin()) {
		s.keyboard = false
	}
	if hovered || panel.Hovered() || s.keyboard || s.touchOpen {
		s.left = time.Time{}
		return
	}
	if !s.open {
		return
	}
	if s.left.IsZero() {
		s.left = now
	}
	if wait := readingHoverGrace - now.Sub(s.left); wait > 0 {
		c.After(wait)
	} else {
		s.open = false
		c.Invalidate()
	}
}

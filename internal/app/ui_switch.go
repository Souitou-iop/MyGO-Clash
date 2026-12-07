package app

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// What a segmented control, a row of tabs or a change of state swaps in
// below it: the content of the new choice comes in from the side of the
// segment it came from as the old one slides away the other way, fading,
// and the room they take glides from the one height to the other. A
// change of state with no side to it (loading to loaded, empty to full)
// crossfades in place with a small rise.

const (
	paneDur      = 280 * time.Millisecond
	paneExitDur  = 120 * time.Millisecond
	paneShiftDIP = 20 // DIPs a pane slides by
)

// paneIn is how a pane comes in.
var paneIn = ui.Animation{Duration: paneDur, Delay: 80 * time.Millisecond, Ease: easeOut}

func readInt(v any) int {
	switch x := v.(type) {
	case nil:
		return 0
	case int:
		return x
	case *int:
		if x == nil {
			return 0
		}
		return *x
	case *ui.Signal[int]:
		return x.Get()
	case ui.Reader[int]:
		return x.Get()
	case func() int:
		return x()
	}
	return 0
}

// switchPane shows the index-th pane of a segmented control or tabs,
// built by fn into a column gap apart, flowing in its parent: a scroll, a
// dialog. Its height glides as the panes change.
func (m *mainUI) switchPane(key any, index any, gap float32, fn func()) ui.Element {
	return m.pane(key, func() any { return readInt(index) }, func() int { return readInt(index) }, true, false, gap, fn)
}

// swapPane is a switchPane for a change of state with no side to it, as
// loading to loaded or empty to full: the panes crossfade in place.
func (m *mainUI) swapPane(key any, state any, gap float32, fn func()) ui.Element {
	return m.pane(key, func() any { return readStr(state) }, func() int { return 0 }, false, false, gap, fn)
}

// switchFill is a switchPane that fills the rest of a column, as the
// tile of a page under its tabs; fn's children may Grow in it.
func (m *mainUI) switchFill(key any, index any, fn func()) ui.Element {
	return m.pane(key, func() any { return readInt(index) }, func() int { return readInt(index) }, true, true, 0, fn)
}

// swapFill is a swapPane that fills the rest of a column.
func (m *mainUI) swapFill(key any, state any, fn func()) ui.Element {
	return m.pane(key, func() any { return readStr(state) }, func() int { return 0 }, false, true, 0, fn)
}

func (m *mainUI) pane(key any, stateKey func() any, orderFn func() int, sided, fill bool, gap float32, fn func()) ui.Element {
	c := ui.Current()
	clip := ui.NewSignal(false)
	var host ui.Element
	if fill {
		host = ui.Box().Key(key).Style(
			s.Grow(1), s.Basis(0), s.MinHeight(0),
			s.When(clip, s.Overflow(s.Clip)),
		)
	} else {
		host = ui.Column().Key(key).Style(
			s.When(clip, s.Overflow(s.Clip)),
			ui.Animate(&ui.Transition{Height: true, Animation: ui.Animation{Duration: flipDur, Ease: easeStd}}),
		)
	}

	var (
		prevOrder = ui.Untrack(orderFn)
		curDir    float32 = 1
		havePrev  bool
		stopClip  func()
		mounted   bool
	)
	ui.OnCleanup(func() {
		if stopClip != nil {
			stopClip()
		}
	})
	ui.Watch(stateKey, func(_, _ any) {
		if !mounted {
			mounted = true
			return
		}
		if stopClip != nil {
			stopClip()
		}
		clip.Set(true)
		stopClip = c.After(paneIn.Delay+paneDur+40*time.Millisecond, func() {
			clip.Set(false)
		})
	})

	host.ChildExit(s.Dynamic(func() s.Attr {
		if !sided {
			return s.Opacity(0)
		}
		dx := paneShiftDIP * curDir
		if c.Direction() == ui.RightToLeft {
			dx = -dx
		}
		return s.Of(s.Opacity(0), s.X(-dx))
	}))

	host.Children(func() {
		ui.DynamicOn(stateKey, func(_ any) {
			cur := ui.Untrack(orderFn)
			if havePrev {
				curDir = 1
				if cur < prevOrder {
					curDir = -1
				}
			}
			prevOrder = cur
			havePrev = true

			var dx float32
			enterAttr := s.Enter(s.Opacity(0), s.Y(4))
			exitAttr := s.Exit(s.Opacity(0))
			if sided {
				dx = paneShiftDIP * curDir
				if ui.Untrack(func() ui.Direction { return c.Direction() }) == ui.RightToLeft {
					dx = -dx
				}
				enterAttr = s.Enter(s.Opacity(0), s.X(dx))
				exitAttr = s.Exit(s.Opacity(0), s.X(-dx))
			}
			// The old pane is quick to go, and the new waits a beat for it, so
			// that the two are seldom seen through each other.
			tr := ui.Animate(&ui.Transition{
				Animation:    paneIn,
				ExitDuration: paneExitDur,
				ExitEase:     ui.EaseOut,
				ExitDelay:    -1,
			})
			var pane ui.Element
			if fill {
				pane = ui.Column().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), enterAttr, exitAttr, tr)
			} else {
				pane = ui.Column().Style(s.Gap(gap), s.NoShrink(true), enterAttr, exitAttr, tr)
			}
			pane.Children(fn)
		})
	})
	return host
}

// badgeMotion is how a badge of state changes: its colors fade, its width
// glides to its new words, which crossfade, and it pops in and out.
var badgeMotion = s.Of(
	s.Enter(s.Opacity(0), s.Scale(0.8)),
	s.Exit(s.Opacity(0), s.Scale(0.8)),
	ui.Animate(&ui.Transition{
		Colors:    true,
		Width:     true,
		Opacity:   true,
		Pose:      true,
		Animation: ui.Animation{Duration: 220 * time.Millisecond, Ease: easeOut},
	}),
)

func (m *mainUI) badgeColors(tone string) (bg, fg s.Color) {
	p := m.palette()
	switch tone {
	case "success":
		return p.SuccessSoft, p.Success
	case "warning":
		return p.WarningSoft, p.Warning
	case "danger":
		return p.DangerSoft, p.Danger
	case "info":
		return p.AccentSoft, p.AccentFg
	default:
		return p.Surface3, p.Text2
	}
}

// stateBadge is a badge that says the state of something, which changes
// in place: a connection's, a service's. Use badge for those that do not
// change, as the rows of a list.
func (m *mainUI) stateBadge(key any, text any, tone any) ui.Element {
	bgFn := func() s.Color { bg, _ := m.badgeColors(readStr(tone)); return bg }
	fgFn := func() s.Color { _, fg := m.badgeColors(readStr(tone)); return fg }
	b := ui.Row().Key(key).Style(
		s.Height(20), s.Padding(0, 8), s.Radius(10),
		s.Background(bgFn),
		s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.Overflow(s.Clip),
		badgeMotion,
	)
	b.Children(func() {
		ui.Text(func() string { return readStr(text) }).Style(
			s.FontSize(11.5), s.FontWeight(600), s.SingleLine(true),
			s.TextColor(fgFn),
			ui.Animate(&ui.Transition{Colors: true, Animation: ui.Animation{Duration: 220 * time.Millisecond}}),
		).ContentTransition(ui.ContentTransition{})
	})
	return b
}

// iconSegments is a segmented control of icons: the selected one's card
// slides from the one before, as segmented's does, and the icons fade to
// their colors.
func (m *mainUI) iconSegments(key any, selected any, onSelect func(int), icons ...*ui.SVG) ui.Element {
	track := ui.Row().Key(key).Style(s.Gap(2), s.Padding(2), s.Radius(8), s.Background(m.cSurface3), s.NoShrink(true))
	thumb := segThumb{track.ID()}
	track.Children(func() {
		for i, icon := range icons {
			on := func() bool { return readInt(selected) == i }
			hot := ui.NewSignal(false)
			seg := ui.ButtonBase().Key(i).Style(
				s.Width(30), s.Height(26), s.Radius(6), s.Align(s.Center), s.Justify(s.Center),
				s.When(func() bool { return !on() }, s.Hover(s.Background(s.Palette.SurfaceHover))),
			)
			pressable(seg)
			seg.OnHover(hot.Set)
			seg.Children(func() {
				ui.Show(on, func() {
					ui.Box().Key("thumb").Style(
						s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
						s.Radius(6), s.Background(m.cCard),
						s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: s.RGBA(0, 0, 0, 0.12)}),
						ui.Animate(&ui.Transition{Animation: segSlide, Position: true, Size: true, Colors: true, Shadow: true, Match: thumb}),
					)
				})
				m.icon(icon, 14, func() s.Color {
					if on() {
						return s.Palette.Text
					}
					return s.Palette.TextMuted
				}, hot).Style(s.ZIndex(1))
			})
			seg.OnClick(func() {
				if readInt(selected) == i {
					return
				}
				if sig, ok := selected.(*ui.Signal[int]); ok {
					sig.Set(i)
				}
				if onSelect != nil {
					onSelect(i)
				}
			})
		}
	})
	return track
}

// busyMotion is how a control and the spinner standing in for it while
// it works turn into each other.
var busyMotion = s.Of(
	s.Enter(s.Opacity(0), s.Scale(0.6)),
	s.Exit(s.Opacity(0), s.Scale(0.6)),
	ui.Animate(&ui.Transition{
		Animation:    ui.Animation{Duration: 200 * time.Millisecond, Ease: easeOut},
		ExitDuration: 140 * time.Millisecond,
	}),
)

// busySwap shows what fn builds (a button, say), or a spinner in its
// place while busy: the two turn into each other where they stand, the
// room between them gliding, rather than the row jumping.
func (m *mainUI) busySwap(key any, busy any, fn func()) ui.Element {
	host := ui.Row().Key(key).Style(
		s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 220 * time.Millisecond, Ease: easeStd}, Width: true}),
	)
	host.Children(func() {
		ui.Show(func() bool { return readBool(busy) }, func() {
			ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), busyMotion).Children(func() { ui.Spinner() })
		}, func() {
			ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), busyMotion).Children(fn)
		})
	})
	return host
}

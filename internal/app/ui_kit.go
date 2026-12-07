package app

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mygo-clash/mygo-clash/internal/app/locales"
)

// The main window's own widgets, in the app's look.

func readStrFn(v any) func() string {
	return func() string { return readStr(v) }
}

func readColorFn(v any) func() style.Color {
	return func() style.Color { return readColor(v) }
}

func setVal[T any](s *ui.Signal[T]) func(T, T) {
	return func(v, _ T) { s.Set(v) }
}

// gutter gives a scroll container a strip of its own at its end, from
// DIPs wide, taken from the padding around it, for its scroll bar to lie
// in rather than over what scrolls; what scrolls keeps its width.
func gutter(e ui.Element, from float32) ui.Element {
	return e.Style(style.MarginEnd(-from), style.PaddingEnd(from))
}

// iconButton is a small button with an icon alone, named by its tip.
func (m *mainUI) iconButton(key any, icon *ui.SVG, tip any) ui.Element {
	hot := ui.NewSignal(false)
	tipFn := readStrFn(tip)
	b := ui.ButtonBase().Key(key).Style(
		style.Width(28), style.Height(28), style.Radius(8),
		style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true),
		style.Hover(style.Background(style.Palette.SurfaceHover)),
	).Label(tipFn)
	pressable(b)
	b.OnHover(hot.Set)
	b.Children(func() { m.icon(icon, 15, style.Palette.TextMuted, hot) })
	b.Tooltip(tipFn)
	return b
}

// spinButton is an iconButton that turns into a spinner while busy.
func (m *mainUI) spinButton(key any, icon *ui.SVG, tip any, busy any) ui.Element {
	hot := ui.NewSignal(false)
	busyFn := func() bool { return readBool(busy) }
	tipFn := readStrFn(tip)
	b := ui.ButtonBase().Key(key).Style(
		style.Width(28), style.Height(28), style.Radius(8),
		style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true),
		style.When(func() bool { return !busyFn() }, style.Hover(style.Background(style.Palette.SurfaceHover))),
	).Label(tipFn).Disabled(busyFn)
	pressable(b)
	b.OnHover(hot.Set)
	b.Children(func() {
		ui.Show(busyFn, func() {
			ui.Spinner()
		}, func() {
			m.icon(icon, 15, style.Palette.TextMuted, hot)
		})
	})
	b.Tooltip(tipFn)
	return b
}

// button is a button with a label, and an icon before it if given.
// variant is "" (plain), "primary", "ghost" or "danger".
func (m *mainUI) button(key any, label any, icon *ui.SVG, variant string) ui.Element {
	var bg, fg any
	var hoverBg style.Color
	hasHover := true
	switch variant {
	case "primary":
		bg, hoverBg, fg = style.Palette.Accent, style.Palette.AccentHover, style.Palette.AccentText
	case "ghost":
		bg, hoverBg, fg = style.Transparent, style.Palette.SurfaceHover, m.cText2
	case "danger":
		bg, fg = m.cDangerSoft, style.Palette.Danger
		hasHover = false
	default:
		bg, hoverBg, fg = m.cSurface3, style.Palette.SurfacePressed, style.Palette.Text
	}
	b := ui.ButtonBase().Key(key).Style(
		style.Direction(style.Horizontal), style.Height(30), style.Padding(0, 12),
		style.Gap(6), style.Radius(9), style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true),
		style.Background(readColorFn(bg)),
		style.When(hasHover, style.Hover(style.Background(hoverBg))),
	)
	pressable(b)
	var hot *ui.Signal[bool]
	if icon != nil {
		hot = ui.NewSignal(false)
		b.OnHover(hot.Set)
	}
	b.Children(func() {
		if icon != nil {
			m.icon(icon, 14, fg, hot)
		}
		ui.Text(readStrFn(label)).Style(style.FontSize(12.5), style.FontWeight(550), style.TextColor(readColorFn(fg)), style.SingleLine(true))
	})
	return b
}

// card is a tile with a title, the icon of what it is about, and its
// actions at the end of the title's line. Tiles stand apart by the gap
// between them, filled a step above the window, with no outline.
func (m *mainUI) card(key any, title any, icon *ui.SVG, actions, body func()) ui.Element {
	grow := m.fillCard
	card := ui.Column().Key(key).Style(
		style.Background(m.cCard), style.Radius(tileRadius),
		style.When(grow, style.Grow(1)),
	)
	card.Children(func() {
		ui.Row().Style(style.Height(46), style.PaddingStart(18), style.PaddingEnd(10), style.Gap(8), style.Align(style.Center), style.NoShrink(true)).Children(func() {
			if icon != nil {
				ui.Icon(icon).Style(style.FontSize(15), style.TextColor(style.Palette.TextMuted))
			}
			ui.Text(readStrFn(title)).Style(style.FontSize(13), style.FontWeight(600), style.TextColor(m.cText2), style.SingleLine(true), style.Grow(1))
			if actions != nil {
				actions()
			}
		})
		ui.Column().Style(style.Padding(2, 18, 18), style.Gap(12), style.Grow(1)).Children(body)
	})
	return card
}

// linkTo is a card's way to its page.
func (m *mainUI) linkTo(page, tab string, label any) {
	hot := ui.NewSignal(false)
	b := ui.ButtonBase().Key("to-"+page).Style(
		style.Direction(style.Horizontal), style.Height(26),
		style.PaddingStart(8), style.PaddingEnd(4), style.Gap(2), style.Radius(6),
		style.Align(style.Center), style.NoShrink(true),
		style.Hover(style.Background(style.Palette.SurfaceHover)),
	)
	pressable(b)
	b.OnHover(hot.Set)
	fg := func() style.Color {
		if hot.Get() {
			return style.Palette.Text
		}
		return style.Palette.TextMuted
	}
	b.Children(func() {
		ui.Text(readStrFn(label)).Style(style.FontSize(12), style.TextColor(fg), style.SingleLine(true))
		ui.Icon(icChevronRight).Style(style.FontSize(13), style.TextColor(fg))
	})
	b.OnClick(func() {
		m.goTo(page, tab)
	})
}

// lead is the first line of a card: what the card is about, in a word,
// what is under it, and something at its end.
func (m *mainUI) lead(title any, sub any, extra func()) {
	staticEmpty := false
	if s, ok := sub.(string); ok && s == "" {
		staticEmpty = true
	} else if sub == nil {
		staticEmpty = true
	}
	ui.Row().Style(style.Gap(10), style.Align(style.Center)).Children(func() {
		ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(2)).Children(func() {
			ui.Text(readStrFn(title)).Style(style.FontSize(16), style.FontWeight(650), style.SingleLine(true))
			if !staticEmpty {
				ui.Show(func() bool { return readStr(sub) != "" }, func() {
					ui.Text(readStrFn(sub)).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
				})
			}
		})
		if extra != nil {
			extra()
		}
	})
}

// kv is a list of names and their values, a line each.
func (m *mainUI) kv(rows func()) {
	ui.Column().Style(style.Gap(7)).Children(rows)
}

// kvRow is a line of kv whose value fn builds.
func (m *mainUI) kvRow(name any, fn func()) {
	ui.Row().Style(style.Gap(12), style.Align(style.Center), style.MinHeight(18)).Children(func() {
		ui.Text(readStrFn(name)).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted), style.SingleLine(true), style.NoShrink(true))
		ui.Spacer()
		fn()
	})
}

// kvText is a line of kv whose value is text.
func (m *mainUI) kvText(name any, value any) ui.Element {
	var v ui.Element
	m.kvRow(name, func() {
		v = ui.Text(readStrFn(value)).Style(style.FontSize(12.5), style.TextColor(m.cText2), style.SingleLine(true), style.FontFeatures("tnum")).ContentTransition(numRoll)
	})
	return v
}

// delayText shows a delay as the rest of the app does: untested (-1) as a
// dash, failed (0) as a timeout, and a spinner while it is measured.
func (m *mainUI) delayText(d any, loading any) {
	m.delayTextOf(d, loading, delayKindOf)
}

// siteDelayText is a site's delay, rated as sites are (siteKindOf).
func (m *mainUI) siteDelayText(d any, loading any) {
	m.delayTextOf(d, loading, siteKindOf)
}

func (m *mainUI) delayTextOf(d any, loading any, kindOf func(int) delayKind) {
	dFn := func() int { return readInt(d) }
	loadFn := func() bool { return readBool(loading) }
	box := ui.Row().Style(style.NoShrink(true), style.Align(style.Center))
	freshDelay(box, dFn, loadFn)
	box.Children(func() {
		ui.Show(loadFn, func() {
			ui.Spinner()
		}, func() {
			textFn := func() string {
				v := dFn()
				if v > 0 {
					return fmt.Sprintf("%d ms", v)
				}
				if v == 0 {
					return locales.CommonTimeout()
				}
				return "—"
			}
			colFn := func() style.Color {
				switch kindOf(dFn()) {
				case delayGood:
					return style.Palette.Success
				case delayOK:
					return style.Palette.Warning
				case delayBad:
					return style.Palette.Danger
				default:
					return m.cFaint()
				}
			}
			ui.Text(textFn).Style(style.FontSize(12), style.TextColor(colFn), style.FontFeatures("tnum"), style.SingleLine(true), style.NoShrink(true))
		})
	})
}

// badge is a short text in a pill, in the tone of what it says: success,
// warning, danger, or none.
func (m *mainUI) badge(text any, tone any) {
	bgFn := func() style.Color { bg, _ := m.badgeColors(readStr(tone)); return bg }
	fgFn := func() style.Color { _, fg := m.badgeColors(readStr(tone)); return fg }
	ui.Row().Style(style.Height(20), style.Padding(0, 8), style.Radius(10), style.Background(bgFn), style.Align(style.Center), style.NoShrink(true)).Children(func() {
		ui.Text(readStrFn(text)).Style(style.FontSize(11.5), style.FontWeight(600), style.TextColor(fgFn), style.SingleLine(true))
	})
}

// segmented is a row of segments choosing one.
func (m *mainUI) segmented(key any, selected any, onSelect func(int), labels ...any) ui.Element {
	return m.segmentedBase(key, selected, false, onSelect, labels...)
}

// segmentedFill is a segmented control stretched across its container with
// segments of equal width.
func (m *mainUI) segmentedFill(key any, selected any, onSelect func(int), labels ...any) ui.Element {
	return m.segmentedBase(key, selected, true, onSelect, labels...)
}

func (m *mainUI) segmentedBase(key any, selected any, fill bool, onSelect func(int), labels ...any) ui.Element {
	track := ui.Row().Key(key).Style(
		style.Gap(2), style.Padding(2), style.Radius(8), style.Background(m.cSurface3), style.NoShrink(true),
		style.When(fill, style.Width(style.Fill)),
	)
	thumb := segThumb{track.ID()}
	track.Children(func() {
		for i, label := range labels {
			on := func() bool { return readInt(selected) == i }
			seg := ui.ButtonBase().Key(i).Style(
				style.Height(26), style.Padding(0, 12), style.Radius(6), style.Align(style.Center), style.Justify(style.Center),
				style.When(fill, style.Grow(1), style.Basis(0)),
				style.When(func() bool { return !on() }, style.Hover(style.Background(style.Palette.SurfaceHover))),
				hoverFade,
			)
			seg.Children(func() {
				// The selected segment's card slides from the one before.
				ui.Show(on, func() {
					ui.Box().Key("thumb").Style(
						style.Position(style.Absolute), style.Left(0), style.Top(0), style.Right(0), style.Bottom(0),
						style.Radius(6), style.Background(m.cCard),
						style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: style.RGBA(0, 0, 0, 0.12)}),
						ui.Animate(&ui.Transition{Animation: segSlide, Position: true, Size: true, Colors: true, Shadow: true, Match: thumb}),
					)
				})
				col := func() style.Color {
					if on() {
						return style.Palette.Text
					}
					return style.Palette.TextMuted
				}
				ui.Text(readStrFn(label)).Style(
					style.FontSize(12.5), style.SingleLine(true), style.ZIndex(1),
					style.When(on, style.FontWeight(600)),
					style.TextColor(col),
					ui.Animate(&ui.Transition{Colors: true, Animation: ui.Animation{Duration: 200 * time.Millisecond}}),
				)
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

// empty fills a page or a card that has nothing to show.
func (m *mainUI) empty(title any, body func()) {
	ui.Column().Style(style.Grow(1), style.Align(style.Center), style.Justify(style.Center), style.Gap(10), style.Padding(24)).Children(func() {
		ui.Text(readStrFn(title)).Style(style.FontSize(13), style.TextColor(style.Palette.TextMuted), style.TextAlign(style.Center))
		if body != nil {
			body()
		}
	})
}

// errorLine is the last line of a card, what went wrong.
func (m *mainUI) errorLine(msg any) {
	msgFn := readStrFn(msg)
	ui.Row().Style(style.Padding(6, 9), style.Radius(6), style.Background(m.cDangerSoft), noticeIn).Children(func() {
		ui.Text(msgFn).Style(style.FontSize(12), style.TextColor(style.Palette.Danger), style.SingleLine(true)).Tooltip(msgFn)
	})
}

// trafficGraph draws the last n seconds of the traffic: the download as
// an area in the accent, the upload as a line of what goes up. It slides
// between samples rather than stepping.
func (m *mainUI) trafficGraph(n int, height float32, minimal bool) ui.Element {
	c := ui.Current()
	m.ensure()
	box := ui.Box().Style(
		style.When(height > 0, style.Height(height)),
		style.When(height == 0, style.Grow(1), style.MinHeight(60)),
	)
	ui.Effect(func() {
		_ = m.trafficVer.Get()
		_ = c.Theme()
		box.Repaint()
	})
	return box.Draw(func(pt *ui.Painter, r ui.Rect) {
		p := m.palPeek()
		if len(m.up) < n || len(m.down) < n || n < 3 {
			return
		}
		up, down := m.up[len(m.up)-n:], m.down[len(m.down)-n:]
		var peak int64 = 1024
		for i := range up {
			peak = max(peak, up[i], down[i])
		}
		// The newest sample comes in from the right over a second.
		frac := float32(pt.Now().Sub(m.sampleAt).Seconds())
		if frac < 1 && frac >= 0 {
			pt.AnimationFrame()
		} else {
			frac = 1
		}
		step := r.W / float32(n-2)
		at := func(v []int64, i int) (float32, float32) {
			return r.X + (float32(i)-frac)*step, r.Y + r.H - 1 - (r.H-3)*float32(v[i])/float32(peak)
		}
		pt.Clip(r, 0, func() {
			if !minimal {
				for i := 1; i < 4; i++ {
					y := r.Y + r.H*float32(i)/4
					pt.Line(r.X, y, r.X+r.W, y, 1, pt.Theme().Resolve(style.Palette.Border).Alpha(0.6))
				}
			}
			line := func(v []int64, col style.Color, fill bool) {
				var path, area ui.Path
				for i := range v {
					x, y := at(v, i)
					if i == 0 {
						path.MoveTo(x, y)
						area.MoveTo(x, r.Y+r.H).LineTo(x, y)
						continue
					}
					px, py := at(v, i-1)
					mx := (px + x) / 2
					path.CubeTo(mx, py, mx, y, x, y)
					area.CubeTo(mx, py, mx, y, x, y)
				}
				if fill {
					lx, _ := at(v, len(v)-1)
					area.LineTo(lx, r.Y+r.H).Close()
					pt.FillPath(&area, col.Alpha(0.14))
				}
				pt.StrokePath(&path, 1.5, col)
			}
			line(down, pt.Theme().Resolve(style.Palette.Accent), true)
			line(up, p.Accent2, false)
		})
	})
}

// segThumb is the identity of a segmented control's selected card, which
// slides from segment to segment.
type segThumb struct{ track any }

var segSlide = ui.Animation{Duration: 260 * time.Millisecond, Ease: ui.CubicBezier(0.3, 0.7, 0.3, 1)}

// tabs is a row of tabs setting selected, the soft fill behind the
// selected one sliding from the one before.
func (m *mainUI) tabs(key any, selected any, onSelect func(int), labels ...any) ui.Element {
	row := ui.Row().Key(key).Style(style.Gap(2), style.NoShrink(true))
	line := segThumb{row.ID()}
	row.Children(func() {
		for i, label := range labels {
			on := func() bool { return readInt(selected) == i }
			hot := ui.NewSignal(false)
			labelFn := readStrFn(label)
			b := ui.ButtonBase().Key(i).Style(
				style.Padding(6, 12), style.Radius(9), style.Align(style.Center),
				style.When(func() bool { return !on() }, style.Hover(style.Background(style.Palette.SurfaceHover.Alpha(0.6)))),
				hoverFade,
			).Label(labelFn)
			b.OnHover(hot.Set)
			b.Children(func() {
				ui.Show(on, func() {
					ui.Box().Key("line").Style(
						style.Position(style.Absolute), style.Left(0), style.Right(0), style.Top(0), style.Bottom(0),
						style.Radius(9), style.Background(m.cSurface3),
						ui.Animate(&ui.Transition{Animation: segSlide, Position: true, Size: true, Colors: true, Shadow: true, Match: line}),
					)
				})
				col := func() style.Color {
					if on() {
						return style.Palette.Text
					}
					if hot.Get() {
						return m.cText2()
					}
					return style.Palette.TextMuted
				}
				ui.Text(labelFn).Style(
					style.FontSize(13.5), style.SingleLine(true), style.ZIndex(1),
					style.When(on, style.FontWeight(600)),
					style.TextColor(col),
					ui.Animate(&ui.Transition{Colors: true, Animation: ui.Animation{Duration: 200 * time.Millisecond}}),
				)
			})
			b.OnClick(func() {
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
	return row
}

// formWidth is the widest a column of settings grows: rows wider than
// this put a label and its control too far apart to read as one.
const formWidth = 860

// formColumn is a column of settings, as wide as the page up to formWidth
// and centred in it, so that a wide or full-screen window does not leave
// it against one side with the rest of the page empty.
func formColumn() ui.Element {
	return ui.Column().Style(style.Gap(20), style.MaxWidth(formWidth), style.Width(style.Fill), style.AlignSelf(style.Center))
}

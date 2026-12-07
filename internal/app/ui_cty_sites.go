package app

import (
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mygo-clash/mygo-clash/internal/tools"
)

// The connectivity page's site cards, and 常用's grid, whose cards the
// pointer drags to another place.

// siteCardH is a site card's height: its name's line and its bars.
const siteCardH = 82

// siteCard fills box with a site: its logo and name, the dot of its
// service check where it has one, its star while the pointer is over it,
// its delay, and a bar each round.
func (m *mainUI) siteCard(st tools.Site, slowest any, box ui.Element) {
	s := m.cty.ensure()
	hot := ui.NewSignal(false)
	box.Style(style.Padding(12), style.Gap(10), style.Radius(tileRadius), style.Background(m.cCard))
	box.Tooltip(st.URL)
	box.OnHover(hot.Set)
	roundsFn := func() []int {
		_ = m.ctyRoundsVer()
		return s.rounds[st.ID]
	}
	starShow := ui.AnimateTo(func() float32 { return b2f(hot.Get()) }, ui.Animation{Duration: 120 * time.Millisecond})
	box.Children(func() {
		ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
			m.logo(st.ID, st.Name, 22)
			ui.Text(st.Name).Style(style.FontSize(13), style.FontWeight(550), style.SingleLine(true), style.Grow(1), style.Basis(0))
			m.siteUnlockDot(st.ID)
			ui.Box().Key("star-slot").Style(style.NoShrink(true), style.Opacity(starShow.Get)).Children(func() {
				m.starButton(st.ID, 22)
			})
			m.siteDelay(roundsFn)
		})
		m.siteBars(roundsFn, slowest, 26)
	})
}

// siteUnlockDot is the result of the service check of a site, a dot of
// its color, its words in its tip; nothing for a site with no check.
func (m *mainUI) siteUnlockDot(site string) {
	s := m.cty.ensure()
	find := func() (tools.Unlock, unlockResult, bool) {
		_ = m.ctyUnlocksVer()
		for _, u := range s.unlocks {
			if u.Site != site {
				continue
			}
			r, ok := s.results[u.ID]
			if !ok || s.checking[u.ID] {
				return tools.Unlock{}, unlockResult{}, false
			}
			return u, r, true
		}
		return tools.Unlock{}, unlockResult{}, false
	}
	ui.Show(func() bool {
		_, _, ok := find()
		return ok
	}, func() {
		u := ui.Untrack(func() tools.Unlock { u, _, _ := find(); return u })
		colFn := func() style.Color {
			p := m.palette()
			_, r, ok := find()
			if !ok {
				return p.BorderStrong
			}
			switch r.Status {
			case "yes":
				return p.Success
			case "partial":
				return p.Warning
			case "no":
				return p.Danger
			}
			return p.BorderStrong
		}
		tipFn := func() string {
			cu, r, ok := find()
			if !ok {
				return ""
			}
			tip := m.unlockName(cu) + " · " + m.T("unlock."+r.Status)
			if d := unlockDetailText(r.Detail); d != "" {
				tip += " · " + d
			}
			if r.Region != "" && m.reveal() {
				tip += " · " + r.Region
			}
			return tip
		}
		ui.Box().Key("unlock-" + u.ID).Style(style.Width(7), style.Height(7), style.Radius(4), style.Background(colFn), style.NoShrink(true), checkIn).Tooltip(tipFn)
	})
}

// favoriteGrid lays out 常用's cards in slots, each gliding to its own on
// a spring. A card dragged (as soon as it moves, or once held) lifts and
// follows the pointer, the cards it passes making way, a slot along; let
// go, it springs into the slot it is over and the order is kept.
func (m *mainUI) favoriteGrid(ofFn func() []tools.Site, card func(tools.Site, ui.Element)) {
	c := ui.Current()
	s := m.cty.ensure()
	const gap, least = 12, 180
	wrap := ui.Box().Key("fav-grid")
	wrapSize := wrap.Size()
	metrics := func() (w float32, n, cols, rows int, cellW float32) {
		n = len(ofFn())
		w = wrapSize.Get().Width
		cols = max(1, int((w+gap)/(least+gap)))
		rows = (n + cols - 1) / cols
		if w > 0 {
			cellW = (w - float32(cols-1)*gap) / float32(cols)
		}
		return
	}
	wrap.Style(style.Height(func() float32 {
		_, _, _, rows, _ := metrics()
		if rows == 0 {
			return 0
		}
		return float32(rows)*(siteCardH+gap) - gap
	}))
	slot := func(i int, cellW float32, cols int) (float32, float32) {
		return float32(i%cols) * (cellW + gap), float32(i/cols) * (siteCardH + gap)
	}
	target := func(n, cols, rows int, cellW float32) int {
		if cellW <= 0 || n == 0 {
			return 0
		}
		from := s.favFromSig.Get()
		drag := s.favDragSig.Get()
		x, y := slot(from, cellW, cols)
		col := int(math.Floor(float64((x + drag.X + cellW/2) / (cellW + gap))))
		row := int(math.Floor(float64((y + drag.Y + siteCardH/2) / (siteCardH + gap))))
		col, row = max(0, min(cols-1, col)), max(0, min(rows-1, row))
		return min(n-1, row*cols+col)
	}
	liftedFn := func() bool { return s.favPressSig.Get() != "" && s.favLiftSig.Get() }

	wrap.Children(func() {
		ui.Show(func() bool {
			w, _, _, _, _ := metrics()
			return w > 0
		}, func() {
			ui.For(ofFn, func(st tools.Site) string { return st.ID }, func(st tools.Site) {
				idxFn := func() int {
					items := ofFn()
					return slices.IndexFunc(items, func(x tools.Site) bool { return x.ID == st.ID })
				}
				mineFn := func() bool { return s.favPressSig.Get() == st.ID }
				draggedFn := func() bool { return mineFn() && s.favLiftSig.Get() }
				posFor := func() (x, y float32, jump bool) {
					_, n, cols, rows, cellW := metrics()
					i := idxFn()
					if i < 0 || cellW <= 0 {
						return 0, 0, false
					}
					if draggedFn() {
						sx, sy := slot(i, cellW, cols)
						drag := s.favDragSig.Get()
						maxX, maxY := float32(cols-1)*(cellW+gap), float32(rows-1)*(siteCardH+gap)
						return rubberBand(sx+drag.X, 0, maxX), rubberBand(sy+drag.Y, 0, maxY), true
					}
					at := i
					if liftedFn() && !mineFn() {
						from, to := s.favFromSig.Get(), target(n, cols, rows, cellW)
						switch {
						case from < i && i <= to:
							at--
						case to <= i && i < from:
							at++
						}
					}
					tx, ty := slot(at, cellW, cols)
					return tx, ty, false
				}
				type xyState struct {
					x, y float32
					jump bool
				}
				initXY := ui.Untrack(func() xyState {
					x, y, jump := posFor()
					return xyState{x: x, y: y, jump: jump}
				})
				xAnim := ui.NewAnimated(initXY.x, ui.Animation{Spring: regionMakeWay})
				yAnim := ui.NewAnimated(initXY.y, ui.Animation{Spring: regionMakeWay})
				wasDrag := false
				ui.Watch(func() xyState {
					x, y, jump := posFor()
					return xyState{x: x, y: y, jump: jump}
				}, func(st, _ xyState) {
					if st.jump {
						wasDrag = true
						xAnim.Jump(st.x)
						yAnim.Jump(st.y)
						return
					}
					sp := regionMakeWay
					if wasDrag {
						wasDrag = false
						sp = regionSettle
					}
					xAnim.Animate(st.x, ui.Animation{Spring: sp})
					yAnim.Animate(st.y, ui.Animation{Spring: sp})
				})
				upAnim := ui.Spring(func() float32 { return b2f(draggedFn()) }, regionLiftSpring)
				cursorFn := func() style.CursorShape {
					if draggedFn() {
						return style.CursorGrabbing
					}
					return style.CursorGrab
				}

				box := ui.Column().Key(st.ID).Style(
					style.Position(style.Absolute),
					style.Width(func() float32 { _, _, _, _, cw := metrics(); return cw }),
					style.Height(siteCardH),
					style.Left(xAnim.Get),
					style.Top(yAnim.Get),
					style.Scale(func() float32 { return 1 + 0.03*upAnim.Get() }),
					style.ZIndex(func() int {
						if upAnim.Get() > 0.001 {
							return 10
						}
						return 0
					}),
					style.Shadow(func() style.BoxShadow {
						up := upAnim.Get()
						if up <= 0.001 {
							return style.BoxShadow{}
						}
						return style.BoxShadow{X: 0, Y: 6 * up, Blur: 18 * up, Color: style.RGBA(0, 0, 0, 0.22*up)}
					}),
					style.Cursor(cursorFn),
				)
				box.OnPointer(func(ev ui.PointerEvent) {
					switch ev.Kind {
					case ui.PointerPress:
						if ev.Button != 0 {
							return
						}
						if s.favHoldStop != nil {
							s.favHoldStop()
							s.favHoldStop = nil
						}
						idx := slices.IndexFunc(ofFn(), func(x tools.Site) bool { return x.ID == st.ID })
						s.favAnchorWin = ev.Window
						s.favPress = st.ID
						s.favFrom = idx
						s.favDrag = ui.Point{}
						s.favLift = false
						s.favPressSig.Set(st.ID)
						s.favFromSig.Set(idx)
						s.favDragSig.Set(ui.Point{})
						s.favLiftSig.Set(false)
						s.favHoldStop = c.After(regionHold, func() {
							if s.favPressSig.Peek() == st.ID && !s.favLiftSig.Peek() {
								s.favLift = true
								s.favLiftSig.Set(true)
							}
						})
					case ui.PointerMove:
						if s.favPressSig.Peek() != st.ID {
							return
						}
						drag := ui.Point{X: ev.Window.X - s.favAnchorWin.X, Y: ev.Window.Y - s.favAnchorWin.Y}
						s.favDrag = drag
						s.favDragSig.Set(drag)
						if !s.favLiftSig.Peek() && math.Hypot(float64(drag.X), float64(drag.Y)) >= 4 {
							if s.favHoldStop != nil {
								s.favHoldStop()
								s.favHoldStop = nil
							}
							s.favLift = true
							s.favLiftSig.Set(true)
						}
					case ui.PointerRelease, ui.PointerCancel:
						if s.favHoldStop != nil {
							s.favHoldStop()
							s.favHoldStop = nil
						}
						if s.favPressSig.Peek() == st.ID {
							dragged := s.favLiftSig.Peek()
							from := s.favFromSig.Peek()
							_, n, cols, rows, cellW := metrics()
							to := target(n, cols, rows, cellW)
							s.favPress, s.favLift, s.favDrag = "", false, ui.Point{}
							s.favPressSig.Set("")
							s.favLiftSig.Set(false)
							s.favDragSig.Set(ui.Point{})
							if dragged {
								m.moveFavorite(from, to)
							}
						}
					}
				})
				card(st, box)
			})
		})
	})
}

// lazyCards are the cards of a grid at most this many are built whole; of a
// larger one, a screenful and a margin are, the rest being plates. A
// category of 248 sites builds ten times the elements of one of 30, every
// frame its sites are tested or it is scrolled, which most are out of view
// for.
const lazyCards = 48

// lazyMargin is how many cards beyond those in view a large grid builds
// whole, which a scroll shows before the frame after it builds them.
const lazyMargin = 18

// siteGrid is the sites of a category as cards in a grid. A large one
// builds the cards in view, as the frame before had them, and a margin of
// them; any other is a plate, a card's box and color, which the frame after
// it comes into view builds whole.
func (m *mainUI) siteGrid(key any, n int, id func(i int) any, card func(i int, box ui.Element)) {
	idxs := make([]int, n)
	for i := range n {
		idxs[i] = i
	}
	if n <= lazyCards {
		cardGridItems(m, key, 180, idxs, id, func(i int) { card(i, ui.Column().Style(style.Grow(1))) })
		return
	}
	flipGrid(m, key, 12, func(w float32) int { return int((w + 12) / (180 + 12)) }, gridReflowOut, idxs, id, func(i int, box ui.Element) {
		shown := box.InView(ui.InViewOptions{Margin: style.Edges{Top: 600, Bottom: 600}})
		box.Children(func() {
			ui.Show(shown.Get, func() {
				card(i, ui.Column().Style(style.Grow(1)))
			}, func() {
				ui.Box().Style(style.Grow(1), style.Height(siteCardH), style.Radius(tileRadius), style.Background(m.cCard))
			})
		})
	})
}

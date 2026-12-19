package app

import (
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mygo-clash/mygo-clash/internal/app/locales"
)

// The motion of the main window, as the pages had it: the curves, a press
// that gives under the pointer, dialogs that pop in and out, panels that
// fold, and delays that land.

var (
	// easeStd folds, reflows and slides: panels, the sidebar, a group's
	// chevron.
	easeStd = ui.CubicBezier(0.3, 0.7, 0.2, 1)
	// easeOut brings things in: a page rising, a dialog popping, a delay
	// landing.
	easeOut = ui.CubicBezier(0.2, 0.8, 0.3, 1)
	// easeBack overshoots a little: a bar growing, a node picked.
	easeBack = ui.CubicBezier(0.2, 0.8, 0.3, 1.2)

	// pressSpring scales a button pressed and let go.
	pressSpring = ui.Animation{Spring: ui.SpringOptions{Stiffness: 600, Damping: 32}}

	// hoverFade fades the colors and shadows of what the pointer is over,
	// and nothing else, so that a button does not drift as the layout moves.
	hoverFade = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 120 * time.Millisecond}, Colors: true, Shadow: true})

	// pressableAttr gives an interactive element hover/color fades and press give.
	pressableAttr = style.Of(
		style.Pressed(style.Scale(0.97)),
		ui.Animate(&ui.Transition{Animation: pressSpring, Colors: true, Shadow: true, Pose: true}),
	)

	// pageIn rises a page in as it comes.
	pageIn = style.Of(
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: easeOut}, Colors: true, Pose: true}),
		style.Enter(style.Opacity(0), style.Y(6)),
	)

	// labelIn fades a label in as the sidebar opens, once it has room for it.
	labelIn = style.Of(
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Delay: 100 * time.Millisecond}, Colors: true, Opacity: true}),
		style.Enter(style.Opacity(0)),
	)

	// tabIn rises a settings tab in: its scroll, which each tab has anew.
	tabIn = style.Of(
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond}, Colors: true, Pose: true}),
		style.Enter(style.Opacity(0), style.Y(4)),
	)

	// reflow glides the cards of a grid to their places, and grows the new ones in.
	reflow = reflowAttr(true, 0.97, 0, 0)

	// gridReflow, gridReflowOut, and gridNodeMotion keep enter/exit and color
	// transitions for grids whose card movement and height are driven by gridFlip
	// so window-resize glides also animate while resizing.
	gridReflow     = reflowAttr(false, 0.97, 0, 0)
	gridReflowOut  = reflowAttr(false, 0.97, 0.96, 180*time.Millisecond)
	gridNodeMotion = reflowAttr(false, 0.94, 0.94, 160*time.Millisecond)

	// numRoll rolls the digits of a number that change.
	numRoll = ui.ContentTransition{Numeric: true}

	// noticeIn grows a notice in where it shows, and folds it away as it goes.
	noticeIn = style.Of(
		ui.Animate(&ui.Transition{Colors: true, Pose: true, Animation: ui.Animation{Duration: 220 * time.Millisecond, Ease: easeStd}}),
		style.Enter(style.Opacity(0), style.Collapse(true)),
		style.Exit(style.Opacity(0), style.Collapse(true)),
	)

	// checkIn pops a check mark in as its item is chosen.
	checkIn = style.Of(
		ui.Animate(&ui.Transition{Animation: ui.Animation{Spring: ui.SpringOptions{Duration: 350 * time.Millisecond, Bounce: 0.35}}}),
		style.Enter(style.Opacity(0), style.Scale(0.4)),
		style.Exit(style.Opacity(0), style.Scale(0.4)),
	)

	// revealIn brings content in as it arrives in place of its skeleton.
	revealIn = style.Of(
		ui.Animate(&ui.Transition{Colors: true, Pose: true, Animation: ui.Animation{Duration: 300 * time.Millisecond}, ExitDuration: 150 * time.Millisecond}),
		style.Enter(style.Opacity(0), style.Y(3)),
		style.Exit(style.Opacity(0)),
	)

	// unveil brings a flag in and out as the values beside it show and hide.
	unveil = style.Of(
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 240 * time.Millisecond, Ease: easeOut}}),
		style.Enter(style.Opacity(0), style.Scale(0.6), style.Collapse(true)),
		style.Exit(style.Opacity(0), style.Scale(0.6), style.Collapse(true)),
	)

	// flagFadeAttr fades a masked flag's picture in and out over its block.
	flagFadeAttr = style.Of(
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 220 * time.Millisecond, Ease: easeOut}}),
		style.Enter(style.Opacity(0), style.Scale(0.8)),
		style.Exit(style.Opacity(0), style.Scale(0.8)),
	)

	// collapseAttr folds a panel in and out smoothly along its parent's axis.
	collapseAttr = style.Of(
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: collapseDur, Ease: easeStd}}),
		style.Enter(style.Opacity(0), style.Collapse(true)),
		style.Exit(style.Opacity(0), style.Collapse(true)),
	)

	// listRow is how a row of a short list comes and goes as it is filtered or changes.
	listRow = style.Of(
		ui.Animate(&ui.Transition{Position: true, Colors: true, Animation: ui.Animation{Duration: 240 * time.Millisecond, Ease: easeStd}, ExitDuration: 200 * time.Millisecond}),
		style.Enter(style.Opacity(0), style.Collapse(true)),
		style.Exit(style.Opacity(0), style.Collapse(true)),
	)
)

// pressable gives b the feel of a button: its colors fade as the pointer
// comes and goes, and it gives under a press.
func pressable(b ui.Element) ui.Element {
	return b.Style(pressableAttr)
}

// enterPose poses e at from on mount and animates it to its resting pose.
func enterPose(e ui.Element, from style.Transform, a ui.Animation) {
	c := ui.Current()
	if ui.Untrack(func() bool { return c.Preferences().ReduceMotion }) {
		return
	}
	sc := from.Scale
	if sc == 0 {
		sc = 1
	}
	x := ui.NewAnimated(from.X, a)
	y := ui.NewAnimated(from.Y, a)
	scale := ui.NewAnimated(sc, a)
	rot := ui.NewAnimated(from.Rotate, a)
	e.Style(ui.LivePose(ui.AnimatedPose{X: x, Y: y, Scale: scale, Rotate: rot}))
	c.Post(func() {
		x.Set(0)
		y.Set(0)
		scale.Set(1)
		rot.Set(0)
	})
}

const (
	modalOut = 140 * time.Millisecond
	// modalHome is how long a dialog opened from a control takes to come
	// out of it, and modalHomeOut to go back into it.
	modalHome    = 320 * time.Millisecond
	modalHomeOut = 220 * time.Millisecond
)

// modal shows fn in a centered modal dialog while open is true.
func (m *mainUI) modal(key any, open *ui.Signal[bool], fn func()) {
	m.modalPanel(key, open, nil, func(ui.Element) { fn() })
}

// modalFrom is modal for a dialog that a control opens: the dialog grows
// out of from(), the control's box in the window, and shrinks back into it.
func (m *mainUI) modalFrom(key any, open *ui.Signal[bool], from func() ui.Rect, fn func()) {
	m.modalPanel(key, open, from, func(ui.Element) { fn() })
}

// modalPanel shows fn in a modal dialog, passing the panel element to fn so
// callers can attach OverlayShortcut or OnPressOutside handlers.
func (m *mainUI) modalPanel(key any, open *ui.Signal[bool], from func() ui.Rect, fn func(panel ui.Element)) {
	ui.DialogBase(open, func(back, panel ui.Element) {
		c := ui.Current()
		sz := c.Size().Peek()
		w, h := sz.Width, sz.Height
		back.Style(style.Background(style.RGBA(0, 0, 0, 0.4)))
		var r ui.Rect
		if from != nil {
			r = from()
		}
		homed := r.W > 0 && r.H > 0
		var anim style.Attr
		if homed {
			dx := r.X + r.W/2 - w/2
			dy := r.Y + r.H/2 - h/2
			sc := max(0.08, min(0.5, r.W/max(w-40, 1)))
			anim = style.Of(
				ui.Animate(&ui.Transition{
					Animation:    ui.Animation{Duration: modalHome, Ease: easeStd},
					ExitDuration: modalHomeOut,
					ExitEase:     ui.CubicBezier(0.4, 0, 0.8, 0.4),
				}),
				style.Enter(style.Opacity(0), style.X(dx), style.Y(dy), style.Scale(sc)),
				style.Exit(style.Opacity(0), style.X(dx), style.Y(dy), style.Scale(sc)),
			)
		} else {
			anim = style.Of(
				ui.Animate(&ui.Transition{
					Animation:    ui.Animation{Duration: 180 * time.Millisecond, Ease: easeOut},
					ExitDuration: modalOut,
					ExitEase:     ui.EaseIn,
				}),
				style.Enter(style.Opacity(0), style.Y(6), style.Scale(0.985)),
				style.Exit(style.Opacity(0), style.Y(4), style.Scale(0.985)),
			)
		}
		panel.Key(key).Style(
			style.Padding(20), style.Gap(12), style.Radius(10),
			style.Background(m.cBg),
			style.MaxWidth(func() style.Length { return style.Px(c.Size().Get().Width - 40) }),
			style.MaxHeight(func() style.Length { return style.Px(c.Size().Get().Height - 40) }),
			style.Shadow(style.BoxShadow{Y: 10, Blur: 30, Color: style.RGBA(0, 0, 0, 0.3)}),
			anim,
		)
		fn(panel)
	})
}

const collapseDur = 260 * time.Millisecond

// collapse shows fn's elements while open, growing in and folding away.
func (m *mainUI) collapse(key string, open any, fn func()) {
	ui.Show(func() bool { return readBool(open) }, func() {
		ui.Column().Key("collapse-" + key).Style(style.Gap(12), style.Overflow(style.Clip), collapseAttr).Children(fn)
	})
}

// collapseInline is a collapse along a row: what a switch shows beside itself.
func (m *mainUI) collapseInline(key string, open any, fn func()) {
	ui.Show(func() bool { return readBool(open) }, func() {
		ui.Row().Key("collapse-" + key).Style(style.Gap(8), style.Align(style.Center), style.Overflow(style.Clip), style.NoShrink(true), collapseAttr).Children(fn)
	})
}

// collapseRows is a collapse among the rows of a settings box, with hairlines.
func (m *mainUI) collapseRows(key string, open any, fn func()) {
	m.collapse(key, open, func() {
		ui.Column().Dividers(style.Rule{Width: 1, Color: style.Palette.Border}).Children(fn)
	})
}

// pickPose gives a node's tile its press, the fade of its colors, and a
// small pop as it becomes the one chosen.
func pickPose(tile ui.Element, active func() bool, list bool) {
	pop := ui.NewAnimated(1, ui.Animation{Spring: ui.SpringOptions{Duration: 450 * time.Millisecond, Bounce: 0.35}})
	first := true
	ui.Watch(active, func(on, prev bool) {
		if first {
			first = false
			return
		}
		if on && !prev {
			s := float32(0.96)
			if list {
				s = 0.98
			}
			pop.Jump(s)
			pop.Set(1)
		}
	})
	tile.Style(
		style.Pressed(style.Scale(0.97)),
		ui.LivePose(ui.AnimatedPose{Scale: pop}),
	)
}

// freshDelay plays the landing of a delay measured: the number drops into
// place from a little above, brighter and larger, as it is measured or changes.
func freshDelay(e ui.Element, d func() int, loading func() bool) {
	c := ui.Current()
	kf := ui.NewAnimated(1, ui.Animation{Duration: 600 * time.Millisecond, Ease: easeOut})
	frames := []ui.Keyframe{{Value: 0}, {At: 600 * time.Millisecond, Value: 1, Ease: easeOut}}
	type delaySnap struct {
		d       int
		loading bool
	}
	first := true
	ui.Watch(func() delaySnap { return delaySnap{d(), loading()} }, func(cur, prev delaySnap) {
		if first {
			first = false
			return
		}
		if !cur.loading && (prev.loading || prev.d != cur.d) && !c.Preferences().ReduceMotion {
			kf.Play(frames)
		}
	})
	e.Style(
		ui.LiveOpacity(func() float32 { return 0.2 + 0.8*kf.Get() }),
		ui.LivePose(func() style.Transform {
			k := kf.Get()
			sc := 1 + 0.15*(1-k)
			return style.Transform{Y: -4 * (1 - k), Scale: sc}
		}),
	)
}

func b2f(b bool) float32 {
	if b {
		return 1
	}
	return 0
}

// toasts shows the window's toasts in the app's look: each slides in from
// the side, and slides out and folds as it goes, the others closing up.
func (m *mainUI) toasts() {
	c := ui.Current()
	motion := style.Dynamic(func() style.Attr {
		dir := float32(1)
		if c.Direction() == ui.RightToLeft {
			dir = -1
		}
		return style.Of(
			ui.Animate(&ui.Transition{
				Position:     true,
				Animation:    ui.Animation{Duration: 200 * time.Millisecond, Ease: easeOut},
				ExitDuration: 260 * time.Millisecond,
			}),
			style.Enter(style.Opacity(0), style.X(16*dir)),
			style.Exit(style.Opacity(0), style.X(16*dir), style.Collapse(true)),
		)
	})
	// The column sits at a corner, out of the flow: the window's drag
	// band at the top (and, on Windows, its caption buttons) stays clear,
	// and with no toast showing the column takes no room and no press.
	bar := c.TitleBar()
	ui.ToastViewportBase(func(viewport ui.Element) {
		viewport.Style(style.Dynamic(func() style.Attr {
			b := bar.Get()
			sidebar := float32(212)
			if m.settingsRead().UI.CollapseNav {
				sidebar = max(68, b.Left+9)
			}
			rtl := c.Direction() == ui.RightToLeft
			pos := m.settingsRead().UI.ToastPosition
			rightSide := pos == "top-right" || pos == "bottom-right"
			bottom := pos == "bottom-right" || pos == "bottom-left"
			// Beside the sidebar the toast steps past it; on the far
			// side it keeps to the window's edge.
			offset := float32(16)
			if rightSide == rtl {
				offset = sidebar + 16
			}
			attrs := []style.Attr{style.Position(style.Absolute), style.Gap(8)}
			if bottom {
				attrs = append(attrs, style.Bottom(16))
			} else {
				attrs = append(attrs, style.Top(max(b.Height, 44)+8))
			}
			if rightSide {
				attrs = append(attrs, style.Right(offset))
			} else {
				attrs = append(attrs, style.Left(offset))
			}
			return style.Of(attrs...)
		}))
	}, func(t ui.ToastParts) {
		icon, col := icInfo, m.cAccentFg
		switch t.Type {
		case "success":
			icon, col = icCircleCheck, func() style.Color { return style.Palette.Success }
		case "warning":
			icon, col = icAlertTriangle, func() style.Color { return style.Palette.Warning }
		case "error":
			icon, col = icAlertTriangle, func() style.Color { return style.Palette.Danger }
		}
		t.Root.Style(
			style.Direction(style.Horizontal), style.Gap(10), style.Padding(10, 12),
			style.Width(340), style.Radius(14), style.Background(m.cCard),
			style.Align(style.Start),
			style.Shadow(style.BoxShadow{Y: 6, Blur: 20, Color: style.RGBA(0, 0, 0, 0.18)}),
			motion,
		)
		ui.Icon(icon).Style(style.FontSize(16), style.TextColor(col), style.NoShrink(true))
		ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(3)).Children(func() {
			ui.Text(t.Title).Style(style.FontSize(13), style.FontWeight(600))
			if t.Description != "" {
				ui.Text(t.Description).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
			}
		})
		if t.Action != "" {
			act := t.ActionButton().Style(
				style.Height(26), style.Padding(0, 10), style.Radius(6),
				style.Background(m.cSurface3), style.Align(style.Center), style.NoShrink(true),
			)
			pressable(act).Children(func() {
				ui.Text(t.Action).Style(style.FontSize(12), style.FontWeight(600))
			})
		}
		cl := t.CloseButton().Style(
			style.Width(22), style.Height(22), style.Radius(6),
			style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true),
			style.Hover(style.Background(style.Palette.SurfaceHover)),
		).Label(locales.CommonClose())
		hot := ui.NewSignal(false)
		cl.OnHover(hot.Set)
		cl.Style(hoverFade)
		cl.Children(func() { m.icon(icX, 13, style.Palette.TextMuted, hot) })
	})
}

func reflowAttr(layout bool, enterScale, exitScale float32, exitDur time.Duration) style.Attr {
	tr := &ui.Transition{
		Position:     layout,
		Size:         layout,
		Colors:       true,
		Shadow:       true,
		Pose:         true,
		ExitDuration: exitDur,
		Animation:    ui.Animation{Duration: flipDur, Ease: easeStd},
	}
	attrs := []style.Attr{ui.Animate(tr), style.Enter(style.Opacity(0), style.Scale(enterScale))}
	if exitScale > 0 {
		attrs = append(attrs, style.Exit(style.Opacity(0), style.Scale(exitScale)))
	}
	return style.Of(attrs...)
}

func lerp(a, b, k float32) float32 { return a + (b-a)*k }

const flipDur = 320 * time.Millisecond

type gridFlipCell struct {
	box        ui.Element
	anim       *ui.Animated
	offX, offY *ui.Animated
	fromW      float32
	cols       int
	col, span  int
	lastH      float32
}

type gridFlipTarget[K comparable] struct {
	key       K
	col, span int
	x, y, w   float32
}

type gridSpanCell[K comparable] struct {
	key  K
	span int
}

// gridFlip glides cells of a responsive grid across column-count and order
// changes, including during live window resizes where built-in Transition
// suppresses Position/Size animations. CSS Grid keeps natural heights while
// offX/offY (via LivePose) and animated width interpolate smoothly together.
type gridFlip[K comparable] struct {
	c        *ui.Context
	wrap     ui.Element
	grid     ui.Element
	gridSize ui.Reader[ui.Size]
	gap      float32
	wrapH    *ui.Animated
	cells    map[K]*gridFlipCell
}

func newGridFlip[K comparable](wrap, grid ui.Element, gap float32) *gridFlip[K] {
	gridSize := grid.Size()
	g := &gridFlip[K]{
		c:        ui.Current(),
		wrap:     wrap,
		grid:     grid,
		gridSize: gridSize,
		gap:      gap,
		wrapH:    ui.NewAnimated(0, ui.Animation{Duration: flipDur, Ease: easeStd}),
		cells:    map[K]*gridFlipCell{},
	}
	wrap.Style(style.Height(func() style.Length {
		if g.wrapH.Settled() {
			return style.Auto
		}
		return style.Px(g.wrapH.Get())
	}))
	ui.Watch(func() float32 { return gridSize.Get().Height }, func(h, _ float32) {
		if !g.wrapH.Settled() && h > 0 && abs32(h-g.wrapH.Target()) > 0.5 {
			g.wrapH.Set(h)
		}
	})
	return g
}

func (g *gridFlip[K]) cellGeom(totalCols, col, span int, width float32) (x, w float32) {
	totalCols = max(totalCols, 1)
	span = max(span, 1)
	colW := (width - float32(totalCols-1)*g.gap) / float32(totalCols)
	w = colW*float32(span) + g.gap*float32(span-1)
	x = float32(col) * (colW + g.gap)
	if g.c.Direction() == ui.RightToLeft {
		x = width - x - w
	}
	return x, w
}

func (g *gridFlip[K]) liveWidth() float32 {
	if gw := g.gridSize.Get().Width; gw > 0 {
		return gw
	}
	return ui.Untrack(func() float32 {
		if gw := g.grid.LayoutBounds().W; gw > 0 {
			return gw
		}
		return g.wrap.LayoutBounds().W
	})
}

func (g *gridFlip[K]) curCellWidth(fc *gridFlipCell, fallbackW, gridW float32) float32 {
	if fc.anim.Settled() {
		return fallbackW
	}
	if gridW <= 0 {
		gridW = g.wrap.LayoutBounds().W
	}
	_, tgtW := g.cellGeom(fc.cols, fc.col, fc.span, gridW)
	return fc.fromW + (tgtW-fc.fromW)*fc.anim.Peek()
}

func (g *gridFlip[K]) attach(key K, box ui.Element) {
	anim := ui.Animation{Duration: flipDur, Ease: easeStd}
	prog := ui.NewAnimated(1, anim)
	offX := ui.NewAnimated(0, anim)
	offY := ui.NewAnimated(0, anim)
	fc := &gridFlipCell{box: box, anim: prog, offX: offX, offY: offY, cols: 1, span: 1}
	box.Style(
		ui.LivePose(ui.AnimatedPose{X: offX, Y: offY}),
		style.Width(func() style.Length {
			if fc.anim.Settled() {
				return style.Auto
			}
			p := fc.anim.Get()
			gw := g.liveWidth()
			if gw <= 0 {
				return style.Auto
			}
			_, tgtW := g.cellGeom(fc.cols, fc.col, fc.span, gw)
			return style.Px(fc.fromW + (tgtW-fc.fromW)*p)
		}),
	)
	g.cells[key] = fc
	ui.OnCleanup(func() {
		if g.cells[key] == fc {
			delete(g.cells, key)
		}
	})
}

func (g *gridFlip[K]) cellHeight(key K, fallback float32) float32 {
	if fc := g.cells[key]; fc != nil {
		if h := fc.box.LayoutBounds().H; h > 0 {
			fc.lastH = h
			return h
		}
		if fc.lastH > 0 {
			return fc.lastH
		}
	}
	return fallback
}

func (g *gridFlip[K]) avgHeight(keys []K) float32 {
	var sum float32
	var cnt int
	for _, k := range keys {
		if h := g.cellHeight(k, 0); h > 0 {
			sum += h
			cnt++
		}
	}
	if cnt == 0 {
		return 0
	}
	return sum / float32(cnt)
}

func (g *gridFlip[K]) glideUniform(keys []K, cols int) {
	wb := g.wrap.LayoutBounds()
	if wb.W <= 0 || cols <= 0 || len(keys) == 0 {
		return
	}
	avgH := g.avgHeight(keys)
	targets := make([]gridFlipTarget[K], 0, len(keys))
	var rowTop float32
	for rowStart := 0; rowStart < len(keys); rowStart += cols {
		rowEnd := min(len(keys), rowStart+cols)
		var rowH float32
		for col, idx := 0, rowStart; idx < rowEnd; col, idx = col+1, idx+1 {
			k := keys[idx]
			rowH = max(rowH, g.cellHeight(k, avgH))
			x, w := g.cellGeom(cols, col, 1, wb.W)
			targets = append(targets, gridFlipTarget[K]{
				key:  k,
				col:  col,
				span: 1,
				x:    x,
				y:    rowTop,
				w:    w,
			})
		}
		rowTop += rowH + g.gap
	}
	g.apply(targets, cols, max(0, rowTop-g.gap))
}

func (g *gridFlip[K]) glideSpans(rows [][]gridSpanCell[K], totalCols int) {
	wb := g.wrap.LayoutBounds()
	if wb.W <= 0 || totalCols <= 0 || len(rows) == 0 {
		return
	}
	var allKeys []K
	for _, r := range rows {
		for _, cell := range r {
			allKeys = append(allKeys, cell.key)
		}
	}
	avgH := g.avgHeight(allKeys)
	targets := make([]gridFlipTarget[K], 0, len(allKeys))
	var rowTop float32
	for _, r := range rows {
		var rowH float32
		col := 0
		for _, cell := range r {
			rowH = max(rowH, g.cellHeight(cell.key, avgH))
			x, w := g.cellGeom(totalCols, col, cell.span, wb.W)
			targets = append(targets, gridFlipTarget[K]{
				key:  cell.key,
				col:  col,
				span: cell.span,
				x:    x,
				y:    rowTop,
				w:    w,
			})
			col += cell.span
		}
		rowTop += rowH + g.gap
	}
	g.apply(targets, totalCols, max(0, rowTop-g.gap))
}

func (g *gridFlip[K]) apply(targets []gridFlipTarget[K], totalCols int, newH float32) {
	wb := g.wrap.LayoutBounds()
	if wb.W <= 0 || g.c.Preferences().ReduceMotion {
		return
	}
	gw := g.grid.LayoutBounds().W
	if gw <= 0 {
		gw = wb.W
	}
	for _, t := range targets {
		fc := g.cells[t.key]
		if fc == nil {
			continue
		}
		lb := fc.box.LayoutBounds()
		if lb.W <= 0 {
			continue
		}
		fc.lastH = lb.H
		curX := (lb.X - wb.X) + fc.offX.Peek()
		curY := (lb.Y - wb.Y) + fc.offY.Peek()
		curW := g.curCellWidth(fc, lb.W, gw)
		dx := curX - t.x
		dy := curY - t.y
		dw := curW - t.w
		if abs32(dx) > 0.5 || abs32(dy) > 0.5 || abs32(dw) > 0.5 {
			fc.cols = max(totalCols, 1)
			fc.col = t.col
			fc.span = max(t.span, 1)
			if abs32(dw) > 0.5 || !fc.anim.Settled() {
				fc.fromW = curW
				fc.anim.Jump(0)
				fc.anim.Set(1)
			}
			fc.offX.Jump(dx)
			fc.offY.Jump(dy)
			fc.offX.Set(0)
			fc.offY.Set(0)
		}
	}
	oldH := g.grid.LayoutBounds().H
	if oldH > 0 && newH > 0 && abs32(oldH-newH) > 0.5 {
		g.wrapH.Jump(oldH)
		g.wrapH.Set(newH)
	}
}

// readListGet reads a ui.ListValue[T] reactively, subscribing the caller.
func readListGet[T any](v any) []T {
	switch x := v.(type) {
	case []T:
		return x
	case func() []T:
		return x()
	case *ui.Signal[[]T]:
		return x.Get()
	case *ui.Memo[[]T]:
		return x.Get()
	case *ui.Async[[]T]:
		return x.Get()
	}
	return nil
}

// flipGrid lays items out in responsive columns colsFor gives its width,
// gap apart, each built into its box by cell and keyed by id.
func flipGrid[T any, K comparable, V ui.ListValue[T]](m *mainUI, key any, gap float32, colsFor func(width float32) int, motion style.Attr, items V, id func(T) K, cell func(it T, box ui.Element)) {
	wrap := ui.Column().Key(key)
	wrapSize := wrap.Size()
	colsFn := func() int { return max(1, colsFor(wrapSize.Get().Width)) }
	type flipSnap struct {
		ready bool
		cols  int
		keys  []K
	}
	var flip *gridFlip[K]
	wrap.Children(func() {
		grid := ui.Box().Key("grid").Style(
			style.Gap(gap),
			style.NoShrink(true),
			style.Columns(func() style.TrackList {
				return style.Repeat(colsFn(), style.Fr(1))
			}),
		)
		flip = newGridFlip[K](wrap, grid, gap)
		grid.Children(func() {
			ui.For(items, id, func(it T) {
				box := ui.Column().Style(motion)
				flip.attach(id(it), box)
				cell(it, box)
			})
		})
	})
	ui.WatchFunc(func() flipSnap {
		w := wrapSize.Get().Width
		list := readListGet[T](items)
		keys := make([]K, len(list))
		for i, it := range list {
			keys[i] = id(it)
		}
		return flipSnap{ready: w > 0, cols: max(1, colsFor(w)), keys: keys}
	}, func(cur, prev flipSnap) {
		if !prev.ready || !cur.ready {
			return
		}
		flip.glideUniform(cur.keys, cur.cols)
	}, func(a, b flipSnap) bool {
		return a.ready == b.ready && a.cols == b.cols && slices.Equal(a.keys, b.keys)
	})
}

// skeleton holds the place of what is loading, breathing.
func (m *mainUI) skeleton(h float32) ui.Element {
	loop := ui.Loop(1600*time.Millisecond, ui.Bounce(ui.EaseInOut))
	return ui.Box().Style(
		style.Height(h), style.Radius(6),
		style.Background(m.cSurface2),
		ui.LiveOpacity(func() float32 { return 0.45 + 0.55*loop.Get() }),
	)
}

// maskRoll is how a value hidden for privacy turns into itself and back:
// its characters roll, up as it shows and down as it hides.
func maskRoll(_ bool) ui.ContentTransition {
	return ui.ContentTransition{Numeric: true}
}

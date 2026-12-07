package app

import (
	"math"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The pieces the home page's sheets are made of, so that each reads the
// same way: what it is about, large, first; then how it went over time, as
// a trail; then the facts, side by side; then what can be done there. The
// parts rise in one after another as the sheet opens, and a few marks are
// the app's own: the compass's ring of ticks for a day, and its glint for
// "now".

func readFloat(v any) float32 {
	switch x := v.(type) {
	case nil:
		return 0
	case float32:
		return x
	case *float32:
		if x == nil {
			return 0
		}
		return *x
	case *ui.Signal[float32]:
		return x.Get()
	case ui.Reader[float32]:
		return x.Get()
	case func() float32:
		return x()
	}
	return 0
}

func readVals(v any) []float64 {
	switch x := v.(type) {
	case []float64:
		return x
	case *ui.Signal[[]float64]:
		return x.Get()
	case ui.Reader[[]float64]:
		return x.Get()
	case func() []float64:
		return x()
	}
	return nil
}

// sheetSection is a part of a sheet, the i-th: it rises in a beat after
// the sheet has grown, after the parts before it.
func (m *mainUI) sheetSection(key string, i int, fn func()) ui.Element {
	return ui.Column().Key(key).Style(
		style.Gap(12), style.NoShrink(true),
		style.Enter(style.Opacity(0), style.Y(12)),
		ui.Animate(&ui.Transition{
			Colors:    true,
			Opacity:   true,
			Pose:      true,
			Animation: ui.Animation{Duration: 340 * time.Millisecond, Delay: 180*time.Millisecond + time.Duration(i)*45*time.Millisecond, Ease: easeOut},
		}),
	).Children(fn)
}

// sheetSplit lays a sheet w wide out in two columns where it is wide
// enough, what it is about on the left and its details on the right; one
// above the other where it is not.
func (m *mainUI) sheetSplit(w any, hero, detail func()) {
	wFn := func() float32 { return readFloat(w) }
	ui.DynamicOn(func() bool { return wFn() >= 760 }, func(wide bool) {
		if wide {
			ui.Row().Key("split").Style(style.Gap(18), style.Align(style.Start), style.NoShrink(true)).Children(func() {
				ui.Column().Key("hero").Style(
					style.Width(func() float32 { return min(420, wFn()*0.42) }),
					style.NoShrink(true), style.Gap(14),
				).Children(hero)
				ui.Column().Key("detail").Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(14)).Children(detail)
			})
			return
		}
		ui.Column().Key("split").Style(style.Gap(14), style.NoShrink(true)).Children(func() {
			hero()
			detail()
		})
	})
}

// panel is a block of a sheet: a step of grey, rounded, padded.
func (m *mainUI) panel(key string, fn func()) ui.Element {
	return ui.Column().Key(key).Style(style.Padding(16, 18), style.Gap(10), style.Radius(16), style.Background(m.cSurface2)).Children(fn)
}

// panelLabel is the small grey name of a panel's content.
func (m *mainUI) panelLabel(s any) {
	ui.Text(readStrFn(s)).Style(style.FontSize(12), style.FontWeight(600), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
}

// figure is a number large, its unit beside it.
func (m *mainUI) figure(num, unit any, size float32, col any) {
	ui.Row().Style(style.Gap(4), style.Align(style.Baseline), style.NoShrink(true)).Children(func() {
		colFn := func() style.Color {
			if c := readColor(col); c != (style.Color{}) {
				return c
			}
			return style.Palette.Text
		}
		ui.Text(readStrFn(num)).Style(
			style.FontSize(size), style.FontWeight(700), style.LetterSpacing(-0.6),
			style.FontFeatures("tnum"), style.SingleLine(true),
			style.TextColor(colFn),
		).ContentTransition(numRoll)
		staticEmpty := false
		if u, ok := unit.(string); ok && u == "" {
			staticEmpty = true
		} else if unit == nil {
			staticEmpty = true
		}
		if !staticEmpty {
			ui.Show(func() bool { return readStr(unit) != "" }, func() {
				ui.Text(readStrFn(unit)).Style(style.FontSize(max(12, size*0.36)), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
			})
		}
	})
}

// stat is a fact of a row of them: its name small, its value below.
func (m *mainUI) stat(key string, label, value any) {
	ui.Column().Key(key).Style(style.Gap(3), style.MinWidth(0)).Children(func() {
		ui.Text(readStrFn(label)).Style(style.FontSize(11.5), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
		ui.Text(readStrFn(value)).Style(style.FontSize(14), style.FontWeight(620), style.FontFeatures("tnum"), style.SingleLine(true)).ContentTransition(numRoll)
	})
}

// trail draws vals as a line, w by h (a w of 0 takes the width there is):
// 1.5 points of col, the last point the glint of "now"; a zero, a failure,
// a dash of the danger color at the top. It draws itself in as it comes.
func (m *mainUI) trail(key any, vals any, w, h float32, col any) ui.Element {
	c := ui.Current()
	box := ui.Box().Key(key).Style(
		style.Height(h), style.NoShrink(true),
		style.When(w > 0, style.Width(w)),
		style.When(w <= 0, style.Grow(1), style.MinWidth(0)),
	)
	var in *ui.Animated
	if !ui.Untrack(func() bool { return c.Preferences().ReduceMotion }) {
		in = ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 700 * time.Millisecond, Value: 1, Ease: easeStd}})
	}
	ui.Effect(func() {
		if in != nil {
			_ = in.Get()
		}
		_ = readVals(vals)
		_ = readColor(col)
		_ = c.Theme()
		box.Repaint()
	})
	return box.Draw(func(pt *ui.Painter, r ui.Rect) {
		vs := ui.Untrack(func() []float64 { return readVals(vals) })
		if len(vs) == 0 {
			return
		}
		p := m.palPeek()
		lineCol := pt.Theme().Resolve(ui.Untrack(func() style.Color { return readColor(col) }))
		dangerCol := pt.Theme().Resolve(style.Palette.Danger)
		inVal := float32(1)
		if in != nil {
			inVal = in.Peek()
		}
		lo, hi := math.Inf(1), math.Inf(-1)
		for _, v := range vs {
			if v > 0 {
				lo, hi = math.Min(lo, v), math.Max(hi, v)
			}
		}
		if math.IsInf(lo, 0) {
			lo, hi = 0, 1
		}
		if hi-lo < 1e-9 {
			lo, hi = lo-1, hi+1
		}
		pad := float32(4)
		step := (r.W - 2*pad) / float32(max(1, len(vs)-1))
		at := func(i int) (float32, float32) {
			x := r.X + pad + float32(i)*step
			y := r.Y + pad + (r.H-2*pad)*float32(1-(vs[i]-lo)/(hi-lo))
			return x, y
		}
		end := r.X + pad + (r.W-2*pad)*inVal
		pt.Clip(ui.Rect{X: r.X, Y: r.Y - 4, W: end - r.X + 6, H: r.H + 8}, 0, func() {
			var path ui.Path
			open := false
			for i, v := range vs {
				x, y := at(i)
				if v <= 0 {
					pt.Line(x-3, r.Y+1, x+3, r.Y+1, 2, dangerCol)
					open = false
					continue
				}
				if !open {
					path.MoveTo(x, y)
					open = true
				} else {
					path.LineTo(x, y)
				}
			}
			pt.StrokePath(path.Join(ui.RoundJoin).Cap(ui.RoundCap), 1.5, lineCol)
		})
		if inVal >= 1 {
			for i := len(vs) - 1; i >= 0; i-- {
				if vs[i] > 0 {
					x, y := at(i)
					drawSparkle(pt, x, y, 4.5, p.Spark)
					break
				}
			}
		}
	})
}

// tickRing draws a day around a circle of size, as the compass's outer
// ring: 72 ticks, three an hour, those lit in the accent, the tick of now
// with the glint. lit(i) says whether the i-th third of an hour is lit.
func (m *mainUI) tickRing(key any, size float32, lit func(i int) bool, now any) ui.Element {
	c := ui.Current()
	box := ui.Box().Key(key).Style(style.Width(size), style.Height(size), style.NoShrink(true))
	var in *ui.Animated
	if !ui.Untrack(func() bool { return c.Preferences().ReduceMotion }) {
		in = ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 900 * time.Millisecond, Value: 1, Ease: easeStd}})
	}
	ui.Effect(func() {
		if in != nil {
			_ = in.Get()
		}
		_ = readInt(now)
		_ = c.Theme()
		box.Repaint()
	})
	return box.Draw(func(pt *ui.Painter, r ui.Rect) {
		p := m.palPeek()
		borderCol := pt.Theme().Resolve(style.Palette.Border)
		accentCol := pt.Theme().Resolve(style.Palette.Accent)
		inVal := float32(1)
		if in != nil {
			inVal = in.Peek()
		}
		nowIdx := ui.Untrack(func() int { return readInt(now) })
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		outer := r.W/2 - 2
		for i := range 72 {
			if float32(i) > inVal*72 {
				break
			}
			a := float64(i)/72*2*math.Pi - math.Pi/2
			long := i%3 == 0
			inner := outer - 6
			if long {
				inner = outer - 10
			}
			col := borderCol
			if ui.Untrack(func() bool { return lit != nil && lit(i) }) {
				col = accentCol
			}
			cs, sn := float32(math.Cos(a)), float32(math.Sin(a))
			w := float32(1.5)
			if long {
				w = 2
			}
			pt.Line(cx+cs*inner, cy+sn*inner, cx+cs*outer, cy+sn*outer, w, col)
		}
		if nowIdx >= 0 && inVal >= 1 {
			a := float64(nowIdx)/72*2*math.Pi - math.Pi/2
			drawSparkle(pt, cx+float32(math.Cos(a))*(outer+1), cy+float32(math.Sin(a))*(outer+1), 6, p.Spark)
		}
	})
}

// ghost holds the place of what has no history yet: the same shape, in a
// step of grey.
func (m *mainUI) ghost(w, h float32) ui.Element {
	return ui.Box().Style(
		style.Height(h), style.Radius(6), style.Background(m.cSurface3),
		style.When(w > 0, style.Width(w)),
		style.When(w <= 0, style.Grow(1)),
	)
}

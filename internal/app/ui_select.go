package app

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// selectPopup is how the list of a drop-down, or a menu, comes and goes: it
// grows from the edge of its trigger, a little smaller and nearer to it, and
// shrinks back as it closes, faster than it came. Flip makes it come up from
// the trigger where it opened above it.
var selectPopup = ui.Transition{
	Animation:    ui.Animation{Duration: 170 * time.Millisecond, Ease: easeOut},
	ExitDuration: 110 * time.Millisecond,
	ExitEase:     ui.EaseIn,
	Flip:         true,
}

var selectPopupAttr = s.Of(
	ui.Animate(&selectPopup),
	s.Enter(s.Opacity(0), s.Scale(0.96), s.Y(-6)),
	s.Exit(s.Opacity(0), s.Scale(0.96), s.Y(-6)),
)

// Keep popup items and dividers alive for the closing frame instead of letting
// layer exit remove un-animated children before the panel finishes shrinking.
var selectExitHold = s.Of(
	ui.Animate(&ui.Transition{
		Animation:    ui.Animation{Duration: selectPopup.ExitDuration},
		ExitDuration: selectPopup.ExitDuration,
		ExitEase:     selectPopup.ExitEase,
		Opacity:      true,
	}),
	s.Exit(s.Opacity(0.99)),
)

// menuOptions places a button's menu, at its end below it unless place says
// otherwise, and gives it the motion of a drop-down's list.
func menuOptions(place ...ui.Placement) ui.PopoverMenuButtonOptions {
	o := ui.PopoverMenuButtonOptions{
		Placement: ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 4},
		Panel:     selectPopupAttr,
		Item:      selectExitHold,
		Separator: selectExitHold,
	}
	if len(place) > 0 {
		o.Placement = place[0]
	}
	return o
}

// readList reads a ui.ListValue[T] once without subscribing the caller.
func readList[T any](v any) []T {
	switch x := v.(type) {
	case []T:
		return x
	case func() []T:
		return ui.Untrack(x)
	case *ui.Signal[[]T]:
		return x.Peek()
	case *ui.Memo[[]T]:
		return ui.Untrack(x.Get)
	case *ui.Async[[]T]:
		return x.Peek()
	}
	return nil
}

// dropdown is ui.Select, a drop-down choosing one of options into selected,
// whose list opens and closes with a motion.
func dropdown[V ui.ListValue[string]](selected *ui.Signal[string], options V) ui.Element {
	c := ui.Current()
	t := ui.Untrack(func() *ui.Theme { return c.Theme() })
	open := ui.NewSignal(false)
	sel := ui.SelectBaseOpen(selected, open)
	b := sel.Trigger
	b.Style(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween),
		s.MinWidth(t.Space(35)), s.Padding(t.Space(1.5), t.Space(3.5)), s.Gap(t.Space(1.5)),
		s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.TextColor(s.Palette.Text),
		s.Background(s.Palette.Surface),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
		s.Disabled(s.Background(s.Palette.Surface)),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 120 * time.Millisecond}, Colors: true}),
	)
	b.Children(func() {
		ui.Text(selected).Style(s.SingleLine(true))
		// The arrow turns over as the list opens.
		arrow := ui.Box().Style(
			s.Width(t.Space(2.5)), s.Height(t.Space(2.5)), s.NoShrink(true),
			s.Rotate(func() float32 {
				if open.Get() {
					return 180
				}
				return 0
			}),
			ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 170 * time.Millisecond, Ease: easeOut}, Pose: true}),
		)
		arrow.Draw(func(p *ui.Painter, r ui.Rect) {
			var path ui.Path
			path.MoveTo(r.X+r.W*0.1, r.Y+r.H*0.3).LineTo(r.X+r.W*0.5, r.Y+r.H*0.7).LineTo(r.X+r.W*0.9, r.Y+r.H*0.3)
			p.StrokePath(&path, 1.5, s.Palette.TextMuted)
		})
	})
	optStyle := s.Of(
		s.Padding(t.Space(1.5), t.Space(2.5)),
		s.Radius(t.Radius),
		s.Checked(s.Background(s.Palette.Surface), s.TextColor(s.Palette.Text)),
		s.Focused(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)),
	)
	sel.Popup(func(panel ui.Element) {
		panel.Style(
			s.Padding(t.Space(1)), s.Radius(t.Radius+2),
			s.Background(s.Palette.Background),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			s.Shadow(s.BoxShadow{Y: 6, Blur: 20, Color: s.RGBA(0, 0, 0, 0.18)}),
			selectPopupAttr,
		)
		opts := readList[string](options)
		list := func(itemAttr s.Attr) {
			for _, opt := range opts {
				sel.Item(opt).Style(optStyle, itemAttr).Children(func() { ui.Text(opt).Style(s.SingleLine(true)) })
			}
		}
		// A long list scrolls instead of running off the window.
		if len(opts) > 10 {
			ui.ScrollView().Style(s.MaxHeight(340), selectExitHold).Children(func() { list(s.Attr{}) })
			return
		}
		list(selectExitHold)
	}, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: t.Space(1)})
	return b
}

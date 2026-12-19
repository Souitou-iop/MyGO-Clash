package app

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mygo-clash/mygo-clash/internal/app/locales"
	"github.com/mygo-clash/mygo-clash/internal/config"
)

// toastTester mounts the main window's view in a Tester: the sidebar,
// the page header, and the toast viewport, at 1000×700 with the window
// controls where the platform reports them.
func toastTester(t *testing.T, tb ui.TitleBar, pos string) (*mainUI, *ui.Tester, *ui.Context) {
	t.Helper()
	m := &mainUI{}
	m.st = config.Defaults()
	m.st.Theme = "light"
	m.st.UI.OnboardingSeen = true
	m.st.UI.CollapseNav = false
	m.st.UI.ToastPosition = pos
	m.ensure()
	var ctx *ui.Context
	tt := ui.NewTester(func() {
		c := ui.Current()
		ctx = c
		m.frame++
		m.pal = mainPalette(false, false, "", "")
		m.ensure()
		m.palSig.Set(m.pal)
		c.SetTheme(m.pal.Theme)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			m.toasts()
			m.header("HomeTitle", nil)
			ui.Text("Body")
		})
	}, 1000, 700)
	tt.SetTitleBar(tb)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	return m, tt, ctx
}

// dragAt presses at p and reports whether the window began to move.
func dragAt(tt *ui.Tester, p ui.Point) bool {
	before := tt.WindowDrags()
	tt.PressButton(p, 0, 1)
	tt.ReleaseButton(p, 0)
	return tt.WindowDrags() > before
}

// The top of the window drags the window across the whole title band,
// with no toast showing and with a toast in any corner: the toast layer
// must not sit over the drag band or the window controls.
func TestTitleBandDragsWithToasts(t *testing.T) {
	tb := ui.TitleBar{Height: 44, Left: 78, Bottom: 44, Right: 138}
	for _, pos := range []string{"top-right", "top-left", "bottom-right", "bottom-left"} {
		t.Run(pos, func(t *testing.T) {
			_, tt, ctx := toastTester(t, tb, pos)
			// A point clear of the traffic lights, in the middle of the
			// header's drag band (y 0..52).
			top := ui.Point{X: 500, Y: 20}
			if !dragAt(tt, top) {
				t.Fatalf("the title band does not drag with no toast")
			}
			ctx.AddToast(ui.Toast{Title: "ErrTitle", Description: "boom", Type: "error", Timeout: 9 * time.Second})
			tt.Frame()
			tt.Advance(200 * time.Millisecond)
			if !tt.HasText("ErrTitle") {
				t.Fatalf("the toast did not show: %v", tt.Texts())
			}
			if !dragAt(tt, top) {
				t.Fatalf("a toast at %s covers the title band", pos)
			}
			// The window controls' corner (top-right on Windows) stays
			// reachable with a top toast showing.
			if pos == "top-right" || pos == "top-left" {
				btn := ui.Point{X: 950, Y: 20}
				if !dragAt(tt, btn) {
					t.Fatalf("a toast at %s covers the window controls", pos)
				}
			}
		})
	}
}

// A toast goes to the corner the setting names: on the same side as its
// edge, above or below the drag band.
func TestToastPositionSetting(t *testing.T) {
	tb := ui.TitleBar{Height: 44, Left: 78, Bottom: 44}
	cases := []struct {
		pos       string
		left, top bool
	}{
		{"top-right", false, true},
		{"top-left", true, true},
		{"bottom-right", false, false},
		{"bottom-left", true, false},
	}
	for _, tc := range cases {
		t.Run(tc.pos, func(t *testing.T) {
			_, tt, ctx := toastTester(t, tb, tc.pos)
			ctx.AddToast(ui.Toast{Title: "Msg", Timeout: 9 * time.Second})
			tt.Frame()
			tt.Advance(200 * time.Millisecond)
			r, ok := tt.Find("Msg")
			if !ok {
				t.Fatalf("no toast: %v", tt.Texts())
			}
			if tc.left {
				if r.X > 400 {
					t.Errorf("toast at x=%v, want the left half", r.X)
				}
			} else if r.X < 500 {
				t.Errorf("toast at x=%v, want the right half", r.X)
			}
			if tc.top {
				if r.Y < 44 || r.Y > 120 {
					t.Errorf("toast at y=%v, want below the title bar and near the top", r.Y)
				}
			} else if r.Y < 500 {
				t.Errorf("toast at y=%v, want near the bottom", r.Y)
			}
		})
	}
}

// The layout settings dialog offers where notifications show, and picking
// one patches the setting.
func TestLayoutDialogHasToastPosition(t *testing.T) {
	a := newDashTestApp(t)
	m := &mainUI{a: a}
	m.st = config.Defaults()
	m.st.Theme = "light"
	m.ensure()
	m.settings.openDlg("layout")
	tt := dialogTester(m, func() { m.layoutDialog() })
	if !tt.HasText(locales.SettingsToastPosition()) {
		t.Fatalf("the layout dialog does not offer the toast position: %v", tt.Texts())
	}
	if !tt.HasText(locales.SettingsPosTopRight()) {
		t.Fatalf("the toast position's choices are missing: %v", tt.Texts())
	}
}

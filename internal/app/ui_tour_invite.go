package app

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mygo-clash/mygo-clash/internal/app/locales"
	"github.com/mygo-clash/mygo-clash/internal/config"
)

// The invitation to the guide for those who knew the app before it: they
// never see it play by itself (see config.Load), so the sidebar's mark
// asks instead, on a few launches. Its needle swings once as the window
// first shows, a dot stays by it, and a press plays the guide out of it.

// tourInvite is whether this launch invites; decided once, so that
// counting the launch does not end the invitation under the user's eyes.
type tourInvite struct {
	decided, on bool
	onSig       *ui.Signal[bool]
	nudgeSig    *ui.Signal[float32]
	since       time.Time // when the invitation first showed
}

func (t *tourInvite) ensure() {
	if t.onSig == nil {
		t.onSig = ui.NewSignal(t.on)
	}
	if t.nudgeSig == nil {
		t.nudgeSig = ui.NewSignal[float32](0)
	}
}

// watchTourInvite evaluates whether the launch invites once settings arrive,
// and keeps the invitation signal and needle nudge loop up to date.
func (m *mainUI) watchTourInvite(c *ui.Context) {
	m.ensure()
	t := &m.tour
	t.ensure()
	ui.Watch(func() string { return m.stSig.Get().Theme }, func(th, _ string) {
		if t.decided || th == "" {
			return
		}
		st := m.stSig.Peek()
		t.decided = true
		t.on = st.UI.InvitesToTour()
		t.onSig.Set(t.on)
		if t.on {
			t.since = c.Now()
			m.patch(map[string]any{"ui": map[string]any{"tourInvites": st.UI.TourInvites + 1}})
		}
	})
	var loop *ui.FrameLoop
	startNudge := func() {
		if t.since.IsZero() {
			t.nudgeSig.Set(0)
			return
		}
		if loop != nil {
			loop.Start()
			return
		}
		loop = ui.OnFrame(func(f ui.Frame) bool {
			if !t.onSig.Peek() || ui.Untrack(func() bool { return c.Preferences().ReduceMotion }) {
				t.nudgeSig.Set(0)
				return false
			}
			dt := secsOf(f.Now.Sub(t.since)) - tourNudgeAt
			if dt > tourNudgeFor {
				t.nudgeSig.Set(0)
				return false
			}
			if dt <= 0 {
				t.nudgeSig.Set(0)
				return true
			}
			t.nudgeSig.Set(tourNudgeDeg * float32(math.Exp(float64(-dt/0.7))*math.Sin(2*math.Pi*0.9*float64(dt))))
			return true
		})
	}
	ui.Watch(func() bool { return m.tourInviting() }, func(on, _ bool) {
		if on {
			startNudge()
		} else {
			t.nudgeSig.Set(0)
		}
	})
}

// tourInviting reports whether the mark invites to the guide.
func (m *mainUI) tourInviting() bool {
	t := &m.tour
	t.ensure()
	return t.onSig.Get() && !m.onb.openRead()
}

// playTour plays the guide from the mark, which ends the invitation.
func (m *mainUI) playTour() {
	m.endTourInvites()
	m.replayOnboarding()
}

// endTourInvites keeps the mark from inviting again: the guide played.
// Only once the sidebar has weighed the invitation: before, nothing has
// counted the launches.
func (m *mainUI) endTourInvites() {
	t := &m.tour
	t.on = false
	if t.onSig != nil {
		t.onSig.Set(false)
	}
	if t.nudgeSig != nil {
		t.nudgeSig.Set(0)
	}
	if t.decided && m.st.UI.TourInvites < config.TourInviteLaunches {
		m.patch(map[string]any{"ui": map[string]any{"tourInvites": config.TourInviteLaunches}})
	}
}

// Its swing: tourNudgeAt seconds after the window shows, the needle is
// pushed tourNudgeDeg aside and settles as a real one does.
const (
	tourNudgeAt  = 1.2
	tourNudgeDeg = 38
	tourNudgeFor = 3.2
)

// tourTip is the mark's tip.
func (m *mainUI) tourTip(mark ui.Element, inviting func() bool) {
	tipText := func() string {
		if inviting() {
			return locales.NavTourInvite()
		}
		return ""
	}
	ui.TooltipBase(mark, tipText, func(tip ui.Element) {
		fillFn := func() s.Color {
			if p := m.palette(); p.Inverse != s.Transparent {
				return p.Inverse
			}
			return s.Palette.Text
		}
		inkFn := func() s.Color {
			if p := m.palette(); p.InverseText != s.Transparent {
				return p.InverseText
			}
			return s.Palette.Background
		}
		tip.Style(
			s.Margin(6, 0, 0, 0), s.Padding(5, 10), s.Radius(6),
			s.Background(fillFn), s.TextColor(inkFn), s.FontSize(12.5),
			s.Shadow(s.BoxShadow{Y: 2, Blur: 8, Color: s.RGBA(0, 0, 0, 0.2)}),
		)
		ui.Text(locales.NavTourInvite).Style(s.SingleLine(true))
	})
}

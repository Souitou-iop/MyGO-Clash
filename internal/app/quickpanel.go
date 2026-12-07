package app

import (
	"context"
	"fmt"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mygo-clash/mygo-clash/internal/config"
	"github.com/mygo-clash/mygo-clash/internal/coreapi"
	"github.com/mygo-clash/mygo-clash/internal/coremgr"
)

// quickPanel is a small window of native UI under the tray icon: the
// mode, the switches, the proxies of a group and the traffic, at a glance.
// It draws without a web view, so it opens at once and works in
// lightweight mode, when the main window is closed.
type quickPanel struct {
	a *App

	mu   sync.Mutex
	win  *mygo.Window
	stop context.CancelFunc

	// What the view shows, changed on the main thread (Window.Update).
	st       config.Settings
	stSig    *ui.Signal[config.Settings]
	state    AppState
	stateSig *ui.Signal[AppState]
	ts       coreapi.TailscaleStatus
	tsSig    *ui.Signal[coreapi.TailscaleStatus]
	groups   []ProxyGroup
	groupsSig *ui.Signal[[]ProxyGroup]
	group    string
	groupSig *ui.Signal[string]
	traffic  coreapi.Traffic
	trafficSig *ui.Signal[coreapi.Traffic]
	testing    bool
	testingSig *ui.Signal[bool]
	selected    int // the mode's segment
	selectedSig *ui.Signal[int]
	sysOn    bool
	sysOnSig *ui.Signal[bool]
	tunOn    bool
	tunOnSig *ui.Signal[bool]

	history    []int64 // the download speeds of the last seconds, for the graph
	historySig *ui.Signal[[]int64]
	query      string // filters the proxies of the group
	querySig   *ui.Signal[string]
	profile    string // the name of the current profile
	profileSig *ui.Signal[string]
	profiles    ProfilesView
	profilesSig *ui.Signal[ProfilesView]
	height   int       // the content's height, fitted to what shows
	hiddenAt time.Time // when the panel hid, to tell a click on the icon that closed it

	sysSw panelSwitch
	tunSw panelSwitch
}

func (p *quickPanel) ensure() {
	if p.stSig == nil {
		p.stSig = ui.NewSignalFunc(p.st, nil)
	}
	if p.stateSig == nil {
		p.stateSig = ui.NewSignalFunc(p.state, nil)
	}
	if p.tsSig == nil {
		p.tsSig = ui.NewSignalFunc(p.ts, nil)
	}
	if p.groupsSig == nil {
		p.groupsSig = ui.NewSignalFunc(p.groups, nil)
	}
	if p.groupSig == nil {
		p.groupSig = ui.NewSignal(p.group)
	}
	if p.trafficSig == nil {
		p.trafficSig = ui.NewSignal(p.traffic)
	}
	if p.testingSig == nil {
		p.testingSig = ui.NewSignal(p.testing)
	}
	if p.selectedSig == nil {
		p.selectedSig = ui.NewSignal(p.selected)
	}
	if p.sysOnSig == nil {
		p.sysOnSig = ui.NewSignal(p.sysOn)
	}
	if p.tunOnSig == nil {
		p.tunOnSig = ui.NewSignal(p.tunOn)
	}
	if p.historySig == nil {
		p.historySig = ui.NewSignalFunc(p.history, nil)
	}
	if p.querySig == nil {
		p.querySig = ui.NewSignal(p.query)
	}
	if p.profileSig == nil {
		p.profileSig = ui.NewSignal(p.profile)
	}
	if p.profilesSig == nil {
		p.profilesSig = ui.NewSignalFunc(p.profiles, nil)
	}
}

// panelSwitch coalesces rapid UI clicks for one toggle onto a single ordered
// worker so intermediate clicks apply in order without stale load snapshots
// overwriting optimistic UI state.
type panelSwitch struct {
	mu      sync.Mutex
	seq     uint64
	want    bool
	running bool
}

func (q *panelSwitch) busy() bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.running
}

func (q *panelSwitch) trigger(want bool, onStart func(), apply func(bool), onFinish func()) {
	q.mu.Lock()
	q.seq++
	seq := q.seq
	q.want = want
	alreadyRunning := q.running
	if !alreadyRunning {
		q.running = true
	}
	q.mu.Unlock()
	if alreadyRunning {
		return
	}
	if onStart != nil {
		onStart()
	}
	go func() {
		defer func() {
			if onFinish != nil {
				onFinish()
			}
		}()
		for {
			apply(want)
			q.mu.Lock()
			if q.seq == seq {
				q.running = false
				q.mu.Unlock()
				return
			}
			seq = q.seq
			want = q.want
			q.mu.Unlock()
		}
	}()
}

const (
	panelW        = 340
	panelMinH     = 330
	panelMaxH     = 640
	panelRowH     = 32
	panelMaxRows  = 9
	panelSearchAt = 8 // members from which a search field shows
	historyLen    = 30
)

func newQuickPanel(a *App) *quickPanel {
	p := &quickPanel{a: a}
	p.ensure()
	return p
}

func (p *quickPanel) window() *mygo.Window {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.win != nil && !p.win.IsDestroyed() {
		return p.win
	}
	return nil
}

// toggle shows the panel, or hides it.
func (p *quickPanel) toggle() {
	if w := p.window(); w != nil && w.IsVisible() {
		p.hide()
		return
	}
	// A click on the icon blurs the open panel, which hides it, before the
	// click itself comes: that one must not open it again.
	p.mu.Lock()
	justHid := time.Since(p.hiddenAt) < 300*time.Millisecond
	p.mu.Unlock()
	if justHid {
		return
	}
	p.show()
}

func (p *quickPanel) show() {
	win := p.make()
	p.load(win)
	p.place(win)
	win.Show()
	win.Focus()
	p.live(win)
}

// prepare makes the panel's window, hidden, ahead of the first click,
// which then only shows it.
func (p *quickPanel) prepare() {
	if p.window() == nil {
		p.load(p.make())
	}
}

// make returns the panel's window, made hidden the first time. Main
// thread only.
func (p *quickPanel) make() *mygo.Window {
	p.ensure()
	win := p.window()
	if win == nil {
		opts := mygo.WindowOptions{
			Title: p.a.name, Width: panelW, Height: p.contentHeight(), Hidden: true,
			Frameless: true, AlwaysOnTop: true, SkipTaskbar: true,
			DisableResize: true, DisableMinimize: true, DisableMaximize: true, DisableFullScreen: true,
			Content: ui.View(p.view),
		}
		if runtime.GOOS == "darwin" {
			opts.Transparent, opts.Vibrancy = true, mygo.VibrancyPopover
		}
		win = mygo.NewWindow(opts)
		win.OnBlur(p.hide)
		p.mu.Lock()
		p.win = win
		p.mu.Unlock()
	}
	return win
}

func (p *quickPanel) hide() {
	p.mu.Lock()
	if p.stop != nil {
		p.stop()
		p.stop = nil
	}
	p.hiddenAt = time.Now()
	win := p.win
	p.mu.Unlock()
	if win != nil && !win.IsDestroyed() {
		win.Hide()
	}
}

// place puts the panel under the tray icon (above it, when the taskbar is
// at the bottom), on the screen.
func (p *quickPanel) place(win *mygo.Window) {
	var x, y int
	placed := false
	if p.a.tray != nil && p.a.tray.tray != nil {
		if b := p.a.tray.tray.Bounds(); b.Width > 0 {
			x = b.X + b.Width/2 - panelW/2
			d := mygo.Screen.DisplayNearestPoint(mygo.Point{X: b.X, Y: b.Y})
			if b.Y < d.Bounds.Y+d.Bounds.Height/2 {
				y = b.Y + b.Height + 6
			} else {
				y = b.Y - p.contentHeight() - 6
			}
			placed = true
		}
	}
	d := mygo.Screen.PrimaryDisplay()
	if placed {
		d = mygo.Screen.DisplayNearestPoint(mygo.Point{X: x, Y: y})
	}
	wa := d.WorkArea
	if !placed {
		x, y = wa.X+wa.Width-panelW-12, wa.Y+12
		if runtime.GOOS == "windows" {
			y = wa.Y + wa.Height - p.contentHeight() - 12
		}
	}
	x = max(wa.X+8, min(x, wa.X+wa.Width-panelW-8))
	y = max(wa.Y+8, min(y, wa.Y+wa.Height-p.contentHeight()-8))
	win.SetPosition(x, y)
}

// load reads the app's state into the panel's.
func (p *quickPanel) load(win *mygo.Window) {
	if win == nil {
		return
	}
	st, state, ts, pv := p.a.settings.Get(), p.a.snapshot(), p.a.ts.current(), p.a.profilesView()
	win.Update(func() {
		p.ensure()
		p.st, p.state, p.ts = st, state, ts
		p.stSig.Set(st)
		p.stateSig.Set(state)
		p.tsSig.Set(ts)
		p.selected = slices.Index([]string{"rule", "global", "direct"}, st.Clash.Mode)
		p.selectedSig.Set(p.selected)
		if !p.sysSw.busy() {
			p.sysOn = st.SystemProxy.Enabled && state.SystemProxyError == ""
			p.sysOnSig.Set(p.sysOn)
		}
		if !p.tunSw.busy() {
			p.tunOn = st.Tun.Enabled && state.TunAvailable
			p.tunOnSig.Set(p.tunOn)
		}
		p.profiles, p.profile = pv, state.ProfileName
		p.profilesSig.Set(pv)
		p.profileSig.Set(p.profile)
		p.fit(win)
	})
}

func (p *quickPanel) switchTile(want bool, sw *panelSwitch, applying *atomic.Int32, apply func(string, bool)) {
	p.ensure()
	p.a.tray.expectSwitch(p.sysOn, p.tunOn)
	sw.trigger(want,
		func() { applying.Add(1) },
		func(on bool) { apply("quick panel", on) },
		func() {
			if applying.Add(-1) == 0 && p.a.tray != nil {
				p.a.tray.refresh()
			}
			if w := p.window(); w != nil {
				p.load(w)
			}
		},
	)
}

// invalidate redraws the panel with the app's state, when it shows.
func (p *quickPanel) invalidate() {
	if p == nil {
		return
	}
	if w := p.window(); w != nil && w.IsVisible() {
		p.load(w)
	}
}

// live follows the traffic and the groups while the panel shows.
func (p *quickPanel) live(win *mygo.Window) {
	p.mu.Lock()
	if p.stop != nil {
		p.stop()
	}
	ctx, cancel := context.WithCancel(p.a.ctx)
	p.stop = cancel
	p.mu.Unlock()
	go func() {
		ch, unsub := p.a.traffic.Subscribe()
		defer unsub()
		for {
			select {
			case <-ctx.Done():
				return
			case t, ok := <-ch:
				if !ok {
					return
				}
				win.Update(func() {
					p.ensure()
					p.traffic = t
					p.history = append(p.history, t.Down)
					if len(p.history) > historyLen {
						p.history = p.history[len(p.history)-historyLen:]
					}
					p.trafficSig.Set(t)
					p.historySig.Set(slices.Clone(p.history))
				})
			}
		}
	}()
	go func() {
		for {
			p.refreshGroups(ctx, win)
			select {
			case <-ctx.Done():
				return
			case <-time.After(3 * time.Second):
			}
		}
	}()
}

func (p *quickPanel) refreshGroups(ctx context.Context, win *mygo.Window) {
	if p.a.core.Client() == nil {
		return
	}
	rctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	v, err := Proxies{p.a}.View(rctx)
	if err != nil {
		return
	}
	var groups []ProxyGroup
	if v.Mode == "global" && v.Global != nil {
		groups = append(groups, *v.Global)
	}
	for _, g := range v.Groups {
		if !g.Hidden {
			groups = append(groups, g)
		}
	}
	win.Update(func() {
		p.ensure()
		p.groups = groups
		if !slices.ContainsFunc(groups, func(g ProxyGroup) bool { return g.Name == p.group }) {
			p.group = ""
			for _, g := range groups {
				if g.Type == "Selector" {
					p.group = g.Name
					break
				}
			}
		}
		p.groupsSig.Set(groups)
		p.groupSig.Set(p.group)
		p.fit(win)
	})
}

func delayPaletteColor(d int) s.Color {
	switch delayKindOf(d) {
	case delayGood:
		return s.Palette.Success
	case delayOK:
		return s.Palette.Warning
	case delayBad:
		return s.Palette.Danger
	}
	return s.Palette.TextMuted
}

// panelThemes caches panelTheme's light, dark and pure black themes.
var panelThemes [3]*ui.Theme

// panelTheme is mygo/ui's theme in the app's colors, as the web UI has
// them: MyGO's night blues, Tomori's blue for the accent, the members'
// hues for the states. oled turns the dark one pure black.
func panelTheme(dark, oled bool) *ui.Theme {
	i := 0
	if dark {
		i = 1
		if oled {
			i = 2
		}
	}
	if panelThemes[i] != nil {
		return panelThemes[i]
	}
	var t *ui.Theme
	if dark {
		t = ui.DarkTheme()
		t.Background, t.Surface, t.SurfaceHover, t.SurfacePressed = s.Hex("#1c1c1f"), s.Hex("#26262b"), s.Hex("#303036"), s.Hex("#3a3a41")
		t.Border, t.Text, t.TextMuted = s.Hex("#36363d"), s.Hex("#ececef"), s.Hex("#8e8e97")
		t.Accent, t.AccentHover, t.AccentPressed, t.AccentText = s.Hex("#46acdb"), s.Hex("#5db8e2"), s.Hex("#3698c6"), s.Hex("#04131b")
		t.Danger, t.Warning, t.Success = s.Hex("#ff6b61"), s.Hex("#f0c766"), s.Hex("#5cc985")
		t.Selection, t.Focus = s.RGBA(70, 172, 219, 0.22), s.RGBA(70, 172, 219, 0.55)
		if oled {
			t.Background, t.Surface, t.SurfaceHover, t.SurfacePressed = s.Hex("#000000"), s.Hex("#101012"), s.Hex("#19191c"), s.Hex("#222226")
			t.Border = s.Hex("#232327")
		}
	} else {
		t = ui.LightTheme()
		t.Surface, t.SurfaceHover, t.SurfacePressed = s.Hex("#f1f1f3"), s.Hex("#e8e8eb"), s.Hex("#dddde1")
		t.Border, t.Text, t.TextMuted = s.Hex("#dcdce1"), s.Hex("#18181b"), s.Hex("#6c6c75")
		t.Accent, t.AccentHover, t.AccentPressed, t.AccentText = s.Hex("#0b88bb"), s.Hex("#0a79a7"), s.Hex("#086a93"), s.Hex("#ffffff")
		t.Danger, t.Warning, t.Success = s.Hex("#d1333f"), s.Hex("#b26b00"), s.Hex("#1f9254")
		t.Selection, t.Focus = s.RGBA(11, 136, 187, 0.16), s.RGBA(11, 136, 187, 0.5)
	}
	t.Radius = 7
	// The panel and the speed overlay float above every app, so they are
	// rarely the key window: keep Tomori's blue as their accent rather
	// than ui's gray for a window that is not active.
	t.InactiveAccent = t.Accent
	panelThemes[i] = t
	return t
}

// current is the group the list shows, nil when there is none.
func (p *quickPanel) current() *ProxyGroup {
	for i := range p.groups {
		if p.groups[i].Name == p.group {
			return &p.groups[i]
		}
	}
	return nil
}

func (p *quickPanel) currentRead() *ProxyGroup {
	groups := p.groupsSig.Get()
	name := p.groupSig.Get()
	for i := range groups {
		if groups[i].Name == name {
			return &groups[i]
		}
	}
	return nil
}

// members are the proxies of g that the search keeps.
func (p *quickPanel) members(g *ProxyGroup) []ProxyItem {
	return filterMembers(g, p.query)
}

func filterMembers(g *ProxyGroup, query string) []ProxyItem {
	if g == nil || query == "" {
		if g == nil {
			return nil
		}
		return g.All
	}
	q := strings.ToLower(query)
	var out []ProxyItem
	for _, m := range g.All {
		if strings.Contains(strings.ToLower(m.Name), q) {
			out = append(out, m)
		}
	}
	return out
}

// contentHeight is the height the panel has, or will have.
func (p *quickPanel) contentHeight() int {
	if p.height == 0 {
		return 520
	}
	return p.height
}

// fit sizes the panel to what it shows, as a popover is: the list is as
// long as the group, up to a limit. On the main thread.
func (p *quickPanel) fit(win *mygo.Window) {
	if win == nil {
		return
	}
	g := p.current()
	rows := min(max(len(p.members(g)), 3), panelMaxRows)
	h := 281 + rows*panelRowH
	if g != nil && len(g.All) > panelSearchAt {
		h += 40
	}
	if p.ts.Source == "embedded" || p.ts.Source == "system" {
		h += 18
	}
	h = min(max(h, panelMinH), panelMaxH)
	if h == p.height {
		return
	}
	p.height = h
	win.SetContentSize(panelW, h)
	if win.IsVisible() {
		p.place(win)
	}
}

// view builds the panel.
func (p *quickPanel) view() {
	c := ui.Current()
	a := p.a
	p.ensure()

	ui.Watch(func() bool { return p.stSig.Get().OLED }, func(oled, _ bool) {
		c.SetThemes(panelTheme(false, oled), panelTheme(true, oled))
	})
	if runtime.GOOS == "darwin" {
		c.Root().Style(s.Background(s.Transparent))
	}
	ui.Shortcut(0, ui.KeyEscape, func() {
		p.hide()
	})

	trFn := func(key string) func() string {
		return func() string {
			_ = p.stSig.Get()
			return tr(a, key)
		}
	}

	// iconButton is a small button with an icon, for the header and the
	// footer.
	iconButton := func(key string, icon *ui.SVG, tipKey string, onClick func()) {
		tipFn := trFn(tipKey)
		b := ui.ButtonBase().Key(key).Style(
			s.Width(28), s.Height(28), s.Radius(7), s.Align(s.Center), s.Justify(s.Center),
			s.Hover(s.Background(s.Palette.SurfaceHover)),
		).Label(tipFn).Tooltip(tipFn)
		pressable(b)
		b.Children(func() { ui.Icon(icon).Style(s.FontSize(15), s.TextColor(s.Palette.TextMuted)) })
		b.OnClick(onClick)
	}

	// tile is a switch drawn as a tile, in the accent color while on.
	tile := func(key string, icon *ui.SVG, labelKey string, subFn func() string, onFn func() bool, onClick func()) {
		hot := ui.NewSignal(false)
		fade := ui.Animate(&ui.Transition{Colors: true, Animation: ui.Animation{Duration: 160 * time.Millisecond}})
		bgFn := func() s.Color {
			on, h := onFn(), hot.Get()
			switch {
			case on && h:
				return s.Palette.AccentHover
			case on:
				return s.Palette.Accent
			case h:
				return s.Palette.SurfaceHover
			default:
				return s.Palette.Surface
			}
		}
		fgFn := func() s.Color {
			if onFn() {
				return s.Palette.AccentText
			}
			return s.Palette.Text
		}
		mutedFn := func() s.Color {
			if onFn() {
				return s.Palette.AccentText.Alpha(0.78)
			}
			return s.Palette.TextMuted
		}
		b := ui.ButtonBase().Key(key).Style(
			s.Direction(s.Horizontal), s.Grow(1), s.Gap(9), s.Padding(9, 11), s.Radius(10),
			s.Align(s.Center), s.Background(bgFn), fade,
		)
		pressable(b)
		b.OnHover(hot.Set)
		b.Children(func() {
			ui.Icon(icon).Style(s.FontSize(17), s.TextColor(fgFn), fade)
			ui.Column().Style(s.Grow(1), s.Gap(1)).Children(func() {
				ui.Text(trFn(labelKey)).Style(s.FontSize(12.5), s.FontWeight(s.Bold), s.SingleLine(true), s.TextColor(fgFn), fade)
				ui.Text(subFn).Style(s.FontSize(11), s.SingleLine(true), s.TextColor(mutedFn), fade).ContentTransition(ui.ContentTransition{})
			})
		})
		b.OnClick(onClick)
	}

	onOff := func(on bool) string {
		_ = p.stSig.Get()
		if on {
			return tr(a, "on")
		}
		return tr(a, "off")
	}

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(10)).Children(func() {
		// Header: the core's state, and the way to the window and the settings.
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).DragWindow().Children(func() {
			dotFn := func() s.Color {
				switch p.stateSig.Get().Core.Status {
				case coremgr.StatusRunning:
					return s.Palette.Success
				case coremgr.StatusError:
					return s.Palette.Danger
				case coremgr.StatusStarting:
					return s.Palette.Warning
				default:
					return s.Palette.TextMuted
				}
			}
			ui.Box().Style(
				s.Width(8), s.Height(8), s.Radius(4),
				s.Background(dotFn),
				ui.Animate(&ui.Transition{Colors: true, Animation: ui.Animation{Duration: 240 * time.Millisecond}}),
			)
			ui.Text(a.name).Style(s.FontWeight(s.Bold), s.FontSize(14), s.SingleLine(true))
			ui.Text(func() string {
				_ = p.stSig.Get()
				return statusLabel(a, p.stateSig.Get().Core)
			}).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(12), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
			ui.Spacer()
			iconButton("settings", iconSettings, "settings", func() {
				p.hide()
				a.navigate("settings")
			})
			iconButton("dashboard", iconWindow, "dashboard", func() {
				p.hide()
				a.showMain()
			})
		})

		// Speeds, and the last seconds of the download.
		ui.Row().Style(s.Gap(6), s.Align(s.Center), s.Padding(0, 2)).Children(func() {
			ui.Icon(iconUp).Style(s.FontSize(13), s.TextColor(s.Palette.Accent))
			ui.Text(func() string { return shortRate(p.trafficSig.Get().Up) + "/s" }).Style(s.FontSize(13), s.FontWeight(s.Bold), s.FontFeatures("tnum"), s.Width(64))
			ui.Icon(iconDown).Style(s.FontSize(13), s.TextColor(s.Palette.Success))
			ui.Text(func() string { return shortRate(p.trafficSig.Get().Down) + "/s" }).Style(s.FontSize(13), s.FontWeight(s.Bold), s.FontFeatures("tnum"), s.Width(64))
			ui.Spacer()
			ui.Row().Style(s.Gap(1.5), s.Align(s.End), s.Height(20)).Children(func() {
				for i := range historyLen {
					alpha := 0.35 + 0.65*float32(i)/historyLen
					barH := func() float32 {
						hist := p.historySig.Get()
						var peak int64 = 1
						for _, v := range hist {
							peak = max(peak, v)
						}
						var v int64
						if j := i - (historyLen - len(hist)); j >= 0 {
							v = hist[j]
						}
						if v > 0 {
							return max(2, 20*float32(v)/float32(peak))
						}
						return 2
					}
					ui.Box().Key(i).Style(
						s.Width(2.5), s.Height(barH), s.Radius(1),
						s.Background(func() s.Color { return s.Palette.Success.Alpha(alpha) }),
					)
				}
			})
		})

		// Mode: three segments of one width, across the panel.
		modes := ui.Row().Key("modes").Style(s.Gap(2), s.Padding(2), s.Radius(9), s.Background(s.Palette.Surface)).Label(trFn("mode"))
		thumb := segThumb{modes.ID()}
		modes.Children(func() {
			for i, mode := range []string{"rule", "global", "direct"} {
				on := func() bool { return p.selectedSig.Get() == i }
				seg := ui.ButtonBase().Key(mode).Style(
					s.Grow(1), s.Basis(0), s.Height(28), s.Radius(7), s.Align(s.Center), s.Justify(s.Center),
					s.When(func() bool { return !on() }, s.Hover(s.Background(s.Palette.SurfaceHover))),
					hoverFade,
				)
				seg.Children(func() {
					ui.Show(on, func() {
						ui.Box().Key("thumb").Style(
							s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
							s.Radius(7), s.Background(s.Palette.Background),
							s.BorderWidth(1), s.BorderColor(s.Palette.Border),
							ui.Animate(&ui.Transition{Animation: segSlide, Position: true, Size: true, Colors: true, Shadow: true, Match: thumb}),
						)
					})
					ui.Text(trFn(mode)).Style(
						s.FontSize(13), s.SingleLine(true), s.ZIndex(1),
						s.When(on, s.FontWeight(s.Bold)),
						s.When(func() bool { return !on() }, s.TextColor(s.Palette.TextMuted)),
					)
				})
				seg.OnClick(func() {
					if p.selectedSig.Peek() == i {
						return
					}
					p.selected = i
					p.selectedSig.Set(i)
					go a.setMode("quick panel", mode)
				})
			}
		})

		// Switches.
		ui.Row().Style(s.Gap(8)).Children(func() {
			tile("sys", iconGlobe, "systemProxy", func() string { return onOff(p.sysOnSig.Get()) }, p.sysOnSig.Get, func() {
				p.sysOn = !p.sysOn
				p.sysOnSig.Set(p.sysOn)
				p.switchTile(p.sysOn, &p.sysSw, &a.sysApplying, a.setSystemProxy)
			})
			tile("tun", iconShield, "tun", func() string {
				st := p.stateSig.Get()
				if !st.TunAvailable {
					_ = p.stSig.Get()
					return tunLabel(a, st)
				}
				return onOff(p.tunOnSig.Get())
			}, p.tunOnSig.Get, func() {
				if !p.tunOn && !p.stateSig.Peek().TunAvailable {
					go a.installServiceForTun() // on once the service is in
					return
				}
				p.tunOn = !p.tunOn
				p.tunOnSig.Set(p.tunOn)
				p.switchTile(p.tunOn, &p.tunSw, &a.tunApplying, a.setTun)
			})
		})

		// The proxies of a group.
		groupNames := ui.NewMemoFunc(func() []string {
			groups := p.groupsSig.Get()
			names := make([]string, len(groups))
			for i, g := range groups {
				names[i] = g.Name
			}
			return names
		}, nil)

		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Show(func() bool { return len(groupNames.Get()) > 0 }, func() {
				dropdown(p.groupSig, groupNames).Style(s.Grow(1)).Label(trFn("group")).OnChange(func() {
					p.group = p.groupSig.Peek()
					p.query = ""
					p.querySig.Set("")
					p.fit(p.window())
				})
			}, func() {
				ui.Text(trFn("notRunning")).Style(s.TextColor(s.Palette.TextMuted), s.Grow(1))
			})
			ui.Show(func() bool { return p.currentRead() != nil }, func() {
				testingFn := p.testingSig.Get
				b := ui.ButtonBase().Key("test").Style(
					s.Width(32), s.Height(32), s.Radius(7), s.Align(s.Center), s.Justify(s.Center),
					s.Background(s.Palette.Surface),
					s.When(func() bool { return !testingFn() }, s.Hover(s.Background(s.Palette.SurfaceHover))),
				).Disabled(testingFn).Label(trFn("testDelay")).Tooltip(trFn("testDelay"))
				pressable(b)
				// The bolt and the spinner turn into each other in place.
				boltMotion := s.Of(
					s.Enter(s.Opacity(0), s.Scale(0.5)),
					s.Exit(s.Opacity(0), s.Scale(0.5)),
					ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 180 * time.Millisecond, Ease: easeOut}}),
				)
				b.Children(func() {
					ui.Show(testingFn, func() {
						ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.Align(s.Center), s.Justify(s.Center), boltMotion).Children(func() {
							ui.Spinner()
						})
					}, func() {
						ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.Align(s.Center), s.Justify(s.Center), boltMotion).Children(func() {
							ui.Icon(iconZap).Style(s.FontSize(15), s.TextColor(s.Palette.Text))
						})
					})
				})
				b.OnClick(func() {
					cur := p.current()
					if cur == nil {
						return
					}
					p.testing = true
					p.testingSig.Set(true)
					group, testURL := cur.Name, cur.TestURL
					win := p.window()
					go func() {
						a.testGroup(group, testURL)
						if win != nil {
							ctx, cancel := context.WithTimeout(a.ctx, 10*time.Second)
							defer cancel()
							p.refreshGroups(ctx, win)
							win.Update(func() {
								p.testing = false
								p.testingSig.Set(false)
							})
						}
					}()
				})
			})
		})

		ui.Show(func() bool {
			g := p.currentRead()
			return g != nil && len(g.All) > panelSearchAt
		}, func() {
			ui.SearchField(p.querySig).OnChange(func() {
				p.query = p.querySig.Peek()
				p.fit(p.window())
			})
		})

		ui.ScrollView().Style(s.Grow(1), s.Radius(10), s.Background(s.Palette.Surface), s.Padding(4, 0)).Children(func() {
			curName := func() string {
				if g := p.currentRead(); g != nil {
					return g.Name
				}
				return ""
			}
			ui.DynamicOn(curName, func(groupName string) {
				if groupName == "" {
					return
				}
				// Another group's members come in anew, rising a little.
				ui.Column().Style(
					s.Enter(s.Opacity(0), s.Y(6)),
					ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 220 * time.Millisecond, Ease: easeOut}}),
				).Children(func() {
					membersFn := func() []ProxyItem {
						return filterMembers(p.currentRead(), p.querySig.Get())
					}
					ui.For(membersFn, func(m ProxyItem) string { return m.Name }, func(member ProxyItem) {
						name := member.Name
						memberFn := func() ProxyItem {
							if cur := p.currentRead(); cur != nil {
								for _, item := range cur.All {
									if item.Name == name {
										return item
									}
								}
							}
							return member
						}
						selectableFn := func() bool {
							cur := p.currentRead()
							return cur != nil && cur.Type == "Selector"
						}
						selectedFn := func() bool {
							cur := p.currentRead()
							return cur != nil && cur.Now == name
						}
						row := ui.ButtonBase().Key(name).Style(
							s.Direction(s.Horizontal), s.Gap(8), s.Padding(0, 10), s.Height(panelRowH), s.Align(s.Center),
							s.When(selectedFn, s.Background(s.Palette.Selection)),
							s.When(func() bool { return !selectedFn() && selectableFn() }, s.Hover(s.Background(s.Palette.SurfaceHover))),
							hoverFade,
						).Disabled(func() bool { return !selectableFn() }).Tooltip(member.Type)
						row.Children(func() {
							ui.Box().Style(s.Width(14), s.Height(14)).Children(func() {
								ui.Show(selectedFn, func() {
									ui.Icon(iconCheck).Style(s.FontSize(14), s.TextColor(s.Palette.Accent), checkIn)
								})
							})
							ui.Text(name).Style(s.SingleLine(true), s.FontSize(13), s.Grow(1))
							delayFn := func() string {
								_ = p.stSig.Get()
								d := memberFn().Delay
								if d > 0 {
									return fmt.Sprintf("%d ms", d)
								}
								if d == 0 {
									return tr(a, "timeout")
								}
								return "—"
							}
							colFn := func() s.Color { return delayPaletteColor(memberFn().Delay) }
							ui.Text(delayFn).Style(
								s.FontSize(12), s.FontFeatures("tnum"),
								s.TextColor(colFn),
								ui.Animate(&ui.Transition{Colors: true, Animation: ui.Animation{Duration: 200 * time.Millisecond}}),
							).ContentTransition(numRoll)
						})
						row.OnClick(func() {
							cur := p.current()
							if cur == nil || cur.Type != "Selector" || cur.Now == name {
								return
							}
							group := cur.Name
							cur.Now = name // at once; the core confirms
							p.groupsSig.Set(slices.Clone(p.groups))
							go func() { a.notifyErr("proxies", group, a.selectProxy(context.Background(), group, name)) }()
						})
					})
				})
			})
		})

		// Footer: the tailnet, the profile, and the way out.
		ui.Column().Style(s.Gap(6)).Children(func() {
			ui.Show(func() bool {
				src := p.tsSig.Get().Source
				return src == "embedded" || src == "system"
			}, func() {
				lineFn := func() string {
					_ = p.stSig.Get()
					ts := p.tsSig.Get()
					line := tr(a, "tailscale") + ": " + tr(a, "disconnected")
					switch ts.BackendState {
					case "Running":
						line = tr(a, "tailscale") + ": " + tr(a, "connected")
						if ts.Self != nil && len(ts.Self.TailscaleIPs) > 0 {
							line += " · " + ts.Self.TailscaleIPs[0]
						}
					case "NeedsLogin":
						line = tr(a, "tailscale") + ": " + tr(a, "tsNeedsLogin")
					}
					return line
				}
				ui.Text(lineFn).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
			})

			profileNames := ui.NewMemoFunc(func() []string {
				pv := p.profilesSig.Get()
				names := make([]string, len(pv.Items))
				for i, it := range pv.Items {
					names[i] = it.Name
				}
				return names
			}, nil)

			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Show(func() bool { return len(profileNames.Get()) > 0 }, func() {
					dropdown(p.profileSig, profileNames).Style(s.Grow(1)).Label(trFn("profile")).OnChange(func() {
						name := p.profileSig.Peek()
						p.profile = name
						var uid string
						for _, it := range p.profiles.Items {
							if it.Name == name {
								uid = it.UID
								break
							}
						}
						go func() {
							if err := (Profiles{a}).Activate(context.Background(), uid); err != nil {
								a.notifyErr("profiles", tr(a, "applyFailed"), err)
							}
						}()
					})
				}, func() {
					ui.Text(trFn("noProfile")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Grow(1))
				})
				iconButton("quit", iconPower, "quit", func() {
					go a.quit()
				})
			})
		})
	})
}

package app

import (
	"context"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mygo-clash/mygo-clash/internal/app/locales"
	"github.com/mygo-clash/mygo-clash/internal/config"
	"github.com/mygo-clash/mygo-clash/internal/coreapi"
)

// pages are the pages of the main window, in the order of the navigation.
var pages = []string{"home", "proxies", "profiles", "connections", "stats", "rules", "logs", "tailscale", "connectivity", "settings"}

const trafficLen = 120 // samples of the traffic kept, one a second

// mainUI is the main window drawn by MyGo: the navigation, and the page
// it shows. Its fields below mu are the view's, read and changed on the
// main thread only (Window.Update).
type mainUI struct {
	a *App

	// fillCard has the card being built fill the cell it is in: set
	// while the home page builds its cards, whose cells are buttons.
	fillCard bool

	mu     sync.Mutex
	win    *mygo.Window
	cancel context.CancelFunc

	pal    *palette
	palSig *ui.Signal[*palette]

	frame     uint64 // frames built, for the motion that spans them

	st    config.Settings
	stSig *ui.Signal[config.Settings]

	state    AppState
	stateSig *ui.Signal[AppState]

	pv    ProfilesView
	pvSig *ui.Signal[ProfilesView]

	ts    coreapi.TailscaleStatus
	tsSig *ui.Signal[coreapi.TailscaleStatus]

	sy    SyncStatus
	sySig *ui.Signal[SyncStatus]

	info    AppInfo
	infoSig *ui.Signal[AppInfo]

	page    string
	pageSig *ui.Signal[string]
	tab     string // of the settings
	tabSig  *ui.Signal[string]

	now        coreapi.Traffic
	nowSig     *ui.Signal[coreapi.Traffic]
	up, down   []int64 // the last trafficLen seconds
	sampleAt   time.Time
	trafficVer *ui.Signal[uint64]
	memory     int64
	memorySig  *ui.Signal[int64]
	conns      int
	connsSig   *ui.Signal[int]
	connsVer   *ui.Signal[uint64]

	// runtime counts applied configurations and selection the selections
	// made elsewhere, for pages to load again.
	runtime, selection int
	runtimeSig         *ui.Signal[int]
	selectionSig       *ui.Signal[int]
	notices            []Notice
	noticeVer          *ui.Signal[uint64]

	home     homePage
	proxies  proxiesPage
	logs     logsPage
	connPage connsPage
	profs    profilesPage
	rules    rulesPage
	stats    statsPage
	cty      connectivityPage
	tsPage   tailscalePage
	viz      vizState
	settings settingsPage
	syncPg   syncPage
	dash     dashState
	nav      navState
	onb      onboarding
	tour     tourInvite
	connList []coreapi.Connection
	// The last trafficLen seconds of the core's memory and connections, and
	// the last routeLen of what each route (a chain's last proxy) brings
	// down, for the sheets' trails.
	memHist      []int64
	connHist     []int
	routeHist    map[string][]int64
	upd          *UpdateState
	updSig       *ui.Signal[*UpdateState]
	releaseNotes releaseNotesPage
}

func newMainUI(a *App) *mainUI {
	m := &mainUI{a: a, page: "home", tab: "general", up: make([]int64, trafficLen), down: make([]int64, trafficLen)}
	m.ensure()
	return m
}

// ensure allocates any signals left nil (as in unit tests constructing &mainUI{})
// from the plain struct fields on m.
func (m *mainUI) ensure() {
	if len(m.up) < trafficLen {
		up := make([]int64, trafficLen)
		copy(up[trafficLen-len(m.up):], m.up)
		m.up = up
	}
	if len(m.down) < trafficLen {
		down := make([]int64, trafficLen)
		copy(down[trafficLen-len(m.down):], m.down)
		m.down = down
	}
	if m.pal == nil {
		m.pal = mainPalette(false, false, "", "")
	}
	if m.palSig == nil {
		m.palSig = ui.NewSignal(m.pal)
	}
	if m.stSig == nil {
		m.stSig = ui.NewSignalFunc(m.st, nil)
	}
	if m.stateSig == nil {
		m.stateSig = ui.NewSignalFunc(m.state, nil)
	}
	if m.pvSig == nil {
		m.pvSig = ui.NewSignalFunc(m.pv, nil)
	}
	if m.tsSig == nil {
		m.tsSig = ui.NewSignalFunc(m.ts, nil)
	}
	if m.sySig == nil {
		m.sySig = ui.NewSignalFunc(m.sy, nil)
	}
	if m.infoSig == nil {
		m.infoSig = ui.NewSignalFunc(m.info, nil)
	}
	if m.updSig == nil {
		m.updSig = ui.NewSignalFunc(m.upd, nil)
	}
	if m.page == "" {
		m.page = "home"
	}
	if m.pageSig == nil {
		m.pageSig = ui.NewSignal(m.page)
	}
	if m.tab == "" {
		m.tab = "general"
	}
	if m.tabSig == nil {
		m.tabSig = ui.NewSignal(m.tab)
	}
	if m.nowSig == nil {
		m.nowSig = ui.NewSignal(m.now)
	}
	if m.trafficVer == nil {
		m.trafficVer = ui.NewSignal[uint64](0)
	}
	if m.memorySig == nil {
		m.memorySig = ui.NewSignal(m.memory)
	}
	if m.connsSig == nil {
		m.connsSig = ui.NewSignal(m.conns)
	}
	if m.connsVer == nil {
		m.connsVer = ui.NewSignal[uint64](0)
	}
	if m.runtimeSig == nil {
		m.runtimeSig = ui.NewSignal(m.runtime)
	}
	if m.selectionSig == nil {
		m.selectionSig = ui.NewSignal(m.selection)
	}
	if m.noticeVer == nil {
		m.noticeVer = ui.NewSignal[uint64](0)
	}
	m.home.ensure()
	m.proxies.ensure()
	m.logs.ensure()
	m.connPage.ensure()
	m.profs.ensure()
	m.rules.ensure()
	m.stats.ensure()
	m.cty.ensure()
	m.tsPage.ensure()
	m.settings.ensure()
	m.syncPg.ensure()
	m.dash.ensure()
	m.nav.ensure()
	m.onb.ensure()
	m.tour.ensure()
	m.releaseNotes.ensure()
}

func incInt(v int) int { return v + 1 }

func (m *mainUI) settingsRead() config.Settings {
	if m.stSig != nil {
		return m.stSig.Get()
	}
	return m.st
}

func (m *mainUI) stateRead() AppState {
	if m.stateSig != nil {
		return m.stateSig.Get()
	}
	return m.state
}

func (m *mainUI) pvRead() ProfilesView {
	if m.pvSig != nil {
		return m.pvSig.Get()
	}
	return m.pv
}

func (m *mainUI) tsRead() coreapi.TailscaleStatus {
	if m.tsSig != nil {
		return m.tsSig.Get()
	}
	return m.ts
}

func (m *mainUI) syRead() SyncStatus {
	if m.sySig != nil {
		return m.sySig.Get()
	}
	return m.sy
}

func (m *mainUI) infoRead() AppInfo {
	if m.infoSig != nil {
		return m.infoSig.Get()
	}
	return m.info
}

func (m *mainUI) updRead() *UpdateState {
	if m.updSig != nil {
		return m.updSig.Get()
	}
	return m.upd
}

func (m *mainUI) curPage() string {
	if m.pageSig != nil {
		return m.pageSig.Get()
	}
	return m.page
}

func (m *mainUI) setSettings(st config.Settings) {
	m.ensure()
	m.st = st
	m.stSig.Set(st)
}

func (m *mainUI) setTab(tab string) {
	m.ensure()
	m.tab = tab
	m.tabSig.Set(tab)
}

func (m *mainUI) setUpd(u *UpdateState) {
	m.ensure()
	m.upd = u
	m.updSig.Set(u)
	if m.settings.updVer != nil {
		m.settings.updVer.Update(incU64)
	}
}

func (m *mainUI) window() *mygo.Window {
	if m == nil {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.win != nil && !m.win.IsDestroyed() {
		return m.win
	}
	return nil
}

// attach makes win the window the view shows in, and follows the core's
// streams for it until it is destroyed.
func (m *mainUI) attach(win *mygo.Window) {
	m.ensure()
	m.mu.Lock()
	if m.cancel != nil {
		m.cancel()
	}
	ctx, cancel := context.WithCancel(m.a.ctx)
	m.win, m.cancel = win, cancel
	m.mu.Unlock()
	m.refresh()
	go func() {
		info, _ := AppService{m.a}.Info(ctx)
		win.Update(func() {
			m.info = info
			m.infoSig.Set(info)
		})
	}()
	go follow(ctx, m.a.traffic, func(t coreapi.Traffic) {
		win.Update(func() {
			m.now, m.sampleAt = t, time.Now()
			m.up = append(m.up[1:], t.Up)
			m.down = append(m.down[1:], t.Down)
			m.nowSig.Set(t)
			m.trafficVer.Update(func(v uint64) uint64 { return v + 1 })
		})
	})
	go follow(ctx, m.a.memory, func(v coreapi.Memory) {
		win.Update(func() {
			m.memHist = keepLast(append(m.memHist, int64(v.Inuse)), trafficLen)
			m.memory = int64(v.Inuse)
			m.memorySig.Set(m.memory)
		})
	})
	go follow(ctx, m.a.conns, func(v coreapi.Connections) {
		win.Update(func() {
			m.connList = v.Connections
			m.connHist = keepLast(append(m.connHist, len(v.Connections)), trafficLen)
			m.noteRoutes(v.Connections)
			m.conns = len(v.Connections)
			m.connsSig.Set(m.conns)
			m.connsVer.Update(func(n uint64) uint64 { return n + 1 })
		})
	})
}

// routeLen is how many seconds of each route's speed are kept.
const routeLen = 40

// noteRoutes adds a second of what each route brings down, from the
// connections now: every route seen keeps going, at nothing once idle,
// until it has been idle all its routeLen seconds.
func (m *mainUI) noteRoutes(conns []coreapi.Connection) {
	now := map[string]int64{}
	for _, cn := range conns {
		if len(cn.Chains) > 0 {
			now[cn.Chains[0]] += cn.DownloadSpeed + cn.UploadSpeed
		}
	}
	if m.routeHist == nil {
		m.routeHist = map[string][]int64{}
	}
	for r := range now {
		if _, ok := m.routeHist[r]; !ok {
			m.routeHist[r] = nil
		}
	}
	for r, h := range m.routeHist {
		h = keepLast(append(h, now[r]), routeLen)
		idle := true
		for _, v := range h {
			idle = idle && v == 0
		}
		if idle && len(h) == routeLen {
			delete(m.routeHist, r)
			continue
		}
		m.routeHist[r] = h
	}
}

// keepLast is the last n of s.
func keepLast[T any](s []T, n int) []T {
	if len(s) > n {
		return s[len(s)-n:]
	}
	return s
}

// follow calls fn with the values of a hub until ctx ends.
func follow[T any](ctx context.Context, h *hub[T], fn func(T)) {
	if h == nil {
		return
	}
	ch, stop := h.Subscribe()
	defer stop()
	for {
		select {
		case <-ctx.Done():
			return
		case v, ok := <-ch:
			if !ok {
				return
			}
			fn(v)
		}
	}
}

// refresh shows the app's state as it is now. From any goroutine.
func (m *mainUI) refresh() {
	win := m.window()
	if win == nil {
		return
	}
	a := m.a
	st, state, pv := a.settings.Get(), a.snapshot(), a.profilesView()
	var ts coreapi.TailscaleStatus
	if a.ts != nil {
		ts = a.ts.current()
	}
	var sy SyncStatus
	if a.syncer != nil {
		sy = a.syncer.statusSnapshot()
	}
	go a.noteHistory(state, pv)
	win.Update(func() {
		m.ensure()
		m.st, m.state, m.pv, m.ts, m.sy = st, state, pv, ts, sy
		m.stSig.Set(st)
		m.stateSig.Set(state)
		m.pvSig.Set(pv)
		m.tsSig.Set(ts)
		m.sySig.Set(sy)
	})
}

// applied tells the pages that a configuration was applied.
func (m *mainUI) applied() {
	if win := m.window(); win != nil {
		win.Update(func() {
			m.ensure()
			m.runtime++
			m.runtimeSig.Set(m.runtime)
		})
	}
}

// selected tells the pages that a group's selection changed elsewhere.
func (m *mainUI) selected() {
	if win := m.window(); win != nil {
		win.Update(func() {
			m.ensure()
			m.selection++
			m.selectionSig.Set(m.selection)
		})
	}
}

// notice shows a message as a toast.
func (m *mainUI) notice(n Notice) {
	if win := m.window(); win != nil {
		win.Update(func() {
			m.ensure()
			m.notices = append(m.notices, n)
			m.noticeVer.Update(func(v uint64) uint64 { return v + 1 })
		})
	}
}

// navigate shows a page: "proxies", "logs" (a tab of activity), or
// "settings/sync" for a tab of the settings; "home/<tile>" opens a tile's
// sheet, "home/" closes it; "back" goes back.
func (m *mainUI) navigate(target string) {
	page, tab, _ := strings.Cut(target, "/")
	if pl, _ := placeOf(page); pl == "" && page != "back" {
		return
	}
	set := func() {
		m.ensure()
		switch page {
		case "back":
			m.goBack()
			return
		case "home":
			m.goTo(page, "")
			// home/<tile>+page opens a tile's sheet and grows it on into its
			// page.
			key, grow := strings.CutSuffix(tab, "+page")
			if key == "nodes" {
				key = "exit"
			}
			m.setDashSheet(key, grow)
			return
		}
		m.goTo(page, tab)
	}
	if win := m.window(); win != nil {
		win.Update(set)
	} else {
		set() // before the window exists: the first frame reads it
	}
}

// goTo is navigate from the view: a page, by the name links know it by,
// and for the settings a tab of theirs.
func (m *mainUI) goTo(page, tab string) {
	pl, sub := placeOf(page)
	if pl == "" {
		return
	}
	m.show(pl, sub, "", false)
	if pl == "settings" && tab != "" {
		m.setTab(tab)
	}
}

// patch changes settings from the view, and reports a failure.
func (m *mainUI) patch(patch map[string]any) {
	m.ensure()
	mergePatch(&m.st, patch) // at once; the settings confirm
	m.stSig.Set(m.st)
	go func() {
		if _, err := (SettingsService{m.a}).Patch(context.Background(), patch); err != nil {
			m.notice(Notice{Level: "error", Message: locales.CommonFailed(), Detail: err.Error()})
		}
	}()
}

// run does work off the main thread and reports its failure in a toast;
// done, if any, runs on the main thread after it.
func (m *mainUI) run(failure string, fn func() error, done func(err error)) {
	win := m.window()
	go func() {
		err := fn()
		if err != nil && failure != "" {
			m.notice(Notice{Level: "error", Message: failure, Detail: err.Error()})
		}
		if done != nil && win != nil {
			win.Update(func() { done(err) })
		}
	}()
}

// ---- The view ----

type themeChoice struct {
	mode, accent, font string
	oled               bool
}

func (m *mainUI) view() {
	c := ui.Current()
	m.ensure()

	// The logs stream only while their page shows; it loads the recent
	// ones again when it comes back.
	ui.Watch(func() bool { return m.showing("logs") }, func(on, _ bool) {
		if !on && m.logs.started {
			m.logs.stop()
			m.logs.started, m.logs.logs = false, nil
		}
	})

	ui.Watch(func() themeChoice {
		st := m.stSig.Get()
		return themeChoice{mode: st.Theme, accent: st.Accent, font: st.FontFamily, oled: st.OLED}
	}, func(tc, _ themeChoice) {
		light := mainPalette(false, tc.oled, tc.accent, tc.font)
		dark := mainPalette(true, tc.oled, tc.accent, tc.font)
		switch tc.mode {
		case "light":
			c.SetTheme(light.Theme)
		case "dark":
			c.SetTheme(dark.Theme)
		default:
			c.SetThemes(light.Theme, dark.Theme)
		}
	})

	ui.Watch(func() *palette {
		st := m.stSig.Get()
		dark := c.Theme().Dark
		switch st.Theme {
		case "light":
			dark = false
		case "dark":
			dark = true
		}
		return mainPalette(dark, st.OLED, st.Accent, st.FontFamily)
	}, func(p, _ *palette) {
		m.pal = p
		m.palSig.Set(p)
	})

	ui.Watch(m.noticeVer.Get, func(_, _ uint64) {
		for _, n := range m.notices {
			m.toast(n)
		}
		m.notices = nil
	})

	m.toasts()

	// Back: Cmd+[ (Alt+← elsewhere), a mouse's back button, a swipe.
	back := func() { m.goBack() }
	ui.Shortcut(0, ui.KeyBack, back)
	if runtime.GOOS == "darwin" {
		ui.Shortcut(ui.Super, ui.KeyBracketLeft, back)
	} else {
		ui.Shortcut(ui.Alt, ui.KeyLeft, back)
	}

	ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Stretch)).Children(func() {
		m.sidebar()
		// A page comes in from the side of the navigation it lies on, and
		// the one it replaces goes the other way; one a sheet grew into
		// takes the sheet's place, fading in.
		n := &m.nav
		host := ui.Box().Key("pages").Style(style.Grow(1), style.Basis(0), style.MinWidth(0)).ChildExit(style.Dynamic(func() style.Attr {
			if n.instant {
				return style.Opacity(0)
			}
			return style.Of(style.Opacity(0), style.Y(-12*n.dir))
		}))
		host.Children(func() {
			ui.DynamicOn(m.pageSig.Get, func(pageName string) {
				enterY := 12 * n.dir
				if n.instant {
					enterY = 0
				}
				page := ui.Column().Style(
					style.Position(style.Absolute), style.Left(0), style.Top(0), style.Right(0), style.Bottom(0),
					style.Enter(style.Opacity(0), style.Y(enterY)),
					style.Exit(style.Opacity(0), style.Y(-enterY)),
					ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: pageMotion, Ease: easeOut}}),
				)
				page.Children(func() {
					switch pageName {
					case "home":
						m.homeView()
					case "proxies":
						m.tabbed("proxies", map[string]func(){
							"groups": func() { m.proxiesView() }, "providers": func() { m.providersView() }, "chains": func() { m.chainsView() },
						})
					case "activity":
						m.tabbed("activity", map[string]func(){
							"connections": func() { m.connectionsView() }, "stats": func() { m.statsView() }, "logs": func() { m.logsView() },
						})
					case "connectivity":
						m.connectivityView()
					case "tailscale":
						m.tailscaleView()
					case "profiles":
						m.profilesView()
					case "rules":
						m.rulesView()
					case "settings":
						m.settingsView()
					default:
						m.header(func() string { return m.T("nav." + pageName) }, nil)
						m.empty(func() string { return m.T("nav." + pageName) }, nil)
					}
				})
			})
		})
	})
	m.onboardingView()
	m.confirmDialog()
}

// toast shows a notice, with the button of its action if it has one.
func (m *mainUI) toast(n Notice) {
	c := ui.Current()
	t := ui.Toast{Title: n.Message, Description: n.Detail, Type: n.Level}
	switch n.Level {
	case "error":
		t.Timeout = 9 * time.Second
	case "warning":
		t.Timeout = 7 * time.Second
	}
	if label, do := m.noticeAction(n.Action); label != "" {
		t.Action, t.OnAction = label, do
	}
	c.AddToast(t)
}

// noticeAction is the button of a notice's action, and what it does.
func (m *mainUI) noticeAction(action string) (string, func()) {
	a := m.a
	switch action {
	case "":
		return "", nil
	case "install-service", "repair-service":
		return locales.ServiceInstall(), func() {
			m.run(locales.ServiceInstallFailed(), func() error { return System{a}.InstallService(context.Background(), false) }, nil)
		}
	case "install-tun":
		return locales.ServiceInstall(), func() { go a.installServiceForTun() }
	case "relaunch":
		return locales.ActionRelaunch(), func() { go mygo.App.Relaunch() }
	case "open-sync":
		return locales.CommonOpen(), func() { m.goTo("settings", "sync") }
	}
	return locales.CommonOpen(), func() { m.goTo("settings", "") }
}

// sidebar is the navigation: the brand, the pages, and the traffic. It
// stands on the window itself, no slab of its own: a rail of icons whose
// names show as tips, or with the names beside them when unfolded.
//
// It folds and unfolds in one continuous move: everything in it follows
// a single progress, so the icons glide to and from their places in the
// rail, each item's soft fill narrows to its icon and widens back, and
// the names and the traffic graph fade as the edge passes over them,
// rather than the layout flipping to the other state at the start.
func (m *mainUI) sidebar() {
	c := ui.Current()
	m.ensure()
	m.watchTourInvite(c)

	bar := c.TitleBar()
	collapsed := func() bool { return m.settingsRead().UI.CollapseNav }
	const wideW = float32(212)
	railW := func() float32 { return max(68, bar.Get().Left+9) }

	// k is how far folded it is: 0 unfolded, 1 a rail.
	k := ui.AnimateTo(func() float32 { return b2f(collapsed()) }, ui.Animation{Duration: navFoldDur, Ease: easeStd})
	railFn := func() bool { return collapsed() && k.Get() > 0.999 }
	fadeFn := func() float32 { return max(0, 1-k.Get()*1.7) }
	foldingFn := func() bool {
		kv := k.Get()
		return kv > 0.0001 && kv < 0.9999
	}

	dotOn := func(id string) bool {
		st := m.stateRead()
		switch id {
		case "settings":
			return st.ConfigError != "" || (st.Service.Installed && st.Service.Outdated) || len(m.syRead().Conflicts) > 0
		case "tailscale":
			return m.tsRead().BackendState == "NeedsLogin"
		case "profiles":
			return st.ConfigError != ""
		}
		return false
	}

	side := ui.Column().Key("sidebar").Style(
		style.Width(func() float32 { return lerp(wideW, railW(), k.Get()) }),
		style.NoShrink(true),
		style.Overflow(style.Clip),
	)
	side.Children(func() {
		ui.Box().Style(style.Height(func() float32 { return max(bar.Get().Height, 44) })).DragWindow()
		// Brand: the compass stays where the rail centers it.
		ui.Row().Key("brand").Style(
			style.Height(40), style.Gap(10), style.Align(style.Center), style.Overflow(style.Clip),
			style.PaddingStart(func() float32 { return lerp(18, (railW()-30)/2, k.Get()) }),
		).DragWindow().Children(func() {
			mark := ui.ButtonBase().Key("mark").Style(style.Width(30), style.Height(30), style.NoShrink(true)).Label("MyGO-Clash")
			pressable(mark)
			spin, triggerSpin := newCompassSpin()
			inviting := func() bool { return m.tourInviting() }
			m.tourTip(mark, inviting)
			mark.OnClick(func() {
				triggerSpin()
				if ui.Untrack(inviting) {
					m.playTour()
				}
			})
			ui.Effect(func() {
				_ = spin.Get()
				_ = m.tour.nudgeSig.Get()
				_ = c.Theme()
				mark.Repaint()
			})
			mark.Children(func() {
				ui.Show(inviting, func() {
					// Cut out of the ring by the window behind it.
					ui.Box().Key("tour").Style(
						style.Width(10), style.Height(10), style.Radius(5),
						style.Background(style.Palette.Accent), style.BorderWidth(2), style.BorderColor(m.cBg),
						style.Position(style.Absolute), style.Top(-2), style.InsetEnd(-2),
					)
				})
			})
			mark.Draw(func(pt *ui.Painter, r ui.Rect) {
				turn := spin.Peek() + m.tour.nudgeSig.Peek()
				drawCompass(pt, r.X+r.W/2, r.Y+r.H/2, 34, compassLook{Ring: true, Turn: turn})
			})
			ui.Show(func() bool { return !railFn() }, func() {
				ui.RichText(func() {
					ui.Text("MyGO").Style(style.FontWeight(700), style.TextColor(m.cAccentFg))
					ui.Text("-Clash").Style(style.FontWeight(700))
				}).Style(style.FontSize(15), style.SingleLine(true), style.NoShrink(true), style.Opacity(fadeFn))
			})
		})

		// The selection's soft fill slides from the place left to the one chosen.
		thumb := segThumb{side.ID()}
		itemH := func() float32 { return lerp(38, 42, k.Get()) }
		item := func(id string) {
			active := func() bool { return m.navSelected() == id }
			hot := ui.NewSignal(false)
			labelFn := func() string { return m.T("nav." + id) }
			b := ui.ButtonBase().Key(id).Style(
				style.Direction(style.Horizontal),
				style.Height(itemH),
				style.PaddingStart(func() float32 { return lerp(12, (42-19)/2, k.Get()) }),
				style.Gap(12), style.Radius(12), style.Align(style.Center), style.Justify(style.Start),
				style.Overflow(style.Clip),
				style.When(func() bool { return !active() }, style.Hover(style.Background(style.Palette.SurfaceHover))),
			).Label(labelFn)
			b.Tooltip(func() string {
				if railFn() {
					return labelFn()
				}
				return ""
			})
			b.OnHover(hot.Set)
			fg := func() style.Color {
				if active() {
					return m.cAccentFg()
				}
				if hot.Get() {
					return m.cText2()
				}
				return style.Palette.TextMuted
			}
			b.Children(func() {
				ui.Show(active, func() {
					// While the bar folds the fill keeps to its item, which
					// narrows or widens with it, rather than chasing it.
					ui.Box().Key("thumb").Style(
						style.Position(style.Absolute), style.Left(0), style.Top(0), style.Right(0), style.Bottom(0),
						style.Radius(12), style.Background(m.cAccentSoft),
						style.When(func() bool { return !foldingFn() }, ui.Animate(&ui.Transition{Match: thumb, Animation: segSlide, Position: true, Size: true, Colors: true, Shadow: true})),
					)
				})
				m.icon(placeIcons[id], 19, fg, func() bool { return active() || hot.Get() }).Style(style.ZIndex(1), style.NoShrink(true))
				ui.Show(func() bool { return dotOn(id) }, func() {
					ui.Box().Style(style.Width(7), style.Height(7), style.Radius(4), style.Background(style.Palette.Danger), style.Position(style.Absolute), style.Top(6), style.InsetEnd(6), style.ZIndex(2))
				})
				ui.Show(func() bool { return !railFn() }, func() {
					ui.Text(labelFn).Style(
						style.FontSize(13.5), style.TextColor(fg), style.SingleLine(true), style.NoShrink(true),
						style.ZIndex(1), style.Opacity(fadeFn),
						style.When(active, style.FontWeight(600)),
					)
				})
			})
			pressable(b)
			b.OnClick(func() {
				m.show(id, "", "", false)
			})
		}

		ui.Column().Style(
			style.PaddingY(18),
			style.PaddingX(func() float32 { return lerp(12, (railW()-42)/2, k.Get()) }),
			style.Gap(4), style.Grow(1),
		).Children(func() {
			ui.For(func() []string { main, _ := m.navPlaces(); return main }, func(id string) string { return id }, item)
			ui.Spacer()
			ui.For(func() []string { _, foot := m.navPlaces(); return foot }, func(id string) string { return id }, item)
		})

		// Traffic, the eye and the way to fold the navigation. The lines
		// keep to the bar's edge either way, and the two buttons glide from
		// it to the middle of the rail, from places worked out rather than
		// measured, so that nothing jerks as the numbers change.
		ui.Column().Key("foot").Style(style.Padding(10, 0, 14)).Children(func() {
			ui.Show(func() bool { return m.settingsRead().UI.TrafficGraph && !railFn() }, func() {
				// It keeps its width, the edge passing over it, and gives
				// up its height as it goes.
				ui.Box().Key("graph").Style(
					style.Height(func() float32 { return (34 + 8) * (1 - k.Get()) }),
					style.Overflow(style.Clip), style.Padding(0, 14, 0, 14),
					style.Opacity(fadeFn),
				).Children(func() {
					m.trafficGraph(40, 34, true).Style(style.Width(wideW-28), style.NoShrink(true))
				})
			})
			ui.Column().Key("rates").Style(style.Gap(8)).Children(func() {
				// Folded, each rate is centered on the column of the icons
				// above; as its digits change its width, its place glides
				// rather than jumps.
				rate := func(key string, icon *ui.SVG, col any, v func() int64) {
					var inSize ui.Reader[ui.Size]
					row := ui.Row().Key(key)
					row.Children(func() {
						in := ui.Row().Key("in").Style(style.Gap(5), style.Align(style.Center), style.NoShrink(true))
						inSize = in.Size()
						in.Children(func() {
							ui.Icon(icon).Style(style.FontSize(12), style.TextColor(readColorFn(col)), style.NoShrink(true))
							// Folded, the rate is said short. The two ways of
							// saying it swap at once rather than roll into each
							// other; within each the digits roll.
							ui.DynamicOn(collapsed, func(fold bool) {
								ui.Text(func() string {
									if fold {
										return shortRate(v())
									}
									return fmtRate(v())
								}).Style(
									style.FontSize(11.5), style.TextColor(style.Palette.TextMuted),
									style.FontFeatures("tnum"), style.SingleLine(true), style.NoShrink(true),
								).ContentTransition(numRoll)
							})
						})
					})
					center := ui.AnimateTo(func() float32 {
						return (railW() - inSize.Get().Width) / 2
					}, ui.Animation{Duration: 200 * time.Millisecond, Ease: easeStd})
					row.Style(
						style.PaddingStart(func() float32 { return lerp(14, max(0, center.Get()), k.Get()) }),
					)
				}
				rate("up", icArrowUp, m.cAccent2, func() int64 { return m.nowSig.Get().Up })
				rate("down", icArrowDown, style.Palette.Accent, func() int64 { return m.nowSig.Get().Down })

				// The two buttons side by side at the bar's edge, unfolded;
				// one above the other on the icons' column, folded, gliding
				// between the two as it folds.
				const btn, gap = float32(28), float32(4)
				mid := func() float32 { return (railW() - btn) / 2 }
				ui.Box().Key("buttons").Style(
					style.Height(func() float32 { return lerp(btn, 2*btn+gap, k.Get()) }),
					style.NoShrink(true),
				).Children(func() {
					tipFn := func() string {
						if collapsed() {
							return locales.NavExpand()
						}
						return locales.NavCollapse()
					}
					hotFold := ui.NewSignal(false)
					fold := ui.ButtonBase().Key("fold").Style(
						style.Width(28), style.Height(28), style.Radius(8),
						style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true),
						style.Hover(style.Background(style.Palette.SurfaceHover)),
						style.Position(style.Absolute),
						style.Left(func() float32 { return lerp(14, mid(), k.Get()) }),
						style.Top(0),
					).Label(tipFn).Tooltip(tipFn)
					pressable(fold)
					fold.OnHover(hotFold.Set)
					fold.Children(func() {
						ui.DynamicOn(collapsed, func(fold bool) {
							ic := icPanelLeftClose
							if fold {
								ic = icPanelLeftOpen
							}
							m.icon(ic, 15, style.Palette.TextMuted, hotFold)
						})
					})
					fold.OnClick(func() {
						next := !collapsed()
						m.st.UI.CollapseNav = next // at once; the settings confirm
						m.stSig.Set(m.st)
						m.patch(map[string]any{"ui": map[string]any{"collapseNav": next}})
					})

					eye := m.eyeButton().Style(
						style.Position(style.Absolute),
						style.Left(func() float32 { return lerp(14+btn+gap, mid(), k.Get()) }),
						style.Top(func() float32 { return lerp(0, btn+gap, k.Get()) }),
					)
					eye.OnClick(func() {
						v := !ui.Untrack(func() bool { return m.reveal() })
						m.st.UI.RevealPrivate = v
						m.stSig.Set(m.st)
						m.patch(map[string]any{"ui": map[string]any{"revealPrivate": v}})
					})
				})
			})
		})
	})
}

// reveal reports whether the addresses, places and providers the app
// hides behind dots show: the eye in the navigation, for the whole app.
func (m *mainUI) reveal() bool { return m.settingsRead().UI.RevealPrivate }

// eyeButton is the navigation's eye, which shows and hides what is
// private across the app; its eye opens and shuts as it turns.
func (m *mainUI) eyeButton() ui.Element {
	shown := func() bool { return m.reveal() }
	tipFn := func() string {
		if shown() {
			return locales.CommonHide()
		}
		return locales.CommonShow()
	}
	b := ui.ButtonBase().Key("eye").Style(
		style.Width(28), style.Height(28), style.Radius(8),
		style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true),
		style.Hover(style.Background(style.Palette.SurfaceHover)),
	).Label(tipFn).Tooltip(tipFn)
	pressable(b)
	hot := ui.NewSignal(false)
	b.OnHover(hot.Set)
	b.Children(func() {
		ui.Box().Style(style.Width(15), style.Height(15)).Children(func() {
			ui.Show(shown, func() {
				ui.Box().Style(
					style.Position(style.Absolute), style.Left(0), style.Top(0), style.Right(0), style.Bottom(0),
					style.Align(style.Center), style.Justify(style.Center), eyeTurn,
				).Children(func() { m.icon(icEyeOff, 15, style.Palette.TextMuted, hot) })
			}, func() {
				ui.Box().Style(
					style.Position(style.Absolute), style.Left(0), style.Top(0), style.Right(0), style.Bottom(0),
					style.Align(style.Center), style.Justify(style.Center), eyeTurn,
				).Children(func() { m.icon(icEye, 15, style.Palette.TextMuted, hot) })
			})
		})
	})
	return b
}

// eyeTurn is how the eye's open and shut icons turn into each other.
var eyeTurn = style.Of(
	style.Enter(style.Opacity(0), style.Scale(0.5)),
	style.Exit(style.Opacity(0), style.Scale(0.5)),
	ui.Animate(&ui.Transition{
		Colors:       true,
		Opacity:      true,
		Pose:         true,
		Animation:    ui.Animation{Duration: 220 * time.Millisecond, Ease: easeOut},
		ExitDuration: 140 * time.Millisecond,
	}),
)

// navFoldDur is how long the navigation takes to fold or unfold.
const navFoldDur = 380 * time.Millisecond

// header is the top of a page: its title, where the window drags, and
// the page's actions.
func (m *mainUI) header(title any, actions func()) {
	c := ui.Current()
	bar := c.TitleBar()
	end := func() float32 {
		v := float32(20)
		if runtime.GOOS != "darwin" {
			v += bar.Get().Right
		}
		return v
	}
	inTabs := m.nav.inTabs
	ui.Row().Style(
		style.Height(func() float32 { return max(bar.Get().Height, 44) + 8 }),
		style.PaddingStart(22), style.PaddingEnd(end),
		style.Gap(8), style.Align(style.Center), style.NoShrink(true),
	).DragWindow().Children(func() {
		// A page shown as a tab leaves its title's place to the tabs.
		showGap := func() bool { return inTabs && m.navTabsW() > 0 }
		ui.Show(showGap, func() {
			ui.Box().Style(style.Width(func() float32 { return m.navTabsW() - 6 }), style.NoShrink(true))
		}, func() {
			ui.Text(readStrFn(title)).Style(style.FontSize(18), style.FontWeight(650), style.SingleLine(true))
		})
		ui.Spacer()
		if actions != nil {
			actions()
		}
	})
}

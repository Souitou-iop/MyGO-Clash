package app

import (
	"context"
	"fmt"
	"log"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"

	"github.com/mygo-clash/mygo-clash/internal/art"
	"github.com/mygo-clash/mygo-clash/internal/config"
	"github.com/mygo-clash/mygo-clash/internal/coreapi"
	"github.com/mygo-clash/mygo-clash/internal/coremgr"
)

type paintKey struct {
	ok       bool
	variant  art.Variant
	speedOn  bool
	upRate   string
	downRate string
}

// trayUI is the tray icon and its menu.
type trayUI struct {
	a       *App
	tray    *mygo.Tray
	setIcon func([]byte, bool) error

	mu           sync.Mutex
	variant      art.Variant
	wantSys      bool
	wantTun      bool
	menuKey      string // the state the menu was built from
	menuAttached bool
	node         string // leafNode when the menu was built
	menu         *mygo.Menu
	timer        *time.Timer
	painting     bool
	paintDirty   bool
	paintDone    chan struct{}
	paintedKey   paintKey
	iconCache    map[art.Variant][]byte

	speedStop     func()
	speedOn       bool            // the traffic shows beside the icon
	speedPrimed   bool            // waits for the first startup rate sample before painting speed
	up, down      int64           // the traffic it shows
	core          coreapi.Traffic // the core's last traffic, and when it came
	coreAt        time.Time
	coreLive      bool // core reported > 0 since takeover turned on
	coreNonZero   coreapi.Traffic
	coreNonZeroAt time.Time
	sys           struct{ up, down int64 } // the machine's, from the interface counters
	takeover      bool
	takeoverAt    time.Time
	offAt         time.Time
	lastClick     time.Time

	nowFn        func() time.Time
	countersFn   func() (map[string]ifBytes, error)
	primeDelay   time.Duration
	samplePeriod time.Duration
	osName       string // test override; empty uses runtime.GOOS
}

var template = runtime.GOOS == "darwin"

func newTrayUI(a *App) *trayUI {
	t := &trayUI{a: a, variant: -1}
	initial := art.Tray(trayPx(), art.Off, template)
	t.iconCache = map[art.Variant][]byte{art.Off: initial}
	tray, err := mygo.NewTray(mygo.TrayOptions{
		Icon:           initial,
		IconIsTemplate: template,
		ToolTip:        a.name,
	})
	if err != nil {
		log.Printf("tray: %v", err) // e.g. Linux without AppIndicator
		return t
	}
	t.tray = tray
	t.setIcon = tray.SetIcon
	tray.OnClick(func() {
		// Windows: a double click opens the main window, whatever a
		// single click does; the first click has already done that.
		if t.doubleClick() {
			a.showMain()
			return
		}
		switch a.settings.Get().TrayClick {
		case "window":
			a.toggleMain()
		case "panel":
			a.panel.toggle()
		}
	})
	tray.OnRightClick(func() {
		if a.settings.Get().TrayClick != "menu" {
			t.popup()
		}
	})
	t.rebuild()
	t.speed(a.settings.Get().Tray.ShowSpeed)
	return t
}

// doubleClick reports whether this click is the second of a double click
// (Windows only).
func (t *trayUI) doubleClick() bool {
	d := doubleClickTime()
	if d == 0 {
		return false
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	now := time.Now()
	if now.Sub(t.lastClick) <= d {
		t.lastClick = time.Time{}
		return true
	}
	t.lastClick = now
	return false
}

func trayPx() int {
	if runtime.GOOS == "windows" {
		return 32
	}
	return 36
}

// popup shows the menu of a tray whose clicks do something else.
func (t *trayUI) popup() {
	t.mu.Lock()
	m := t.menu
	t.mu.Unlock()
	if t.tray == nil || m == nil {
		return
	}
	t.tray.SetMenu(m)
	t.tray.PopUpMenu()
	t.tray.SetMenu(nil)
}

func variantFor(sys, tun bool) art.Variant {
	switch {
	case tun:
		return art.Tun
	case sys:
		return art.SystemProxy
	default:
		return art.Off
	}
}

// refresh updates the icon and the tooltip from the state.
func (t *trayUI) refresh() {
	if t == nil || (t.tray == nil && t.setIcon == nil) {
		return
	}
	s := t.a.snapshot()
	sys, tun := s.SystemProxy, s.Tun
	key := menuKey(s)
	t.mu.Lock()
	if t.a != nil {
		if t.a.sysApplying.Load() > 0 {
			sys = t.wantSys
		}
		if t.a.tunApplying.Load() > 0 {
			tun = t.wantTun
		}
	}
	v := variantFor(sys, tun)
	changed := v != t.variant
	t.variant = v
	stale := key != t.menuKey
	node := t.node
	t.mu.Unlock()
	if t.tray != nil && stale {
		t.rebuild()
	}
	if changed {
		t.schedulePaint()
	}
	t.refreshSpeed()
	if t.tray != nil {
		t.tray.SetToolTip(toolTip(statusLine(t.a, s, node)))
	}
}

// menuKey is the part of the state the menu shows, outside the settings.
func menuKey(s AppState) string {
	return fmt.Sprint(s.Core.Status, s.TunAvailable, s.Service.Installed, s.Service.Outdated, s.ProfileName, s.Mode, s.SystemProxy, s.Tun)
}

func statusLabel(a *App, c coremgr.State) string {
	switch c.Status {
	case coremgr.StatusRunning:
		return tr(a, "running")
	case coremgr.StatusStarting:
		return tr(a, "starting")
	case coremgr.StatusError:
		return tr(a, "error")
	}
	return tr(a, "stopped")
}

// rebuild builds the menu again, soon: changes come in bursts.
func (t *trayUI) rebuild() {
	if t == nil || t.tray == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.timer != nil {
		t.timer.Stop()
	}
	t.timer = time.AfterFunc(250*time.Millisecond, t.build)
}

func (t *trayUI) build() {
	a := t.a
	st := a.settings.Get()
	s := a.snapshot()
	view := t.view()
	node := leafNode(view, s.Mode)
	t.mu.Lock()
	t.menuKey = menuKey(s)
	t.node = node
	t.mu.Unlock()
	item := func(key string, fn func()) *mygo.MenuItem {
		return &mygo.MenuItem{Label: tr(a, key), Click: func(*mygo.MenuItem, *mygo.Window) { fn() }}
	}
	var items []*mygo.MenuItem
	items = append(items, &mygo.MenuItem{Label: statusLine(a, s, node), Disabled: true})
	items = append(items, mygo.Separator())
	items = append(items, item("dashboard", a.showMain), item("quickPanel", func() { a.panel.toggle() }), mygo.Separator())

	modes := []*mygo.MenuItem{}
	for _, m := range []string{"rule", "global", "direct"} {
		mode := m
		modes = append(modes, &mygo.MenuItem{Label: tr(a, m), Type: mygo.MenuItemRadio, Checked: st.Clash.Mode == m,
			Click: func(*mygo.MenuItem, *mygo.Window) { go a.setMode("tray", mode) }})
	}
	if st.Tray.InlineModes {
		items = append(items, modes...)
	} else {
		items = append(items, &mygo.MenuItem{Label: tr(a, "mode") + ": " + tr(a, st.Clash.Mode), Submenu: modes})
	}

	if st.Tray.Groups != "off" {
		if groups := t.groups(view); len(groups) > 0 {
			if st.Tray.Groups == "inline" {
				items = append(items, mygo.Separator())
				items = append(items, groups...)
			} else {
				items = append(items, &mygo.MenuItem{Label: tr(a, "proxies"), Submenu: groups})
			}
		}
	}
	items = append(items, t.profiles())
	items = append(items, mygo.Separator())
	items = append(items, &mygo.MenuItem{Label: tr(a, "systemProxy"), Type: mygo.MenuItemCheckbox, Checked: st.SystemProxy.Enabled,
		Click: func(*mygo.MenuItem, *mygo.Window) { go a.toggleSystemProxy("tray") }})
	items = append(items, &mygo.MenuItem{Label: tunLabel(a, s), Type: mygo.MenuItemCheckbox, Checked: st.Tun.Enabled && s.TunAvailable,
		Click: func(*mygo.MenuItem, *mygo.Window) { go a.toggleTun("tray") }})
	if st.Tailscale.Mode != "off" {
		items = append(items, t.tailscale())
	}
	items = append(items, mygo.Separator())
	items = append(items, item("copyEnv", func() { mygo.Clipboard.WriteText(envCommand(a.settings.Get())) }))
	items = append(items, &mygo.MenuItem{Label: tr(a, "openDir"), Submenu: []*mygo.MenuItem{
		item("dataDir", func() { _ = mygo.Shell.OpenPath(a.dirs.Data) }),
		item("coreDir", func() { _ = mygo.Shell.OpenPath(a.dirs.Core) }),
		item("logsDir", func() { _ = mygo.Shell.OpenPath(a.dirs.Logs) }),
	}})
	items = append(items, &mygo.MenuItem{Label: tr(a, "more"), Submenu: []*mygo.MenuItem{
		item("restartCore", func() { go a.startCore(context.Background()) }),
		item("reapply", func() {
			go func() {
				if err := a.applyConfig(context.Background()); err != nil {
					a.notifyErr("profiles", tr(a, "applyFailed"), err)
				}
			}()
		}),
		item("updateGeo", func() {
			go func() {
				if c := a.core.Client(); c != nil {
					a.notifyErr("settings/clash", tr(a, "updateGeo"), c.UpdateGeo(context.Background()))
				}
			}()
		}),
		item("syncNow", func() {
			go func() {
				if _, err := a.syncer.run(context.Background()); err != nil {
					a.notifyErr("settings/sync", tr(a, "syncFailed"), err)
				}
			}()
		}),
		mygo.Separator(),
		item("lightweight", a.enterLightweight),
		item("checkUpdates", updater.CheckForUpdates),
		item("restartApp", func() { go mygo.App.Relaunch() }),
		item("settings", func() { a.navigate("settings") }),
	}})
	items = append(items, mygo.Separator(), item("quit", a.quit))

	menu := mygo.NewMenu(items)
	t.mu.Lock()
	t.menu = menu
	if st.TrayClick == "menu" {
		t.menuAttached = true
		t.mu.Unlock()
		t.tray.SetMenu(menu)
	} else {
		wasAttached := t.menuAttached
		t.menuAttached = false
		t.mu.Unlock()
		if wasAttached {
			t.tray.SetMenu(nil)
		}
	}
	t.refresh()
}

// view is the proxies of the running core, or nil.
func (t *trayUI) view() *ProxiesView {
	if t.a.core.Client() == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	v, err := Proxies{t.a}.View(ctx)
	if err != nil {
		return nil
	}
	return &v
}

// groups returns a submenu for each selector group, with its members.
func (t *trayUI) groups(view *ProxiesView) []*mygo.MenuItem {
	a := t.a
	if view == nil {
		return nil
	}
	var out []*mygo.MenuItem
	for _, g := range view.Groups {
		if g.Type != "Selector" || g.Hidden {
			continue
		}
		group := g
		test := &mygo.MenuItem{Label: tr(a, "testDelay"), Click: func(*mygo.MenuItem, *mygo.Window) {
			go a.testGroup(group.Name, group.TestURL)
		}}
		if testingGroup(group.Name) {
			test.Label, test.Disabled = tr(a, "testDelay")+"…", true
		}
		members := []*mygo.MenuItem{test, mygo.Separator()}
		for _, m := range g.All {
			member := m
			label := m.Name
			if d := delayLabel(a, m.Delay); d != "" {
				label += "   " + d
			}
			members = append(members, &mygo.MenuItem{Label: label, Type: mygo.MenuItemRadio, Checked: m.Name == g.Now,
				Click: func(*mygo.MenuItem, *mygo.Window) {
					go func() {
						if err := a.selectProxy(context.Background(), group.Name, member.Name); err != nil {
							a.notifyErr("proxies", group.Name, err)
						}
					}()
				}})
			if len(members) >= 82 {
				break // menus are not lists
			}
		}
		out = append(out, &mygo.MenuItem{Label: fmt.Sprintf("%s  ›  %s", g.Name, g.Now), Submenu: members})
	}
	return out
}

func (t *trayUI) profiles() *mygo.MenuItem {
	a := t.a
	v := a.profilesView()
	var items []*mygo.MenuItem
	for _, p := range v.Items {
		uid := p.UID
		items = append(items, &mygo.MenuItem{Label: p.Name, Type: mygo.MenuItemRadio, Checked: p.UID == v.Current,
			Click: func(*mygo.MenuItem, *mygo.Window) {
				go func() {
					if err := (Profiles{a}).Activate(context.Background(), uid); err != nil {
						a.notifyErr("profiles", tr(a, "applyFailed"), err)
					}
				}()
			}})
	}
	if len(items) == 0 {
		items = append(items, &mygo.MenuItem{Label: tr(a, "noProfile"), Disabled: true})
	}
	label := tr(a, "profiles")
	if s := a.snapshot(); s.ProfileName != "" {
		label += ": " + s.ProfileName
	}
	return &mygo.MenuItem{Label: label, Submenu: items}
}

func (t *trayUI) tailscale() *mygo.MenuItem {
	a := t.a
	s := a.ts.current()
	var items []*mygo.MenuItem
	state := tr(a, "disconnected")
	if s.BackendState == "Running" {
		state = tr(a, "connected")
		if s.Self != nil && len(s.Self.TailscaleIPs) > 0 {
			state += " · " + s.Self.TailscaleIPs[0]
		}
	} else if s.BackendState == "NeedsLogin" {
		state = tr(a, "tsNeedsLogin")
	}
	items = append(items, &mygo.MenuItem{Label: state, Disabled: true})
	if s.BackendState == "Running" {
		exits := []*mygo.MenuItem{{Label: tr(a, "none"), Type: mygo.MenuItemRadio, Checked: s.ExitNodeID == "",
			Click: func(*mygo.MenuItem, *mygo.Window) { go t.exitNode("") }}}
		for _, p := range s.Peers {
			if !p.ExitNodeOption {
				continue
			}
			id, label := p.ID, p.HostName
			if !p.Online {
				label += " (offline)"
			}
			exits = append(exits, &mygo.MenuItem{Label: label, Type: mygo.MenuItemRadio, Checked: p.ID == s.ExitNodeID,
				Click: func(*mygo.MenuItem, *mygo.Window) { go t.exitNode(id) }})
		}
		items = append(items, &mygo.MenuItem{Label: tr(a, "exitNode"), Submenu: exits})
		if s.Self != nil && len(s.Self.TailscaleIPs) > 0 {
			ip := s.Self.TailscaleIPs[0]
			items = append(items, &mygo.MenuItem{Label: tr(a, "copyIP") + " (" + ip + ")", Click: func(*mygo.MenuItem, *mygo.Window) { mygo.Clipboard.WriteText(ip) }})
		}
	}
	items = append(items, mygo.Separator(), &mygo.MenuItem{Label: tr(a, "adminConsole"), Click: func(*mygo.MenuItem, *mygo.Window) { _ = (Tailscale{a}).OpenAdmin() }})
	// A submenu has no checkmark: its label carries the state instead.
	label := tr(a, "tailscale")
	switch s.BackendState {
	case "Running":
		label += ": " + tr(a, "connected")
	case "NeedsLogin":
		label += ": " + tr(a, "tsNeedsLogin")
	}
	return &mygo.MenuItem{Label: label, Submenu: items}
}

func (t *trayUI) exitNode(id string) {
	if err := (Tailscale{t.a}).SetExitNode(context.Background(), id); err != nil {
		t.a.notifyErr("tailscale", tr(t.a, "exitNode"), err)
	}
}

// speed shows the traffic next to the icon (macOS), or stops showing it.
//
// Which traffic it is: while the app takes traffic over (the system proxy or
// TUN is on and the core is streaming) the core's, what goes through the
// proxy; otherwise the machine's, from the interface counters, so that the
// rate does not sit at 0 B/s with the proxy off. Showing the machine's
// always would be simpler, but with the proxy on it would add the direct
// traffic and the tunnel's overhead to what the user turned the proxy on to
// watch. Both sources are kept current all the while and the choice is made
// at every reading, so that a switch never passes through zero.
func (t *trayUI) now() time.Time {
	if t.nowFn != nil {
		return t.nowFn()
	}
	return time.Now()
}

func (t *trayUI) counters() (map[string]ifBytes, error) {
	if t.countersFn != nil {
		return t.countersFn()
	}
	return ifCounters()
}

// canShowSpeed reports whether tray traffic speed beside the icon is
// supported on this OS. Only macOS renders wide template status icons;
// Windows and Linux force tray icons into a square slot.
func (t *trayUI) canShowSpeed() bool {
	if t == nil {
		return false
	}
	if t.osName != "" {
		return t.osName == "darwin"
	}
	return runtime.GOOS == "darwin"
}

func (t *trayUI) speed(on bool) {
	if t == nil || (t.tray == nil && t.setIcon == nil) || !t.canShowSpeed() {
		return
	}
	t.mu.Lock()
	if !on {
		if t.speedStop != nil {
			t.speedStop()
			t.speedStop, t.speedOn, t.speedPrimed = nil, false, false
			t.mu.Unlock()
			t.schedulePaint()
			return
		}
		t.mu.Unlock()
		return
	}
	if t.speedStop != nil {
		t.mu.Unlock()
		return
	}
	var ch <-chan coreapi.Traffic
	unsub := func() {}
	if t.a != nil && t.a.traffic != nil {
		ch, unsub = t.a.traffic.Subscribe()
	}
	done := make(chan struct{})
	var once sync.Once
	t.speedStop = func() { once.Do(func() { close(done); unsub() }) }
	t.speedOn = true
	t.speedPrimed = false
	t.core, t.coreAt = coreapi.Traffic{}, time.Time{}
	t.coreLive = false
	t.coreNonZero, t.coreNonZeroAt = coreapi.Traffic{}, time.Time{}
	t.sys.up, t.sys.down = 0, 0
	s := t.a.snapshot()
	takeover := s.Core.Status == coremgr.StatusRunning && (s.SystemProxy || s.Tun)
	t.takeover = takeover
	if takeover {
		t.takeoverAt = t.now()
	} else {
		t.offAt = time.Time{}
	}
	primeDelay := t.primeDelay
	if primeDelay <= 0 {
		primeDelay = 250 * time.Millisecond
	}
	samplePeriod := t.samplePeriod
	if samplePeriod <= 0 {
		samplePeriod = time.Second
	}
	t.mu.Unlock()

	if ch != nil {
		go func() {
			for tr := range ch {
				ts := t.now()
				t.mu.Lock()
				t.core, t.coreAt = tr, ts
				if tr.Up > 0 || tr.Down > 0 {
					t.coreLive = true
					t.coreNonZero, t.coreNonZeroAt = tr, ts
					t.speedPrimed = true
				}
				t.mu.Unlock()
				t.refreshSpeed()
			}
		}()
	}
	go func() {
		// Take an immediate baseline sample and paint the first real rate after
		// primeDelay so startup never flashes 0 B/s for two seconds.
		var meter netRate
		if base, err := t.counters(); err == nil {
			meter.Update(t.now(), base)
		}
		sample := func() {
			if cur, err := t.counters(); err == nil {
				ts := t.now()
				up, down := meter.Update(ts, cur)
				t.mu.Lock()
				t.sys.up, t.sys.down = up, down
				t.speedPrimed = true
				t.mu.Unlock()
			} else {
				t.mu.Lock()
				t.speedPrimed = true
				t.mu.Unlock()
			}
			t.refreshSpeed()
		}
		prime := time.NewTimer(primeDelay)
		select {
		case <-done:
			prime.Stop()
			return
		case <-prime.C:
			sample()
		}
		tick := time.NewTicker(samplePeriod)
		defer tick.Stop()
		for {
			select {
			case <-done:
				return
			case <-tick.C:
				sample()
			}
		}
	}()
}

// refreshSpeed picks the source of the rate and repaints if the text
// changed.
func (t *trayUI) refreshSpeed() {
	if t == nil || !t.canShowSpeed() {
		return
	}
	s := t.a.snapshot()
	takeover := s.Core.Status == coremgr.StatusRunning && (s.SystemProxy || s.Tun)
	now := t.now()
	t.mu.Lock()
	if !t.speedOn {
		t.mu.Unlock()
		return
	}
	if takeover != t.takeover {
		t.takeover = takeover
		if takeover {
			t.takeoverAt = now
			t.coreLive = false
		} else {
			t.offAt = now
			t.coreLive = false
		}
	}
	if !t.speedPrimed {
		t.mu.Unlock()
		return
	}
	up, down := t.chooseRateLocked(now, takeover)
	same := t.paintedKey.ok && t.paintedKey.speedOn && !t.painting && trayRate(up) == trayRate(t.up) && trayRate(down) == trayRate(t.down)
	t.up, t.down = up, down
	t.mu.Unlock()
	if !same {
		t.schedulePaint()
	}
}

func (t *trayUI) chooseRateLocked(now time.Time, takeover bool) (int64, int64) {
	if takeover && !t.coreAt.IsZero() && now.Sub(t.coreAt) < 3*time.Second {
		if t.core.Up > 0 || t.core.Down > 0 {
			t.coreLive = true
			return t.core.Up, t.core.Down
		}
		// Keep showing physical rate briefly right after enabling takeover until
		// proxied connections open and /traffic carries non-zero flow.
		if !t.coreLive && !t.takeoverAt.IsZero() && now.Sub(t.takeoverAt) < 4*time.Second && (t.sys.up > 0 || t.sys.down > 0) {
			return t.sys.up, t.sys.down
		}
		return t.core.Up, t.core.Down
	}
	if !takeover && !t.offAt.IsZero() && now.Sub(t.offAt) < 2*time.Second &&
		t.sys.up == 0 && t.sys.down == 0 &&
		!t.coreNonZeroAt.IsZero() && now.Sub(t.coreNonZeroAt) < 3*time.Second {
		return t.coreNonZero.Up, t.coreNonZero.Down
	}
	return t.sys.up, t.sys.down
}

// expect shows the icon of what the settings just turned on or off,
// before the system proxy or the core has followed.
func (t *trayUI) expect(st config.Settings) {
	if t == nil {
		return
	}
	tun := st.Tun.Enabled
	if t.a != nil {
		tun = tun && t.a.snapshot().TunAvailable
	}
	t.expectSwitch(st.SystemProxy.Enabled, tun)
}

// expectSwitch updates the expected proxy/TUN icon immediately before
// settings persistence or system apply completes.
func (t *trayUI) expectSwitch(sys, tun bool) {
	if t == nil || (t.tray == nil && t.setIcon == nil) {
		return
	}
	v := variantFor(sys, tun)
	t.mu.Lock()
	t.wantSys, t.wantTun = sys, tun
	changed := v != t.variant
	t.variant = v
	t.mu.Unlock()
	if changed {
		t.schedulePaint()
	}
}

func (t *trayUI) currentPaintKeyLocked() paintKey {
	v := t.variant
	if v < 0 {
		v = art.Off
	}
	showSpeed := t.canShowSpeed() && t.speedOn && t.speedPrimed
	k := paintKey{
		ok:      true,
		variant: v,
		speedOn: showSpeed,
	}
	if showSpeed {
		k.upRate = trayRate(t.up)
		k.downRate = trayRate(t.down)
	}
	return k
}

func (t *trayUI) baseIcon(v art.Variant) []byte {
	t.mu.Lock()
	if img, ok := t.iconCache[v]; ok {
		t.mu.Unlock()
		return img
	}
	t.mu.Unlock()
	img := art.Tray(trayPx(), v, template)
	t.mu.Lock()
	if t.iconCache == nil {
		t.iconCache = make(map[art.Variant][]byte, 3)
	}
	t.iconCache[v] = img
	t.mu.Unlock()
	return img
}

// schedulePaint coalesces icon redraws onto a single painter goroutine so
// SetIcon calls never run out of order or duplicate unchanged frames.
func (t *trayUI) schedulePaint() {
	if t == nil || (t.tray == nil && t.setIcon == nil) {
		return
	}
	t.mu.Lock()
	key := t.currentPaintKeyLocked()
	if !t.painting && key == t.paintedKey {
		t.mu.Unlock()
		return
	}
	t.paintDirty = true
	if t.painting {
		t.mu.Unlock()
		return
	}
	t.painting = true
	done := make(chan struct{})
	t.paintDone = done
	t.mu.Unlock()
	go t.paintLoop(done)
}

func (t *trayUI) waitPaint() {
	if t == nil {
		return
	}
	for {
		t.mu.Lock()
		done := t.paintDone
		t.mu.Unlock()
		if done == nil {
			return
		}
		<-done
	}
}

func (t *trayUI) paintLoop(done chan struct{}) {
	for {
		t.mu.Lock()
		if !t.paintDirty {
			t.painting = false
			if t.paintDone == done {
				t.paintDone = nil
			}
			close(done)
			t.mu.Unlock()
			return
		}
		t.paintDirty = false
		key := t.currentPaintKeyLocked()
		if key == t.paintedKey {
			t.mu.Unlock()
			continue
		}
		up, down := t.up, t.down
		setIcon := t.setIcon
		t.mu.Unlock()

		icon := t.baseIcon(key.variant)
		if key.speedOn {
			icon = speedIcon(icon, up, down, key.variant == art.Off)
		}
		if setIcon != nil {
			_ = setIcon(icon, template)
		}

		t.mu.Lock()
		t.paintedKey = key
		t.mu.Unlock()
	}
}

// shortRate formats bytes per second in at most 5 characters.
func shortRate(b int64) string {
	units := []string{"B", "K", "M", "G"}
	f := float64(b)
	i := 0
	for f >= 1000 && i < len(units)-1 {
		f /= 1024
		i++
	}
	if f < 10 && i > 0 {
		return strings.TrimSuffix(fmt.Sprintf("%.1f", f), ".0") + units[i]
	}
	return fmt.Sprintf("%.0f%s", f, units[i])
}

// tunLabel names TUN mode in the tray and the quick panel, with what
// turning it on takes when the service is missing or outdated.
func tunLabel(a *App, s AppState) string {
	switch {
	case s.TunAvailable:
		return tr(a, "tun")
	case s.Service.Installed && s.Service.Outdated:
		return tr(a, "tunUpdate")
	}
	return tr(a, "tunNeeds")
}

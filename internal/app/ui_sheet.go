package app

import (
	"cmp"
	"context"
	"fmt"
	"hash/fnv"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mygo-clash/mygo-clash/internal/app/locales"
	"github.com/mygo-clash/mygo-clash/internal/coreapi"
	"github.com/mygo-clash/mygo-clash/internal/coremgr"
	"github.com/mygo-clash/mygo-clash/internal/profiles"
	"github.com/mygo-clash/mygo-clash/internal/tools"
	"github.com/mygo-clash/mygo-clash/internal/usage"
)

// Every tile of the home page opens into a sheet of its details, which
// grows out of the tile, from its place and its size, over the page, and
// shrinks back into it as it closes: from where it came, back to where it
// came from. A sheet turned back on its way goes back from where it is.
// Esc, a press beside the sheet, or one on its title closes it.

// noteTile keeps where a tile that opens a sheet is, for its sheet to grow
// from and shrink back to.
func (m *mainUI) noteTile(key string, e ui.Element) {
	d := &m.dash
	if d.tiles == nil {
		d.tiles = map[string]ui.Rect{}
	}
	m.registerTileEl(key, e)
	if r := e.LayoutBounds(); r.W > 0 {
		d.tiles[key] = r
	}
}

func (m *mainUI) tileRectFor(key string) (ui.Rect, bool) {
	d := &m.dash
	if el := d.tileEls[key]; el.ID() != 0 {
		if r := el.LayoutBounds(); r.W > 0 {
			return r, true
		}
	}
	r, ok := d.tiles[key]
	return r, ok
}

// openSheet opens the sheet of the tile key. While another closes, the
// press lands on what covers the page, so a sheet only ever grows from the
// tile it shrinks back to.
func (m *mainUI) openSheet(key string) {
	d := &m.dash
	d.ensure()
	if d.sheetKey != "" && d.sheetKey != key {
		return
	}
	switch key {
	case "card:ip":
		m.ctySetView(ctyExit)
	case "card:test":
		m.ctySetView(ctySites)
	}
	d.sheet, d.sheetKey = key, key
	d.sheetSig.Set(key)
	d.sheetKeySig.Set(key)
	d.animTick.Update(func(v uint64) uint64 { return v + 1 })
}

// tween is a value going from one number to another over a time, which a
// change on its way turns back from where it is.
type tween struct {
	from, to float32
	start    time.Time
	dur      time.Duration
}

// at is the value at now.
func (t *tween) at(now time.Time) float32 {
	if t.dur <= 0 || now.Sub(t.start) >= t.dur {
		return t.to
	}
	e := float32(now.Sub(t.start)) / float32(t.dur)
	if e < 0 {
		e = 0
	}
	return t.from + (t.to-t.from)*sheetEase(e)
}

// moving reports whether it is on its way at now.
func (t *tween) moving(now time.Time) bool { return t.dur > 0 && now.Sub(t.start) < t.dur }

// set sends it to v over d, from where it is at now.
func (t *tween) set(now time.Time, v float32, d time.Duration) {
	t.from, t.to, t.start, t.dur = t.at(now), v, now, d
}

// hold puts it at v, still.
func (t *tween) hold(v float32) { *t = tween{from: v, to: v} }

var sheetEase = ui.CubicBezier(0.6, 0, 0.3, 1)

// sheetDurations are how long a sheet takes to open or close, and to grow
// on into its page or back: less motion fades them, quickly.
func sheetDurations() (open, full time.Duration) {
	c := ui.Current()
	if ui.Untrack(func() bool { return c.Preferences().ReduceMotion }) {
		return 140 * time.Millisecond, 140 * time.Millisecond
	}
	return 420 * time.Millisecond, 260 * time.Millisecond
}

// stepSheet moves the sheet on, frame by frame: where it is open, and
// grown into its page. A sheet grown all the way gives way to the page;
// one back from it shrinks to its sheet, then into its tile.
func (m *mainUI) stepSheet(now time.Time) bool {
	d := &m.dash
	d.ensure()
	od, fd := sheetDurations()
	if d.backStart {
		d.backStart = false
		d.full.set(now, 0, fd)
	}
	if want := b2f(d.sheet != ""); d.open.to != want {
		d.open.set(now, want, od)
	}
	if d.backing && !d.full.moving(now) {
		d.backing, d.sheet = false, ""
		d.backingSig.Set(false)
		d.sheetSig.Set("")
		d.open.set(now, 0, od)
	}
	// The home page that the page grown into replaces goes as it was last
	// drawn, under the sheet grown over it; it is put away the next time
	// it shows.
	if d.leftFull {
		d.leftFull, d.sheet, d.sheetKey = false, "", ""
		d.sheetSig.Set("")
		d.sheetKeySig.Set("")
		d.open.hold(0)
		d.full.hold(0)
	}
	if d.toPlace != "" && !d.full.moving(now) && d.full.to == 1 {
		place, tab, tile := d.toPlace, d.toTab, d.sheetKey
		d.toPlace, d.toTab, d.leftFull = "", "", true
		d.toPlaceSig.Set("")
		d.openVal.Set(1)
		d.fullVal.Set(1)
		m.show(place, tab, tile, false)
		return false
	}
	if d.growAfter && d.open.to == 1 && !d.open.moving(now) {
		d.growAfter = false
		m.growIntoPage(d.sheetKey)
	}
	open := d.open.at(now)
	full := d.full.at(now)
	d.openVal.Set(open)
	d.fullVal.Set(full)
	if !(open > 0.001 || full > 0.001) && d.sheet == "" && d.toPlace == "" {
		if d.sheetKey != "" {
			d.sheetKey = ""
			d.sheetKeySig.Set("")
		}
		return false
	}
	return d.open.moving(now) || d.full.moving(now)
}

// sheetBack brings the sheet of tile back from the page it grew into:
// over the home page at first, shrinking to the sheet, then into the tile.
func (m *mainUI) sheetBack(tile string) {
	d := &m.dash
	d.ensure()
	d.sheet, d.sheetKey, d.leftFull = tile, tile, false
	d.sheetSig.Set(tile)
	d.sheetKeySig.Set(tile)
	d.open.hold(1)
	d.full.hold(1)
	d.openVal.Set(1)
	d.fullVal.Set(1)
	d.backing, d.backStart = true, true
	d.backingSig.Set(true)
	d.animTick.Update(func(v uint64) uint64 { return v + 1 })
}

// sheetPlace is the page a sheet grows into: its place and its tab.
func (m *mainUI) sheetPlace(key string) (place, tab string) {
	switch key {
	case "compass", "card:system":
		return "settings", ""
	case "exit", "routes":
		return "proxies", "groups"
	case "mode":
		return "rules", ""
	case "speed", "today":
		return "activity", "stats"
	case "apps":
		return "activity", "connections"
	case "card:profile":
		return "profiles", ""
	case "card:tailscale":
		return "tailscale", ""
	case "card:ip":
		return "connectivity", ""
	case "card:test":
		return "connectivity", ""
	case "card:core":
		return "activity", "logs"
	}
	if strings.HasPrefix(key, "group:") {
		return "proxies", "groups"
	}
	return "home", ""
}

// growIntoPage grows the open sheet on into the page of its tile, the
// navigation's selection going there at once.
func (m *mainUI) growIntoPage(key string) {
	c := ui.Current()
	d := &m.dash
	d.ensure()
	place, tab := m.sheetPlace(key)
	if place == "home" || d.toPlace != "" {
		return
	}
	switch key {
	case "compass":
		m.setTab("network")
	case "card:system":
		m.setTab("advanced")
	case "card:ip":
		m.ctySetView(ctyExit)
	case "card:test":
		m.ctySetView(ctySites)
	}
	if g := m.sheetGroup(key); g != nil {
		m.proxies.ensure()
		m.proxies.dial.Set(g.Name)
	}
	_, fd := sheetDurations()
	d.toPlace, d.toTab = place, tab
	d.toPlaceSig.Set(place)
	d.full.set(c.Now(), 1, fd)
	d.animTick.Update(func(v uint64) uint64 { return v + 1 })
	m.setNavAhead(place)
}

// homeSheet draws the open sheet over the stage, growing from its
// tile to its place, and on to the whole stage.
func (m *mainUI) homeSheet(stageEl ui.Element, sb ui.Reader[ui.Size], key string) {
	c := ui.Current()
	d := &m.dash
	d.ensure()
	endsFn := func() (ui.Rect, ui.Rect) {
		sz := sb.Get()
		sbPos := stageEl.LayoutBounds()
		stageRect := ui.Rect{X: sbPos.X, Y: sbPos.Y, W: sz.Width, H: sz.Height}
		if stageRect.W <= 0 {
			stageRect = sbPos
		}
		tile, ok := m.tileRectFor(key)
		bar := c.TitleBar().Get()
		return sheetEnds(stageRect, tile, ok, c.Preferences().ReduceMotion, max(bar.Height, 44)+8)
	}
	rFn := func() ui.Rect {
		from, to := endsFn()
		sz := sb.Get()
		k := d.openVal.Get()
		f := d.fullVal.Get()
		return sheetFrame(sheetFrame(from, to, k), ui.Rect{W: sz.Width, H: sz.Height}, f)
	}
	var pressPos ui.Point
	// Beside the sheet, the page dims; a press there closes the sheet, or,
	// on the tile it shrinks back to, opens it again.
	scrim := ui.ButtonBase().Key("scrim").Style(
		style.Position(style.Absolute), style.Left(0), style.Top(0),
		style.Width(func() float32 { return sb.Get().Width }),
		style.Height(func() float32 { return sb.Get().Height }),
		style.Background(func() style.Color {
			return m.palette().Theme.Background.Alpha(0.62 * d.openVal.Get())
		}),
		style.Cursor(style.CursorDefault),
	).Label(locales.CommonClose)
	scrim.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerPress {
			pressPos = ui.Point{X: ev.X, Y: ev.Y}
		}
	})
	scrim.OnClick(func() {
		if d.toPlace != "" || d.backing {
			return
		}
		if d.sheet != "" {
			m.setSheet("")
			return
		}
		from, _ := endsFn()
		if from.Contains(pressPos) {
			m.setSheet(key)
		}
	})
	// Grown into its page, the sheet becomes the window's ground, square.
	sheet := ui.Column().Key("sheet-" + key).Style(
		style.Position(style.Absolute),
		style.Left(func() float32 { return rFn().X }),
		style.Top(func() float32 { return rFn().Y }),
		style.Width(func() float32 { return rFn().W }),
		style.Height(func() float32 { return rFn().H }),
		style.Background(func() style.Color {
			p := m.palette()
			return p.Card.Mix(p.Theme.Background, d.fullVal.Get())
		}),
		style.Radius(func() float32 { return tileRadius * (1 - d.fullVal.Get()) }),
		style.Overflow(style.Clip),
		style.Shadow(func() style.BoxShadow {
			k, f := d.openVal.Get(), d.fullVal.Get()
			return style.BoxShadow{X: 0, Y: 12, Blur: 34, Spread: 0, Color: style.RGBA(0, 0, 0, 0.16*k*(1-f))}
		}),
		ui.LiveOpacity(func() float32 {
			if c.Preferences().ReduceMotion {
				return d.openVal.Get()
			}
			return 1
		}),
	)
	// Its content keeps the size it has open, and shows as the sheet nears
	// it, so that nothing reflows on the way; it fades as the sheet grows
	// on into its page.
	fadeFn := func() float32 {
		k, f := d.openVal.Get(), d.fullVal.Get()
		return float32(math.Max(0, math.Min(1, float64((k-0.45)/0.55)))) * float32(math.Max(0, 1-float64(f)*1.6))
	}
	busyFn := func() bool { return d.toPlaceSig.Get() != "" || d.backingSig.Get() }
	sheet.Children(func() {
		in := ui.Column().Key("in").Style(
			style.Width(func() float32 { _, to := endsFn(); return to.W }),
			style.Height(func() float32 { _, to := endsFn(); return to.H }),
			style.Gap(16), style.Padding(20, 22, 22),
			ui.LiveOpacity(fadeFn),
		).IgnoreInput(busyFn)
		in.Children(func() {
			ui.Row().Key("head").Style(style.Gap(10), style.Align(style.Center), style.NoShrink(true)).Children(func() {
				// The title is the tile pressed again: it closes the sheet.
				title := ui.ButtonBase().Key("title").Style(
					style.Direction(style.Horizontal), style.Grow(1), style.Basis(0),
					style.MinWidth(0), style.Height(36), style.Align(style.Center), style.Justify(style.Start),
				).Label(locales.CommonClose)
				title.Children(func() {
					ui.Text(func() string { return m.sheetTitle(key) }).Style(style.FontSize(24), style.FontWeight(680), style.SingleLine(true))
				})
				title.OnClick(func() {
					m.setSheet("")
				})
				m.sheetActions(key)
				if pl, _ := m.sheetPlace(key); pl != "home" {
					m.bigChip("full", locales.HomeFullPage, icSquareArrowOutUpRight, false, false).OnClick(func() {
						m.growIntoPage(key)
					})
				}
				m.iconButton("close", icX, locales.CommonClose).Style(style.Width(36), style.Height(36)).OnClick(func() {
					m.setSheet("")
				})
			})
			bodyWFn := func() float32 {
				_, to := endsFn()
				return to.W - 44
			}
			ui.Column().Key("body").Style(style.Grow(1), style.Basis(0), style.MinHeight(0), style.Gap(14)).Children(func() {
				m.sheetBody(key, bodyWFn)
			})
		})
	})
}

// sheetEnds are where a sheet starts and ends, inside the stage sb: from
// its tile, where the tile was last laid out (if known), to the stage
// under its header (top high) less the page's margins. With less motion it starts where it ends, and only
// fades.
func sheetEnds(sb, tile ui.Rect, known, still bool, top float32) (from, to ui.Rect) {
	to = ui.Rect{X: 22, Y: top, W: max(0, sb.W-44), H: max(0, sb.H-22-top)}
	from = to
	if known && !still {
		from = ui.Rect{X: tile.X - sb.X, Y: tile.Y - sb.Y, W: tile.W, H: tile.H}
	}
	return from, to
}

// sheetFrame is the sheet k of the way from from to to: wherever k turns,
// the sheet goes on from where it is.
func sheetFrame(from, to ui.Rect, k float32) ui.Rect {
	lerp := func(a, b float32) float32 { return a + (b-a)*k }
	return ui.Rect{X: lerp(from.X, to.X), Y: lerp(from.Y, to.Y), W: lerp(from.W, to.W), H: lerp(from.H, to.H)}
}

// sheetTitle names the sheet of a tile.
func (m *mainUI) sheetTitle(key string) string {
	switch key {
	case "compass":
		return locales.HomeTakeover()
	case "exit", "routes":
		if g, _ := m.heroGroup(); g != nil && key == "exit" {
			return g.Name
		}
		return locales.HomeOtherRoutes()
	case "mode":
		return locales.HomeMode()
	case "speed":
		return locales.HomeSpeedNow()
	case "apps":
		return locales.HomeWhoUses()
	case "today":
		return locales.HomeTraffic()
	case "card:profile":
		return locales.HomeProfile()
	case "card:tailscale":
		return "Tailscale"
	case "card:ip":
		return locales.HomeCardIp()
	case "card:test":
		return locales.HomeSites()
	case "card:core":
		return locales.HomeCore()
	case "card:system":
		return locales.HomeSystem()
	}
	return strings.TrimPrefix(key, "group:")
}

// sheetGroup is the group a sheet shows the nodes of, if it does.
func (m *mainUI) sheetGroup(key string) *ProxyGroup {
	g, byName := m.heroGroup()
	if key == "exit" || key == "routes" {
		return g // the other routes are in the exit's sheet
	}
	if name, ok := strings.CutPrefix(key, "group:"); ok {
		return byName[name]
	}
	return nil
}

// sheetActions are the buttons on a sheet's title line, before the way to
// its page and the one that closes it.
func (m *mainUI) sheetActions(key string) {
	h := &m.home
	h.ensure()
	ui.Show(func() bool {
		_ = h.viewSig.Get()
		return m.sheetGroup(key) != nil
	}, func() {
		m.bigChip("test", locales.ProxiesTestGroup, icZap, false, h.testingSig).OnClick(func() {
			if g := m.sheetGroup(key); g != nil && !h.testing {
				m.homeTest(g, nil)
			}
		})
	})
}

// sheetBody fills the sheet of a tile, w wide.
func (m *mainUI) sheetBody(key string, w func() float32) {
	runningFn := func() bool { return m.stateRead().Core.Status == coremgr.StatusRunning }
	scroll := func(fn func()) {
		gutter(ui.ScrollView().Key("scroll").Style(style.Grow(1), style.Gap(14)), 16).Children(fn)
	}
	switch key {
	case "compass", "mode":
		scroll(func() { m.takeoverSheet(w) })
	case "speed":
		scroll(func() { m.speedSheet() })
	case "apps":
		m.appsSheet()
	case "today":
		scroll(func() { m.todaySheet() })
	case "card:profile":
		scroll(func() { m.profileSheet(w) })
	case "card:tailscale":
		scroll(func() { m.tailnetSheet(w) })
	case "card:ip":
		// The page it grows into opens at the addresses.
		m.ctyInit()
		scroll(func() { m.ipSheet(runningFn) })
	case "card:test":
		m.ctyInit()
		m.ctyStart(ui.Untrack(runningFn))
		scroll(func() { m.sitesDetail(runningFn) })
	case "card:core":
		scroll(func() { m.machineSheet(w, false) })
	case "card:system":
		scroll(func() { m.machineSheet(w, true) })
	default:
		if strings.HasPrefix(key, "group:") || key == "exit" || key == "routes" {
			scroll(func() {
				hero := key == "exit" || key == "routes"
				ui.Show(func() bool {
					_ = m.home.viewSig.Get()
					return m.sheetGroup(key) != nil
				}, func() {
					m.groupSheet(key, hero, w)
				}, func() {
					m.empty(locales.HomeNoGroups, nil)
				})
			})
		} else {
			m.empty(locales.HomeNoGroups, nil)
		}
	}
}

// sheetDialogs are the dialogs what the sheets reuse from their pages may
// open, while those sheets show.
func (m *mainUI) sheetDialogs() {
	d := &m.dash
	d.ensure()
	runningFn := func() bool { return m.stateRead().Core.Status == coremgr.StatusRunning }
	ui.DynamicOn(d.sheetKeySig.Get, func(sk string) {
		switch sk {
		case "card:test":
			m.sitesDialog(runningFn)
		case "apps":
			m.connDetail()
		}
	})
}

// sheetRow is a line of a sheet: a title, what it says under it, and a
// control at its end, on a step of grey.
func (m *mainUI) sheetRow(key, title, desc any, descCol any, control func()) {
	ui.Row().Key(key).Style(style.Padding(16, 18), style.Gap(14), style.Radius(14), style.Background(m.cSurface2), style.Align(style.Center)).Children(func() {
		ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(3)).Children(func() {
			ui.Text(readStrFn(title)).Style(style.FontSize(16), style.FontWeight(650), style.SingleLine(true))
			descFn := readStrFn(desc)
			ui.Show(func() bool { return descFn() != "" }, func() {
				ui.Text(descFn).Style(style.FontSize(13), style.TextColor(readColorFn(descCol)))
			})
		})
		if control != nil {
			control()
		}
	})
}

// takeoverSheet is the switch that takes traffic over, large, in the ring
// of today's hours, lit where it took traffic over; what is true now; the
// two ways of taking over, each with its switch and what goes through it;
// and the three modes, each drawn as what it does to traffic.
func (m *mainUI) takeoverSheet(w any) {
	m.sheetSplit(w, func() {
		m.sheetSection("dial", 0, func() { m.takeoverHero() })
	}, func() {
		m.sheetSection("ways", 1, func() { m.takeoverWays() })
		m.sheetSection("modes", 2, func() { m.modeCards() })
	})
}

// takeoverHero is the dial in the ring of today, and what is true now.
func (m *mainUI) takeoverHero() {
	onFn := func() bool {
		s := m.stateRead()
		return s.Core.Status == coremgr.StatusRunning && (s.SystemProxy || s.Tun)
	}
	now := time.Now()
	lit := takeoverOn(m.sheetHistory().Takeover, now)
	nowTick := (now.Hour()*60 + now.Minute()) / 20
	stateFn := func() string {
		s := m.stateRead()
		running := s.Core.Status == coremgr.StatusRunning
		switch {
		case s.Core.Status == coremgr.StatusStarting:
			return locales.HomeStateStarting()
		case s.Core.Status == coremgr.StatusError:
			return locales.HomeStateError()
		case !running:
			return locales.HomeStateStopped()
		case s.Tun:
			return locales.HomeStateTun()
		case s.SystemProxy:
			return locales.HomeStateOn()
		default:
			return locales.HomeStateOff()
		}
	}
	colFn := func() style.Color {
		p := m.palette()
		s := m.stateRead()
		switch {
		case s.Core.Status == coremgr.StatusStarting, s.Core.Status != coremgr.StatusRunning && s.Core.Status != coremgr.StatusError:
			return p.Warning
		case s.Core.Status == coremgr.StatusError:
			return p.Danger
		default:
			return p.Text
		}
	}
	m.panel("hero", func() {
		ui.Column().Style(style.Align(style.Center), style.Gap(14), style.Padding(6, 0, 4)).Children(func() {
			ui.Box().Key("ring").Style(style.Width(232), style.Height(232), style.NoShrink(true)).Children(func() {
				m.tickRing("ticks", 232, func(i int) bool { return lit[i] || (onFn() && i == nowTick) }, nowTick).Style(style.Position(style.Absolute), style.Left(0), style.Top(0))
				ui.Box().Key("dial-slot").Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Right(0), style.Bottom(0), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
					m.takeoverDial(float32(168))
				})
			})
			ui.Box().Style(style.Height(32), style.NoShrink(true)).Children(func() {
				ui.DynamicOn(stateFn, func(st string) {
					ui.Text(st).Key("state-"+st).Style(
						style.FontSize(22), style.FontWeight(650),
						style.TextColor(colFn), style.SingleLine(true),
						ui.Animate(&ui.Transition{Pose: true, Colors: true, Animation: ui.Animation{Duration: 320 * time.Millisecond, Ease: easeOut}}),
						style.Enter(style.Opacity(0), style.Y(10)),
						style.Exit(style.Opacity(0), style.Y(-8)),
					)
				})
			})
			ui.Row().Style(style.Gap(24)).Children(func() {
				m.stat("core", locales.HomeCore, func() string { return strings.TrimSpace("mihomo " + m.stateRead().Core.CoreVersion) })
				m.stat("conns", locales.HomeConnections, func() string { return fmt.Sprint(m.connsSig.Get()) })
				m.stat("mem", locales.HomeMemory, func() string { return fmtBytes(m.memorySig.Get()) })
			})
		})
	})
}

// takeoverWays are the two ways of taking traffic over, side by side, each
// with its switch, what it does now and how many connections go through
// it.
func (m *mainUI) takeoverWays() {
	h, a := &m.home, m.a
	h.ensure()
	runningFn := func() bool { return m.stateRead().Core.Status == coremgr.StatusRunning }
	set := func(path string, on bool) {
		m.setHomeBusy("takeover")
		m.run(locales.CommonFailed(), func() error {
			_, err := (SettingsService{a}).Patch(context.Background(), patchPath(path, on))
			return err
		}, func(error) { m.setHomeBusy("") })
	}
	type tunCounts struct{ viaTun, viaPort int }
	countsMemo := ui.NewMemoFunc(func() tunCounts {
		_ = m.connsVer.Get()
		var c tunCounts
		for _, cn := range m.connList {
			if strings.EqualFold(cn.Metadata.Type, "tun") {
				c.viaTun++
			} else {
				c.viaPort++
			}
		}
		return c
	}, nil)
	way := func(key string, title, desc func() string, descCol func() style.Color, active func() bool, conns func() int, control func()) {
		bg := ui.AnimateColorTo(func() style.Color {
			p := m.palette()
			if active() {
				return p.AccentSoft
			}
			return p.Surface2
		}, ui.Animation{Duration: 200 * time.Millisecond})
		box := ui.Column().Key(key).Style(
			style.Grow(1), style.Basis(0), style.MinWidth(220),
			style.Padding(16, 18), style.Gap(8), style.Radius(16),
			style.Background(bg.Get),
		)
		box.Children(func() {
			ui.Row().Style(style.Gap(10), style.Align(style.Center)).Children(func() {
				ui.Text(title).Style(
					style.FontSize(16), style.FontWeight(650), style.SingleLine(true), style.Grow(1),
					style.TextColor(func() style.Color {
						p := m.palette()
						if active() {
							return p.AccentFg
						}
						return p.Text
					}),
				)
				control()
			})
			ui.Text(desc).Style(style.FontSize(12.5), style.TextColor(descCol))
			ui.Show(active, func() {
				ui.Text(func() string { return locales.HomeConns(fmt.Sprint(conns())) }).Key("n").Style(
					style.FontSize(12.5), style.FontWeight(600), style.TextColor(m.cText2), style.FontFeatures("tnum"),
					revealIn,
				).ContentTransition(numRoll)
			})
		})
	}
	sysSw := ui.NewSignal(ui.Untrack(m.settingsRead).SystemProxy.Enabled)
	ui.Watch(func() bool { return m.settingsRead().SystemProxy.Enabled }, func(v, _ bool) { sysSw.Set(v) })
	tunSw := ui.NewSignal(ui.Untrack(m.settingsRead).Tun.Enabled)
	ui.Watch(func() bool { return m.settingsRead().Tun.Enabled }, func(v, _ bool) { tunSw.Set(v) })
	ui.Row().Style(style.Gap(12), style.Wrap(true)).Children(func() {
		sysDescFn := func() string {
			s := m.stateRead()
			st := m.settingsRead()
			switch {
			case s.SystemProxyError != "":
				return s.SystemProxyError
			case s.SystemProxy:
				return fmt.Sprintf("%s:%d", st.SystemProxy.Host, s.MixedPort)
			default:
				return locales.HomeSysproxyOff()
			}
		}
		sysColFn := func() style.Color {
			p := m.palette()
			if m.stateRead().SystemProxyError != "" {
				return p.Danger
			}
			return p.TextMuted
		}
		way("sys", locales.SettingsSystemProxy, sysDescFn, sysColFn, func() bool { return m.stateRead().SystemProxy }, func() int { return countsMemo.Get().viaPort }, func() {
			ui.Switch(sysSw, "").Key("sw").Label(locales.SettingsSystemProxy).Disabled(func() bool { return !runningFn() || h.busySig.Get() != "" }).OnChange(func() {
				set("systemProxy.enabled", sysSw.Peek())
			})
		})
		tunDescFn := func() string {
			s := m.stateRead()
			st := m.settingsRead()
			switch {
			case s.Tun:
				return locales.HomeTunOn() + " · " + st.Tun.Stack
			case s.TunAvailable:
				return locales.HomeTunOff()
			case s.Service.Updating:
				return locales.ServiceUpdating()
			case s.Service.Installed && s.Service.Outdated:
				return locales.HomeTunServiceOutdated()
			default:
				return locales.HomeTunNeedsService()
			}
		}
		way("tun", func() string { return "TUN" }, tunDescFn, m.cTextMuted, func() bool { return m.stateRead().Tun }, func() int { return countsMemo.Get().viaTun }, func() {
			tunKindFn := func() string {
				s := m.stateRead()
				if s.TunAvailable {
					return "switch"
				}
				if s.Service.Supported {
					return "install"
				}
				return "none"
			}
			ui.DynamicOn(tunKindFn, func(kind string) {
				switch kind {
				case "switch":
					ui.Switch(tunSw, "").Key("sw").Label("TUN").Disabled(func() bool { return !runningFn() || h.busySig.Get() != "" }).OnChange(func() {
						set("tun.enabled", tunSw.Peek())
					})
				case "install":
					ui.Show(func() bool { return h.busySig.Get() == "svc" || m.stateRead().Service.Updating }, func() {
						ui.Spinner()
					}, func() {
						m.button("svc", locales.ServiceInstall, nil, "").OnClick(func() {
							m.setHomeBusy("svc")
							m.run("", func() error { a.installServiceForTun(); return nil }, func(error) { m.setHomeBusy("") })
						})
					})
				}
			})
		})
	})
}

// modeCards are the three modes, each drawn as what it does to traffic:
// the rules split it, global sends it all one way, direct goes past. The
// one in use is in the accent's soft fill; a press uses another.
func (m *mainUI) modeCards() {
	a := m.a
	curFn := func() string { return m.settingsRead().Clash.Mode }
	m.panelLabel(locales.HomeMode)
	ui.Row().Style(style.Gap(10), style.Wrap(true)).Children(func() {
		for _, md := range []string{"rule", "global", "direct"} {
			onFn := func() bool { return curFn() == md }
			labelFn := func() string { return m.T("mode." + md) }
			descFn := func() string { return m.T("mode." + md + "Desc") }
			bg := ui.AnimateColorTo(func() style.Color {
				p := m.palette()
				if onFn() {
					return p.AccentSoft
				}
				return p.Surface2
			}, ui.Animation{Duration: 160 * time.Millisecond})
			lit := ui.AnimateTo(func() float32 { return b2f(onFn()) }, ui.Animation{Duration: 260 * time.Millisecond, Ease: easeStd})
			hotBtn := ui.NewSignal(false)
			b := ui.ButtonBase().Key(md).Style(
				style.Direction(style.Vertical), style.Grow(1), style.Basis(0), style.MinWidth(150),
				style.Padding(14, 16), style.Gap(8), style.Radius(16),
				style.Align(style.Stretch), style.Justify(style.Start),
				style.Background(func() style.Color {
					if hotBtn.Get() {
						p := m.palette()
						if onFn() {
							return p.AccentSoft
						}
						return p.Surface3
					}
					return bg.Get()
				}),
				style.Pressed(style.Scale(0.97)),
				ui.Animate(&ui.Transition{Animation: pressSpring, Colors: true, Pose: true}),
			).Label(labelFn)
			b.OnHover(hotBtn.Set)
			b.Children(func() {
				pic := ui.Box().Key("pic").Style(style.Height(44))
				ui.Effect(func() {
					_ = lit.Get()
					pic.Repaint()
				})
				pic.Draw(func(pt *ui.Painter, r ui.Rect) { m.drawMode(pt, r, md, lit.Peek()) })
				ui.Text(labelFn).Style(
					style.FontSize(15), style.FontWeight(650), style.SingleLine(true),
					style.TextColor(func() style.Color {
						p := m.palette()
						if onFn() {
							return p.AccentFg
						}
						return p.Text
					}),
				)
				ui.Text(descFn).Style(style.FontSize(12), style.TextColor(m.cTextMuted))
			})
			b.OnClick(func() {
				if !onFn() {
					st := m.st
					st.Clash.Mode = md // at once; the settings confirm
					m.setSettings(st)
					m.run(locales.CommonFailed(), func() error { return Core{a}.SetMode(context.Background(), md) }, nil)
				}
			})
		}
	})
}

// drawMode draws what a mode does to traffic, in r: lines from the left
// to a compass in the middle, and on to the right; lit, in the accent.
func (m *mainUI) drawMode(pt *ui.Painter, r ui.Rect, mode string, lit float32) {
	p := m.pal
	col := p.TextMuted.Mix(p.Accent, lit)
	faint := p.Border.Mix(p.Accent.Alpha(0.5), lit)
	cx, cy := r.X+r.W*0.42, r.Y+r.H/2
	x0, x1 := r.X+4, r.X+r.W-6
	ys := []float32{r.Y + 8, cy, r.Y + r.H - 8}
	stroke := func(path *ui.Path, c style.Color) {
		pt.StrokePath(path.Cap(ui.RoundCap).Join(ui.RoundJoin), 1.6, c)
	}
	switch mode {
	case "rule":
		// Many in, each to its own way out.
		for _, y := range ys {
			stroke((&ui.Path{}).MoveTo(x0, y).CubeTo(cx-14, y, cx-14, cy, cx-7, cy), faint)
		}
		for _, y := range []float32{r.Y + 8, r.Y + r.H - 8} {
			stroke((&ui.Path{}).MoveTo(cx+7, cy).CubeTo(cx+20, cy, cx+20, y, x1, y), col)
		}
	case "global":
		// Many in, all one way out.
		for _, y := range ys {
			stroke((&ui.Path{}).MoveTo(x0, y).CubeTo(cx-14, y, cx-14, cy, cx-7, cy), faint)
		}
		stroke((&ui.Path{}).MoveTo(cx+7, cy).LineTo(x1, cy), col)
	case "direct":
		// Straight past, the compass aside.
		for _, y := range []float32{r.Y + 10, r.Y + r.H - 10} {
			stroke((&ui.Path{}).MoveTo(x0, y).LineTo(x1, y), col)
		}
	}
	look := monoLook(p.TextMuted.Mix(p.AccentFg, lit), 0)
	if mode == "direct" {
		look = monoLook(p.Faint, -30)
	}
	drawCompass(pt, cx, cy, 22, look)
}

// speedSheet is the speed now and at its peak; the last two minutes as
// one curve, down above the middle and up below it, the pointer reading
// any second of it; and what each route brings now, over its last forty
// seconds.
func (m *mainUI) speedSheet() {
	d := &m.dash
	d.ensure()
	peakFn := func() int64 {
		_ = m.trafficVer.Get()
		var peak int64
		for i := range m.down {
			peak = max(peak, m.down[i], m.up[i])
		}
		return peak
	}
	m.sheetSection("now", 0, func() {
		ui.Row().Style(style.Gap(28), style.Align(style.End), style.Wrap(true)).Children(func() {
			big := func(icon *ui.SVG, colFn func() style.Color, vFn func() int64) {
				ui.Row().Style(style.Gap(6), style.Align(style.Baseline)).Children(func() {
					ui.Icon(icon).Style(style.FontSize(22), style.TextColor(colFn))
					ui.Text(func() string { num, _, _ := strings.Cut(fmtRate(vFn()), " "); return num }).Style(style.FontSize(44), style.FontWeight(680), style.LetterSpacing(-0.6), style.FontFeatures("tnum")).ContentTransition(numRoll)
					ui.Text(func() string { _, unit, _ := strings.Cut(fmtRate(vFn()), " "); return unit }).Style(style.FontSize(15), style.TextColor(m.cTextMuted))
				})
			}
			big(icArrowDown, func() style.Color { return m.palette().Accent }, func() int64 { return m.nowSig.Get().Down })
			big(icArrowUp, m.cAccent2, func() int64 { return m.nowSig.Get().Up })
			ui.Spacer()
			ui.Row().Style(style.Gap(24)).Children(func() {
				m.stat("peak", func() string { return strings.TrimSpace(locales.HomePeak("")) }, func() string { return fmtRate(peakFn()) })
				m.stat("conns", locales.HomeConnections, func() string { return fmt.Sprint(m.connsSig.Get()) })
				m.stat("today", locales.StatsToday, func() string { _ = d.totalsVer.Get(); return fmtBytes(d.today) })
			})
		})
	})
	m.sheetSection("curve", 1, func() {
		ui.Column().Style(style.Height(200), style.Padding(14), style.Radius(16), style.Background(m.cSurface2)).Children(func() { m.mirrorCurve() })
	})
	ui.Show(func() bool {
		_ = m.connsVer.Get()
		return len(m.routeHist) > 0
	}, func() {
		m.sheetSection("routes", 2, func() { m.routeRates() })
	})
}

// mirrorCurve is the last two minutes, the speed down above the middle and
// up below it; the pointer over it reads that second.
func (m *mainUI) mirrorCurve() {
	box := ui.Box().Key("mirror").Style(style.Grow(1))
	over := ui.NewSignal(false)
	pos := ui.NewSignal(ui.Point{})
	box.OnHover(over.Set)
	box.OnPointer(func(ev ui.PointerEvent) { pos.Set(ui.Point{X: ev.X, Y: ev.Y}) })
	ui.Effect(func() {
		_ = m.trafficVer.Get()
		_ = over.Get()
		_ = pos.Get()
		box.Repaint()
	})
	box.Draw(func(pt *ui.Painter, r ui.Rect) {
		p := m.palette()
		_ = m.trafficVer.Peek()
		n := len(m.down)
		if n < 2 {
			return
		}
		var peak int64 = 1024
		for i := range n {
			peak = max(peak, m.down[i], m.up[i])
		}
		mid := r.Y + r.H/2
		step := r.W / float32(n-1)
		y := func(v int64, sign float32) float32 { return mid - sign*(r.H/2-4)*float32(v)/float32(peak) }
		area := func(v []int64, sign float32, col style.Color) {
			var line, fill ui.Path
			fill.MoveTo(r.X, mid)
			for i := range v {
				x := r.X + float32(i)*step
				if i == 0 {
					line.MoveTo(x, y(v[i], sign))
				} else {
					line.LineTo(x, y(v[i], sign))
				}
				fill.LineTo(x, y(v[i], sign))
			}
			fill.LineTo(r.X+r.W, mid).Close()
			pt.FillPath(&fill, col.Alpha(0.16))
			pt.StrokePath(line.Join(ui.RoundJoin), 1.5, col)
		}
		pt.Line(r.X, mid, r.X+r.W, mid, 1, p.Border)
		area(m.down, 1, p.Accent)
		area(m.up, -1, p.Accent2)
		drawSparkle(pt, r.X+r.W-2, y(m.down[n-1], 1), 4.5, p.Spark)
		if px := pos.Peek().X; over.Peek() && px >= 0 && px <= r.W {
			i := int(math.Round(float64(px / step)))
			i = max(0, min(n-1, i))
			x := r.X + float32(i)*step
			pt.Line(x, r.Y, x, r.Y+r.H, 1, p.TextMuted.Alpha(0.6))
			pt.FillPath((&ui.Path{}).Circle(x, y(m.down[i], 1), 3.5), p.Accent)
			pt.FillPath((&ui.Path{}).Circle(x, y(m.up[i], -1), 3.5), p.Accent2)
			label := fmt.Sprintf("-%ds   ↓ %s   ↑ %s", n-1-i, fmtRate(m.down[i]), fmtRate(m.up[i]))
			tx := max(r.X, min(x+10, r.X+r.W-200))
			pt.Fill(ui.Rect{X: tx - 8, Y: r.Y, W: 200, H: 24}, p.Card, 7)
			tl := pt.ShapeText(label, style.FontSize(12), 0)
			pt.Text(tl, tx, r.Y+(24-tl.Height)/2, p.Text2)
		}
	})
}

// routeRates are the routes moving now, the busiest first: each with its
// flag, its last forty seconds and its speed now.
func (m *mainUI) routeRates() {
	type route struct {
		name string
		hist []int64
	}
	routesMemo := ui.NewMemoFunc(func() []route {
		_ = m.connsVer.Get()
		var rs []route
		for name, h := range m.routeHist {
			rs = append(rs, route{name, h})
		}
		sum := func(r route) (t int64) {
			for _, v := range r.hist {
				t += v
			}
			return
		}
		slices.SortFunc(rs, func(a, b route) int { return cmp.Or(cmp.Compare(sum(b), sum(a)), strings.Compare(a.name, b.name)) })
		return rs[:min(8, len(rs))]
	}, nil)
	m.panelLabel(locales.HomeByRoute)
	m.rows("route-rates", func() {
		ui.For(routesMemo.Get, func(r route) string { return r.name }, func(initR route) {
			rName := initR.name
			histFn := func() []float64 {
				for _, r := range routesMemo.Get() {
					if r.name == rName {
						vals := make([]float64, len(r.hist))
						for i, v := range r.hist {
							vals[i] = float64(v) + 0.001 // standing still is no failure
						}
						return vals
					}
				}
				return nil
			}
			lastFn := func() int64 {
				for _, r := range routesMemo.Get() {
					if r.name == rName && len(r.hist) > 0 {
						return r.hist[len(r.hist)-1]
					}
				}
				return 0
			}
			ui.Row().Key(rName).Style(style.Padding(10, 14), style.Gap(12), style.Align(style.Center), listRow).Children(func() {
				ui.Row().Style(style.Width(150), style.Gap(8), style.Align(style.Center), style.NoShrink(true)).Children(func() {
					if cc := flagOf(rName); cc != "" {
						m.flagSmall(cc)
					}
					ui.Text(stripFlag(rName)).Style(style.FontSize(13.5), style.FontWeight(600), style.SingleLine(true))
				})
				m.trail("trail", histFn, 0, 26, func() style.Color { return m.palette().Accent })
				ui.Text(func() string { return fmtRate(lastFn()) }).Style(style.FontSize(13), style.TextColor(m.cTextMuted), style.FontFeatures("tnum"), style.Width(84), style.TextAlign(style.End), style.NoShrink(true)).ContentTransition(numRoll)
			})
		})
	})
}

// groupSheet is a group, w wide: where its traffic leaves, large, with the
// chain that leads there, how fast and how steady it has been, and where
// it comes out; the other routes, each to open in its place; and its
// nodes as keys, as listed, by delay or by region.
func (m *mainUI) groupSheet(sheetKey string, hero bool, w any) {
	h, d := &m.home, &m.dash
	h.ensure()
	d.ensure()
	groupFn := func() (*ProxyGroup, map[string]*ProxyGroup) {
		_ = h.viewSig.Get()
		g := m.sheetGroup(sheetKey)
		_, byName := m.heroGroup()
		return g, byName
	}
	nowFn := func() string {
		g, _ := groupFn()
		if g == nil {
			return ""
		}
		if hero {
			if p := h.pendingSig.Get(); p != "" {
				return p
			}
		}
		return g.Now
	}
	m.sheetSplit(w, func() {
		m.sheetSection("exit", 0, func() { m.exitPanel(sheetKey, hero) })
		m.sheetSection("routes", 1, func() { m.otherRoutes(sheetKey) })
	}, func() {
		m.sheetSection("nodes", 2, func() {
			ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
				m.panelLabel(func() string {
					g, _ := groupFn()
					if g == nil {
						return locales.ProfilesNodes("0")
					}
					return locales.ProfilesNodes(fmt.Sprint(len(g.All)))
				})
				ui.Spacer()
				m.segmented("order", d.nodeOrderSig, func(i int) {
					d.nodeOrder = i
					d.nodeOrderSig.Set(i)
				}, locales.HomeOrderListed, locales.HomeOrderDelay, locales.HomeOrderRegion)
			})
			m.nodeKeys(sheetKey, hero, nowFn, w)
		})
	})
}

// exitPanel is where a group's traffic leaves: the node, large, its flag
// and the chain that leads to it; its delay and its last tests; and, for
// the group the page leads with, where it comes out.
func (m *mainUI) exitPanel(sheetKey string, hero bool) {
	h := &m.home
	h.ensure()
	type exitData struct {
		exit  string
		path  []string
		item  *ProxyItem
		delay int
	}
	dataMemo := ui.NewMemoFunc(func() exitData {
		_ = h.viewSig.Get()
		_ = h.delaysVer.Get()
		pending := h.pendingSig.Get()
		g := m.sheetGroup(sheetKey)
		if g == nil {
			return exitData{delay: -1}
		}
		_, byName := m.heroGroup()
		now := g.Now
		if hero && pending != "" {
			now = pending
		}
		path := proxyChain(g, byName, now)
		exit := path[len(path)-1]
		var item *ProxyItem
		if last := byName[path[max(0, len(path)-2)]]; last != nil {
			for i := range last.All {
				if last.All[i].Name == exit {
					item = &last.All[i]
				}
			}
		}
		delay := -1
		if item != nil {
			delay = item.Delay
		}
		if v, ok := h.delays[exit]; ok {
			delay = v
		}
		return exitData{exit: exit, path: path, item: item, delay: delay}
	}, nil)
	m.panel("exit-panel", func() {
		ui.Row().Style(style.Gap(12), style.Align(style.Center)).Children(func() {
			ui.DynamicOn(func() string { return flagOf(dataMemo.Get().exit) }, func(cc string) {
				if cc != "" {
					m.flag(cc, false)
				} else {
					ui.Icon(icLayers).Style(style.FontSize(20), style.TextColor(m.cTextMuted))
				}
			})
			ui.DynamicOn(func() string { return dataMemo.Get().exit }, func(exit string) {
				ui.Text(stripFlag(exit)).Key("n-"+exit).Style(
					style.FontSize(26), style.FontWeight(700), style.SingleLine(true), style.Shrink(1),
					ui.Animate(&ui.Transition{Pose: true, Colors: true, Animation: ui.Animation{Duration: 300 * time.Millisecond, Ease: easeOut}}),
					style.Enter(style.Opacity(0), style.Y(8)),
				)
			})
		})
		ui.DynamicOn(func() string { return strings.Join(dataMemo.Get().path, "\x00") }, func(_ string) {
			path := dataMemo.Peek().path
			if len(path) <= 1 {
				return
			}
			ui.Row().Style(style.Gap(6), style.Align(style.Center), style.Wrap(true)).Children(func() {
				for i, n := range path {
					if i > 0 {
						ui.Icon(icChevronRight).Style(style.FontSize(12), style.TextColor(m.cFaint))
					}
					last := i == len(path)-1
					colFn := func() style.Color {
						p := m.palette()
						if last {
							return p.Text2
						}
						return p.TextMuted
					}
					ui.Text(stripFlag(n)).Style(style.FontSize(12.5), style.TextColor(colFn), style.SingleLine(true))
				}
			})
		})
		ui.Row().Style(style.Gap(14), style.Align(style.End)).Children(func() {
			ui.DynamicOn(func() int {
				dl := dataMemo.Get().delay
				if dl > 0 {
					return 1
				}
				if dl == 0 {
					return 0
				}
				return -1
			}, func(kind int) {
				switch kind {
				case 1:
					m.figure(func() string { return fmt.Sprint(dataMemo.Get().delay) }, "ms", 40, func() style.Color { return m.delayColor(dataMemo.Get().delay) })
				case 0:
					m.figure(locales.CommonTimeout, "", 30, func() style.Color { return m.palette().Danger })
				}
			})
			ui.DynamicOn(func() string { return dataMemo.Get().exit }, func(_ string) {
				item := dataMemo.Peek().item
				if item != nil && len(item.History) >= 2 {
					m.trail("trail", historyVals(item.History), 0, 44, func() style.Color { return m.palette().Accent })
				}
			})
		})
		// What it is, and what it carries besides TCP.
		ui.DynamicOn(func() string { return dataMemo.Get().exit }, func(_ string) {
			item := dataMemo.Peek().item
			ui.Row().Style(style.Gap(6), style.Wrap(true)).Children(func() {
				if item != nil && item.Type != "" {
					m.badge(item.Type, "")
				}
				if item != nil {
					for _, f := range []struct {
						on   bool
						name string
					}{{item.UDP, "UDP"}, {item.XUDP, "XUDP"}, {item.TFO, "TFO"}, {item.MPTCP, "MPTCP"}} {
						if f.on {
							m.badge(f.name, "info")
						}
					}
				}
			})
		})
		ui.Show(func() bool {
			d := dataMemo.Get()
			return hero && h.ipSig.Get() != nil && d.exit != "DIRECT"
		}, func() {
			ipFn := h.ipSig.Get
			ui.Box().Style(style.Height(1), style.Background(m.cBorder), style.Margin(4, 0, 0))
			ui.Row().Key("ip").Style(style.Gap(12), style.Align(style.Center)).Children(func() {
				ui.Show(func() bool { ip := ipFn(); return ip != nil && ip.CountryCode != "" }, func() {
					m.flagMasked(func() string {
						if ip := ipFn(); ip != nil {
							return ip.CountryCode
						}
						return ""
					}, func() bool { return !m.reveal() })
				})
				ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(2)).Children(func() {
					ui.Text(func() string {
						ip := ipFn()
						if ip == nil {
							return ""
						}
						return m.ctyMask(strings.TrimSpace(ip.City + " " + ip.Country))
					}).Style(style.FontSize(14), style.FontWeight(620), style.SingleLine(true)).ContentTransition(maskRoll(false))
					ui.Text(func() string {
						ip := ipFn()
						if ip == nil {
							return ""
						}
						return m.ctyMask(strings.TrimSpace(ip.IP + "  " + cmp.Or(ip.ASN, ip.ISP)))
					}).Style(style.FontSize(12), style.Font("ui-monospace"), style.TextColor(m.cTextMuted), style.SingleLine(true)).ContentTransition(maskRoll(false))
				})
				m.spinButton("reload", icRefreshCw, locales.CommonRefresh, h.ipLoadingSig).OnClick(func() {
					m.loadIP()
				})
			})
		})
	})
}

// otherRoutes are the groups but this one, each where it leaves: a press
// shows its sheet in this one's place.
func (m *mainUI) otherRoutes(sheetKey string) {
	h, d := &m.home, &m.dash
	h.ensure()
	d.ensure()
	groupsMemo := ui.NewMemoFunc(func() []*ProxyGroup {
		_ = h.viewSig.Get()
		cur := m.sheetGroup(sheetKey)
		curName := ""
		if cur != nil {
			curName = cur.Name
		}
		var gs []*ProxyGroup
		for i := range h.view.Groups {
			o := &h.view.Groups[i]
			if o.Name != curName && !o.Hidden && (o.Type == "Selector" || o.Type == "URLTest" || o.Type == "Fallback") {
				gs = append(gs, o)
			}
		}
		return gs
	}, nil)
	ui.Show(func() bool { return len(groupsMemo.Get()) > 0 }, func() {
		m.panelLabel(locales.HomeOtherRoutes)
		m.rows("route-rows", func() {
			ui.For(groupsMemo.Get, func(o *ProxyGroup) string { return o.Name }, func(initO *ProxyGroup) {
				oName := initO.Name
				exitFn := func() (exit, cc string) {
					_ = h.viewSig.Get()
					_, byName := m.heroGroup()
					o := byName[oName]
					if o == nil {
						return "", ""
					}
					path := proxyChain(o, byName, o.Now)
					exit = path[len(path)-1]
					return exit, flagOf(exit)
				}
				b := ui.ButtonBase().Key(oName).Style(
					style.Direction(style.Horizontal), style.Padding(10, 14),
					style.Gap(10), style.Align(style.Center), style.Justify(style.Start),
					style.Hover(style.Background(style.Palette.SurfaceHover)), hoverFade,
				).Label(oName)
				b.Children(func() {
					ui.Text(oName).Style(style.FontSize(13.5), style.FontWeight(600), style.SingleLine(true), style.Grow(1), style.Basis(0), style.MinWidth(0))
					ui.DynamicOn(func() string { _, cc := exitFn(); return cc }, func(cc string) {
						if cc != "" {
							m.flagSmall(cc)
						}
					})
					ui.Text(func() string { ex, _ := exitFn(); return stripFlag(ex) }).Style(style.FontSize(13), style.TextColor(m.cTextMuted), style.SingleLine(true))
					ui.Icon(icChevronRight).Style(style.FontSize(13), style.TextColor(m.cFaint))
				})
				b.OnClick(func() {
					hero, _ := m.heroGroup()
					next := "group:" + oName
					if hero != nil && oName == hero.Name {
						next = "exit"
					}
					d.sheet, d.sheetKey = next, next
					d.sheetSig.Set(next)
					d.sheetKeySig.Set(next)
					d.animTick.Update(func(v uint64) uint64 { return v + 1 })
				})
			})
		})
	})
}

// nodeKeys are a group's nodes as keys, in the order chosen: by region,
// under each country's flag, name and count.
func (m *mainUI) nodeKeys(sheetKey string, hero bool, nowFn func() string, w any) {
	h, d := &m.home, &m.dash
	h.ensure()
	d.ensure()
	colsFn := func() int {
		avail := readFloat(w)
		if avail >= 760 {
			avail = avail - min(420, avail*0.42) - 18
		}
		return max(2, int((avail+10)/(176+10)))
	}
	delayOf := func(it *ProxyItem) int {
		_ = h.delaysVer.Get()
		if v, ok := h.delays[it.Name]; ok {
			return v
		}
		return it.Delay
	}
	sortedMemo := ui.NewMemoFunc(func() []*ProxyItem {
		_ = h.viewSig.Get()
		g := m.sheetGroup(sheetKey)
		if g == nil {
			return nil
		}
		items := make([]*ProxyItem, len(g.All))
		for i := range g.All {
			items[i] = &g.All[i]
		}
		if d.nodeOrderSig.Get() == 1 {
			rank := func(it *ProxyItem) int {
				if v := delayOf(it); v > 0 {
					return v
				}
				return math.MaxInt32
			}
			slices.SortStableFunc(items, func(a, b *ProxyItem) int { return rank(a) - rank(b) })
		}
		return items
	}, nil)
	grid := func(key string, itemsFn func() []*ProxyItem) {
		ui.Box().Key(key).Style(
			style.Gap(10),
			style.Columns(func() style.TrackList { return style.Repeat(colsFn(), style.Fr(1)) }),
			style.NoShrink(true),
		).Children(func() {
			ui.For(itemsFn, func(it *ProxyItem) string { return it.Name }, func(initIt *ProxyItem) {
				name := initIt.Name
				itemDelayFn := func() int {
					for _, x := range sortedMemo.Get() {
						if x.Name == name {
							return delayOf(x)
						}
					}
					return delayOf(initIt)
				}
				tile, _ := m.nodeTile(name, initIt, itemDelayFn, func() bool { return name == nowFn() }, h.testingSig)
				tile.Style(reflow)
				tile.OnClick(func() {
					g := m.sheetGroup(sheetKey)
					if g != nil && name != nowFn() && g.Type == "Selector" {
						if hero {
							m.homeSelect(g.Name, name)
						} else {
							m.selectIn(g.Name, name)
						}
						m.setSheet("")
					}
				})
			})
		})
	}
	ui.DynamicOn(func() bool { return d.nodeOrderSig.Get() == 2 }, func(byRegion bool) {
		if !byRegion {
			grid("all", sortedMemo.Get)
			return
		}
		type regionGroup struct {
			cc    string
			items []*ProxyItem
		}
		regionsMemo := ui.NewMemoFunc(func() []regionGroup {
			items := sortedMemo.Get()
			var order []string
			by := map[string][]*ProxyItem{}
			for _, it := range items {
				cc := flagOf(it.Name)
				if _, ok := by[cc]; !ok {
					order = append(order, cc)
				}
				by[cc] = append(by[cc], it)
			}
			out := make([]regionGroup, len(order))
			for i, cc := range order {
				out[i] = regionGroup{cc: cc, items: by[cc]}
			}
			return out
		}, nil)
		ui.For(regionsMemo.Get, func(rg regionGroup) string { return rg.cc }, func(initRG regionGroup) {
			cc := initRG.cc
			itemsFn := func() []*ProxyItem {
				for _, rg := range regionsMemo.Get() {
					if rg.cc == cc {
						return rg.items
					}
				}
				return nil
			}
			ui.Column().Key("region-" + cc).Style(style.Gap(8)).Children(func() {
				ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
					if cc != "" {
						m.flagSmall(cc)
						m.panelLabel(func() string { return m.countryName(cc) })
					} else {
						m.panelLabel(locales.ConnectivityCatOther)
					}
					ui.Text(func() string { return fmt.Sprint(len(itemsFn())) }).Style(style.FontSize(12), style.TextColor(m.cFaint), style.FontFeatures("tnum"))
				})
				grid("grid", itemsFn)
			})
		})
	})
}

// delayColor is a delay's color: good, fair or slow.
func (m *mainUI) delayColor(d int) style.Color {
	p := m.pal
	switch delayKindOf(d) {
	case delayGood:
		return p.Success
	case delayOK:
		return p.Warning
	case delayBad:
		return p.Danger
	}
	return p.Faint
}

// appsSheet is who moves traffic now: each app with the routes its
// connections take, how many it has and its share of the speed now; and
// the connections that just closed, so that it says something when
// nothing is open. The page it grows into lists every connection.
func (m *mainUI) appsSheet() {
	c := ui.Current()
	d, a := &m.dash, m.a
	d.ensure()
	fetchClosed := func() {
		if time.Since(d.closedAt) <= 5*time.Second {
			return
		}
		d.closedAt = time.Now()
		go func() {
			page, err := (Stats{a}).Closed(context.Background(), usage.ClosedQuery{Limit: 8})
			if err == nil {
				m.postUI(c, func() {
					d.closed = page.Items
					d.closedVer.Update(func(v uint64) uint64 { return v + 1 })
				})
			}
		}()
	}
	c.Post(fetchClosed)
	gutter(ui.ScrollView().Key("scroll").Style(style.Grow(1), style.Gap(14)), 16).Children(func() {
		hasOpenFn := func() bool {
			_ = m.connsVer.Get()
			return len(m.connList) > 0
		}
		hasClosedFn := func() bool {
			_ = d.closedVer.Get()
			return len(d.closed) > 0
		}
		ui.Show(hasOpenFn, func() {
			m.sheetSection("apps", 0, func() { m.appRoutes() })
		})
		ui.Show(hasClosedFn, func() {
			m.sheetSection("closed", 1, func() { m.justClosed() })
		})
		ui.Show(func() bool { return !hasOpenFn() && !hasClosedFn() }, func() {
			m.empty(locales.ConnEmpty, nil)
		})
	})
}

// appRoutes are the apps with open connections, the busiest first.
func (m *mainUI) appRoutes() {
	type appEntry struct {
		name   string
		rate   int64
		n      int
		routes []string
	}
	type appList struct {
		list  []*appEntry
		total int64
	}
	appsMemo := ui.NewMemoFunc(func() appList {
		_ = m.connsVer.Get()
		byName := map[string]*appEntry{}
		var list []*appEntry
		var total int64
		for _, cn := range m.connList {
			name := cmp.Or(cn.Metadata.Process, cn.Metadata.Host, cn.Metadata.DestinationIP)
			ap := byName[name]
			if ap == nil {
				ap = &appEntry{name: name}
				byName[name] = ap
				list = append(list, ap)
			}
			ap.rate += cn.DownloadSpeed + cn.UploadSpeed
			ap.n++
			total += cn.DownloadSpeed + cn.UploadSpeed
			if len(cn.Chains) > 0 && !slices.Contains(ap.routes, cn.Chains[0]) {
				ap.routes = append(ap.routes, cn.Chains[0])
			}
		}
		slices.SortStableFunc(list, func(x, y *appEntry) int {
			return cmp.Or(cmp.Compare(y.rate, x.rate), cmp.Compare(y.n, x.n), strings.Compare(x.name, y.name))
		})
		return appList{list: list[:min(12, len(list))], total: total}
	}, nil)
	m.panelLabel(locales.HomeWhoUses)
	m.rows("app-rows", func() {
		ui.For(func() []*appEntry { return appsMemo.Get().list }, func(ap *appEntry) string { return ap.name }, func(initAp *appEntry) {
			name := initAp.name
			getFn := func() (*appEntry, int64) {
				al := appsMemo.Get()
				for _, x := range al.list {
					if x.name == name {
						return x, al.total
					}
				}
				return initAp, al.total
			}
			ui.Row().Key(name).Style(style.Padding(10, 14), style.Gap(12), style.Align(style.Center), listRow).Children(func() {
				ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(5)).Children(func() {
					ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
						ui.Text(name).Style(style.FontSize(14), style.FontWeight(620), style.SingleLine(true), style.Shrink(1))
						ui.Text(func() string { ap, _ := getFn(); return locales.HomeConns(fmt.Sprint(ap.n)) }).Style(style.FontSize(12), style.TextColor(m.cFaint), style.SingleLine(true), style.NoShrink(true))
					})
					ui.DynamicOn(func() string {
						ap, _ := getFn()
						return strings.Join(ap.routes, "\x00")
					}, func(_ string) {
						ap, _ := getFn()
						ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
							for i, r := range ap.routes {
								if i == 3 {
									ui.Textf("+%d", len(ap.routes)-3).Style(style.FontSize(11.5), style.TextColor(m.cFaint))
									break
								}
								ui.Row().Key(r).Style(style.Height(20), style.Padding(0, 7), style.Gap(5), style.Radius(6), style.Background(m.cSurface3), style.Align(style.Center), style.NoShrink(true)).Children(func() {
									if cc := flagOf(r); cc != "" {
										m.flagSmall(cc)
									}
									ui.Text(stripFlag(r)).Style(style.FontSize(11.5), style.TextColor(m.cText2), style.SingleLine(true))
								})
							}
						})
					})
				})
				ui.Box().Style(style.Width(80), style.NoShrink(true)).Children(func() {
					m.meter("share", func() float64 {
						ap, total := getFn()
						if total <= 0 {
							return 0
						}
						return float64(ap.rate) / float64(total)
					}, func() style.Color { return m.palette().Accent.Alpha(0.8) })
				})
				ui.Text(func() string { ap, _ := getFn(); return fmtRate(ap.rate) }).Style(style.FontSize(13), style.TextColor(m.cTextMuted), style.FontFeatures("tnum"), style.Width(84), style.TextAlign(style.End), style.NoShrink(true)).ContentTransition(numRoll)
			})
		})
	})
}

// justClosed are the connections that closed last: where to, by whom,
// through what, how much, and when.
func (m *mainUI) justClosed() {
	d := &m.dash
	d.ensure()
	m.panelLabel(locales.HomeJustClosed)
	m.rows("closed-rows", func() {
		ui.For(func() []usage.Closed {
			_ = d.closedVer.Get()
			return d.closed
		}, func(cl usage.Closed) string { return cl.ID }, func(cl usage.Closed) {
			ui.Row().Key(cl.ID).Style(style.Padding(9, 14), style.Gap(10), style.Align(style.Center), listRow).Children(func() {
				ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(2)).Children(func() {
					ui.Text(cmp.Or(cl.Host, cl.DestinationIP)).Style(style.FontSize(13), style.FontWeight(600), style.SingleLine(true))
					sub := cl.Process
					if len(cl.Chains) > 0 {
						sub = strings.TrimSpace(sub + " → " + stripFlag(cl.Chains[0]))
					}
					ui.Text(sub).Style(style.FontSize(11.5), style.TextColor(m.cTextMuted), style.SingleLine(true))
				})
				ui.Text(fmtBytes(cl.Up+cl.Down)).Style(style.FontSize(12), style.TextColor(m.cTextMuted), style.FontFeatures("tnum"), style.SingleLine(true), style.NoShrink(true))
				ui.Text(m.relTime(cl.End)).Style(style.FontSize(11.5), style.TextColor(m.cFaint), style.SingleLine(true), style.Width(64), style.TextAlign(style.End), style.NoShrink(true))
			})
		})
	})
}

// todaySheet is today's traffic, large, against yesterday's and beside
// the last seven days; its hours, one of which may be chosen; and by app,
// site, node and destination, all day or in the hour chosen. A name chosen
// opens the statistics narrowed to it.
func (m *mainUI) todaySheet() {
	c := ui.Current()
	d, a := &m.dash, m.a
	d.ensure()
	fetchReport := func(hour string) {
		if time.Since(d.reportAt) <= 30*time.Second && d.reportHour == hour {
			return
		}
		d.reportAt, d.reportHour = time.Now(), hour
		go func() {
			q := usage.StatsQuery{Range: "today", Top: 8}
			if hour != "" {
				q.Where = map[string]string{usage.WhereHour: hour}
			}
			r, err := (Stats{a}).Query(context.Background(), q)
			if err == nil {
				m.postUI(c, func() {
					if d.hour != hour {
						return
					}
					if hour == "" {
						d.allDay = &r
					}
					d.report = &r
					d.reportVer.Update(func(v uint64) uint64 { return v + 1 })
				})
			}
		}()
	}
	c.Post(func() { fetchReport(d.hour) })
	ui.Watch(d.hourSig.Get, func(hour, _ string) {
		fetchReport(hour)
	})
	ui.Watch(m.stats.whereVer.Get, func(_, _ uint64) {
		if d.sheet != "" && d.sheetKey == "today" {
			m.setSheet("")
			m.goTo("stats", "")
		}
	})
	ui.Show(func() bool {
		_ = d.reportVer.Get()
		return d.report == nil
	}, func() {
		ui.Column().Style(style.Height(200), style.Align(style.Center), style.Justify(style.Center)).Children(func() { ui.Spinner() })
	}, func() {
		reportFn := func() *usage.StatsReport {
			_ = d.reportVer.Get()
			return d.report
		}
		m.sheetSection("sum", 0, func() {
			ui.Row().Style(style.Gap(18), style.Align(style.End), style.Wrap(true)).Children(func() {
				ui.Column().Style(style.Gap(4)).Children(func() {
					m.figure(
						func() string { _ = d.totalsVer.Get(); num, _, _ := strings.Cut(fmtBytes(d.today), " "); return num },
						func() string { _ = d.totalsVer.Get(); _, unit, _ := strings.Cut(fmtBytes(d.today), " "); return unit },
						44, style.Color{},
					)
					ui.Row().Style(style.Gap(14)).Children(func() {
						deltaFn := func() (float64, bool) {
							_ = d.reportVer.Get()
							all := d.allDay
							if all == nil || all.Prev == nil || all.Prev.Up+all.Prev.Down <= 0 {
								return 0, false
							}
							return float64(all.Up+all.Down)/float64(all.Prev.Up+all.Prev.Down) - 1, true
						}
						ui.Show(func() bool { _, ok := deltaFn(); return ok }, func() {
							ui.Text(func() string {
								delta, _ := deltaFn()
								return locales.HomeVsYesterday(fmt.Sprintf("%+.0f%%", delta*100))
							}).Style(
								style.FontSize(13), style.SingleLine(true),
								style.TextColor(func() style.Color {
									p := m.palette()
									if delta, _ := deltaFn(); delta > 0.3 {
										return p.Warning
									}
									return p.TextMuted
								}),
							)
						})
						ui.Text(func() string {
							_ = d.totalsVer.Get()
							return locales.HomeMonth(fmtBytes(d.month))
						}).Style(style.FontSize(13), style.TextColor(m.cTextMuted), style.SingleLine(true))
					})
				})
				ui.Spacer()
				m.weekBars()
			})
		})
		hoursFn := func() []usage.StatsPoint {
			_ = d.reportVer.Get()
			if d.allDay != nil {
				return d.allDay.Hours // the hours of all day, which a choice does not reshape
			}
			if d.report != nil {
				return d.report.Hours
			}
			return nil
		}
		m.sheetSection("hours", 1, func() { m.hourBars(hoursFn) })
		m.sheetSection("ranks", 2, func() {
			narrowedFn := func() bool { return d.hourSig.Get() != "" }
			ui.Row().Key("ranks").Style(style.Gap(12), style.Align(style.Stretch), style.Wrap(true)).Children(func() {
				for _, x := range []struct {
					dim   string
					title func() string
					items func(r *usage.StatsReport) []usage.StatsItem
				}{
					{"app", locales.StatsApps, func(r *usage.StatsReport) []usage.StatsItem { return r.Apps }},
					{"site", locales.StatsSites, func(r *usage.StatsReport) []usage.StatsItem { return r.Sites }},
					{"node", locales.StatsNodes, func(r *usage.StatsReport) []usage.StatsItem { return r.Nodes }},
					{"country", locales.StatsCountries, func(r *usage.StatsReport) []usage.StatsItem { return r.Countries }},
				} {
					x := x
					allFn := func() []usage.StatsItem {
						if r := reportFn(); r != nil {
							return x.items(r)
						}
						return nil
					}
					ui.Show(func() bool { return len(allFn()) > 0 }, func() {
						ui.Column().Key(x.dim).Style(style.Grow(1), style.Basis(0), style.MinWidth(240)).Children(func() {
							m.ranking(x.dim, x.title, allFn, narrowedFn)
						})
					})
				}
			})
		})
	})
}

// weekBars are the last seven days, today's in the accent.
func (m *mainUI) weekBars() {
	d := &m.dash
	d.ensure()
	type weekData struct {
		week []int64
		most int64
	}
	weekMemo := ui.NewMemoFunc(func() weekData {
		_ = d.totalsVer.Get()
		week := slices.Clone(d.week)
		if len(week) == 0 {
			week = []int64{d.today}
		}
		var most int64 = 1
		for _, v := range week {
			most = max(most, v)
		}
		return weekData{week: week, most: most}
	}, nil)
	ui.Row().Key("week").Style(style.Height(64), style.Gap(6), style.Align(style.End), style.NoShrink(true)).Children(func() {
		ui.For(func() []int {
			w := weekMemo.Get().week
			out := make([]int, len(w))
			for i := range w {
				out[i] = i
			}
			return out
		}, func(i int) int { return i }, func(i int) {
			vFn := func() int64 {
				w := weekMemo.Get().week
				if i < len(w) {
					return w[i]
				}
				return 0
			}
			colFn := func() style.Color {
				p := m.palette()
				w := weekMemo.Get().week
				if i == len(w)-1 {
					return p.Accent
				}
				return p.Surface3
			}
			hAnim := ui.AnimateTo(func() float32 {
				most := weekMemo.Get().most
				return 6 + 58*float32(vFn())/float32(most)
			}, ui.Animation{Duration: 500 * time.Millisecond, Ease: easeStd})
			ui.Box().Key(i).Style(style.Width(14), style.Radius(4), style.Background(colFn), style.Height(hAnim.Get)).Tooltip(func() string { return fmtBytes(vFn()) })
		})
	})
}

// hourBars are today's hours, down and up in each: a press chooses one,
// which the rankings narrow to, and again lets it go.
func (m *mainUI) hourBars(hoursFn func() []usage.StatsPoint) {
	d := &m.dash
	d.ensure()
	mostFn := func() int64 {
		var most int64 = 1
		for _, h := range hoursFn() {
			most = max(most, h.Up+h.Down)
		}
		return most
	}
	ui.Row().Style(style.Height(28), style.Align(style.Center)).Children(func() {
		m.panelLabel(locales.StatsToday)
		ui.Spacer()
		ui.Show(func() bool { return d.hourSig.Get() != "" }, func() {
			m.bigChip("all-day", locales.HomeAllDay, icX, false, false).OnClick(func() {
				d.hour = ""
				d.hourSig.Set("")
			})
		})
	})
	ui.Row().Key("hour-bars").Style(style.Height(124), style.Gap(3), style.Align(style.Stretch)).Children(func() {
		ui.For(func() []int {
			hs := hoursFn()
			out := make([]int, len(hs))
			for i := range hs {
				out[i] = i
			}
			return out
		}, func(i int) int { return i }, func(i int) {
			ptFn := func() usage.StatsPoint {
				hs := hoursFn()
				if i < len(hs) {
					return hs[i]
				}
				return usage.StatsPoint{}
			}
			labelFn := func() string { return ptFn().Label }
			onFn := func() bool { return d.hourSig.Get() == labelFn() }
			dimFn := func() float32 {
				if cur := d.hourSig.Get(); cur != "" && cur != labelFn() {
					return 0.4
				}
				return 1
			}
			anim := ui.Animation{Duration: 420 * time.Millisecond, Delay: time.Duration(i) * 10 * time.Millisecond, Ease: easeStd}
			upH := ui.AnimateTo(func() float32 {
				h := ptFn()
				frac := float32(h.Up+h.Down) / float32(mostFn())
				return 96 * frac * float32(h.Up) / float32(h.Up+h.Down+1)
			}, anim)
			downH := ui.AnimateTo(func() float32 {
				h := ptFn()
				frac := float32(h.Up+h.Down) / float32(mostFn())
				return 2 + 96*frac*float32(h.Down+1)/float32(h.Up+h.Down+1)
			}, anim)
			hotBar := ui.NewSignal(false)
			b := ui.ButtonBase().Key(i).Style(
				style.Direction(style.Vertical), style.Grow(1), style.Basis(0),
				style.Radius(5), style.Justify(style.End), style.Align(style.Stretch),
				style.Background(func() style.Color {
					if onFn() {
						return m.cAccentSoft()
					}
					if hotBar.Get() {
						return m.cSurface2()
					}
					return style.Color{}
				}),
				hoverFade,
			).Label(labelFn).Tooltip(func() string { h := ptFn(); return h.Label + ":00 · " + fmtBytes(h.Up+h.Down) })
			b.OnHover(hotBar.Set)
			b.Children(func() {
				ui.Box().Key("u").Style(
					style.Radius(3), style.Margin(0, 2), style.Height(upH.Get),
					style.Background(func() style.Color { return m.palette().Accent2.Alpha(0.85 * dimFn()) }),
				)
				ui.Box().Key("d").Style(
					style.Radius(3), style.Margin(1, 2, 0), style.Height(downH.Get),
					style.Background(func() style.Color { return m.palette().Accent.Alpha(0.85 * dimFn()) }),
				)
				if i%6 == 0 {
					ui.Text(labelFn).Style(style.FontSize(10), style.TextColor(m.cFaint), style.TextAlign(style.Center), style.Margin(4, 0, 0))
				} else {
					ui.Box().Style(style.Height(16))
				}
			})
			b.OnClick(func() {
				if onFn() {
					d.hour = ""
					d.hourSig.Set("")
				} else {
					lbl := labelFn()
					d.hour = lbl
					d.hourSig.Set(lbl)
				}
			})
		})
	})
}

// machineSheet is the core and this computer, w wide, the one the sheet
// opened for first: the core's state and how long it has run, the days
// it started on, what it holds now and over the last two minutes, and its
// latest warnings; this computer, the app's version and how it keeps
// itself (launch at login, secrets, sync).
func (m *mainUI) machineSheet(w any, systemFirst bool) {
	m.followLogs()
	core := func(i int) {
		m.sheetSection("core", i, func() { m.corePanel() })
		m.sheetSection("days", i+1, func() { m.coreDays() })
	}
	system := func(i int) { m.sheetSection("system", i, func() { m.systemPanel() }) }
	m.sheetSplit(w, func() {
		if systemFirst {
			system(0)
			core(1)
		} else {
			core(0)
			system(2)
		}
	}, func() {
		m.sheetSection("trails", 3, func() {
			memVals := func() []float64 {
				_ = m.memorySig.Get()
				mem := make([]float64, len(m.memHist))
				for i, v := range m.memHist {
					mem[i] = float64(max(v, 0)) + 0.001 // none yet is no failure
				}
				return mem
			}
			connVals := func() []float64 {
				_ = m.connsVer.Get()
				conns := make([]float64, len(m.connHist))
				for i, v := range m.connHist {
					conns[i] = float64(max(v, 0)) + 0.001 // nothing open is no failure
				}
				return conns
			}
			ui.Row().Style(style.Gap(12), style.Wrap(true)).Children(func() {
				m.trailPanel("mem", locales.HomeMemory, func() string { return fmtBytes(m.memorySig.Get()) }, memVals)
				m.trailPanel("conns", locales.HomeConnections, func() string { return fmt.Sprint(m.connsSig.Get()) }, connVals)
			})
		})
		m.sheetSection("warnings", 4, func() { m.recentWarnings() })
	})
}

// trailPanel is a value now, large, over its last two minutes as a trail.
func (m *mainUI) trailPanel(key string, label, now any, vals any) {
	valsFn := func() []float64 { return readVals(vals) }
	nowFn := readStrFn(now)
	ui.Column().Key(key).Style(style.Grow(1), style.Basis(0), style.MinWidth(220), style.Padding(16, 18), style.Gap(8), style.Radius(16), style.Background(m.cSurface2)).Children(func() {
		ui.Row().Style(style.Align(style.Center)).Children(func() {
			m.panelLabel(label)
			ui.Spacer()
			ui.Text(locales.HomeWindow).Style(style.FontSize(11.5), style.TextColor(m.cFaint), style.SingleLine(true))
		})
		m.figure(
			func() string { num, _, _ := strings.Cut(nowFn(), " "); return num },
			func() string { _, unit, _ := strings.Cut(nowFn(), " "); return unit },
			28, style.Color{},
		)
		ui.Show(func() bool { return len(valsFn()) >= 2 }, func() {
			m.trail("trail", valsFn, 0, 46, func() style.Color { return m.palette().Accent })
		}, func() {
			m.ghost(0, 46)
		})
	})
}

// corePanel is the core: its version and how it runs, how long it has,
// and the ways to restart it and to read its logs.
func (m *mainUI) corePanel() {
	c := ui.Current()
	h, a := &m.home, m.a
	h.ensure()
	ui.Effect(func() {
		if m.stateRead().Core.StartedAt.IsZero() {
			return
		}
		var cancel func()
		var tick func()
		tick = func() {
			cancel = c.After(10*time.Second, func() {
				h.uptimeTick.Update(func(v uint64) uint64 { return v + 1 })
				tick()
			})
		}
		tick()
		ui.OnCleanup(func() {
			if cancel != nil {
				cancel()
			}
		})
	})
	toneFn := func() string {
		switch m.stateRead().Core.Status {
		case coremgr.StatusRunning:
			return "success"
		case coremgr.StatusError:
			return "danger"
		}
		return "warning"
	}
	m.panel("core-panel", func() {
		ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
			ui.Icon(icCpu).Style(style.FontSize(18), style.TextColor(m.cTextMuted))
			ui.Text(func() string {
				return strings.TrimSpace("mihomo " + cmp.Or(m.stateRead().Core.CoreVersion, m.infoRead().CoreVersion))
			}).Style(style.FontSize(20), style.FontWeight(700), style.SingleLine(true), style.Grow(1), style.Basis(0), style.MinWidth(0))
			m.badge(func() string { return m.T("core." + m.stateRead().Core.Status) }, toneFn)
		})
		ui.Row().Style(style.Gap(6), style.Wrap(true)).Children(func() {
			m.badge(func() string {
				if m.stateRead().Core.Mode == "service" {
					return locales.CoreService()
				}
				return locales.CoreSidecar()
			}, "")
			m.badge(func() string { return m.T("mode." + m.settingsRead().Clash.Mode) }, "info")
			ui.Show(func() bool { return m.stateRead().Core.PID != 0 }, func() {
				m.badge(func() string { return fmt.Sprintf("PID %d", m.stateRead().Core.PID) }, "")
			})
		})
		ui.Column().Style(style.Gap(2), style.Margin(4, 0, 0)).Children(func() {
			ui.Text(locales.CoreUptime).Style(style.FontSize(12), style.TextColor(m.cTextMuted))
			ui.Text(func() string {
				_ = h.uptimeTick.Get()
				started := m.stateRead().Core.StartedAt
				if started.IsZero() {
					return "—"
				}
				return fmtDuration(time.Since(started))
			}).Style(style.FontSize(30), style.FontWeight(700), style.LetterSpacing(-0.4), style.FontFeatures("tnum"), style.SingleLine(true)).ContentTransition(numRoll)
		})
		ui.Row().Style(style.Gap(24), style.Wrap(true)).Children(func() {
			m.stat("applied", locales.HomeApplied, func() string { return m.relTime(m.stateRead().AppliedAt) })
			m.stat("restarts", locales.HomeRestarts, func() string { return fmt.Sprint(m.stateRead().Core.Restarts) })
		})
		errFn := func() string {
			s := m.stateRead()
			return cmp.Or(s.ConfigError, s.Core.Error)
		}
		ui.Show(func() bool { return errFn() != "" }, func() {
			m.errorLine(errFn)
		})
		ui.Row().Style(style.Gap(8), style.Margin(4, 0, 0)).Children(func() {
			m.button("restart", locales.CoreRestart, icRefreshCw, "").OnClick(func() {
				m.run(locales.CommonFailed(), func() error { return Core{a}.Restart(context.Background()) }, nil)
			})
			m.button("logs", locales.NavLogs, icScrollText, "ghost").OnClick(func() {
				m.setSheet("")
				m.goTo("logs", "")
			})
		})
	})
}

// coreDays are the last thirty days, a cell each: lit on the days the
// core started, the brighter the more often it did; today with the glint.
func (m *mainUI) coreDays() {
	c := ui.Current()
	starts := m.sheetHistory().CoreStarts
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	var count [30]int
	for _, t := range starts {
		d := 0 // days before today
		if at := time.Unix(t, 0); at.Before(today) {
			d = int(math.Ceil(today.Sub(at).Hours() / 24))
		}
		if d >= 0 && d < 30 {
			count[29-d]++
		}
	}
	reduce := ui.Untrack(func() bool { return c.Preferences().ReduceMotion })
	m.panel("days-panel", func() {
		ui.Row().Style(style.Align(style.Center)).Children(func() {
			m.panelLabel(locales.StatsDays30)
			ui.Spacer()
			total := 0
			for _, n := range count {
				total += n
			}
			ui.Text(func() string { return locales.HomeRestarts() + " " + fmt.Sprint(max(0, total-1)) }).Style(style.FontSize(11.5), style.TextColor(m.cFaint), style.SingleLine(true))
		})
		row := ui.Row().Key("cells").Style(style.Height(26), style.Gap(3))
		row.Children(func() {
			for i, n := range count {
				n := n
				colFn := func() style.Color {
					p := m.palette()
					switch {
					case n == 1:
						return p.Accent.Alpha(0.55)
					case n > 1:
						return p.Warning
					}
					return p.Surface3
				}
				cell := ui.Box().Key(i).Style(style.Height(26), style.Grow(1), style.Basis(0), style.Radius(3), style.Background(colFn))
				if n > 0 {
					cell.Tooltip(today.AddDate(0, 0, i-29).Format("01-02") + " · " + fmt.Sprint(n))
				}
				if i == 29 {
					cell.Draw(func(pt *ui.Painter, r ui.Rect) { drawSparkle(pt, r.X+r.W/2, r.Y-5, 4, m.palette().Spark) })
				}
				if !reduce {
					cell.Style(
						style.Enter(style.Scale(0.4)),
						ui.Animate(&ui.Transition{Pose: true, Colors: true, Animation: ui.Animation{Duration: 240 * time.Millisecond, Delay: 260*time.Millisecond + time.Duration(i)*12*time.Millisecond, Ease: easeOut}}),
					)
				}
			}
		})
	})
}

// recentWarnings are the core's last warnings and errors, at most three.
func (m *mainUI) recentWarnings() {
	m.logs.ensure()
	lastMemo := ui.NewMemoFunc(func() []coreapi.LogEvent {
		logs := m.logs.logsSig.Get()
		var last []coreapi.LogEvent
		for i := len(logs) - 1; i >= 0 && len(last) < 3; i-- {
			if e := logs[i].ev; e.Type == "warning" || e.Type == "error" {
				last = append(last, e)
			}
		}
		return last
	}, nil)
	ui.Show(func() bool { return len(lastMemo.Get()) > 0 }, func() {
		m.panel("warn-panel", func() {
			m.panelLabel(locales.LogsWarning)
			ui.For(func() []int {
				n := len(lastMemo.Get())
				out := make([]int, n)
				for i := range n {
					out[i] = i
				}
				return out
			}, func(i int) int { return i }, func(i int) {
				entryFn := func() coreapi.LogEvent {
					l := lastMemo.Get()
					if i < len(l) {
						return l[i]
					}
					return coreapi.LogEvent{}
				}
				ui.Row().Key(i).Style(style.Gap(8), style.Align(style.Start)).Children(func() {
					ui.Box().Style(
						style.Width(6), style.Height(6), style.Radius(3),
						style.Background(func() style.Color {
							p := m.palette()
							if entryFn().Type == "error" {
								return p.Danger
							}
							return p.Warning
						}),
						style.NoShrink(true), style.Margin(6, 0, 0),
					)
					ui.Text(func() string { return entryFn().Payload }).Style(style.FontSize(12), style.Font("ui-monospace"), style.TextColor(m.cText2), style.MaxLines(2), style.Grow(1), style.Basis(0), style.MinWidth(0))
					ui.Text(func() string { return m.relTime(entryFn().Time) }).Style(style.FontSize(11), style.TextColor(m.cFaint), style.SingleLine(true), style.NoShrink(true))
				})
			})
		})
	})
}

// systemPanel is this computer, and how the app keeps itself on it.
func (m *mainUI) systemPanel() {
	h := &m.home
	h.ensure()
	autoSig := h.autostartSignal()
	m.panel("system-panel", func() {
		ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
			ui.Icon(icMonitor).Style(style.FontSize(18), style.TextColor(m.cTextMuted))
			ui.Text(func() string { return m.infoRead().Hostname }).Style(style.FontSize(20), style.FontWeight(700), style.SingleLine(true), style.Grow(1), style.Basis(0), style.MinWidth(0))
		})
		ui.Text(func() string { info := m.infoRead(); return info.OS + " / " + info.Arch }).Style(style.FontSize(13), style.TextColor(m.cTextMuted), style.SingleLine(true))
		ui.Row().Style(style.Gap(24), style.Wrap(true), style.Margin(4, 0, 0)).Children(func() {
			m.stat("version", locales.HomeVersion, func() string { return "v" + m.infoRead().Version })
			ui.Show(func() bool { return m.syRead().Configured }, func() {
				m.stat("sync", locales.SyncLast, func() string { return m.relTime(m.syRead().LastSync) })
				ui.Show(func() bool { return m.syRead().Devices > 0 }, func() {
					m.stat("devices", locales.SyncTitle, func() string { return locales.StatsNDevices(fmt.Sprint(m.syRead().Devices)) })
				})
			})
		})
		ui.Show(func() bool { u := m.updRead(); return u != nil && u.Ready != "" }, func() {
			m.badge(func() string {
				if u := m.updRead(); u != nil {
					return locales.UpdatesReady("v" + u.Ready)
				}
				return ""
			}, "info")
		})
		ui.Box().Style(style.Height(1), style.Background(m.cBorder), style.Margin(2, 0))
		ui.Row().Style(style.Gap(10), style.Align(style.Center)).Children(func() {
			ui.Text(locales.SettingsAutoLaunch).Style(style.FontSize(13.5), style.Grow(1))
			ui.Switch(autoSig, "").Key("autostart").Label(locales.SettingsAutoLaunch).OnChange(func() {
				on := autoSig.Peek()
				h.autostart = on
				m.run(locales.CommonFailed(), func() error { return mygo.App.SetOpenAtLogin(on) }, func(err error) {
					if err != nil {
						v := appOpenAtLogin()
						h.autostart = v
						autoSig.Set(v)
					}
				})
			})
		})
		ui.Row().Style(style.Gap(10), style.Align(style.Center)).Children(func() {
			ui.Text(locales.HomeKeyring).Style(style.FontSize(13.5), style.Grow(1))
			m.badge(func() string { return m.infoRead().Keyring }, func() string {
				if m.infoRead().KeyringSecure {
					return "success"
				}
				return "warning"
			})
		})
	})
}

// sheetHistory is what the sheets show over days, read again at most
// every few seconds.
func (m *mainUI) sheetHistory() *uiCache {
	d := &m.dash
	if time.Since(d.histAt) > 10*time.Second {
		d.histAt, d.hist = time.Now(), m.a.loadUICache()
	}
	return &d.hist
}

// profileSheet is the subscription in use as a card of its own: what it
// is and when it updates; how much of it is used, and, from its usage day
// by day, when it would run out; where its nodes are; the version before
// to go back to; and the other profiles, to switch to.
func (m *mainUI) profileSheet(w any) {
	ps := &m.profs
	ps.ensure()
	curUIDFn := func() string {
		pv := m.pvRead()
		if len(pv.Items) == 0 {
			return ""
		}
		for i := range pv.Items {
			if pv.Items[i].UID == pv.Current {
				return pv.Items[i].UID
			}
		}
		return pv.Items[0].UID
	}
	curFn := func() *profiles.Profile {
		uid := curUIDFn()
		pv := m.pvRead()
		for i := range pv.Items {
			if pv.Items[i].UID == uid {
				return &pv.Items[i]
			}
		}
		return nil
	}
	ui.Show(func() bool { return curFn() == nil }, func() {
		m.empty(locales.HomeNoProfile, nil)
	}, func() {
		m.sheetSplit(w, func() {
			m.sheetSection("card", 0, func() { m.profileFace(curFn) })
			ui.Show(func() bool { pr := curFn(); return pr != nil && pr.Usage != nil && pr.Usage.Total > 0 }, func() {
				m.sheetSection("usage", 1, func() { m.profileUsage(curFn) })
			})
		}, func() {
			m.sheetSection("regions", 2, func() { m.nodeRegions() })
			ui.Show(func() bool { pr := curFn(); return pr != nil && pr.Prev != nil }, func() {
				m.sheetSection("prev", 3, func() { m.profilePrev(curFn) })
			})
			ui.Show(func() bool { return len(m.pvRead().Items) > 1 }, func() {
				m.sheetSection("others", 4, func() { m.otherProfiles(curUIDFn) })
			})
		})
	})
}

// profileFace is what a profile is, and when it updates.
func (m *mainUI) profileFace(prFn func() *profiles.Profile) {
	ps, a := &m.profs, m.a
	ps.ensure()
	m.panel("profile-card", func() {
		ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
			ui.Text(func() string {
				if pr := prFn(); pr != nil {
					return pr.Name
				}
				return ""
			}).Style(style.FontSize(24), style.FontWeight(700), style.SingleLine(true), style.Grow(1), style.Basis(0), style.MinWidth(0))
			ui.Show(func() bool { pr := prFn(); return pr != nil && pr.Home != "" }, func() {
				m.iconButton("home", icExternalLink, locales.ProfilesHome).OnClick(func() {
					if pr := prFn(); pr != nil && pr.Home != "" {
						go mygo.Shell.OpenExternal(pr.Home)
					}
				})
			})
			ui.Show(func() bool { pr := prFn(); return pr != nil && pr.Type == "remote" }, func() {
				busyFn := func() bool {
					_ = ps.busyVer.Get()
					pr := prFn()
					return pr != nil && ps.busy[pr.UID] != ""
				}
				m.spinButton("update", icRefreshCw, locales.ProfilesUpdate, busyFn).OnClick(func() {
					pr := prFn()
					if pr == nil || ps.busy[pr.UID] != "" {
						return
					}
					uid := pr.UID
					ps.busy[uid] = "update"
					m.bumpMap(ps.busyVer)
					m.run(locales.ProfilesUpdateFailed(), func() error {
						_, err := (Profiles{a}).Update(context.Background(), uid, nil)
						return err
					}, func(error) {
						delete(ps.busy, uid)
						m.bumpMap(ps.busyVer)
					})
				})
			})
		})
		ui.Text(func() string {
			pr := prFn()
			if pr == nil {
				return ""
			}
			kind := locales.ProfilesLocal()
			if pr.Type == "remote" {
				kind = locales.ProfilesRemote()
			}
			return kind + " · " + locales.ProfilesNodes(fmt.Sprint(pr.Proxies))
		}).Style(style.FontSize(13), style.TextColor(m.cTextMuted), style.SingleLine(true))
		ui.Row().Style(style.Gap(24), style.Wrap(true), style.Margin(4, 0, 0)).Children(func() {
			m.stat("updated", locales.HomeUpdated, func() string {
				if pr := prFn(); pr != nil {
					return m.relTime(time.Unix(pr.Updated, 0))
				}
				return "—"
			})
			ui.Show(func() bool {
				pr := prFn()
				return pr != nil && !profileNext(pr).IsZero()
			}, func() {
				m.stat("next", locales.HomeNextUpdate, func() string {
					if pr := prFn(); pr != nil {
						return m.relTime(profileNext(pr))
					}
					return ""
				})
			})
			ui.Show(func() bool {
				pr := prFn()
				return pr != nil && pr.Usage != nil && pr.Usage.Expire > 0
			}, func() {
				m.stat("expire", locales.HomeExpire, func() string {
					if pr := prFn(); pr != nil && pr.Usage != nil {
						return time.Unix(pr.Usage.Expire, 0).Format(time.DateOnly)
					}
					return ""
				})
			})
		})
		ui.Show(func() bool { pr := prFn(); return pr != nil && pr.LastError != "" }, func() {
			ui.Row().Style(style.Gap(8), style.Padding(8, 10), style.Radius(10), style.Background(m.cDangerSoft), style.Align(style.Center)).Children(func() {
				ui.Icon(icXCircle).Style(style.FontSize(14), style.TextColor(m.cDanger), style.NoShrink(true))
				msgFn := func() string {
					if pr := prFn(); pr != nil {
						return pr.LastError
					}
					return ""
				}
				ui.Text(msgFn).Style(style.FontSize(12.5), style.TextColor(m.cDanger), style.SingleLine(true)).Tooltip(msgFn)
			})
		})
	})
}

// profileNext is when a remote profile next updates by itself; zero for
// one that does not.
func profileNext(pr *profiles.Profile) time.Time {
	if pr.Type != "remote" || pr.Option.NoAutoUpdate || pr.Option.UpdateInterval < 0 || pr.Updated <= 0 {
		return time.Time{}
	}
	every := cmp.Or(pr.Option.UpdateInterval, pr.Suggested)
	if every <= 0 {
		return time.Time{}
	}
	return time.Unix(pr.Updated, 0).Add(time.Duration(every) * time.Minute)
}

// profileUsage is how much of a subscription is used: the share, large;
// days left; and its usage day by day as a line, with where it heads at
// the pace of its last days, and the day it ends.
func (m *mainUI) profileUsage(prFn func() *profiles.Profile) {
	type profileUseInfo struct {
		used, total, expire int64
		share               float64
		marks               []useMark
		runOut              time.Time
	}
	infoMemo := ui.NewMemoFunc(func() profileUseInfo {
		pr := prFn()
		if pr == nil || pr.Usage == nil {
			return profileUseInfo{}
		}
		u := pr.Usage
		used := u.Upload + u.Download
		total := u.Total
		expire := u.Expire
		var share float64
		if total > 0 {
			share = float64(used) / float64(total)
		}
		marks := m.sheetHistory().ProfileUse[pr.UID]
		runOut := usageRunOut(marks, total)
		return profileUseInfo{used: used, total: total, expire: expire, share: share, marks: marks, runOut: runOut}
	}, nil)
	m.panel("usage-panel", func() {
		ui.Row().Style(style.Gap(10), style.Align(style.End)).Children(func() {
			m.figure(
				func() string { num, _, _ := strings.Cut(fmtBytes(infoMemo.Get().used), " "); return num },
				func() string {
					_, unit, _ := strings.Cut(fmtBytes(infoMemo.Get().used), " ")
					return unit
				},
				36, style.Color{},
			)
			ui.Text(func() string { return "/ " + fmtBytes(infoMemo.Get().total) }).Style(style.FontSize(14), style.TextColor(m.cTextMuted), style.SingleLine(true), style.Margin(0, 0, 6))
			ui.Spacer()
			ui.Text(func() string { return fmt.Sprintf("%.0f%%", infoMemo.Get().share*100) }).Style(
				style.FontSize(18), style.FontWeight(650),
				style.TextColor(func() style.Color {
					p := m.palette()
					if infoMemo.Get().share > 0.9 {
						return p.Danger
					}
					return p.Text2
				}),
				style.FontFeatures("tnum"), style.Margin(0, 0, 4),
			).ContentTransition(numRoll)
		})
		m.meter("meter",
			func() float64 { return infoMemo.Get().share },
			func() style.Color {
				p := m.palette()
				if infoMemo.Get().share > 0.9 {
					return p.Danger
				}
				return p.Accent
			},
		)
		ui.Row().Style(style.Gap(16), style.Wrap(true)).Children(func() {
			ui.Show(func() bool { return infoMemo.Get().expire > 0 }, func() {
				ui.Text(func() string {
					days := int(math.Ceil(time.Until(time.Unix(infoMemo.Get().expire, 0)).Hours() / 24))
					return locales.HomeDaysLeft(fmt.Sprint(max(0, days)))
				}).Style(style.FontSize(12.5), style.TextColor(m.cTextMuted), style.SingleLine(true))
			})
			ui.Show(func() bool { return !infoMemo.Get().runOut.IsZero() }, func() {
				ui.Text(func() string {
					return locales.HomeRunsOut(infoMemo.Get().runOut.Format("01-02"))
				}).Style(
					style.FontSize(12.5), style.SingleLine(true),
					style.TextColor(func() style.Color {
						p := m.palette()
						in := infoMemo.Get()
						if in.expire > 0 && in.runOut.Before(time.Unix(in.expire, 0)) {
							return p.Warning
						}
						return p.TextMuted
					}),
				)
			})
		})
		ui.DynamicOn(func() string {
			pr := prFn()
			in := infoMemo.Get()
			uid := ""
			if pr != nil {
				uid = pr.UID
			}
			return fmt.Sprintf("%s:%d", uid, len(in.marks))
		}, func(_ string) {
			in := infoMemo.Peek()
			if len(in.marks) >= 2 {
				m.burnChart(in.marks, in.total, in.expire, in.runOut)
			} else {
				ui.Row().Style(style.Height(90), style.Gap(6), style.Align(style.End)).Children(func() {
					for i := range 14 {
						m.ghost(0, float32(18+i*4))
					}
				})
			}
		})
	})
}

// usageRunOut is when a subscription would be used up at the pace of its
// last two weeks; zero when that is not known, or it is not used.
func usageRunOut(marks []useMark, total int64) time.Time {
	if len(marks) < 2 {
		return time.Time{}
	}
	first := marks[max(0, len(marks)-15)]
	last := marks[len(marks)-1]
	t0, err0 := time.ParseInLocation(time.DateOnly, first.Day, time.Local)
	t1, err1 := time.ParseInLocation(time.DateOnly, last.Day, time.Local)
	days := t1.Sub(t0).Hours() / 24
	if err0 != nil || err1 != nil || days < 1 || last.Used <= first.Used {
		return time.Time{}
	}
	perDay := float64(last.Used-first.Used) / days
	left := float64(total - last.Used)
	if left <= 0 {
		return t1
	}
	return t1.Add(time.Duration(left / perDay * 24 * float64(time.Hour)))
}

// meter is a share of a whole as a bar.
func (m *mainUI) meter(key any, share any, col any) ui.Element {
	shareFn := readPctFn(share)
	colFn := readColorFn(col)
	bar := ui.Box().Key(key).Style(style.Height(8), style.Radius(4), style.Background(m.cSurface3), style.Overflow(style.Clip))
	k := ui.AnimateTo(func() float32 { return float32(math.Max(0, math.Min(1, shareFn()))) }, ui.Animation{Duration: 600 * time.Millisecond, Ease: easeStd})
	ui.Effect(func() {
		_ = k.Get()
		_ = colFn()
		bar.Repaint()
	})
	return bar.Draw(func(pt *ui.Painter, r ui.Rect) {
		pt.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * k.Peek(), H: r.H}, ui.Untrack(colFn), 4)
	})
}

// burnChart draws a subscription's usage by day, its whole as a line at
// the top, the day it ends as a line down, and where its usage heads,
// dashed, to where it runs out; today is the glint.
func (m *mainUI) burnChart(marks []useMark, total, expire int64, runOut time.Time) {
	day0, err := time.ParseInLocation(time.DateOnly, marks[0].Day, time.Local)
	if err != nil {
		return
	}
	at := func(s string) float64 {
		t, _ := time.ParseInLocation(time.DateOnly, s, time.Local)
		return t.Sub(day0).Hours() / 24
	}
	last := at(marks[len(marks)-1].Day)
	end := last + 1
	if expire > 0 {
		end = math.Max(end, time.Unix(expire, 0).Sub(day0).Hours()/24)
	}
	if !runOut.IsZero() {
		end = math.Max(end, runOut.Sub(day0).Hours()/24)
	}
	end = math.Min(end, last+120)
	in := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 800 * time.Millisecond, Value: 1, Ease: easeStd}})
	box := ui.Box().Key("burn").Style(style.Height(110), style.Margin(4, 0, 0))
	ui.Effect(func() {
		_ = in.Get()
		box.Repaint()
	})
	box.Draw(func(pt *ui.Painter, r ui.Rect) {
		p := m.palette()
		inVal := in.Peek()
		x := func(d float64) float32 { return r.X + r.W*float32(d/end) }
		y := func(v int64) float32 { return r.Y + 6 + (r.H-12)*(1-float32(float64(v)/float64(total))) }
		var top ui.Path
		top.MoveTo(r.X, y(total)).LineTo(r.X+r.W, y(total))
		pt.StrokePath(top.Dash(0, 4, 4), 1, p.Border)
		if expire > 0 {
			ex := x(time.Unix(expire, 0).Sub(day0).Hours() / 24)
			if ex <= r.X+r.W {
				var v ui.Path
				v.MoveTo(ex, r.Y).LineTo(ex, r.Y+r.H)
				pt.StrokePath(v.Dash(0, 3, 4), 1, p.TextMuted)
			}
		}
		pt.Clip(ui.Rect{X: r.X - 2, Y: r.Y - 6, W: (r.W + 8) * inVal, H: r.H + 12}, 0, func() {
			var line ui.Path
			for i, mk := range marks {
				px, py := x(at(mk.Day)), y(mk.Used)
				if i == 0 {
					line.MoveTo(px, py)
				} else {
					line.LineTo(px, py)
				}
			}
			pt.StrokePath(line.Join(ui.RoundJoin).Cap(ui.RoundCap), 2, p.Accent)
			lx, ly := x(last), y(marks[len(marks)-1].Used)
			if !runOut.IsZero() {
				ox := x(math.Min(end, runOut.Sub(day0).Hours()/24))
				var ahead ui.Path
				ahead.MoveTo(lx, ly).LineTo(ox, y(total))
				pt.StrokePath(ahead.Dash(0, 4, 4), 1.5, p.Accent.Alpha(0.6))
			}
			if inVal >= 1 {
				drawSparkle(pt, lx, ly, 5, p.Spark)
			}
		})
	})
}

// nodeRegions is where the nodes in use are: each country's flag and how
// many, the most first.
func (m *mainUI) nodeRegions() {
	m.home.ensure()
	type regionCount struct {
		ccs   []string
		count map[string]int
		most  int
	}
	regMemo := ui.NewMemoFunc(func() regionCount {
		_ = m.home.viewSig.Get()
		count := map[string]int{}
		seen := map[string]bool{}
		for _, g := range m.home.view.Groups {
			for _, it := range g.All {
				if it.IsGroup || seen[it.Name] || it.Name == "DIRECT" || it.Name == "REJECT" {
					continue
				}
				seen[it.Name] = true
				count[flagOf(it.Name)]++
			}
		}
		if len(count) == 0 {
			return regionCount{}
		}
		ccs := make([]string, 0, len(count))
		for k := range count {
			ccs = append(ccs, k)
		}
		slices.SortFunc(ccs, func(a, b string) int { return cmp.Or(count[b]-count[a], strings.Compare(a, b)) })
		return regionCount{ccs: ccs, count: count, most: count[ccs[0]]}
	}, nil)
	ui.Show(func() bool { return len(regMemo.Get().ccs) > 0 }, func() {
		m.panel("regions-panel", func() {
			m.panelLabel(locales.HomeNodeRegions)
			ui.For(func() []string { return regMemo.Get().ccs }, func(cc string) string { return cc }, func(cc string) {
				nFn := func() int { return regMemo.Get().count[cc] }
				mostFn := func() int { return max(1, regMemo.Get().most) }
				ui.Row().Key("r-"+cc).Style(style.Gap(10), style.Align(style.Center)).Children(func() {
					ui.Row().Style(style.Width(132), style.Gap(8), style.Align(style.Center), style.NoShrink(true)).Children(func() {
						if cc != "" {
							m.flagSmall(cc)
							ui.Text(func() string { return m.countryName(cc) }).Style(style.FontSize(13), style.SingleLine(true))
						} else {
							ui.Text(locales.ConnectivityCatOther).Style(style.FontSize(13), style.TextColor(m.cTextMuted), style.SingleLine(true))
						}
					})
					m.meter("bar",
						func() float64 { return float64(nFn()) / float64(mostFn()) },
						func() style.Color { return m.palette().Accent.Alpha(0.75) },
					).Style(style.Grow(1), style.Basis(0))
					ui.Text(func() string { return fmt.Sprint(nFn()) }).Style(style.FontSize(12.5), style.TextColor(m.cTextMuted), style.FontFeatures("tnum"), style.Width(28), style.TextAlign(style.End), style.NoShrink(true))
				})
			})
		})
	})
}

// profilePrev is the version before the last update, to go back to.
func (m *mainUI) profilePrev(prFn func() *profiles.Profile) {
	ps, a := &m.profs, m.a
	ps.ensure()
	m.panel("prev-panel", func() {
		ui.Row().Style(style.Gap(10), style.Align(style.Center)).Children(func() {
			ui.Icon(icRotateCcw).Style(style.FontSize(16), style.TextColor(m.cTextMuted))
			ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(2)).Children(func() {
				ui.Text(func() string {
					pr := prFn()
					if pr == nil || pr.Prev == nil {
						return ""
					}
					when := time.Unix(pr.Prev.Updated, 0)
					return locales.ProfilesRollback(when.Format("01-02 15:04"))
				}).Style(style.FontSize(13.5), style.FontWeight(600), style.SingleLine(true))
				ui.Text(func() string {
					pr := prFn()
					if pr == nil || pr.Prev == nil {
						return ""
					}
					d := pr.Prev.Proxies - pr.Proxies
					return locales.ProfilesNodes(fmt.Sprint(pr.Prev.Proxies)) + "  (" + fmt.Sprintf("%+d", d) + ")"
				}).Style(style.FontSize(12.5), style.TextColor(m.cTextMuted), style.SingleLine(true))
			})
			ui.Show(func() bool {
				_ = ps.busyVer.Get()
				pr := prFn()
				return pr != nil && ps.busy[pr.UID] == "rollback"
			}, func() {
				ui.Spinner()
			}, func() {
				m.button("rollback", locales.ProfilesRollbackOk, nil, "").OnClick(func() {
					pr := prFn()
					if pr == nil || pr.Prev == nil {
						return
					}
					uid, prevProx := pr.UID, pr.Prev.Proxies
					m.confirm(locales.ProfilesRollbackTitle(), locales.ProfilesRollbackMsg(fmt.Sprint(prevProx)), locales.ProfilesRollbackOk(), func() {
						ps.busy[uid] = "rollback"
						m.bumpMap(ps.busyVer)
						m.run(locales.CommonFailed(), func() error {
							_, err := (Profiles{a}).Rollback(context.Background(), uid)
							return err
						}, func(error) {
							delete(ps.busy, uid)
							m.bumpMap(ps.busyVer)
						})
					})
				})
			})
		})
	})
}

// otherProfiles are the profiles not in use, each with how much of it is
// used: a press switches to it.
func (m *mainUI) otherProfiles(currentFn func() string) {
	ps, a := &m.profs, m.a
	ps.ensure()
	itemsFn := func() []profiles.Profile {
		cur := currentFn()
		pv := m.pvRead()
		var out []profiles.Profile
		for _, pr := range pv.Items {
			if pr.UID != cur {
				out = append(out, pr)
			}
		}
		return out
	}
	m.panelLabel(locales.HomeOtherProfiles)
	m.rows("other-rows", func() {
		ui.For(itemsFn, func(pr profiles.Profile) string { return pr.UID }, func(initPr profiles.Profile) {
			uid := initPr.UID
			getFn := func() profiles.Profile {
				for _, x := range m.pvRead().Items {
					if x.UID == uid {
						return x
					}
				}
				return initPr
			}
			b := ui.ButtonBase().Key(uid).Style(
				style.Direction(style.Horizontal), style.Padding(10, 14),
				style.Gap(12), style.Align(style.Center), style.Justify(style.Start),
				style.Hover(style.Background(style.Palette.SurfaceHover)), hoverFade,
			).Label(func() string { return getFn().Name })
			b.Children(func() {
				ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(2)).Children(func() {
					ui.Text(func() string { return getFn().Name }).Style(style.FontSize(13.5), style.FontWeight(600), style.SingleLine(true))
					ui.Text(func() string { return locales.ProfilesNodes(fmt.Sprint(getFn().Proxies)) }).Style(style.FontSize(12), style.TextColor(m.cTextMuted), style.SingleLine(true))
				})
				ui.Show(func() bool { u := getFn().Usage; return u != nil && u.Total > 0 }, func() {
					ui.Box().Style(style.Width(90), style.NoShrink(true)).Children(func() {
						m.meter("use",
							func() float64 {
								u := getFn().Usage
								if u == nil || u.Total <= 0 {
									return 0
								}
								return float64(u.Upload+u.Download) / float64(u.Total)
							},
							func() style.Color { return m.palette().Accent.Alpha(0.75) },
						)
					})
				})
				ui.Show(func() bool { _ = ps.busyVer.Get(); return ps.busy[uid] != "" }, func() {
					ui.Spinner()
				})
			})
			b.OnClick(func() {
				if ps.busy[uid] == "" {
					ps.busy[uid] = "activate"
					m.bumpMap(ps.busyVer)
					m.run(locales.ProfilesActivateFailed(), func() error { return Profiles{a}.Activate(context.Background(), uid) }, func(error) {
						delete(ps.busy, uid)
						m.bumpMap(ps.busyVer)
					})
				}
			})
		})
	})
}

// tailnetSheet is Tailscale, w wide: the way to sign in, as the page has
// it, where this device must; running, the tailnet as ripples round this
// device, each peer as far as its ping, the line to it whole where it is
// direct and dashed through a relay; this device, the exit node, and the
// peers.
func (m *mainUI) tailnetSheet(w any) {
	c := ui.Current()
	m.tsInit()
	stateFn := func() string {
		switch m.tsRead().BackendState {
		case "NeedsLogin", "NeedsMachineAuth":
			return "login"
		case "Running":
			return "running"
		default:
			return "card"
		}
	}
	ui.Effect(func() {
		if m.tsRead().BackendState == "Running" {
			c.Post(func() { m.pingPeers(c) })
		}
	})
	ui.DynamicOn(stateFn, func(kind string) {
		switch kind {
		case "login":
			m.sheetSection("login", 0, func() { m.tsLogin() })
		case "running":
			m.sheetSplit(w, func() {
				m.sheetSection("ripple", 0, func() { m.panel("ripple-panel", func() { m.tailnetRipple() }) })
			}, func() {
				m.sheetSection("self", 1, func() { m.tsSelf() })
				m.sheetSection("exit", 2, func() { m.tsExitNode() })
			})
			m.sheetSection("peers", 3, func() { m.tsPeers() })
		default:
			m.sheetSection("card", 0, func() { m.tailscaleCard() })
		}
	})
}

// pingPeers pings the online peers, a few at a time, as the sheet opens
// and every minute while it shows: how far each is places it.
func (m *mainUI) pingPeers(c *ui.Context) {
	s, a := &m.tsPage, m.a
	st := ui.Untrack(m.tsRead)
	mode := ui.Untrack(m.settingsRead).Tailscale.Mode
	if time.Since(s.pingedAt) < time.Minute || mode == "off" {
		return
	}
	s.pingedAt = time.Now()
	type job struct{ id, ip string }
	var jobs []job
	for _, pe := range st.Peers {
		if pe.Online && len(pe.TailscaleIPs) > 0 && !s.pinging[pe.ID] {
			jobs = append(jobs, job{pe.ID, pe.TailscaleIPs[0]})
			s.pinging[pe.ID] = true
		}
	}
	slots := make(chan struct{}, 4)
	for _, j := range jobs {
		go func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			ctx, cancel := context.WithTimeout(a.ctx, 8*time.Second)
			defer cancel()
			r, err := (Tailscale{a}).Ping(ctx, j.ip)
			if err != nil {
				r = coreapi.TailscalePingResult{Err: err.Error()}
			}
			m.postUI(c, func() {
				delete(s.pinging, j.id)
				s.pings[j.id] = &r
				m.tsBumpPings()
			})
		}()
	}
}

// tailnetRipple draws the tailnet round this device: three rings, at 20, 60
// and 150 ms; each online peer as far out as its ping (on the outer ring
// until it answers), the line to it whole when direct, dashed when
// relayed; the exit node ringed in the accent.
func (m *mainUI) tailnetRipple() {
	c := ui.Current()
	type dot struct {
		name           string
		angle          float64 // where round it is, from its ID, so that it stays as others come and go
		r              float32 // 0 to 1 of the radius
		direct, exit   bool
		answered, fail bool
	}
	dotsMemo := ui.NewMemoFunc(func() []dot {
		st := m.tsRead()
		_ = m.tsPingsVer()
		s := &m.tsPage
		var dots []dot
		for _, pe := range st.Peers {
			if !pe.Online {
				continue
			}
			h := fnv.New32a()
			h.Write([]byte(pe.ID))
			d := dot{name: cmp.Or(pe.HostName, strings.Split(pe.DNSName, ".")[0]), angle: float64(h.Sum32()%3600) / 3600 * 2 * math.Pi, r: 0.97, direct: pe.CurAddr != "", exit: pe.ExitNode}
			if r := s.pings[pe.ID]; r != nil {
				d.answered = true
				if r.Err != "" {
					d.fail = true
				} else {
					d.direct = d.direct || r.Endpoint != ""
					// 20, 60 and 150 ms on the rings; between them, between.
					ms := r.LatencyMs
					switch {
					case ms <= 20:
						d.r = float32(0.32 * ms / 20)
					case ms <= 60:
						d.r = float32(0.32 + 0.3*(ms-20)/40)
					case ms <= 150:
						d.r = float32(0.62 + 0.3*(ms-60)/90)
					default:
						d.r = 0.97
					}
					d.r = max(d.r, 0.16)
				}
			}
			dots = append(dots, d)
		}
		return dots
	}, nil)
	var inAnim *ui.Animated
	if !ui.Untrack(func() bool { return c.Preferences().ReduceMotion }) {
		inAnim = ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 900 * time.Millisecond, Value: 1, Ease: easeStd}})
	}
	ui.Column().Style(style.Align(style.Center), style.Gap(10)).Children(func() {
		box := ui.Box().Key("ripple").Style(style.Width(300), style.Height(300), style.NoShrink(true))
		ui.Effect(func() {
			_ = dotsMemo.Get()
			if inAnim != nil {
				_ = inAnim.Get()
			}
			box.Repaint()
		})
		box.Draw(func(pt *ui.Painter, r ui.Rect) {
			p := m.palette()
			dots := dotsMemo.Peek()
			in := float32(1)
			if inAnim != nil {
				in = inAnim.Peek()
			}
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			rad := r.W/2 - 18
			for _, k := range []float32{0.32, 0.62, 0.92} {
				pt.StrokePath((&ui.Path{}).Circle(cx, cy, rad*k*in).Dash(0, 2, 5), 1, p.Border)
			}
			for _, d := range dots {
				a := d.angle - math.Pi/2
				dr := rad * d.r * in
				x, y := cx+float32(math.Cos(a))*dr, cy+float32(math.Sin(a))*dr
				line := (&ui.Path{}).MoveTo(cx, cy).LineTo(x, y)
				col := p.Accent.Alpha(0.55)
				switch {
				case d.fail:
					col = p.Danger.Alpha(0.5)
				case !d.direct:
					line.Dash(0, 4, 4)
				}
				pt.StrokePath(line, 1.2, col)
				if d.exit {
					pt.FillPath((&ui.Path{}).Circle(x, y, 11), p.AccentSoft)
				}
				dc := p.Accent
				if !d.answered {
					dc = p.TextMuted
				} else if d.fail {
					dc = p.Danger
				}
				pt.FillPath((&ui.Path{}).Circle(x, y, 4.5), dc)
				if len(dots) <= 14 && in >= 1 {
					tl := pt.ShapeText(d.name, style.FontSize(11), 0)
					tx := x + 8
					if x < cx {
						tx = x - 8 - tl.Width
					}
					pt.Text(tl, tx, y-tl.Height/2, p.TextMuted)
				}
			}
			drawCompass(pt, cx, cy, 38, compassLook{})
		})
		ui.Row().Style(style.Gap(14)).Children(func() {
			for _, ms := range []string{"20", "60", "150"} {
				ui.Text(ms+" ms").Style(style.FontSize(11), style.TextColor(m.cFaint))
			}
		})
	})
}

// ipSheet is where the traffic comes out, as three sets of eyes see it:
// sites at home, sites abroad and Cloudflare, side by side, what one sees
// other than abroad marked in the accent's soft fill, so that a split
// shows itself; how the address abroad rates; and which services take it.
func (m *mainUI) ipSheet(runningFn func() bool) {
	c := ui.Current()
	s := &m.cty
	ui.Effect(func() {
		if runningFn() && !s.ipsAsked && m.coreSettled() {
			c.Post(func() {
				if runningFn() && !s.ipsAsked && m.coreSettled() {
					s.ipsAsked = true
					m.loadExitIPs()
				}
			})
		}
	})
	abroadFn := func() *tools.IPInfo {
		_ = m.ctyIpsVer()
		if e := s.ips["global"]; e != nil {
			return e.info
		}
		return nil
	}
	m.sheetSection("ids", 0, func() {
		ui.Row().Style(style.Align(style.Center)).Children(func() {
			m.splitBadge()
			ui.Spacer()
			loadingFn := func() bool {
				_ = m.ctyIpsVer()
				return slices.ContainsFunc(exitViews, func(v string) bool { return s.ips[v] != nil && s.ips[v].loading })
			}
			m.spinButton("reload", icRefreshCw, locales.CommonRefresh, loadingFn).Disabled(func() bool {
				return loadingFn() || !runningFn()
			}).OnClick(func() {
				m.loadExitIPs()
			})
		})
		ui.Row().Style(style.Gap(12), style.Wrap(true), style.Align(style.Stretch)).Children(func() {
			for _, v := range exitViews {
				m.identityCard(v, abroadFn)
			}
		})
	})
	ui.DynamicOn(func() string {
		if a := abroadFn(); a != nil {
			return a.IP
		}
		return ""
	}, func(ip string) {
		if ip == "" {
			return
		}
		if q := m.ipQualityOf(ip); q != nil {
			m.sheetSection("quality", 1, func() { m.riskPanel(q) })
		}
	})
	ui.Show(func() bool {
		_ = m.ctyUnlocksVer()
		return len(s.unlocks) > 0
	}, func() {
		m.sheetSection("unlock", 2, func() { m.unlockStrip() })
	})
}

// identityCard is the exit as one set of eyes sees it: its flag and place,
// its address, who runs it; what differs from abroad in the soft fill.
func (m *mainUI) identityCard(v string, abroadFn func() *tools.IPInfo) {
	s := &m.cty
	entryFn := func() (*exitIP, *tools.IPInfo) {
		_ = m.ctyIpsVer()
		e := s.ips[v]
		if e == nil {
			return nil, nil
		}
		return e, e.info
	}
	stateFn := func() string {
		e, in := entryFn()
		switch {
		case e == nil || (e.loading && in == nil):
			return "loading"
		case in == nil:
			return "err"
		default:
			return "info"
		}
	}
	ui.Column().Key(v).Style(style.Grow(1), style.Basis(0), style.MinWidth(180), style.Padding(16, 18), style.Gap(8), style.Radius(16), style.Background(m.cSurface2)).Children(func() {
		m.panelLabel(func() string { return m.T("connectivity.view." + v) })
		ui.DynamicOn(stateFn, func(st string) {
			switch st {
			case "loading":
				m.skeleton(22).Style(style.Width(120))
				m.skeleton(14).Style(style.Width(150))
				m.skeleton(14).Style(style.Width(100))
			case "err":
				ui.Text(func() string {
					if e, _ := entryFn(); e != nil && e.err != "" {
						return e.err
					}
					return "—"
				}).Style(style.FontSize(12.5), style.TextColor(m.cFaint))
			default:
				diffFn := func(same func(in, abroad *tools.IPInfo) bool) func() style.Color {
					return func() style.Color {
						p := m.palette()
						abroad := abroadFn()
						_, in := entryFn()
						if v != "global" && abroad != nil && in != nil && !same(in, abroad) {
							return p.AccentSoft
						}
						return style.Color{}
					}
				}
				field := func(key string, bg func() style.Color, fn func()) {
					ui.Row().Key(key).Style(style.Gap(8), style.Align(style.Center), style.Padding(3, 6), style.Margin(0, -6), style.Radius(7), style.Background(bg)).Children(fn)
				}
				field("place", diffFn(func(in, abroad *tools.IPInfo) bool { return in.CountryCode == abroad.CountryCode }), func() {
					ui.Show(func() bool { _, in := entryFn(); return in != nil && in.CountryCode != "" }, func() {
						m.flagMasked(func() string {
							if _, in := entryFn(); in != nil {
								return in.CountryCode
							}
							return ""
						}, func() bool { return !m.reveal() })
					})
					ui.Text(func() string {
						_, in := entryFn()
						if in == nil {
							return "—"
						}
						return m.ctyMask(cmp.Or(strings.TrimSpace(in.City+" "+in.Country), "—"))
					}).Style(style.FontSize(16), style.FontWeight(650), style.SingleLine(true), style.Shrink(1)).ContentTransition(maskRoll(false))
				})
				field("ip", diffFn(func(in, abroad *tools.IPInfo) bool { return in.IP == abroad.IP }), func() {
					ui.Text(func() string {
						_, in := entryFn()
						if in == nil {
							return ""
						}
						return m.ctyMask(in.IP)
					}).Style(style.FontSize(12.5), style.Font("ui-monospace"), style.TextColor(m.cText2), style.SingleLine(true), style.Shrink(1)).ContentTransition(maskRoll(false))
				})
				field("isp", diffFn(func(in, abroad *tools.IPInfo) bool { return in.ISP == abroad.ISP }), func() {
					ui.Text(func() string {
						_, in := entryFn()
						if in == nil {
							return "—"
						}
						return m.ctyMask(cmp.Or(in.ISP, in.ASN, "—"))
					}).Style(style.FontSize(12.5), style.TextColor(m.cTextMuted), style.SingleLine(true), style.Shrink(1)).ContentTransition(maskRoll(false))
				})
				ui.Show(func() bool { _, in := entryFn(); return in != nil && in.Colo != "" }, func() {
					field("colo", func() style.Color { return style.Color{} }, func() {
						ui.Text(func() string {
							_, in := entryFn()
							if in == nil {
								return ""
							}
							return locales.ConnectivityColo() + " " + in.Colo
						}).Style(style.FontSize(12), style.TextColor(m.cFaint), style.SingleLine(true))
					})
				})
			}
		})
	})
}

// riskPanel is how the address abroad rates: a dial of its risk, what kind
// of line it is, and what it is taken for.
func (m *mainUI) riskPanel(q *tools.IPQuality) {
	m.panel("risk-panel", func() {
		ui.Row().Style(style.Gap(18), style.Align(style.Center)).Children(func() {
			if q.Risk >= 0 {
				colFn := func() style.Color { return m.riskColor(q.Risk) }
				k := ui.AnimateTo(func() float32 { return float32(q.Risk) / 100 }, ui.Animation{Duration: 800 * time.Millisecond, Ease: easeStd})
				g := ui.Box().Key("gauge").Style(style.Width(120), style.Height(70), style.NoShrink(true))
				ui.Effect(func() {
					_ = k.Get()
					_ = colFn()
					g.Repaint()
				})
				g.Draw(func(pt *ui.Painter, r ui.Rect) {
					p := m.palette()
					kVal := k.Peek()
					cx, cy, rad := r.X+r.W/2, r.Y+r.H-6, r.W/2-6
					arc := func(to float64, col style.Color) {
						var path ui.Path
						for i := 0; i <= 48; i++ {
							a := math.Pi + math.Pi*to*float64(i)/48
							x, y := cx+rad*float32(math.Cos(a)), cy+rad*float32(math.Sin(a))
							if i == 0 {
								path.MoveTo(x, y)
							} else {
								path.LineTo(x, y)
							}
						}
						pt.StrokePath(path.Cap(ui.RoundCap), 8, col)
					}
					arc(1, p.Surface3)
					if kVal > 0.005 {
						arc(float64(kVal), ui.Untrack(colFn))
					}
				})
				ui.Column().Style(style.Gap(2)).Children(func() {
					m.figure(fmt.Sprint(q.Risk), "/ 100", 32, colFn)
					ui.Text(locales.IpqQuality).Style(style.FontSize(12), style.TextColor(m.cTextMuted))
				})
			}
			ui.Spacer()
			ui.Column().Style(style.Gap(6), style.Align(style.End)).Children(func() {
				m.ipQualityView(q, func() bool { return !m.reveal() })
			})
		})
	})
}

// unlockStrip is the services checked through this exit, each with its
// logo and name, where it took the exit for, and what it found.
func (m *mainUI) unlockStrip() {
	s := &m.cty
	m.panel("unlock-panel", func() {
		ui.Row().Style(style.Align(style.Center)).Children(func() {
			m.panelLabel(locales.ConnectivityUnlock)
			ui.Spacer()
			m.linkTo("connectivity", "", locales.NavConnectivity)
		})
		cardGridItems(m, "unlock-grid", 190, func() []tools.Unlock {
			_ = m.ctyUnlocksVer()
			return slices.Clone(s.unlocks)
		}, func(u tools.Unlock) string { return u.ID }, func(initU tools.Unlock) {
			id := initU.ID
			stateFn := func() (state string, region string) {
				_ = m.ctyUnlocksVer()
				r, has := s.results[id]
				state = "pending"
				if has {
					state, region = r.Status, r.Region
				}
				if s.checking[id] {
					state = "checking"
				}
				return state, region
			}
			colFn := func() style.Color {
				p := m.palette()
				st, _ := stateFn()
				switch st {
				case "yes":
					return p.Success
				case "partial":
					return p.Warning
				case "no":
					return p.Danger
				}
				return p.BorderStrong
			}
			fgFn := func() style.Color {
				p := m.palette()
				st, _ := stateFn()
				switch st {
				case "yes":
					return p.Success
				case "partial":
					return p.Warning
				case "no":
					return p.Danger
				}
				return p.TextMuted
			}
			regFn := func() string {
				st, reg := stateFn()
				if reg == "" || st == "checking" {
					return ""
				}
				reg = strings.ToUpper(reg)
				if two := iso2(reg); len(reg) == 3 && two != "" {
					reg = two
				}
				if len(reg) == 2 {
					return reg
				}
				return ""
			}
			ui.Row().Style(style.Grow(1), style.Padding(9, 12), style.Gap(10), style.Radius(12), style.Background(m.cSurface3), style.Align(style.Center)).Children(func() {
				ui.Box().Style(
					style.Width(22), style.Height(22), style.NoShrink(true),
					ui.LiveOpacity(func() float32 {
						if st, _ := stateFn(); st == "no" || st == "failed" {
							return 0.45
						}
						return 1
					}),
				).Children(func() { m.logo(cmp.Or(initU.Site, initU.ID), initU.Name, 22) })
				ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(1)).Children(func() {
					ui.Text(func() string { return m.unlockName(initU) }).Style(style.FontSize(13), style.FontWeight(600), style.SingleLine(true))
					ui.Row().Style(style.Gap(5), style.Align(style.Center)).Children(func() {
						ui.Box().Style(style.Width(6), style.Height(6), style.Radius(3), style.Background(colFn), style.NoShrink(true))
						ui.Text(func() string { st, _ := stateFn(); return m.T("unlock." + st) }).Style(style.FontSize(11.5), style.TextColor(fgFn), style.SingleLine(true))
					})
				})
				ui.Show(func() bool { return regFn() != "" }, func() {
					m.flagMasked(regFn, func() bool { return !m.reveal() })
				})
			})
		})
	})
}

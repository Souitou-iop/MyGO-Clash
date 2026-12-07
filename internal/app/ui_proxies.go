package app

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mygo-clash/mygo-clash/internal/app/locales"
	"github.com/mygo-clash/mygo-clash/internal/coremgr"
)

// proxiesPage is what the proxies page keeps between frames.
type proxiesPage struct {
	view       ProxiesView
	viewSig    *ui.Signal[ProxiesView]
	errSig     *ui.Signal[string]
	loadingSig *ui.Signal[bool]
	loaded     homeKey
	has        bool
	hasSig     *ui.Signal[bool]

	search   *ui.Signal[string]
	sort     *ui.Signal[string] // "", delay or name
	hideDead *ui.Signal[bool]
	hide     *ui.Signal[string] // the pattern being typed
	hideSet  bool

	delays     map[string]map[string]int // by group, then by member
	delaysVer  *ui.Signal[uint64]
	testing    map[string]bool // group/member, or the group
	testingVer *ui.Signal[uint64]
	pending    map[string]string // the selection asked for, by group
	pendingVer *ui.Signal[uint64]
	busy       map[string]string // what a provider does, by provider
	busyVer    *ui.Signal[uint64]
	focus      string // a group to bring into view, once
	focusSig   *ui.Signal[string]
	flash      *ui.Signal[string]
	flashAt    time.Time
	dial       *ui.Signal[string] // the group shown
}

func (s *proxiesPage) ensure() {
	if s.viewSig == nil {
		s.viewSig = ui.NewSignalFunc(s.view, nil)
	}
	if s.errSig == nil {
		s.errSig = ui.NewSignal("")
	}
	if s.loadingSig == nil {
		s.loadingSig = ui.NewSignal(false)
	}
	if s.hasSig == nil {
		s.hasSig = ui.NewSignal(s.has)
	}
	if s.search == nil {
		s.search = ui.NewSignal("")
	}
	if s.sort == nil {
		s.sort = ui.NewSignal("")
	}
	if s.hideDead == nil {
		s.hideDead = ui.NewSignal(false)
	}
	if s.delays == nil {
		s.delays = map[string]map[string]int{}
	}
	if s.delaysVer == nil {
		s.delaysVer = ui.NewSignal[uint64](0)
	}
	if s.testing == nil {
		s.testing = map[string]bool{}
	}
	if s.testingVer == nil {
		s.testingVer = ui.NewSignal[uint64](0)
	}
	if s.pending == nil {
		s.pending = map[string]string{}
	}
	if s.pendingVer == nil {
		s.pendingVer = ui.NewSignal[uint64](0)
	}
	if s.busy == nil {
		s.busy = map[string]string{}
	}
	if s.busyVer == nil {
		s.busyVer = ui.NewSignal[uint64](0)
	}
	if s.focusSig == nil {
		s.focusSig = ui.NewSignal(s.focus)
	}
	if s.flash == nil {
		s.flash = ui.NewSignal("")
	}
	if s.dial == nil {
		s.dial = ui.NewSignal("")
	}
}

func (s *proxiesPage) focusGroup(name string) {
	s.ensure()
	s.focus = name
	s.focusSig.Set(name)
}

func (m *mainUI) bumpMap(sig *ui.Signal[uint64]) {
	if sig != nil {
		sig.Update(func(v uint64) uint64 { return v + 1 })
	}
}

// coreDown stands in for what a page shows while the core is not running:
// why, and a button to start it again.
func (m *mainUI) coreDown() {
	coreFn := func() coremgr.State { return m.stateRead().Core }
	startingFn := func() bool { return coreFn().Status == coremgr.StatusStarting }
	failedFn := func() bool { return coreFn().Status == coremgr.StatusError }
	titleFn := func() string {
		if startingFn() {
			return locales.HomeStateStarting()
		}
		if failedFn() {
			return locales.HomeStateError()
		}
		return locales.CommonCoreNotRunning()
	}
	hintFn := func() string {
		c := coreFn()
		if c.Status == coremgr.StatusStarting {
			return locales.CoreStartingHint()
		}
		if c.Status == coremgr.StatusError {
			return cmp.Or(c.Error, locales.CoreErrorHint())
		}
		return locales.CoreStoppedHint()
	}
	m.empty(titleFn, func() {
		ui.Text(hintFn).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted), style.TextAlign(style.Center), style.MaxWidth(420))
		labelFn := func() string {
			if failedFn() {
				return locales.CoreRestart()
			}
			return locales.CoreStart()
		}
		busyFn := func() bool { return startingFn() || m.homeBusy() == "core" }
		ui.Show(busyFn, func() {
			ui.Spinner()
		}, func() {
			m.button("start-core", labelFn, icRotateCw, "primary").OnClick(func() {
				m.setHomeBusy("core")
				m.run(locales.CommonFailed(), func() error { return Core{m.a}.Restart(context.Background()) }, func(error) { m.setHomeBusy("") })
			})
		})
	})
}

// banner is a line across a page, in the tone of what it says.
func (m *mainUI) banner(tone string, text any, action func()) {
	bg, fg := any(m.cAccentSofter), any(m.cAccentFg)
	switch tone {
	case "danger":
		bg, fg = m.cDangerSoft, style.Palette.Danger
	case "warning":
		bg, fg = m.cWarningSoft, style.Palette.Warning
	}
	ui.Row().Style(style.Padding(10, 12), style.Gap(10), style.Radius(8), style.Background(readColorFn(bg)), style.Align(style.Center), noticeIn).Children(func() {
		ui.Text(readStrFn(text)).Style(style.FontSize(12.5), style.TextColor(readColorFn(fg)), style.Grow(1), style.Basis(0))
		if action != nil {
			action()
		}
	})
}

// modeSwitch is the mode's segments, in the header of the pages that
// depend on it.
func (m *mainUI) modeSwitch() {
	modes := []string{"rule", "global", "direct"}
	m.segmented("mode", func() int { return slices.Index(modes, m.settingsRead().Clash.Mode) }, func(i int) {
		m.st.Clash.Mode = modes[i] // at once; the settings confirm
		m.stSig.Set(m.st)
		m.run(locales.CommonFailed(), func() error { return Core{m.a}.SetMode(context.Background(), modes[i]) }, nil)
	}, locales.ModeRule, locales.ModeGlobal, locales.ModeDirect)
}

func (m *mainUI) proxiesView() {
	c := ui.Current()
	s := &m.proxies
	s.ensure()
	reload := m.loadProxies()

	m.header(locales.NavProxies, func() {
		m.spinButton("reload", icRefreshCw, locales.CommonRefresh, s.loadingSig).OnClick(func() {
			reload()
		})
		m.modeSwitch()
	})

	modeFn := func() string { return m.settingsRead().Clash.Mode }
	runningFn := func() bool { return m.stateRead().Core.Status == coremgr.StatusRunning }

	groupsMemo := ui.NewMemoFunc(func() []*ProxyGroup {
		v := s.viewSig.Get()
		mode := modeFn()
		var out []*ProxyGroup
		switch {
		case mode == "global" && v.Global != nil:
			out = []*ProxyGroup{v.Global}
		case mode != "direct":
			for i := range v.Groups {
				if !v.Groups[i].Hidden {
					out = append(out, &v.Groups[i])
				}
			}
		}
		return out
	}, nil)

	// A bad regular expression filters nothing, rather than breaking the page.
	hideMemo := ui.NewMemoFunc(func() *regexp.Regexp {
		if v := strings.TrimSpace(m.settingsRead().UI.ProxyHide); v != "" {
			re, _ := regexp.Compile("(?i)" + v)
			return re
		}
		return nil
	}, nil)

	// A group another page pointed to, such as the target of a rule: show
	// it, and light its tile up for a moment.
	focusTargetFn := func() string {
		f := s.focusSig.Get()
		if f == "" {
			return ""
		}
		if slices.ContainsFunc(groupsMemo.Get(), func(g *ProxyGroup) bool { return g.Name == f }) {
			return f
		}
		return ""
	}
	applyFocus := func(target string) {
		if target == "" {
			return
		}
		s.focus = ""
		s.focusSig.Set("")
		s.search.Set("")
		s.dial.Set(target)
		s.flashAt = c.Now()
		s.flash.Set(target)
	}
	ui.Watch(focusTargetFn, func(target, _ string) {
		applyFocus(target)
	})
	if target := ui.Untrack(focusTargetFn); target != "" {
		c.Post(func() {
			applyFocus(target)
		})
	}
	ui.Effect(func() {
		if s.flash.Get() == "" {
			return
		}
		cancel := c.After(1400*time.Millisecond, func() {
			s.flash.Set("")
		})
		ui.OnCleanup(cancel)
	})

	selNameMemo := ui.NewMemoFunc(func() string {
		groups := groupsMemo.Get()
		dial := s.dial.Get()
		for _, g := range groups {
			if g.Name == dial {
				return g.Name
			}
		}
		if len(groups) > 0 {
			return groups[0].Name
		}
		return ""
	}, nil)

	stateFn := func() string {
		switch {
		case !runningFn():
			return "down"
		case !s.hasSig.Get() && s.errSig.Get() == "":
			return "loading"
		case s.errSig.Get() != "" && !s.hasSig.Get():
			return "error"
		case modeFn() == "direct":
			return "direct"
		case len(groupsMemo.Get()) == 0:
			return "none"
		}
		return "ready"
	}

	// The page crossfades between its states: loading to its groups, a
	// mode with groups to direct and back.
	m.swapFill("proxies-state", stateFn, func() {
		st := ui.Untrack(stateFn)
		if st != "ready" {
			ui.ScrollView().Key("proxies").Style(style.Grow(1), style.Gap(12), style.Padding(0, 22, 22)).Children(func() {
				switch st {
				case "down":
					m.coreDown()
				case "loading":
					ui.Column().Style(style.Height(200), style.Align(style.Center), style.Justify(style.Center)).Children(func() { ui.Spinner() })
				case "error":
					m.banner("danger", s.errSig, nil)
				case "direct":
					m.banner("info", locales.ProxiesDirectMode, nil)
				default:
					m.empty(locales.ProxiesNoGroups, func() {
						ui.Text(locales.ProxiesNoGroupsHint).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted))
					})
				}
			})
			return
		}
		m.proxiesReady(groupsMemo, selNameMemo, hideMemo, reload)
	})
}

// proxiesReady is the proxies page with groups to show.
func (m *mainUI) proxiesReady(groupsMemo *ui.Memo[[]*ProxyGroup], selNameMemo *ui.Memo[string], hideMemo *ui.Memo[*regexp.Regexp], reload func()) {
	s := &m.proxies
	wrap := ui.Column().Key("px").Style(style.Grow(1), style.MinHeight(0), style.Padding(0, 22, 22))
	wrapSize := wrap.Size()
	narrowFn := func() bool {
		w := wrapSize.Get().Width
		return w > 0 && w < 760
	}
	sortKeys := []string{"", "delay", "name"}
	sortLabelsFn := func() []string {
		_ = m.stSig.Get()
		return []string{locales.ProxiesSortDefault(), locales.ProxiesSortDelay(), locales.ProxiesSortName()}
	}
	sortSel := ui.NewSignal("")
	ui.Watch(func() string {
		_ = m.stSig.Get()
		idx := max(0, slices.Index(sortKeys, s.sort.Get()))
		labels := ui.Untrack(sortLabelsFn)
		return labels[idx]
	}, func(v, _ string) {
		sortSel.Set(v)
	})

	wrap.Children(func() {
		ui.DynamicOn(narrowFn, func(narrow bool) {
			var body ui.Element
			if narrow {
				body = ui.Column().Key("narrow").Style(style.Grow(1), style.MinHeight(0), style.Gap(12))
			} else {
				body = ui.Row().Key("wide").Style(style.Grow(1), style.MinHeight(0), style.Gap(12), style.Align(style.Stretch))
			}
			body.Children(func() {
				ui.Show(func() bool { return len(groupsMemo.Get()) > 1 }, func() {
					list := ui.ScrollView().Key("groups").TrackScroll(m.keepScroll("groups")).Style(style.Gap(8), style.NoShrink(true))
					if narrow {
						list.Style(style.Direction(style.Horizontal), style.Height(88), style.Padding(0, 0, 10)).ScrollbarAxes(true, false)
					} else {
						list.Style(style.Width(246), style.PaddingEnd(10))
					}
					list.Children(func() {
						ui.For(groupsMemo.Get, func(g *ProxyGroup) string { return g.Name }, func(initG *ProxyGroup) {
							name := initG.Name
							gFn := func() *ProxyGroup {
								for _, g := range groupsMemo.Get() {
									if g.Name == name {
										return g
									}
								}
								return initG
							}
							onFn := func() bool { return selNameMemo.Get() == name }
							t := m.groupTile(gFn, onFn)
							if narrow {
								t.Style(style.Width(190), style.Shrink(0))
							}
							t.OnClick(func() {
								if selNameMemo.Peek() != name {
									s.dial.Set(name)
								}
							})
						})
					})
				})

				ui.Column().Key("main").Style(
					style.Grow(1), style.Basis(0), style.MinWidth(0), style.MinHeight(0),
					style.Background(m.cCard), style.Radius(tileRadius), style.Overflow(style.Clip),
				).Children(func() {
					ui.DynamicOn(selNameMemo.Get, func(selName string) {
						if selName == "" {
							return
						}
						selFn := func() *ProxyGroup {
							for _, g := range groupsMemo.Get() {
								if g.Name == selName {
									return g
								}
							}
							return nil
						}
						ui.ScrollView().Key("nodes").TrackScroll(m.keepScroll("nodes-" + selName)).Style(style.Grow(1), style.Gap(16), style.Padding(18, 20, 20)).Children(func() {
							ui.Row().Style(style.Gap(8), style.Align(style.Center), style.Wrap(true)).Children(func() {
								ui.SearchField(s.search).Placeholder(locales.ProxiesSearch).Key("search").Style(style.Width(200))
								dropdown(sortSel, sortLabelsFn).Style(style.Width(130)).OnChange(func() {
									labels := ui.Untrack(sortLabelsFn)
									if idx := slices.Index(labels, sortSel.Peek()); idx >= 0 {
										s.sort.Set(sortKeys[idx])
									}
								})
								ui.DynamicOn(s.hideDead.Get, func(hideDead bool) {
									variant := "ghost"
									if hideDead {
										variant = "primary"
									}
									m.button("dead", locales.ProxiesHideDead, icEyeOff, variant).Tooltip(locales.ProxiesHideDeadTip).OnClick(func() {
										s.hideDead.Set(!s.hideDead.Peek())
									})
								})
								hideSig := s.hideSignal(ui.Untrack(m.settingsRead).UI.ProxyHide)
								commitHide := func() {
									s.hideSet = true
									v := strings.TrimSpace(hideSig.Peek())
									if v != m.st.UI.ProxyHide {
										m.st.UI.ProxyHide = v
										m.stSig.Set(m.st)
										m.patch(map[string]any{"ui": map[string]any{"proxyHide": v}})
									}
								}
								ui.TextInput(hideSig).Placeholder(locales.ProxiesHidePh).OnSubmit(commitHide).Key("hide").Style(style.Width(150)).
									Tooltip(locales.ProxiesHideTip).OnFocus(func(f bool) {
									if !f {
										commitHide()
									}
								})
							})
							// The group's nodes come in anew as another group is shown.
							ui.Column().Key("g-" + selName).Style(
								style.Gap(14),
								style.Enter(style.Opacity(0), style.Y(8)),
								ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 260 * time.Millisecond, Ease: easeOut}}),
							).Children(func() {
								m.proxyGroup(selFn, hideMemo, reload)
							})
						})
					})
				})
			})
		})
	})
}

func (s *proxiesPage) hideSignal(initial string) *ui.Signal[string] {
	if s.hide == nil {
		s.hide = ui.NewSignal(initial)
	}
	return s.hide
}

// loadProxies loads the proxies, the groups and the providers, as the
// runtime or the selections change; it returns the way to load them again.
func (m *mainUI) loadProxies() func() {
	s, a := &m.proxies, m.a
	s.ensure()
	hideSig := s.hideSignal(ui.Untrack(m.settingsRead).UI.ProxyHide)
	ui.Watch(func() string { return m.settingsRead().UI.ProxyHide }, func(v, _ string) {
		if !s.hideSet {
			s.hideSet = true
			hideSig.Set(v)
		}
	})
	fetch := func() {
		running := m.stateRead().Core.Status == coremgr.StatusRunning
		if !running || s.loadingSig.Peek() {
			return
		}
		s.loadingSig.Set(true)
		win := m.window()
		go func() {
			ctx, cancel := context.WithTimeout(a.ctx, 8*time.Second)
			defer cancel()
			v, err := (Proxies{a}).View(ctx)
			if win == nil {
				return
			}
			win.Update(func() {
				s.loadingSig.Set(false)
				if err != nil {
					s.errSig.Set(err.Error())
					return
				}
				s.view = v
				s.viewSig.Set(v)
				s.errSig.Set("")
				s.has = true
				s.hasSig.Set(true)
				clear(s.pending)
				m.bumpMap(s.pendingVer)
			})
		}()
	}
	reload := func() {
		s.loaded = homeKey{}
		fetch()
	}
	ui.Watch(func() homeKey {
		running := m.stateRead().Core.Status == coremgr.StatusRunning
		return homeKey{m.runtimeSig.Get() + 1, m.selectionSig.Get(), running, ""}
	}, func(key, _ homeKey) {
		if !key.ready || key == s.loaded {
			return
		}
		s.loaded = key
		fetch()
	})
	return reload
}

// providersView is the proxy providers, a tab of the proxies.
func (m *mainUI) providersView() {
	s := &m.proxies
	s.ensure()
	reload := m.loadProxies()
	m.header(locales.ProxiesProviders, func() {
		m.spinButton("reload", icRefreshCw, locales.CommonRefresh, s.loadingSig).OnClick(func() {
			reload()
		})
	})
	ui.ScrollView().Key("providers").TrackScroll(m.keepScroll("providers")).Style(style.Grow(1), style.Gap(12), style.Padding(0, 22, 22)).Children(func() {
		stateFn := func() string {
			running := m.stateRead().Core.Status == coremgr.StatusRunning
			switch {
			case !running:
				return "down"
			case !s.hasSig.Get() && s.errSig.Get() == "":
				return "loading"
			case len(s.viewSig.Get().Providers) == 0:
				return "empty"
			}
			return "ready"
		}
		ui.DynamicOn(stateFn, func(st string) {
			switch st {
			case "down":
				m.coreDown()
			case "loading":
				ui.Column().Style(style.Height(200), style.Align(style.Center), style.Justify(style.Center)).Children(func() { ui.Spinner() })
			case "empty":
				m.empty(locales.ProxiesProviders, nil)
			default:
				m.providersPanel(reload)
			}
		})
	})
}

// chainsView is the proxy chains, a tab of the proxies.
func (m *mainUI) chainsView() {
	m.header(func() string { return m.T("settings.chain") }, nil)
	ui.ScrollView().Key("chains").TrackScroll(m.keepScroll("chains")).Style(style.Grow(1), style.Padding(0, 22, 22)).Children(func() {
		formColumn().Children(func() {
			m.section("chain", locales.SettingsChain, func() { m.chainsEditor() })
		})
	})
}

// groupTile is a group in the column: its name, where it goes now and how
// far that is; the accent's soft fill when shown, and a glow of it for a
// moment when another page pointed to it.
func (m *mainUI) groupTile(gFn func() *ProxyGroup, onFn func() bool) ui.Element {
	c := ui.Current()
	s := &m.proxies
	initG := ui.Untrack(gFn)
	name := initG.Name
	hot := ui.NewSignal(false)

	flashing := func() bool { return s.flash.Get() == name }
	flashPulse := ui.NewSignal[float32](0)
	var flashLoop *ui.FrameLoop
	ui.OnCleanup(func() {
		if flashLoop != nil {
			flashLoop.Stop()
		}
	})
	startFlash := func() {
		if flashLoop != nil {
			flashLoop.Start()
			return
		}
		flashLoop = ui.OnFrame(func(f ui.Frame) bool {
			if s.flash.Peek() != name {
				flashPulse.Set(0)
				return false
			}
			k := float32(1)
			if t := float32(f.Now.Sub(s.flashAt).Seconds()); t > 0.63 {
				k = 1 - ui.EaseOut(min(1, (t-0.63)/0.77))
			}
			flashPulse.Set(k)
			return true
		})
	}

	b := ui.ButtonBase().Key(name).Style(
		style.Direction(style.Vertical), style.Padding(12, 14), style.Gap(8), style.Radius(tileRadius),
		style.Align(style.Stretch), style.Justify(style.Center),
		style.Background(func() style.Color {
			p := m.palette()
			base := p.Card
			if onFn() {
				base = p.AccentSoft
			} else if hot.Get() {
				base = p.Surface2
			}
			if k := flashPulse.Get(); k > 0 {
				return base.Mix(p.AccentSoft, k)
			}
			return base
		}),
	).Label(name)
	pressable(b)
	b.OnHover(hot.Set)
	scrollFlash := func() {
		c.Post(func() {
			if s.flash.Peek() == name {
				b.ScrollIntoView(ui.ScrollIntoViewOptions{Animation: &ui.Smooth})
			}
		})
	}
	ui.Watch(flashing, func(on, _ bool) {
		if !on {
			flashPulse.Set(0)
			return
		}
		startFlash()
		scrollFlash()
	})
	if ui.Untrack(flashing) {
		startFlash()
		scrollFlash()
	}

	nowFn := func() string {
		g := gFn()
		_ = s.pendingVer.Get()
		if v := s.pending[name]; v != "" {
			return v
		}
		return g.Now
	}
	delayFn := func() int {
		g := gFn()
		now := nowFn()
		_ = s.delaysVer.Get()
		if d, ok := s.delays[name][now]; ok {
			return d
		}
		for _, it := range g.All {
			if it.Name == now {
				return it.Delay
			}
		}
		return -1
	}

	b.Children(func() {
		ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
			colFn := func() style.Color {
				if onFn() {
					return m.cAccentFg()
				}
				return style.Palette.TextMuted
			}
			ui.Text(name).Style(
				style.FontSize(13.5), style.SingleLine(true), style.Grow(1), style.Basis(0),
				style.TextColor(colFn),
				ui.Animate(&ui.Transition{Colors: true, Animation: ui.Animation{Duration: 160 * time.Millisecond}}),
			)
			ui.DynamicOn(func() int {
				d := delayFn()
				if d > 0 {
					return 1
				}
				if d == 0 {
					return 0
				}
				return -1
			}, func(kind int) {
				switch kind {
				case 1:
					ui.Text(func() string { return fmt.Sprintf("%d ms", delayFn()) }).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted), style.FontFeatures("tnum")).ContentTransition(numRoll)
				case 0:
					ui.Text(locales.CommonTimeout).Style(style.FontSize(12.5), style.TextColor(style.Palette.Danger))
				}
			})
		})
		ui.Row().Style(style.Gap(7), style.Align(style.Center)).Children(func() {
			ui.DynamicOn(func() string { return flagOf(nowFn()) }, func(cc string) {
				if cc != "" {
					m.flagSmall(cc)
				}
			})
			ui.DynamicOn(nowFn, func(now string) {
				ui.Text(cmp.Or(stripFlag(now), "—")).Style(
					style.FontSize(16), style.FontWeight(650), style.SingleLine(true), style.Shrink(1),
					style.Enter(style.Opacity(0), style.Y(8)),
					style.Exit(style.Opacity(0), style.Y(-8)),
					ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 300 * time.Millisecond, Ease: easeOut}, ExitDuration: 160 * time.Millisecond}),
				)
			})
		})
	})
	return b
}

// segmentedIcons is segmented with icons for labels.
func (m *mainUI) segmentedIcons(key any, selected any, onSelect func(int), icons ...*ui.SVG) ui.Element {
	return m.iconSegments(key, selected, onSelect, icons...)
}

// proxyGroup is the group shown: its name and what it is, the way to test
// it, and its nodes as keys.
func (m *mainUI) proxyGroup(gFn func() *ProxyGroup, hideMemo *ui.Memo[*regexp.Regexp], reload func()) {
	s, a := &m.proxies, m.a
	initG := ui.Untrack(gFn)
	if initG == nil {
		return
	}
	groupName := initG.Name

	delayOf := func(it *ProxyItem) int {
		_ = s.delaysVer.Get()
		if d, ok := s.delays[groupName][it.Name]; ok {
			return d
		}
		return it.Delay
	}
	nowFn := func() string {
		g := gFn()
		if g == nil {
			return ""
		}
		_ = s.pendingVer.Get()
		if v := s.pending[g.Name]; v != "" {
			return v
		}
		return g.Now
	}
	selectableFn := func() bool {
		g := gFn()
		if g == nil {
			return false
		}
		return g.Type == "Selector" || g.Type == "URLTest" || g.Type == "Fallback"
	}

	itemsMemo := ui.NewMemoFunc(func() []*ProxyItem {
		g := gFn()
		if g == nil {
			return nil
		}
		q := strings.ToLower(strings.TrimSpace(s.search.Get()))
		hideDead := s.hideDead.Get()
		hide := hideMemo.Get()
		_ = s.delaysVer.Get()
		delays := s.delays[g.Name]
		var items []*ProxyItem
		for i := range g.All {
			it := &g.All[i]
			if q != "" && !strings.Contains(strings.ToLower(it.Name), q) && !strings.Contains(strings.ToLower(it.Type), q) {
				continue
			}
			// Hiding the unavailable keeps the selected one, so the group still shows where it goes.
			if it.Name != g.Now {
				d, tested := delays[it.Name]
				if hideDead && ((tested && d == 0) || (!tested && !it.Alive)) {
					continue
				}
				if hide != nil && hide.MatchString(it.Name) {
					continue
				}
			}
			items = append(items, it)
		}
		switch s.sort.Get() {
		case "name":
			slices.SortStableFunc(items, func(x, y *ProxyItem) int { return strings.Compare(x.Name, y.Name) })
		case "delay":
			rank := func(it *ProxyItem) int {
				switch d := delayOf(it); {
				case d > 0:
					return d
				case d == 0:
					return math.MaxInt32
				}
				return math.MaxInt32 - 1
			}
			slices.SortStableFunc(items, func(x, y *ProxyItem) int { return rank(x) - rank(y) })
		}
		return items
	}, nil)

	byItemName := ui.NewMemoFunc(func() map[string]*ProxyItem {
		items := itemsMemo.Get()
		m := make(map[string]*ProxyItem, len(items))
		for _, it := range items {
			m[it.Name] = it
		}
		return m
	}, nil)

	testAll := func() {
		g := ui.Untrack(gFn)
		if g == nil || s.testing[g.Name] {
			return
		}
		s.testing[g.Name] = true
		m.bumpMap(s.testingVer)
		group, url, members := g.Name, g.TestURL, g.All
		win := m.window()
		go func() {
			res, err := (Proxies{a}).GroupDelay(context.Background(), group, url)
			if err != nil {
				m.notice(Notice{Level: "error", Message: locales.ProxiesTestFailed(), Detail: err.Error()})
			}
			if win == nil {
				return
			}
			win.Update(func() {
				delete(s.testing, group)
				m.bumpMap(s.testingVer)
				if err == nil {
					all := map[string]int{}
					for _, it := range members {
						all[it.Name] = res[it.Name]
					}
					s.delays[group] = all
					m.bumpMap(s.delaysVer)
				}
				reload()
			})
		}()
	}
	testOne := func(it *ProxyItem) {
		g := ui.Untrack(gFn)
		if g == nil {
			return
		}
		key := g.Name + "/" + it.Name
		if s.testing[key] {
			return
		}
		s.testing[key] = true
		m.bumpMap(s.testingVer)
		group, name, url := g.Name, it.Name, g.TestURL
		win := m.window()
		go func() {
			// A node that does not answer gives 0, a timeout; an error is the app's.
			d, err := (Proxies{a}).Delay(context.Background(), name, url)
			if err != nil {
				m.notice(Notice{Level: "error", Message: locales.ProxiesTestFailed(), Detail: err.Error()})
			}
			if win == nil {
				return
			}
			win.Update(func() {
				delete(s.testing, key)
				m.bumpMap(s.testingVer)
				if err == nil {
					if s.delays[group] == nil {
						s.delays[group] = map[string]int{}
					}
					s.delays[group][name] = d
					m.bumpMap(s.delaysVer)
				}
			})
		}()
	}
	choose := func(it *ProxyItem) {
		s.pending[groupName] = it.Name // at once; the core confirms
		m.bumpMap(s.pendingVer)
		m.run(locales.ProxiesSelectFailed(), func() error { return Proxies{a}.Select(context.Background(), groupName, it.Name) }, func(err error) {
			if err != nil {
				delete(s.pending, groupName)
				m.bumpMap(s.pendingVer)
			}
			reload()
		})
	}

	ui.Row().Style(style.Gap(10), style.Align(style.Center)).Children(func() {
		ui.Text(groupName).Style(style.FontSize(22), style.FontWeight(680), style.SingleLine(true), style.Shrink(1))
		m.badge(func() string {
			g := gFn()
			if g == nil {
				return ""
			}
			return m.groupType(g.Type)
		}, "")
		ui.Show(func() bool {
			g := gFn()
			return g != nil && g.Fixed != ""
		}, func() {
			m.stateBadge("fixed", locales.ProxiesFixed, "info")
		})
		ui.Text(func() string {
			g := gFn()
			if g == nil {
				return "0"
			}
			return itoa(len(g.All))
		}).Style(style.FontSize(12.5), style.TextColor(m.cFaint), style.FontFeatures("tnum")).ContentTransition(numRoll)
		ui.Spacer()
		ui.Show(func() bool {
			g := gFn()
			return g != nil && g.Fixed != ""
		}, func() {
			m.iconButton("unfix", icPinOff, locales.ProxiesUnfix).OnClick(func() {
				m.run(locales.CommonFailed(), func() error { return Proxies{a}.Unfix(context.Background(), groupName) }, func(error) { reload() })
			})
		})
		layouts := []string{"card", "list"}
		m.segmentedIcons("layout", func() int {
			return max(0, slices.Index(layouts, m.settingsRead().UI.ProxyLayout))
		}, func(i int) {
			m.st.UI.ProxyLayout = layouts[i]
			m.stSig.Set(m.st)
			m.patch(map[string]any{"ui": map[string]any{"proxyLayout": layouts[i]}})
		}, icLayoutGrid, icList)
		groupTestingFn := func() bool {
			_ = s.testingVer.Get()
			return s.testing[groupName]
		}
		m.bigChip("test", locales.ProxiesTestGroup, icZap, false, groupTestingFn).OnClick(func() {
			if !ui.Untrack(groupTestingFn) {
				testAll()
			}
		})
	})

	ui.DynamicOn(func() string {
		if len(itemsMemo.Get()) == 0 {
			return "empty"
		}
		if m.settingsRead().UI.ProxyLayout == "list" {
			return "list"
		}
		return "grid"
	}, func(mode string) {
		if mode == "empty" {
			m.empty(locales.ConnEmpty, nil)
			return
		}
		listMode := mode == "list"
		cols := func(w float32) int {
			st := ui.Untrack(m.settingsRead)
			switch {
			case listMode:
				return 1
			case st.UI.ProxyColumns > 0:
				return st.UI.ProxyColumns
			}
			return int((w + 10) / (196 + 10))
		}
		gap := float32(10)
		if listMode {
			gap = 4
		}
		flipGrid(m, "grid-"+mode, gap, cols, gridNodeMotion, itemsMemo.Get, func(it *ProxyItem) string { return it.Name }, func(initIt *ProxyItem, box ui.Element) {
			itemName := initIt.Name
			itFn := func() *ProxyItem {
				if it := byItemName.Get()[itemName]; it != nil {
					return it
				}
				return initIt
			}
			box.Children(func() {
				activeFn := func() bool { return itemName == nowFn() }
				testingFn := func() bool {
					_ = s.testingVer.Get()
					return s.testing[groupName+"/"+itemName] || s.testing[groupName]
				}
				delayFn := func() int { return delayOf(itFn()) }
				var tile, test ui.Element
				if listMode {
					tile, test = m.nodeRow(initIt, delayFn, activeFn, testingFn)
				} else {
					tile, test = m.nodeTile("tile", initIt, delayFn, activeFn, testingFn)
				}
				tile.Style(style.Grow(1))
				test.OnClick(func() {
					testOne(ui.Untrack(itFn))
				})
				tile.OnClick(func() {
					if ui.Untrack(selectableFn) && !ui.Untrack(activeFn) {
						choose(ui.Untrack(itFn))
					}
				})
			})
		})
	})
}

// nodeRow is a node as a line of the list layout: its name, what it is,
// and how far it is, which tests it.
func (m *mainUI) nodeRow(it *ProxyItem, delay any, active any, testing any) (ui.Element, ui.Element) {
	activeFn := func() bool { return readBool(active) }
	hot := ui.NewSignal(false)
	bgFn := func() style.Color {
		p := m.palette()
		switch {
		case activeFn():
			return p.AccentSoft
		case hot.Get():
			return p.Surface2
		}
		return p.Card
	}
	b := ui.ButtonBase().Key("row").Style(
		style.Direction(style.Horizontal), style.Height(46), style.Padding(0, 14),
		style.Gap(10), style.Radius(12), style.Align(style.Center),
		style.Background(bgFn),
		ui.Animate(&ui.Transition{Colors: true, Animation: ui.Animation{Duration: 160 * time.Millisecond}}),
	).Tooltip(it.Name)
	b.OnHover(hot.Set)
	var test ui.Element
	b.Children(func() {
		if cc := flagOf(it.Name); cc != "" {
			m.flagSmall(cc)
		}
		ui.Text(stripFlag(it.Name)).Style(
			style.FontSize(14.5), style.FontWeight(600), style.SingleLine(true), style.Shrink(1),
			style.Dynamic(func() style.Attr {
				if activeFn() {
					return style.TextColor(m.cAccentFg())
				}
				return style.Attr{}
			}),
		)
		ui.Text(it.Type).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted), style.SingleLine(true), style.Grow(1), style.Basis(0))
		test = ui.ButtonBase().Key("delay").Style(
			style.Direction(style.Horizontal), style.Height(26), style.Padding(0, 8),
			style.Radius(8), style.Align(style.Center), style.NoShrink(true),
			style.Hover(style.Background(style.Palette.SurfaceHover)),
			hoverFade,
		)
		test.Children(func() { m.delayText(delay, testing) })
	})
	return b, test
}

// providersPanel lists the proxy providers of the configuration.
func (m *mainUI) providersPanel(reload func()) {
	s, a := &m.proxies, m.a
	providersFn := func() []ProviderView { return s.viewSig.Get().Providers }
	if len(ui.Untrack(providersFn)) == 0 {
		return
	}
	act := func(name, kind, failure string, fn func() error) {
		s.busy[name] = kind
		m.bumpMap(s.busyVer)
		m.run(failure, fn, func(error) {
			delete(s.busy, name)
			m.bumpMap(s.busyVer)
			reload()
		})
	}
	ui.Row().Style(style.Gap(6), style.Align(style.Center), style.Padding(8, 0, 8, 0)).Children(func() {
		ui.Icon(icServer).Style(style.FontSize(13), style.TextColor(style.Palette.TextMuted))
		ui.Text(locales.ProxiesProviders).Style(style.FontSize(12), style.FontWeight(600), style.TextColor(style.Palette.TextMuted))
		ui.Spacer()
		m.button("update-all", locales.ProxiesUpdateAll, icRefreshCw, "ghost").OnClick(func() {
			ps := ui.Untrack(providersFn)
			names := make([]string, len(ps))
			for i, pr := range ps {
				names[i] = pr.Name
				s.busy[pr.Name] = "update"
			}
			m.bumpMap(s.busyVer)
			m.run(locales.ProxiesProviderUpdateFailed(), func() error {
				var first error
				for _, n := range names {
					if err := (Proxies{a}).UpdateProvider(context.Background(), n); err != nil && first == nil {
						first = err
					}
				}
				return first
			}, func(error) {
				clear(s.busy)
				m.bumpMap(s.busyVer)
				reload()
			})
		})
	})

	byName := ui.NewMemoFunc(func() map[string]ProviderView {
		ps := providersFn()
		out := make(map[string]ProviderView, len(ps))
		for _, p := range ps {
			out[p.Name] = p
		}
		return out
	}, nil)

	flipGrid(m, "providers", 10, func(w float32) int { return int((w + 10) / (280 + 10)) }, gridReflow, providersFn, func(pr ProviderView) string { return pr.Name }, func(initPr ProviderView, box ui.Element) {
		name := initPr.Name
		prFn := func() ProviderView {
			if pr, ok := byName.Get()[name]; ok {
				return pr
			}
			return initPr
		}
		box.Children(func() {
			card := ui.Column().Style(style.Grow(1), style.Background(m.cSurface2), style.Radius(14), style.Padding(12, 14), style.Gap(8))
			card.Children(func() {
				ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
					ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(2)).Children(func() {
						ui.Text(name).Style(style.FontWeight(620), style.SingleLine(true))
						metaFn := func() string {
							_ = m.stSig.Get()
							pr := prFn()
							updated := "—"
							if pr.UpdatedAt != nil {
								updated = m.relTime(*pr.UpdatedAt)
							}
							return pr.VehicleType + " · " + locales.ProfilesNodes(fmt.Sprint(pr.Count)) + " · " + updated
						}
						ui.Text(metaFn).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
					})
					m.spinButton("check", icStethoscope, locales.ProxiesHealthcheck, func() bool {
						_ = s.busyVer.Get()
						return s.busy[name] == "check"
					}).OnClick(func() {
						act(name, "check", locales.CommonFailed(), func() error { return Proxies{a}.HealthcheckProvider(context.Background(), name) })
					})
					m.spinButton("update", icRefreshCw, locales.ProxiesUpdateProvider, func() bool {
						_ = s.busyVer.Get()
						return s.busy[name] == "update"
					}).OnClick(func() {
						act(name, "update", locales.ProxiesProviderUpdateFailed(), func() error { return Proxies{a}.UpdateProvider(context.Background(), name) })
					})
				})
				ui.Show(func() bool {
					info := prFn().SubscriptionInfo
					return info != nil && info.Total > 0
				}, func() {
					infoFn := func() (int64, int64, int64) {
						info := prFn().SubscriptionInfo
						if info == nil {
							return 0, 0, 0
						}
						return info.Upload + info.Download, info.Total, info.Expire
					}
					m.progress(func() float64 {
						used, total, _ := infoFn()
						return fmtPercent(used, total)
					})
					ui.Row().Children(func() {
						ui.Text(func() string {
							used, total, _ := infoFn()
							return fmtBytes(used) + " / " + fmtBytes(total)
						}).Style(style.FontSize(11.5), style.TextColor(style.Palette.TextMuted), style.FontFeatures("tnum")).ContentTransition(numRoll)
						ui.Spacer()
						ui.Show(func() bool { _, _, exp := infoFn(); return exp > 0 }, func() {
							ui.Text(func() string {
								_, _, exp := infoFn()
								return locales.ProfilesExpires(fmtDate(exp))
							}).Style(style.FontSize(11.5), style.TextColor(style.Palette.TextMuted))
						})
					})
				})
			})
		})
	})
}

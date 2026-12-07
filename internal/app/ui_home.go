package app

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mygo-clash/mygo-clash/internal/app/locales"
	"github.com/mygo-clash/mygo-clash/internal/config"
	"github.com/mygo-clash/mygo-clash/internal/coremgr"
	"github.com/mygo-clash/mygo-clash/internal/profiles"
	"github.com/mygo-clash/mygo-clash/internal/tools"
)

// homePage is what the home page keeps between frames.
type homePage struct {
	// cardRows is how the cards below the board were laid out, whose
	// changes glide them.
	cardRows string
	cardsH   float32 // the cards' grid, as last laid out
	busy     string  // what the compass waits for: takeover, svc, core
	busySig  *ui.Signal[string]

	// The board's layout, and its tiles' boxes as last placed and as they
	// were when the layout last changed, which they glide from.
	boardLayout string
	boardAt     map[string]ui.Rect
	boardFrom   map[string]ui.Rect
	boardStart  time.Time
	boardFromH  float32
	pillsH      float32 // the exit tile's route pills, as last laid out
	pillsHSig   *ui.Signal[float32]

	// The proxies of a group.
	view           ProxiesView
	viewSig        *ui.Signal[ProxiesView]
	viewLoading    bool
	viewLoadingSig *ui.Signal[bool]
	loaded         homeKey
	group          string
	testing        bool
	testingSig     *ui.Signal[bool]
	delays         map[string]int
	delaysVer      *ui.Signal[uint64]
	pending        string // the selection asked for, until the core confirms
	pendingSig     *ui.Signal[string]
	nodeScroll     *ui.ScrollState

	// Where the traffic leaves.
	ip           *tools.IPInfo
	ipSig        *ui.Signal[*tools.IPInfo]
	ipErr        string
	ipErrSig     *ui.Signal[string]
	ipLoading    bool
	ipLoadingSig *ui.Signal[bool]
	ipFor        int // the runtime it was looked up for, +1

	// Sites.
	sites        []tools.Site
	sitesSig     *ui.Signal[[]tools.Site]
	results      map[string]tools.SiteResult
	resultsVer   *ui.Signal[uint64]
	sitesBusy    int
	sitesBusySig *ui.Signal[int]
	sitesTested  bool

	autostart, autostartKnown bool
	autostartSig              *ui.Signal[bool]
	retrying                  bool
	retryingSig               *ui.Signal[bool]

	editing    bool
	editingSig *ui.Signal[bool]
	draft      []config.HomeCard
	draftSig   *ui.Signal[[]config.HomeCard]
	draftVis   map[string]*ui.Signal[bool]

	uptimeTick *ui.Signal[uint64]
}

func (h *homePage) ensure() {
	if h.busySig == nil {
		h.busySig = ui.NewSignalFunc(h.busy, nil)
	}
	if h.pillsHSig == nil {
		h.pillsHSig = ui.NewSignalFunc(h.pillsH, nil)
	}
	if h.viewSig == nil {
		h.viewSig = ui.NewSignalFunc(h.view, nil)
	}
	if h.viewLoadingSig == nil {
		h.viewLoadingSig = ui.NewSignalFunc(h.viewLoading, nil)
	}
	if h.testingSig == nil {
		h.testingSig = ui.NewSignalFunc(h.testing, nil)
	}
	if h.delaysVer == nil {
		h.delaysVer = ui.NewSignal[uint64](0)
	}
	if h.pendingSig == nil {
		h.pendingSig = ui.NewSignalFunc(h.pending, nil)
	}
	if h.nodeScroll == nil {
		h.nodeScroll = ui.NewScrollState()
	}
	if h.ipSig == nil {
		h.ipSig = ui.NewSignalFunc(h.ip, nil)
	}
	if h.ipErrSig == nil {
		h.ipErrSig = ui.NewSignalFunc(h.ipErr, nil)
	}
	if h.ipLoadingSig == nil {
		h.ipLoadingSig = ui.NewSignalFunc(h.ipLoading, nil)
	}
	if h.resultsVer == nil {
		h.resultsVer = ui.NewSignal[uint64](0)
	}
	if h.sitesBusySig == nil {
		h.sitesBusySig = ui.NewSignalFunc(h.sitesBusy, nil)
	}
	if h.retryingSig == nil {
		h.retryingSig = ui.NewSignalFunc(h.retrying, nil)
	}
	if h.editingSig == nil {
		h.editingSig = ui.NewSignalFunc(h.editing, nil)
	}
	if h.draftSig == nil {
		h.draftSig = ui.NewSignalFunc(h.draft, nil)
	}
	if h.draftVis == nil {
		h.draftVis = map[string]*ui.Signal[bool]{}
	}
	if h.uptimeTick == nil {
		h.uptimeTick = ui.NewSignal[uint64](0)
	}
}

func (m *mainUI) homeBusy() string {
	m.home.ensure()
	return m.home.busySig.Get()
}

func (m *mainUI) setHomeBusy(v string) {
	m.home.ensure()
	m.home.busy = v
	m.home.busySig.Set(v)
}

func (h *homePage) draftVisSig(id string, on bool) *ui.Signal[bool] {
	h.ensure()
	sig := h.draftVis[id]
	if sig == nil {
		sig = ui.NewSignal(on)
		h.draftVis[id] = sig
	}
	return sig
}

// homeKey is what the proxies card was loaded for.
type homeKey struct {
	runtime, selection int
	ready              bool
	mode               string
}

// ---- Layout ----

type cardSpan struct{ span, least int }

var homeSpans = map[string]cardSpan{
	"control": {12, 12}, "traffic": {8, 8}, "proxy": {4, 4}, "profile": {4, 4}, "ip": {4, 4},
	"tailscale": {4, 4}, "test": {8, 4}, "core": {4, 4}, "system": {4, 4},
}

func homeSpan(id string, width float32) cardSpan {
	s, ok := homeSpans[id]
	if !ok {
		s = cardSpan{4, 4}
	}
	switch {
	case width < 540:
		return cardSpan{12, 12}
	case width < 820:
		if s.span >= 8 {
			return cardSpan{12, 12}
		}
		return cardSpan{6, 6}
	}
	return s
}

// packHome lays the cards out in rows of twelve columns. Each card has
// the span it wants and the least it can live with; rows take cards while
// their least spans fit, then share the row out, so every row is full and
// the cards in it are of one height, whatever is shown and in whatever
// order.
func packHome(ids []string, width float32) [][]struct {
	id   string
	span int
} {
	var rows [][]string
	var row []string
	used := 0
	for _, id := range ids {
		least := homeSpan(id, width).least
		if len(row) > 0 && used+least > 12 {
			rows = append(rows, row)
			row, used = nil, 0
		}
		row = append(row, id)
		used += least
	}
	if len(row) > 0 {
		rows = append(rows, row)
	}
	// A card alone at the end, which would rather share its row, takes the
	// card before it along.
	if n := len(rows); n >= 2 && len(rows[n-1]) == 1 && len(rows[n-2]) >= 2 && homeSpan(rows[n-1][0], width).span < 12 {
		prev := rows[n-2]
		moved := prev[len(prev)-1]
		if homeSpan(moved, width).least+homeSpan(rows[n-1][0], width).least <= 12 {
			rows[n-2] = prev[:len(prev)-1]
			rows[n-1] = []string{moved, rows[n-1][0]}
		}
	}
	out := make([][]struct {
		id   string
		span int
	}, len(rows))
	for ri, r := range rows {
		spans, total := make([]int, len(r)), 0
		for i, id := range r {
			spans[i] = homeSpan(id, width).span
			total += spans[i]
		}
		for total > 12 { // too wide: the most flexible card gives way first
			best := -1
			for i, id := range r {
				if slack := spans[i] - homeSpan(id, width).least; slack > 0 && (best < 0 || slack > spans[best]-homeSpan(r[best], width).least) {
					best = i
				}
			}
			if best < 0 {
				break
			}
			cut := min(total-12, spans[best]-homeSpan(r[best], width).least)
			spans[best] -= cut
			total -= cut
		}
		if total < 12 { // too narrow: shared out evenly, the rest to the widest
			each := (12 - total) / len(r)
			for i := range spans {
				spans[i] += each
			}
			total += each * len(r)
			spans[slices.Index(spans, slices.Max(spans))] += 12 - total
		}
		for i, id := range r {
			out[ri] = append(out[ri], struct {
				id   string
				span int
			}{id, spans[i]})
		}
	}
	return out
}

// ---- The page ----

// secondaryCards are the cards below the board, which the user chooses.
var secondaryCards = []string{"profile", "ip", "tailscale", "test", "core", "system"}

// customizeHome is the dialog that chooses the cards and their order.
func (m *mainUI) customizeHome() {
	h := &m.home
	h.ensure()
	ui.Watch(h.editingSig.Get, func(open, _ bool) { h.editing = open })
	listFn := func() []config.HomeCard {
		var out []config.HomeCard
		for _, c := range h.draftSig.Get() {
			if slices.Contains(secondaryCards, c.ID) {
				out = append(out, c)
			}
		}
		return out
	}
	m.modal("customize", h.editingSig, func() {
		ui.Column().Style(style.Width(340), style.Gap(8)).Children(func() {
			ui.Text(locales.HomeCustomize).Style(style.FontSize(15), style.FontWeight(650))
			ui.Text(locales.HomeCustomizeHint).Style(style.FontSize(12), style.TextColor(m.cTextMuted))
			ui.For(listFn, func(card config.HomeCard) string { return card.ID }, func(initCard config.HomeCard) {
				id := initCard.ID
				vis := h.draftVisSig(id, initCard.Visible)
				idxFn := func() int {
					return slices.IndexFunc(h.draftSig.Get(), func(c config.HomeCard) bool { return c.ID == id })
				}
				ui.Row().Key(id).Style(
					style.Padding(6, 8), style.Gap(8), style.Radius(12),
					style.Background(m.cSurface2), style.Align(style.Center),
					listRow,
				).Children(func() {
					ui.Switch(vis, "").Label(func() string { return m.T("home.card." + id) }).OnChange(func() {
						on := vis.Peek()
						if i := idxFn(); i >= 0 {
							h.draft[i].Visible = on
							h.draftSig.Set(slices.Clone(h.draft))
						}
					})
					ui.Text(func() string { return m.T("home.card." + id) }).Style(style.Grow(1), style.SingleLine(true))
					m.iconButton("up", icArrowUp, "").Disabled(func() bool { return idxFn() <= 0 }).OnClick(func() {
						if i := idxFn(); i > 0 {
							h.draft[i], h.draft[i-1] = h.draft[i-1], h.draft[i]
							h.draftSig.Set(slices.Clone(h.draft))
						}
					})
					m.iconButton("down", icArrowDown, "").Disabled(func() bool {
						i := idxFn()
						return i < 0 || i >= len(h.draftSig.Get())-1
					}).OnClick(func() {
						if i := idxFn(); i >= 0 && i < len(h.draft)-1 {
							h.draft[i], h.draft[i+1] = h.draft[i+1], h.draft[i]
							h.draftSig.Set(slices.Clone(h.draft))
						}
					})
				})
			})
			ui.Row().Style(style.Gap(8), style.Justify(style.End), style.Padding(6, 0, 6, 0)).Children(func() {
				m.button("cancel", locales.CommonCancel, nil, "").OnClick(func() {
					h.editing = false
					h.editingSig.Set(false)
				})
				m.button("save", locales.CommonSave, nil, "primary").OnClick(func() {
					st := m.st
					st.UI.HomeCards = slices.Clone(h.draft)
					m.setSettings(st)
					m.patch(map[string]any{"ui": map[string]any{"homeCards": h.draft}})
					h.editing = false
					h.editingSig.Set(false)
				})
			})
		})
	})
}

// ---- The proxy that carries traffic ----

// chain follows a group's selection down to the proxy that carries traffic.
func proxyChain(g *ProxyGroup, groups map[string]*ProxyGroup, now string) []string {
	out := []string{g.Name}
	for i := 0; now != "" && i < 8; i++ {
		out = append(out, now)
		next := groups[now]
		if next == nil || next.Now == "" {
			break
		}
		now = next.Now
	}
	return out
}

func (m *mainUI) groupType(t string) string {
	if slices.Contains([]string{"Selector", "URLTest", "Fallback", "LoadBalance", "Relay"}, t) {
		return m.T("proxies.type." + t)
	}
	return t
}

// ---- Profile ----

func (m *mainUI) profileCard() {
	h, a := &m.home, m.a
	h.ensure()
	curFn := func() int {
		pv := m.pvRead()
		for i := range pv.Items {
			if pv.Items[i].UID == pv.Current {
				return i
			}
		}
		return -1
	}
	curProf := func() (profiles.Profile, bool) {
		pv := m.pvRead()
		for i := range pv.Items {
			if pv.Items[i].UID == pv.Current {
				return pv.Items[i], true
			}
		}
		return profiles.Profile{}, false
	}
	link := func() { m.linkTo("profiles", "", locales.HomeManage) }
	actions := func() {
		ui.Show(func() bool {
			pr, ok := curProf()
			return ok && pr.Type == "remote"
		}, func() {
			m.spinButton("update", icRefreshCw, locales.ProfilesUpdate, func() bool { return h.busySig.Get() == "profile" }).OnClick(func() {
				pr, ok := curProf()
				if !ok || h.busySig.Get() != "" {
					return
				}
				m.setHomeBusy("profile")
				uid := pr.UID
				m.run(locales.ProfilesUpdateFailed(), func() error { _, err := (Profiles{a}).Update(context.Background(), uid, nil); return err }, func(err error) {
					m.setHomeBusy("")
					if err == nil {
						m.notice(Notice{Level: "success", Message: locales.ProfilesUpdated()})
					}
				})
			})
		})
		link()
	}
	m.card("profile", locales.HomeProfile, icFileStack, actions, func() {
		ui.Show(func() bool { return curFn() < 0 }, func() {
			m.empty(locales.HomeNoProfile, func() {
				m.button("import", locales.HomeImportProfile, nil, "primary").OnClick(func() {
					m.goTo("profiles", "")
				})
			})
		}, func() {
			totalFn := func() int64 {
				pr, ok := curProf()
				if !ok || pr.Usage == nil {
					return 0
				}
				return pr.Usage.Total
			}
			usedFn := func() int64 {
				pr, ok := curProf()
				if !ok || pr.Usage == nil {
					return 0
				}
				return pr.Usage.Upload + pr.Usage.Download
			}
			pctFn := func() float64 {
				return fmtPercent(usedFn(), totalFn())
			}
			nameFn := func() string {
				pr, _ := curProf()
				return pr.Name
			}
			subFn := func() string {
				pr, ok := curProf()
				if !ok {
					return ""
				}
				if pr.Type == "remote" {
					return locales.ProfilesRemote() + " · " + locales.ProfilesNodes(fmt.Sprint(pr.Proxies))
				}
				return locales.ProfilesLocal()
			}
			m.lead(nameFn, subFn, func() {
				ui.Show(func() bool { return totalFn() > 0 }, func() {
					ui.Text(func() string { return fmt.Sprintf("%.0f%%", pctFn()) }).
						Style(style.FontSize(18), style.FontWeight(650), style.FontFeatures("tnum"), style.TextColor(m.cText2)).
						ContentTransition(numRoll)
				})
			})
			ui.Show(func() bool { return totalFn() > 0 }, func() {
				m.progress(pctFn)
			})
			m.kv(func() {
				ui.Show(func() bool {
					pr, ok := curProf()
					return ok && pr.Type == "remote"
				}, func() {
					ui.Show(func() bool { return totalFn() > 0 }, func() {
						m.kvText(locales.HomeUsed, func() string { return fmtBytes(usedFn()) + " / " + fmtBytes(totalFn()) })
					})
					m.kvText(locales.HomeExpire, func() string {
						pr, _ := curProf()
						if pr.Usage != nil && pr.Usage.Expire != 0 {
							return fmtDate(pr.Usage.Expire)
						}
						return locales.ProfilesNoExpiry()
					})
					m.kvText(locales.HomeUpdated, func() string {
						pr, _ := curProf()
						return m.relTime(time.Unix(pr.Updated, 0))
					})
					m.kvText(locales.HomeNextUpdate, func() string {
						pr, _ := curProf()
						if t, ok := m.pvRead().NextUpdates[pr.UID]; ok && !t.IsZero() {
							return m.relTime(t)
						}
						return locales.CommonOff()
					})
				}, func() {
					m.kvText(locales.HomeNodes, func() string { pr, _ := curProf(); return fmt.Sprint(pr.Proxies) })
					m.kvText(locales.HomeGroups, func() string { pr, _ := curProf(); return fmt.Sprint(pr.Groups) })
					m.kvText(locales.HomeUpdated, func() string {
						pr, _ := curProf()
						return m.relTime(time.Unix(pr.Updated, 0))
					})
				})
			})
			ui.Show(func() bool {
				pr, ok := curProf()
				return ok && pr.LastError != ""
			}, func() {
				m.errorLine(func() string { pr, _ := curProf(); return pr.LastError })
			})
		})
	}).Style(style.Grow(1))
}

func readPctFn(v any) func() float64 {
	switch x := v.(type) {
	case float64:
		return func() float64 { return x }
	case float32:
		return func() float64 { return float64(x) }
	case int:
		return func() float64 { return float64(x) }
	case *ui.Signal[float64]:
		return x.Get
	case ui.Reader[float64]:
		return x.Get
	case func() float64:
		return x
	case func() float32:
		return func() float64 { return float64(x()) }
	}
	return func() float64 { return 0 }
}

// progress is a bar of how much of something is used, which warns as it
// fills.
func (m *mainUI) progress(pct any) {
	pctFn := readPctFn(pct)
	bar := ui.Box().Style(style.Height(6), style.Radius(3), style.Background(m.cSurface3))
	w := ui.AnimateTo(func() float32 { return float32(pctFn()) }, ui.Animation{Duration: 400 * time.Millisecond})
	col := ui.AnimateColorTo(func() style.Color {
		p := m.palette()
		v := pctFn()
		switch {
		case v > 90:
			return p.Danger
		case v > 75:
			return p.Warning
		}
		return p.Accent
	}, ui.Animation{Duration: 300 * time.Millisecond})
	bar.Draw(func(pt *ui.Painter, r ui.Rect) {
		pt.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * w.Peek() / 100, H: r.H}, col.Peek(), 3)
	})
	ui.Effect(func() {
		_ = w.Get()
		_ = col.Get()
		bar.Repaint()
	})
}

func appOpenAtLogin() bool {
	if mygo.App == nil || !mygo.App.IsReady() {
		return false
	}
	return mygo.App.OpenAtLogin()
}

func (h *homePage) autostartSignal() *ui.Signal[bool] {
	if h.autostartSig == nil {
		if !h.autostartKnown {
			h.autostartKnown, h.autostart = true, appOpenAtLogin()
		}
		h.autostartSig = ui.NewSignalFunc(h.autostart, nil)
	}
	return h.autostartSig
}

func (h *homePage) sitesSignal(a *App) *ui.Signal[[]tools.Site] {
	if h.sitesSig == nil {
		if h.sites == nil {
			h.sites = (Tools{a}).Sites()
		}
		h.sitesSig = ui.NewSignalFunc(h.sites, nil)
	}
	return h.sitesSig
}

// ---- Tailscale ----

func (m *mainUI) tailscaleCard() {
	modeFn := func() string {
		md := m.settingsRead().Tailscale.Mode
		if md == "" {
			return "off"
		}
		return md
	}
	stateFn := func() string {
		s := m.tsRead().BackendState
		if s == "" {
			return "NoState"
		}
		return s
	}
	m.card("tailscale", "Tailscale", icWaypoints, func() { m.linkTo("tailscale", "", locales.CommonOpen) }, func() {
		ui.Show(func() bool { return modeFn() == "off" }, func() {
			m.lead(locales.TsStateNoState, locales.TsOffHint, func() {
				m.button("setup", locales.TsSetUp, nil, "primary").OnClick(func() {
					m.goTo("tailscale", "")
				})
			})
			ui.Spacer()
		}, func() {
			dotFn := func() style.Color {
				p := m.palette()
				switch stateFn() {
				case "Running":
					return p.Success
				case "NeedsLogin", "NeedsMachineAuth":
					return p.Warning
				}
				return p.Faint
			}
			subFn := func() string {
				ts := m.tsRead()
				if ts.TailnetName != "" {
					return ts.TailnetName
				}
				if ts.User != nil && ts.User.LoginName != "" {
					return ts.User.LoginName
				}
				return m.T("ts.mode." + modeFn())
			}
			ui.Row().Style(style.Gap(10), style.Align(style.Center)).Children(func() {
				ui.Box().Style(style.Width(8), style.Height(8), style.Radius(4), style.Background(dotFn), style.NoShrink(true))
				ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(2)).Children(func() {
					ui.Text(func() string { return m.T("ts.state." + stateFn()) }).Style(style.FontSize(16), style.FontWeight(650), style.SingleLine(true))
					ui.Text(subFn).Style(style.FontSize(12), style.TextColor(m.cTextMuted), style.SingleLine(true))
				})
				ui.Show(func() bool {
					s := stateFn()
					return s == "NeedsLogin" || s == "NeedsMachineAuth"
				}, func() {
					m.button("signin", locales.HomeSignIn, nil, "primary").OnClick(func() {
						m.goTo("tailscale", "")
					})
				})
			})
			statsFn := func() (online int, total int, exit, addr string) {
				ts := m.tsRead()
				exit, addr = locales.CommonNone(), "—"
				for _, peer := range ts.Peers {
					if peer.Online {
						online++
					}
					if peer.ID == ts.ExitNodeID && ts.ExitNodeID != "" {
						exit = peer.HostName
					}
				}
				if ts.Self != nil && len(ts.Self.TailscaleIPs) > 0 {
					addr = ts.Self.TailscaleIPs[0]
				}
				return online, len(ts.Peers), exit, addr
			}
			m.kv(func() {
				m.kvText(locales.TsAddress, func() string { _, _, _, addr := statsFn(); return addr }).Style(style.Font("ui-monospace")).Selectable()
				m.kvText(locales.TsPeers, func() string {
					on, tot, _, _ := statsFn()
					return locales.TsPeersOnline(fmt.Sprint(on), fmt.Sprint(tot))
				})
				m.kvText(locales.TsExitNode, func() string { _, _, exit, _ := statsFn(); return exit })
			})
			ui.Spacer()
		})
	}).Style(style.Grow(1))
}

// ---- Sites ----

func (m *mainUI) testCard() {
	c := ui.Current()
	h, a := &m.home, m.a
	h.ensure()
	sitesSig := h.sitesSignal(a)
	test := func() {
		h.results = map[string]tools.SiteResult{}
		h.resultsVer.Update(func(v uint64) uint64 { return v + 1 })
		h.sitesBusy = len(h.sites)
		h.sitesBusySig.Set(h.sitesBusy)
		win, sites := m.window(), h.sites
		go a.testSites(a.ctx, sites, func(r tools.SiteResult) {
			update := func() {
				if h.results == nil {
					h.results = map[string]tools.SiteResult{}
				}
				h.results[r.ID] = r
				h.resultsVer.Update(func(v uint64) uint64 { return v + 1 })
				h.sitesBusy--
				h.sitesBusySig.Set(h.sitesBusy)
			}
			if win != nil {
				win.Update(update)
			} else {
				c.Post(update)
			}
		})
	}
	if !h.sitesTested {
		h.sitesTested = true
		c.Post(test)
	}
	m.card("test", locales.HomeSites, icTimer, func() {
		m.spinButton("retest", icRefreshCw, locales.CommonRetest, func() bool { return h.sitesBusySig.Get() > 0 }).OnClick(func() {
			test()
		})
		m.linkTo("connectivity", "", locales.NavConnectivity)
	}, func() {
		// Six sites: one row of six, rows of three or two, or a list.
		cols := func(width float32) int {
			switch {
			case width >= 840:
				return 6
			case width >= 480:
				return 3
			case width >= 250:
				// Two by three, so that a card of a third of the home page
				// is about as tall as those beside it.
				return 2
			}
			return 1
		}
		flipGrid(m, "sites", 8, cols, gridReflow, sitesSig.Get, func(s tools.Site) string { return s.ID }, func(s tools.Site, box ui.Element) {
			resFn := func() (tools.SiteResult, bool) {
				_ = h.resultsVer.Get()
				r, ok := h.results[s.ID]
				return r, ok
			}
			box.Children(func() {
				tile := ui.Row().Style(style.Grow(1), style.Height(36), style.Padding(0, 10), style.Gap(8), style.Radius(8), style.Background(m.cSurface2), style.Align(style.Center))
				tile.Tooltip(func() string {
					if r, done := resFn(); done && r.Error != "" {
						return r.Error
					}
					return s.URL
				})
				tile.Children(func() {
					m.logo(s.ID, s.Name, 16)
					ui.Text(s.Name).Style(style.FontSize(12.5), style.SingleLine(true), style.Grow(1), style.Basis(0))
					delayFn := func() int {
						r, done := resFn()
						if !done {
							return -1
						}
						if r.Error != "" {
							return 0
						}
						return r.DelayMs
					}
					loadFn := func() bool {
						_, done := resFn()
						return !done && h.sitesBusySig.Get() > 0
					}
					m.siteDelayText(delayFn, loadFn)
				})
			})
		})
		ui.Spacer()
	}).Style(style.Grow(1))
}

// ---- The core ----

func (m *mainUI) coreCard() {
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
	m.card("core", locales.HomeCore, icCpu, func() {
		m.iconButton("restart", icRefreshCw, locales.CoreRestart).OnClick(func() {
			m.run(locales.CommonFailed(), func() error { return Core{a}.Restart(context.Background()) }, nil)
		})
		m.linkTo("logs", "", locales.NavLogs)
	}, func() {
		titleFn := func() string {
			v := cmp.Or(m.stateRead().Core.CoreVersion, m.infoRead().CoreVersion)
			return strings.TrimSpace("mihomo " + v)
		}
		subFn := func() string {
			core := m.stateRead().Core
			sub := locales.CoreSidecar()
			if core.Mode == "service" {
				sub = locales.CoreService()
			}
			if core.PID != 0 {
				sub += fmt.Sprintf(" · PID %d", core.PID)
			}
			return sub
		}
		m.lead(titleFn, subFn, func() { m.badge(func() string { return m.T("core." + m.stateRead().Core.Status) }, toneFn) })
		m.kv(func() {
			m.kvText(locales.CoreUptime, func() string {
				_ = h.uptimeTick.Get()
				started := m.stateRead().Core.StartedAt
				if started.IsZero() {
					return "—"
				}
				return fmtDuration(time.Since(started))
			})
			m.kvText(locales.HomeApplied, func() string { return m.relTime(m.stateRead().AppliedAt) })
			m.kvText(locales.HomeRestarts, func() string { return fmt.Sprint(m.stateRead().Core.Restarts) })
		})
		errFn := func() string {
			s := m.stateRead()
			return cmp.Or(s.ConfigError, s.Core.Error)
		}
		ui.Show(func() bool { return errFn() != "" }, func() {
			m.errorLine(errFn)
		})
		ui.Spacer()
	}).Style(style.Grow(1))
}

// ---- This computer ----

func (m *mainUI) systemCard() {
	h := &m.home
	h.ensure()
	autoSig := h.autostartSignal()
	m.card("system", locales.HomeSystem, icMonitor, func() { m.linkTo("settings", "advanced", locales.NavSettings) }, func() {
		m.lead(
			func() string { return m.infoRead().Hostname },
			func() string { info := m.infoRead(); return info.OS + " / " + info.Arch },
			nil,
		)
		m.kv(func() {
			m.kvText(locales.HomeVersion, func() string { return "v" + m.infoRead().Version })
			m.kvRow(locales.SettingsAutoLaunch, func() {
				ui.Switch(autoSig, "").Label(locales.SettingsAutoLaunch).OnChange(func() {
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
			m.kvRow(locales.HomeKeyring, func() {
				toneFn := func() string {
					if m.infoRead().KeyringSecure {
						return "success"
					}
					return "warning"
				}
				m.badge(func() string { return m.infoRead().Keyring }, toneFn)
			})
		})
		ui.Spacer()
	}).Style(style.Grow(1))
}

// ---- Where the traffic leaves ----

// ipCard is the gist of the connectivity page's addresses: the address
// sites abroad see, who runs it and how it rates, and whether sites at
// home see another, that is whether the rules split them.
func (m *mainUI) ipCard() {
	c := ui.Current()
	s := &m.cty
	m.ctyInit()
	ui.Effect(func() {
		running := m.stateRead().Core.Status == coremgr.StatusRunning
		if running && !s.ipsAsked && m.coreSettled() {
			c.Post(func() {
				if !s.ipsAsked && m.stateRead().Core.Status == coremgr.StatusRunning && m.coreSettled() {
					s.ipsAsked = true
					m.loadExitIPs()
				}
			})
		}
	})
	m.card("ip", locales.HomeCardIp, icMapPin, func() {
		m.linkTo("connectivity", "", locales.NavConnectivity)
	}, func() {
		stateFn := func() string {
			_ = m.ctyIpsVer()
			abroad := s.ips["global"]
			switch {
			case abroad == nil || (abroad.loading && abroad.info == nil):
				return "loading"
			case abroad.info == nil:
				return "err"
			}
			return "info"
		}
		ui.DynamicOn(stateFn, func(state string) {
			ui.Column().Key(state).Style(style.Gap(12), revealIn).Children(func() {
				switch state {
				case "loading":
					m.skeleton(22).Style(style.Width(140))
					m.skeleton(64)
				case "err":
					errFn := func() string {
						_ = m.ctyIpsVer()
						if ab := s.ips["global"]; ab != nil && ab.err != "" {
							return ab.err
						}
						return locales.CommonFailed()
					}
					m.empty(errFn, nil)
				default:
					abroadFn := func() *tools.IPInfo {
						_ = m.ctyIpsVer()
						if ab := s.ips["global"]; ab != nil {
							return ab.info
						}
						return nil
					}
					homeFn := func() *tools.IPInfo {
						_ = m.ctyIpsVer()
						if hm := s.ips["domestic"]; hm != nil {
							return hm.info
						}
						return nil
					}
					ui.Row().Style(style.Gap(10), style.Align(style.Center)).Children(func() {
						m.flag(func() string {
							if info := abroadFn(); info != nil {
								return info.CountryCode
							}
							return ""
						}, func() bool { return !m.reveal() })
						ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(2)).Children(func() {
							placeFn := func() string {
								info := abroadFn()
								if info == nil {
									return "—"
								}
								place := info.Country
								if info.City != "" && info.City != info.Country {
									place += " · " + info.City
								}
								return m.ctyMask(cmp.Or(place, "—"))
							}
							ipFn := func() string {
								if info := abroadFn(); info != nil {
									return m.ctyMask(info.IP)
								}
								return ""
							}
							ui.Text(placeFn).ContentTransition(maskRoll(false)).Style(style.FontSize(16), style.FontWeight(650), style.SingleLine(true))
							ui.Text(ipFn).ContentTransition(maskRoll(false)).Style(style.FontSize(12), style.Font("ui-monospace"), style.TextColor(m.cTextMuted), style.SingleLine(true))
						})
						m.splitBadge()
					})
					m.kv(func() {
						m.kvText(locales.HomeIsp, func() string {
							if info := abroadFn(); info != nil {
								return m.ctyMask(cmp.Or(info.ISP, "—"))
							}
							return "—"
						})
						ui.DynamicOn(func() string {
							if info := abroadFn(); info != nil {
								return info.IP
							}
							return ""
						}, func(ip string) {
							if ip != "" {
								m.ipQualityRows(ip, func() bool { return !m.reveal() })
							}
						})
						ui.Show(func() bool { return homeFn() != nil }, func() {
							m.kvRow(locales.ConnectivityGroupDomestic, func() {
								ui.Row().Style(style.Gap(6), style.Align(style.Center), style.MinWidth(0)).Children(func() {
									m.flagMasked(func() string {
										if info := homeFn(); info != nil {
											return info.CountryCode
										}
										return ""
									}, func() bool { return !m.reveal() })
									ui.Text(func() string {
										if info := homeFn(); info != nil {
											return m.ctyMask(cmp.Or(info.ISP, info.Country, info.IP))
										}
										return ""
									}).ContentTransition(maskRoll(false)).Style(style.FontSize(12.5), style.SingleLine(true), style.Shrink(1))
								})
							})
						})
					})
				}
			})
		})
		ui.Spacer()
	})
}

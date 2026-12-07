package app

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mygo-clash/mygo-clash/internal/app/locales"
	"github.com/mygo-clash/mygo-clash/internal/coreapi"
	"github.com/mygo-clash/mygo-clash/internal/coremgr"
	"github.com/mygo-clash/mygo-clash/internal/usage"
)

// connsPage is what the connections page keeps between frames.
type connsPage struct {
	started   bool
	snap      coreapi.Connections
	snapSig   *ui.Signal[coreapi.Connections]
	closed    []coreapi.Connection
	closedSig *ui.Signal[[]coreapi.Connection]
	ends      map[string]time.Time
	total     int
	totalSig  *ui.Signal[int]
	paused    *ui.Signal[bool]
	search    *ui.Signal[string]
	net       *ui.Signal[int] // all, tcp, udp
	view      *ui.Signal[int] // active, closed
	sortCol   *ui.Signal[string]
	desc      *ui.Signal[bool]
	detail    *ui.Signal[string] // the ID shown
	detailOn  *ui.Signal[bool]
	tickSig   *ui.Signal[uint64]
	asking    *ui.Signal[bool]
	askID     *ui.Signal[uint64]
	ask       func()
	askTitle  *ui.Signal[string]
	askMsg    *ui.Signal[string]
	askAct    *ui.Signal[string]
	table     *ui.Signal[bool] // the active connections as a table, not as a flow
}

func (s *connsPage) ensure() {
	if s.snapSig == nil {
		s.snapSig = ui.NewSignalFunc(s.snap, nil)
	}
	if s.closedSig == nil {
		s.closedSig = ui.NewSignalFunc(s.closed, nil)
	}
	if s.ends == nil {
		s.ends = map[string]time.Time{}
	}
	if s.totalSig == nil {
		s.totalSig = ui.NewSignal(s.total)
	}
	if s.paused == nil {
		s.paused = ui.NewSignal(false)
	}
	if s.search == nil {
		s.search = ui.NewSignal("")
	}
	if s.net == nil {
		s.net = ui.NewSignal(0)
	}
	if s.view == nil {
		s.view = ui.NewSignal(0)
	}
	if s.sortCol == nil {
		s.sortCol = ui.NewSignal("start")
	}
	if s.desc == nil {
		s.desc = ui.NewSignal(true)
	}
	if s.detail == nil {
		s.detail = ui.NewSignal("")
	}
	if s.detailOn == nil {
		s.detailOn = ui.NewSignal(false)
	}
	if s.tickSig == nil {
		s.tickSig = ui.NewSignal[uint64](0)
	}
	if s.asking == nil {
		s.asking = ui.NewSignal(false)
	}
	if s.askID == nil {
		s.askID = ui.NewSignal[uint64](0)
	}
	if s.askTitle == nil {
		s.askTitle = ui.NewSignal("")
	}
	if s.askMsg == nil {
		s.askMsg = ui.NewSignal("")
	}
	if s.askAct == nil {
		s.askAct = ui.NewSignal("")
	}
	if s.table == nil {
		s.table = ui.NewSignal(false)
	}
}

func (s *connsPage) showClosedFiltered(q string) {
	s.ensure()
	s.search.Set(q)
	s.view.Set(1)
}

// ruleSyntax spells the core's rule types as configurations write them.
var ruleSyntax = map[string]string{
	"Domain": "DOMAIN", "DomainSuffix": "DOMAIN-SUFFIX", "DomainKeyword": "DOMAIN-KEYWORD", "DomainRegex": "DOMAIN-REGEX",
	"DomainWildcard": "DOMAIN-WILDCARD", "GeoSite": "GEOSITE", "GeoIP": "GEOIP", "SrcGeoIP": "SRC-GEOIP", "IPASN": "IP-ASN",
	"SrcIPASN": "SRC-IP-ASN", "IPCIDR": "IP-CIDR", "SrcIPCIDR": "SRC-IP-CIDR", "IPSuffix": "IP-SUFFIX", "SrcIPSuffix": "SRC-IP-SUFFIX",
	"SrcPort": "SRC-PORT", "DstPort": "DST-PORT", "InPort": "IN-PORT", "InUser": "IN-USER", "InName": "IN-NAME", "InType": "IN-TYPE",
	"ProcessName": "PROCESS-NAME", "ProcessPath": "PROCESS-PATH", "ProcessNameRegex": "PROCESS-NAME-REGEX",
	"ProcessPathRegex": "PROCESS-PATH-REGEX", "ProcessNameWildcard": "PROCESS-NAME-WILDCARD",
	"ProcessPathWildcard": "PROCESS-PATH-WILDCARD", "Match": "MATCH", "RuleSet": "RULE-SET", "Network": "NETWORK",
	"DSCP": "DSCP", "Uid": "UID", "SubRules": "SUB-RULE",
}

func ruleTypeName(t, payload string) string {
	s, ok := ruleSyntax[t]
	if !ok {
		s = strings.ToUpper(t)
	}
	if s == "IP-CIDR" && strings.Contains(payload, ":") {
		return "IP-CIDR6"
	}
	return s
}

func connHost(c *coreapi.Connection) string {
	m := c.Metadata
	return cmp.Or(m.Host, m.SniffHost, m.DestinationIP) + ":" + m.DestinationPort
}

func connChain(c *coreapi.Connection) string {
	ch := slices.Clone(c.Chains)
	slices.Reverse(ch)
	return strings.Join(ch, " → ")
}

func fromClosed(c usage.Closed) coreapi.Connection {
	out := coreapi.Connection{ID: c.ID, Start: c.Start, Upload: c.Up, Download: c.Down, Chains: c.Chains, Rule: c.Rule, RulePayload: c.RulePayload}
	out.Metadata = coreapi.ConnectionMetadata{Network: c.Network, Type: c.Type, SourceIP: c.SourceIP, DestinationIP: c.DestinationIP,
		DestinationPort: c.DestinationPort, Host: c.Host, Process: c.Process, ProcessPath: c.ProcessPath}
	if c.Country != "" {
		out.Metadata.DestinationGeoIP = []string{c.Country}
	}
	return out
}

// confirm asks a question in an alert before doing something that can't
// be undone.
func (m *mainUI) confirm(title, message, action string, do func()) {
	s := &m.connPage
	s.ensure()
	s.ask = do
	s.askTitle.Set(title)
	s.askMsg.Set(message)
	s.askAct.Set(action)
	s.askID.Update(func(v uint64) uint64 { return v + 1 })
	s.asking.Set(true)
}

// confirmDialog shows the question confirm asked.
func (m *mainUI) confirmDialog() {
	s := &m.connPage
	s.ensure()
	ui.DynamicOn(s.askID.Get, func(id uint64) {
		if id == 0 {
			return
		}
		ui.AlertDialog(s.asking, s.askTitle.Get, s.askMsg.Get,
			ui.AlertButton{Label: locales.CommonCancel()},
			ui.AlertButton{Label: s.askAct.Peek(), Destructive: true, OnClick: func() {
				if s.ask != nil {
					s.ask()
				}
			}},
		)
	})
}

func (m *mainUI) connectionsView() {
	c := ui.Current()
	s, a := &m.connPage, m.a
	s.ensure()

	if !s.started {
		s.started = true
		win := m.window()
		go follow(a.ctx, a.conns, func(v coreapi.Connections) {
			if win == nil {
				return
			}
			win.Update(func() {
				if !s.paused.Peek() {
					s.snap = v
					s.snapSig.Set(v)
				}
			})
		})
	}

	loadClosed := func(q string) {
		win := m.window()
		go func() {
			page, err := (Stats{a}).Closed(context.Background(), usage.ClosedQuery{Filter: strings.TrimSpace(q), Limit: 500})
			if err != nil || win == nil {
				return
			}
			win.Update(func() {
				s.closed = s.closed[:0]
				for _, it := range page.Items {
					s.closed = append(s.closed, fromClosed(it))
					s.ends[it.ID] = it.End
				}
				s.total = page.Total
				s.closedSig.Set(slices.Clone(s.closed))
				s.totalSig.Set(page.Total)
			})
		}()
	}

	// Reload closed connections when search settles (250ms debounce) or on interval.
	ui.Watch(s.search.Get, func(q, _ string) {
		cancel := c.After(250*time.Millisecond, func() {
			loadClosed(q)
		})
		ui.OnCleanup(cancel)
	})
	ui.Effect(func() {
		v := s.view.Get()
		paused := s.paused.Get()
		every := 15 * time.Second
		if v == 1 {
			every = 3 * time.Second
		}
		if paused {
			return
		}
		loadClosed(s.search.Peek())
		var cancel func()
		var schedule func()
		schedule = func() {
			cancel = c.After(every, func() {
				if !s.paused.Peek() {
					loadClosed(s.search.Peek())
				}
				schedule()
			})
		}
		schedule()
		ui.OnCleanup(func() {
			if cancel != nil {
				cancel()
			}
		})
	})

	runningFn := func() bool { return m.stateRead().Core.Status == coremgr.StatusRunning }

	listMemo := ui.NewMemoFunc(func() []*coreapi.Connection {
		src := s.snapSig.Get().Connections
		if s.view.Get() == 1 {
			src = s.closedSig.Get()
		}
		q := strings.ToLower(strings.TrimSpace(s.search.Get()))
		netIdx := s.net.Get()
		sortKey := s.sortCol.Get()
		desc := s.desc.Get()
		nets := []string{"", "tcp", "udp"}
		list := make([]*coreapi.Connection, 0, len(src))
		for i := range src {
			cn := &src[i]
			if netIdx > 0 && cn.Metadata.Network != nets[netIdx] {
				continue
			}
			if q != "" && !slices.ContainsFunc([]string{connHost(cn), cn.Metadata.Process, ruleTypeName(cn.Rule, cn.RulePayload), cn.RulePayload, connChain(cn), cn.Metadata.SourceIP},
				func(v string) bool { return strings.Contains(strings.ToLower(v), q) }) {
				continue
			}
			list = append(list, cn)
		}
		slices.SortStableFunc(list, func(x, y *coreapi.Connection) int {
			var r int
			switch sortKey {
			case "host":
				r = strings.Compare(connHost(x), connHost(y))
			case "down":
				r = cmp.Compare(x.DownloadSpeed, y.DownloadSpeed)
			case "up":
				r = cmp.Compare(x.UploadSpeed, y.UploadSpeed)
			case "downTotal":
				r = cmp.Compare(x.Download, y.Download)
			case "upTotal":
				r = cmp.Compare(x.Upload, y.Upload)
			default:
				r = x.Start.Compare(y.Start)
			}
			if desc {
				return -r
			}
			return r
		})
		return list
	}, nil)

	m.header(locales.NavConnections, func() {
		ui.Show(func() bool { return s.snapSig.Get().DownloadTotal > 0 }, func() {
			ui.Text(func() string {
				sn := s.snapSig.Get()
				return "↓ " + fmtBytes(sn.DownloadTotal) + " · ↑ " + fmtBytes(sn.UploadTotal)
			}).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.FontFeatures("tnum")).ContentTransition(numRoll)
		})
		ui.DynamicOn(s.paused.Get, func(paused bool) {
			icon, txt := icPause, locales.CommonPause
			if paused {
				icon, txt = icPlay, locales.CommonResume
			}
			m.button("pause", txt, icon, "ghost").OnClick(func() {
				s.paused.Set(!s.paused.Peek())
			})
		})
		ui.DynamicOn(func() int { return s.view.Get() }, func(view int) {
			if view == 1 {
				m.button("clear", locales.ConnClearClosed, icTrash2, "danger").Disabled(func() bool { return s.totalSig.Get() == 0 }).OnClick(func() {
					m.confirm(locales.ConnClearClosedTitle(), locales.ConnClearClosedMsg(), locales.CommonClear(), func() {
						m.run(locales.CommonFailed(), func() error { return Stats{a}.ClearClosed(context.Background()) }, func(error) { loadClosed(s.search.Peek()) })
					})
				})
				return
			}
			filteredFn := func() bool { return s.search.Get() != "" || s.net.Get() > 0 }
			labelFn := func() string {
				if filteredFn() {
					return locales.ConnCloseFiltered()
				}
				return locales.ConnCloseAll()
			}
			m.button("close", labelFn, icXCircle, "danger").Disabled(func() bool { return len(listMemo.Get()) == 0 }).OnClick(func() {
				list := ui.Untrack(listMemo.Get)
				filtered := ui.Untrack(filteredFn)
				msg := locales.ConnCloseAllMsg()
				ids := make([]string, len(list))
				for i, cn := range list {
					ids[i] = cn.ID
				}
				if filtered {
					msg = locales.ConnCloseSomeMsg(fmt.Sprint(len(list)))
				}
				m.confirm(locales.ConnCloseAllTitle(), msg, locales.ConnClose(), func() {
					m.run(locales.CommonFailed(), func() error {
						if !filtered {
							return Connections{a}.CloseAll(context.Background())
						}
						return Connections{a}.Close(context.Background(), ids)
					}, nil)
				})
			})
		})
	})

	ui.Row().Style(style.Padding(0, 22, 10), style.Gap(8), style.Align(style.Center), style.NoShrink(true)).Children(func() {
		m.segmented("view", s.view, func(_ int) {
			loadClosed(s.search.Peek())
		}, func() string { return fmt.Sprintf("%s %d", locales.ConnActive(), len(s.snapSig.Get().Connections)) },
			func() string { return fmt.Sprintf("%s %d", locales.ConnClosed(), s.totalSig.Get()) })
		m.segmented("net", s.net, nil, locales.CommonAll, "TCP", "UDP")
		ui.SearchField(s.search).Placeholder(locales.ConnSearch).Key("search").Style(style.Width(280))
		ui.Spacer()
		// The shapes are those of the active connections alone.
		m.collapseInline("conn-shape", func() bool { return s.view.Get() == 0 }, func() {
			m.segmentedIcons("shape", func() int {
				if s.table.Get() {
					return 1
				}
				return 0
			}, func(i int) {
				s.table.Set(i == 1)
			}, icWaypoints, icList)
		})
	})

	// The views slide the way the segments go (the flow, the table, the
	// closed), and a view crossfades between empty and full.
	viewIdx := func() int {
		if s.view.Get() == 0 {
			if s.table.Get() {
				return 1
			}
			return 0
		}
		return 2
	}
	m.swapFill("conn-state", func() string {
		if runningFn() {
			return "up"
		}
		return "down"
	}, func() {
		if !ui.Untrack(runningFn) {
			m.coreDown()
			return
		}
		m.switchFill("conn-view", viewIdx, func() {
			curView := ui.Untrack(viewIdx)
			m.swapFill("conn-full", func() string {
				if len(listMemo.Get()) == 0 {
					return "empty"
				}
				return "full"
			}, func() {
				if len(ui.Untrack(listMemo.Get)) == 0 {
					m.empty(locales.ConnEmpty, nil)
					return
				}
				if curView == 0 {
					ui.Column().Style(
						style.Grow(1), style.MinHeight(0), style.Padding(6),
						style.Background(m.cCard), style.Radius(tileRadius), style.Overflow(style.Clip),
						style.Margin(0, 22, 22),
					).Children(func() { m.flowView(listMemo) })
					return
				}
				ui.Column().Style(
					style.Grow(1), style.MinHeight(0),
					style.Background(m.cCard), style.Radius(tileRadius), style.Overflow(style.Clip),
					style.Margin(0, 22, 22),
				).Children(func() { m.connTable(listMemo) })
			})
		})
	})
	m.connDetail()
}

// connRowWidth is the least width of the table's rows; narrower, it
// scrolls sideways.
const connRowWidth = 1100

// connTable lists connections in sortable columns.
func (m *mainUI) connTable(listMemo *ui.Memo[[]*coreapi.Connection]) {
	c := ui.Current()
	s, a := &m.connPage, m.a
	activeFn := func() bool { return s.view.Get() == 0 }

	type col struct {
		title func() string
		sort  string
		width float32
		end   bool
	}
	cols := []col{
		{locales.ConnHost, "host", 0, false}, {locales.ConnNetwork, "", 66, false}, {locales.ConnProcess, "", 120, false},
		{locales.ConnRule, "", 150, false}, {locales.ConnChain, "", 150, false}, {locales.ConnDlSpeed, "down", 84, true},
		{locales.ConnUlSpeed, "up", 84, true}, {locales.ConnDl, "downTotal", 78, true}, {locales.ConnUl, "upTotal", 78, true},
		{locales.ConnTime, "start", 66, true}, {func() string { return "" }, "", 30, false},
	}
	cell := func(cl col, fn func()) {
		e := ui.Row().Style(
			style.Gap(4), style.Align(style.Center), style.MinWidth(0),
			style.When(cl.width > 0, style.Width(cl.width), style.Shrink(0)),
			style.When(cl.width <= 0, style.Grow(1), style.Basis(0), style.MinWidth(180)),
			style.When(cl.end, style.Justify(style.End)),
		)
		e.Children(fn)
	}
	head := ui.Row().Style(style.Overflow(style.Clip), style.NoShrink(true), style.BorderColor(style.Palette.Border), style.BorderWidth(0, 0, 1, 0))
	head.Children(func() {
		ui.Row().Style(style.Padding(0, 22), style.Height(32), style.Gap(10), style.Align(style.Center), style.MinWidth(connRowWidth), style.Grow(1)).Children(func() {
			for i, cl := range cols {
				cell(cl, func() {
					if cl.sort == "" {
						ui.Text(cl.title).Style(style.FontSize(11.5), style.FontWeight(600), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
						return
					}
					sortKey := cl.sort
					b := ui.ButtonBase().Key(i).Style(style.Direction(style.Horizontal), style.Gap(3), style.Align(style.Center))
					pressable(b)
					b.Children(func() {
						ui.Text(cl.title).Style(style.FontSize(11.5), style.FontWeight(600), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
						ui.DynamicOn(func() int {
							if s.sortCol.Get() != sortKey {
								return 0
							}
							if s.desc.Get() {
								return 2
							}
							return 1
						}, func(dir int) {
							icon, col := icChevronsUpDown, readColorFn(m.cFaint)
							if dir > 0 {
								col = m.cText2
								if dir == 2 {
									icon = icArrowDown
								} else {
									icon = icArrowUp
								}
							}
							ui.Icon(icon).Style(style.FontSize(11), style.TextColor(col))
						})
					})
					b.OnClick(func() {
						if s.sortCol.Peek() == sortKey {
							s.desc.Set(!s.desc.Peek())
						} else {
							s.sortCol.Set(sortKey)
							s.desc.Set(true)
						}
					})
				})
			}
		})
	})

	byID := ui.NewMemoFunc(func() map[string]*coreapi.Connection {
		list := listMemo.Get()
		out := make(map[string]*coreapi.Connection, len(list))
		for _, cn := range list {
			out[cn.ID] = cn
		}
		return out
	}, nil)

	table := ui.List(listMemo, func(cn *coreapi.Connection) string { return cn.ID }, func(initCn *coreapi.Connection, _ ui.ListRow) {
		id := initCn.ID
		connFn := func() *coreapi.Connection {
			if c := byID.Get()[id]; c != nil {
				return c
			}
			return initCn
		}
		row := ui.ButtonBase().Key(id).Style(
			style.Direction(style.Horizontal), style.Padding(0, 22), style.Height(36),
			style.Gap(10), style.Align(style.Center),
			style.BorderColor(func() style.Color { return style.Palette.Border.Alpha(0.5) }),
			style.BorderWidth(0, 0, 1, 0),
			style.Hover(style.Background(style.Palette.SurfaceHover.Alpha(0.6))),
			hoverFade,
		)
		text := func(val func() string, col any) ui.Element {
			return ui.Text(val).Style(style.FontSize(12), style.TextColor(readColorFn(col)), style.SingleLine(true), style.FontFeatures("tnum"))
		}
		row.Children(func() {
			cell(cols[0], func() {
				hostFn := func() string { return connHost(connFn()) }
				text(hostFn, style.Palette.Text).Style(style.Font("ui-monospace")).Tooltip(hostFn)
			})
			cell(cols[1], func() {
				netFn := func() string { return strings.ToUpper(connFn().Metadata.Network) }
				toneFn := func() string {
					if connFn().Metadata.Network == "udp" {
						return "warning"
					}
					return ""
				}
				m.badge(netFn, toneFn)
			})
			cell(cols[2], func() {
				text(func() string { return cmp.Or(connFn().Metadata.Process, "—") }, style.Palette.TextMuted).
					Tooltip(func() string { return connFn().Metadata.ProcessPath })
			})
			cell(cols[3], func() {
				ui.RichText(func() {
					ui.Text(func() string {
						cn := connFn()
						return ruleTypeName(cn.Rule, cn.RulePayload)
					})
					ui.Text(func() string { return " " + connFn().RulePayload }).Style(style.TextColor(m.cFaint))
				}).Style(style.FontSize(12), style.SingleLine(true)).Tooltip(func() string { return connFn().RulePayload })
			})
			cell(cols[4], func() {
				chainFn := func() string { return connChain(connFn()) }
				text(chainFn, style.Palette.Text).Tooltip(chainFn)
			})
			dash := func(val func(*coreapi.Connection) int64) func() string {
				return func() string {
					if !activeFn() {
						return "—"
					}
					return fmtRate(val(connFn()))
				}
			}
			cell(cols[5], func() { text(dash(func(cn *coreapi.Connection) int64 { return cn.DownloadSpeed }), style.Palette.Text) })
			cell(cols[6], func() { text(dash(func(cn *coreapi.Connection) int64 { return cn.UploadSpeed }), style.Palette.Text) })
			cell(cols[7], func() { text(func() string { return fmtBytes(connFn().Download) }, style.Palette.TextMuted) })
			cell(cols[8], func() { text(func() string { return fmtBytes(connFn().Upload) }, style.Palette.TextMuted) })
			cell(cols[9], func() {
				text(func() string {
					_ = s.tickSig.Get()
					cn := connFn()
					end := time.Now()
					if !activeFn() {
						if t, ok := s.ends[cn.ID]; ok {
							end = t
						}
					}
					return fmtDuration(end.Sub(cn.Start))
				}, m.cFaint)
			})
			cell(cols[10], func() {
				ui.Show(activeFn, func() {
					m.iconButton("x", icX, locales.ConnClose).Style(style.Width(24), style.Height(24)).OnClick(func() {
						m.run(locales.CommonFailed(), func() error { return Connections{a}.Close(context.Background(), []string{id}) }, nil)
					})
				})
			})
		})
		row.OnClick(func() {
			s.detail.Set(id)
			s.detailOn.Set(true)
		})
	})
	table.Style(style.Grow(1)).RowWidth(connRowWidth).ScrollWith(head).Key("conns")

	ui.Effect(func() {
		if !activeFn() {
			return
		}
		var cancel func()
		var tick func()
		tick = func() {
			cancel = c.After(time.Second, func() {
				s.tickSig.Update(func(v uint64) uint64 { return v + 1 })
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
}

// connDetail shows every field of the connection chosen, kept up to date
// while it lasts.
func (m *mainUI) connDetail() {
	s, a := &m.connPage, m.a
	s.ensure()

	find := func() (*coreapi.Connection, bool) {
		id := s.detail.Get()
		if id == "" {
			return nil, false
		}
		snap := s.snapSig.Get()
		for i := range snap.Connections {
			if snap.Connections[i].ID == id {
				return &snap.Connections[i], true
			}
		}
		closed := s.closedSig.Get()
		for i := range closed {
			if closed[i].ID == id {
				return &closed[i], false
			}
		}
		return nil, false
	}

	ui.Watch(func() bool {
		if !s.detailOn.Get() {
			return false
		}
		cn, _ := find()
		return cn == nil
	}, func(gone, _ bool) {
		if gone {
			s.detailOn.Set(false)
			s.detail.Set("")
		}
	})

	m.modal("detail", s.detailOn, func() {
		ui.Column().Style(style.Width(560), style.Gap(12)).Children(func() {
			ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
				ui.Text(locales.ConnDetails).Style(style.FontSize(15), style.FontWeight(650))
				ui.Show(func() bool { _, live := find(); return !live }, func() {
					m.badge(locales.ConnClosed, "")
				})
			})
			type detailField struct {
				key   string
				label func() string
				val   func(*coreapi.Connection) string
			}
			fields := []detailField{
				{"host", locales.ConnHost, func(cn *coreapi.Connection) string { return connHost(cn) }},
				{"net", locales.ConnNetwork, func(cn *coreapi.Connection) string { return cn.Metadata.Network + " · " + cn.Metadata.Type }},
				{"src", locales.ConnSource, func(cn *coreapi.Connection) string { return cn.Metadata.SourceIP + ":" + cn.Metadata.SourcePort }},
				{"dst", locales.ConnDestination, func(cn *coreapi.Connection) string {
					return cmp.Or(cn.Metadata.DestinationIP, "—") + ":" + cn.Metadata.DestinationPort
				}},
				{"sni", func() string { return "SNI" }, func(cn *coreapi.Connection) string { return cmp.Or(cn.Metadata.SniffHost, "—") }},
				{"proc", locales.ConnProcess, func(cn *coreapi.Connection) string { return cmp.Or(cn.Metadata.Process, "—") }},
				{"path", locales.ConnProcessPath, func(cn *coreapi.Connection) string { return cmp.Or(cn.Metadata.ProcessPath, "—") }},
				{"rule", locales.ConnRule, func(cn *coreapi.Connection) string {
					rule := ruleTypeName(cn.Rule, cn.RulePayload)
					if cn.RulePayload != "" {
						rule += " (" + cn.RulePayload + ")"
					}
					return rule
				}},
				{"chain", locales.ConnChain, func(cn *coreapi.Connection) string { return connChain(cn) }},
				{"inbound", locales.ConnInbound, func(cn *coreapi.Connection) string {
					md := cn.Metadata
					inb := strings.Join(slices.DeleteFunc([]string{md.InboundName, func() string {
						if md.InboundIP == "" {
							return ""
						}
						return md.InboundIP + ":" + md.InboundPort
					}()}, func(s string) bool { return s == "" }), " · ")
					return cmp.Or(inb, "—")
				}},
				{"dns", locales.ConnDnsMode, func(cn *coreapi.Connection) string { return cmp.Or(cn.Metadata.DNSMode, "—") }},
				{"remote", locales.ConnRemote, func(cn *coreapi.Connection) string { return cmp.Or(cn.Metadata.RemoteDestination, "—") }},
				{"geo", func() string { return "GeoIP" }, func(cn *coreapi.Connection) string {
					return cmp.Or(strings.Join(cn.Metadata.DestinationGeoIP, ", "), "—")
				}},
				{"asn", func() string { return "ASN" }, func(cn *coreapi.Connection) string { return cmp.Or(cn.Metadata.DestinationIPASN, "—") }},
				{"traffic", locales.ConnTraffic, func(cn *coreapi.Connection) string {
					return "↑ " + fmtBytes(cn.Upload) + "  ↓ " + fmtBytes(cn.Download)
				}},
				{"started", locales.ConnStarted, func(cn *coreapi.Connection) string { return fmtDateTime(cn.Start) }},
			}
			ui.Column().Style(style.Gap(7)).Children(func() {
				for _, f := range fields {
					ui.Row().Key(f.key).Style(style.Gap(12), style.Align(style.Start)).Children(func() {
						ui.Text(f.label).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted), style.Width(130), style.NoShrink(true))
						ui.Text(func() string {
							cn, _ := find()
							if cn == nil {
								return ""
							}
							return f.val(cn)
						}).Style(style.FontSize(12.5), style.Font("ui-monospace"), style.Grow(1), style.Basis(0)).Selectable()
					})
				}
			})
			ui.Show(func() bool { _, live := find(); return live }, func() {
				ui.Row().Style(style.Justify(style.End)).Children(func() {
					m.button("close", locales.ConnClose, icXCircle, "danger").OnClick(func() {
						id := s.detail.Peek()
						m.run(locales.CommonFailed(), func() error { return Connections{a}.Close(context.Background(), []string{id}) }, nil)
						s.detailOn.Set(false)
						s.detail.Set("")
					})
				})
			})
		})
	})
}

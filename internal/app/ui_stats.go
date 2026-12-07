package app

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"golang.org/x/text/language"
	"golang.org/x/text/language/display"

	"github.com/mygo-clash/mygo-clash/internal/app/locales"
	"github.com/mygo-clash/mygo-clash/internal/usage"
)

const statsOther = "\x00other"

var statsRanges = []string{"today", "7d", "30d", "all", "custom"}

// statsPage is what the statistics page keeps between frames.
type statsPage struct {
	rng      *ui.Signal[int]
	from     *ui.Signal[time.Time]
	to       *ui.Signal[time.Time]
	picked   *ui.Signal[[]string] // devices; none is this device alone
	devices  *ui.Signal[[]StatsDevice]
	filter   *ui.Signal[string]
	applied  *ui.Signal[string]
	where    map[string]string
	whereVer *ui.Signal[uint64]
	byConns  *ui.Signal[bool]
	expanded map[string]bool
	expVer   *ui.Signal[uint64]
	report   *ui.Signal[*usage.StatsReport]
	key      string // what the report was asked for
	loading  bool
	started  bool

	settings *ui.Signal[bool]
	exclude  *ui.Signal[string]
	tickVer  *ui.Signal[uint64]
}

func (s *statsPage) ensure() {
	if s.rng == nil {
		s.rng = ui.NewSignal(0)
	}
	if s.from == nil {
		to := time.Now()
		s.from = ui.NewSignal(to.AddDate(0, 0, -6))
		s.to = ui.NewSignal(to)
	}
	if s.to == nil {
		s.to = ui.NewSignal(time.Now())
	}
	if s.picked == nil {
		s.picked = ui.NewSignalFunc[[]string](nil, nil)
	}
	if s.devices == nil {
		s.devices = ui.NewSignalFunc[[]StatsDevice](nil, nil)
	}
	if s.filter == nil {
		s.filter = ui.NewSignal("")
	}
	if s.applied == nil {
		s.applied = ui.NewSignal("")
	}
	if s.where == nil {
		s.where = map[string]string{}
	}
	if s.whereVer == nil {
		s.whereVer = ui.NewSignal[uint64](0)
	}
	if s.byConns == nil {
		s.byConns = ui.NewSignal(false)
	}
	if s.expanded == nil {
		s.expanded = map[string]bool{}
	}
	if s.expVer == nil {
		s.expVer = ui.NewSignal[uint64](0)
	}
	if s.report == nil {
		s.report = ui.NewSignalFunc[*usage.StatsReport](nil, nil)
	}
	if s.settings == nil {
		s.settings = ui.NewSignal(false)
	}
	if s.exclude == nil {
		s.exclude = ui.NewSignal("")
	}
	if s.tickVer == nil {
		s.tickVer = ui.NewSignal[uint64](0)
	}
}

func (s *statsPage) bumpWhere() {
	s.ensure()
	s.whereVer.Update(func(v uint64) uint64 { return v + 1 })
}

func (s *statsPage) bumpExpanded() {
	s.ensure()
	s.expVer.Update(func(v uint64) uint64 { return v + 1 })
}

// countryName names a country in the interface's language.
func (m *mainUI) countryName(cc string) string {
	switch cc {
	case "LAN":
		return locales.StatsLan()
	case "—", "":
		return locales.StatsUnknownCountry()
	}
	r, err := language.ParseRegion(cc)
	if err != nil {
		return cc
	}
	if name := display.Regions(language.Make(i18n.Locale())).Name(r); name != "" {
		return name
	}
	return cc
}

var ccRe = regexp.MustCompile(`^[A-Z]{2}$`)

func (m *mainUI) statsView() {
	c := ui.Current()
	s, a := &m.stats, m.a
	s.ensure()

	if !s.started {
		s.started = true
		win := m.window()
		go func() {
			d, _ := (Stats{a}).Devices(context.Background())
			if win != nil {
				win.Update(func() { s.devices.Set(d) })
			}
		}()
	}

	// Debounce filter -> applied.
	ui.Watch(s.filter.Get, func(q, _ string) {
		cancel := c.After(250*time.Millisecond, func() {
			s.applied.Set(strings.TrimSpace(q))
		})
		ui.OnCleanup(cancel)
	})

	queryMemo := ui.NewMemoFunc(func() usage.StatsQuery {
		_ = s.expVer.Get()
		_ = s.whereVer.Get()
		rng := s.rng.Get()
		top := 10
		if len(s.expanded) > 0 {
			top = 100
		}
		sortBy := "traffic"
		if s.byConns.Get() {
			sortBy = "conns"
		}
		q := usage.StatsQuery{
			Range:  statsRanges[rng],
			Top:    top,
			Filter: s.applied.Get(),
			Where:  s.where,
			SortBy: sortBy,
			Devices: s.picked.Get(),
		}
		if rng == 4 {
			q.From, q.To = s.from.Get().Format("2006-01-02"), s.to.Get().Format("2006-01-02")
		}
		return q
	}, nil)

	fetch := func(q usage.StatsQuery) {
		s.loading = true
		s.key = fmt.Sprint(q)
		win := m.window()
		go func() {
			r, err := (Stats{a}).Query(context.Background(), q)
			if win == nil {
				return
			}
			win.Update(func() {
				s.loading = false
				if err == nil {
					s.report.Set(&r)
				}
			})
		}()
	}

	ui.Watch(func() string {
		_ = s.tickVer.Get()
		return fmt.Sprint(queryMemo.Get())
	}, func(_, _ string) {
		fetch(ui.Untrack(queryMemo.Get))
	})

	var cancel func()
	var tick func()
	tick = func() {
		cancel = c.After(10*time.Second, func() {
			s.tickVer.Update(func(v uint64) uint64 { return v + 1 })
			tick()
		})
	}
	tick()
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})

	meFn := func() string {
		for _, d := range s.devices.Get() {
			if d.This {
				return d.ID
			}
		}
		return ""
	}
	onlyHereFn := func() bool {
		me := meFn()
		pk := s.picked.Get()
		return len(pk) == 0 || (len(pk) == 1 && pk[0] == me)
	}

	m.header(locales.NavStats, func() {
		ui.Show(func() bool { return len(s.devices.Get()) > 1 }, func() {
			m.devicePicker(meFn)
		})
		m.segmented("range", s.rng, func(i int) {
			if i == 4 {
				if r := s.report.Peek(); r != nil {
					if f, err := time.ParseInLocation("2006-01-02", r.From, time.Local); err == nil {
						s.from.Set(f)
					}
					if t, err := time.ParseInLocation("2006-01-02", r.To, time.Local); err == nil {
						s.to.Set(t)
					}
				}
			}
		}, locales.StatsToday, locales.StatsDays7, locales.StatsDays30, locales.StatsAll, locales.StatsCustom)

		m.iconButton("more", icMoreHorizontal, locales.StatsMore).PopoverMenuButton(func(menu *ui.Menu) {
			exportAs := func(format string) {
				from, to := "", ""
				if r := s.report.Peek(); r != nil {
					from, to = r.From, r.To
				}
				picked := s.picked.Peek()
				m.run(locales.CommonFailed(), func() error {
					path, err := (Stats{a}).Export(context.Background(), format, from, to, picked)
					if err == nil && path != "" {
						m.notice(Notice{Level: "success", Message: locales.StatsExported(), Detail: path})
					}
					return err
				}, nil)
			}
			menu.Item(locales.StatsExportCsv()).OnClick(func() { exportAs("csv") })
			menu.Item(locales.StatsExportJson()).Disabled(!ui.Untrack(onlyHereFn)).OnClick(func() { exportAs("json") })
			menu.Item(locales.StatsImport()).OnClick(func() {
				win := m.window()
				go func() {
					n, err := (Stats{a}).Import(context.Background())
					if win == nil {
						return
					}
					win.Update(func() {
						m.ensure()
						if err != nil {
							m.notices = append(m.notices, Notice{Level: "error", Message: locales.CommonFailed(), Detail: err.Error()})
							m.noticeVer.Update(func(v uint64) uint64 { return v + 1 })
						} else if n > 0 {
							m.notices = append(m.notices, Notice{Level: "success", Message: locales.StatsImported(fmt.Sprint(n))})
							m.noticeVer.Update(func(v uint64) uint64 { return v + 1 })
							s.tickVer.Update(func(v uint64) uint64 { return v + 1 })
						}
					})
				}()
			})
			menu.Separator()
			menu.Item(locales.StatsSettings()).OnClick(func() {
				s.exclude.Set(strings.Join(m.settingsRead().Stats.Exclude, "\n"))
				s.settings.Set(true)
			})
			menu.Item(locales.StatsClear()).Danger().OnClick(func() {
				m.confirm(locales.StatsClearTitle(), locales.StatsClearMsg(), locales.StatsClear(), func() {
					m.run(locales.CommonFailed(), func() error { return Stats{a}.Clear(context.Background()) }, func(error) {
						s.tickVer.Update(func(v uint64) uint64 { return v + 1 })
					})
				})
			})
		}, menuOptions())
	})

	ui.ScrollView().Key("stats").TrackScroll(m.keepScroll("stats")).Style(style.Grow(1), style.Gap(14), style.Padding(4, 22, 22)).Children(func() {
		// The days to choose fold in as the range becomes custom.
		m.collapse("stats-custom", func() bool { return s.rng.Get() == 4 }, func() {
			ui.Row().Style(style.Gap(8), style.Align(style.Center), style.Wrap(true)).Children(func() {
				ui.DateInput(s.from).Key("from").Style(style.Width(150))
				ui.Text("–").Style(style.TextColor(m.cFaint))
				ui.DateInput(s.to).Key("to").Style(style.Width(150))
				for _, days := range []int{7, 14, 30, 90} {
					n := days
					m.chip(n, locales.StatsLastDays(fmt.Sprint(n)), false).OnClick(func() {
						now := time.Now()
						s.to.Set(now)
						s.from.Set(now.AddDate(0, 0, -(n - 1)))
					})
				}
			})
		})

		narrowedFn := func() bool {
			_ = s.whereVer.Get()
			return len(s.where) > 0 || s.applied.Get() != ""
		}
		emptyFn := func() bool {
			r := s.report.Get()
			return r == nil || (r.Up+r.Down == 0 && !narrowedFn())
		}

		// Empty and the report crossfade.
		m.swapPane("stats-full", func() string {
			if emptyFn() {
				return "empty"
			}
			return "full"
		}, 14, func() {
			if ui.Untrack(emptyFn) {
				m.empty(locales.StatsEmpty, func() {
					ui.Text(locales.StatsEmptyHint).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted))
				})
				return
			}
			rep := func() *usage.StatsReport {
				if r := s.report.Get(); r != nil {
					return r
				}
				return &usage.StatsReport{}
			}
			ui.Row().Style(style.Gap(12)).Children(func() {
				tile := func(key string, label any, dot any, value func() string, extra func()) {
					ui.Column().Key(key).Style(
						style.Grow(1), style.Basis(0), style.MinWidth(0), style.Padding(14),
						style.Gap(6), style.Radius(tileRadius), style.Background(m.cCard),
					).Children(func() {
						ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
							if dot != nil {
								ui.Box().Style(style.Width(8), style.Height(8), style.Radius(2), style.Background(readColorFn(dot)))
							}
							ui.Text(readStrFn(label)).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
							if extra != nil {
								extra()
							}
						})
						ui.Text(value).Style(style.FontSize(22), style.FontWeight(650), style.FontFeatures("tnum"), style.SingleLine(true)).ContentTransition(numRoll)
					})
				}

				tile("total", locales.StatsTotal, nil, func() string {
					r := rep()
					return fmtBytes(r.Up + r.Down)
				}, func() {
					type pctData struct {
						pct  int
						prev int64
						ok   bool
					}
					pctMemo := ui.NewMemoFunc(func() pctData {
						r := rep()
						if r.Prev == nil || r.Prev.Up+r.Prev.Down < 1<<20 {
							return pctData{}
						}
						prev := r.Prev.Up + r.Prev.Down
						pct := int(math.Round(float64(r.Up+r.Down-prev) / float64(prev) * 100))
						if pct > 999 || pct < -999 {
							return pctData{}
						}
						return pctData{pct: pct, prev: prev, ok: true}
					}, nil)
					ui.DynamicOn(func() int {
						d := pctMemo.Get()
						if !d.ok {
							return 0
						}
						if d.pct < 0 {
							return -1
						}
						return 1
					}, func(sign int) {
						if sign == 0 {
							return
						}
						icon, col := icArrowUpRight, style.Palette.Warning
						if sign < 0 {
							icon, col = icArrowDownRight, style.Palette.Success
						}
						ui.Row().Style(style.Gap(2), style.Align(style.Center)).Tooltip(func() string {
							return locales.StatsPrevTip(fmtBytes(pctMemo.Get().prev))
						}).Children(func() {
							ui.Icon(icon).Style(style.FontSize(12), style.TextColor(col))
							ui.Text(func() string {
								pct := pctMemo.Get().pct
								if pct < 0 {
									pct = -pct
								}
								return fmt.Sprintf("%d%%", pct)
							}).Style(style.FontSize(11.5), style.TextColor(col), style.FontFeatures("tnum")).ContentTransition(numRoll)
						})
					})
				})
				tile("down", locales.CommonDownload, style.Palette.Accent, func() string { return fmtBytes(rep().Down) }, nil)
				tile("up", locales.CommonUpload, m.cAccent2, func() string { return fmtBytes(rep().Up) }, nil)
				tile("conns", locales.StatsConns, style.Palette.TextMuted, func() string { return fmt.Sprint(rep().Conns) }, nil)
			})

			hourlyFn := func() bool { r := rep(); return r.From == r.To }
			titleFn := func() string {
				if hourlyFn() {
					return locales.StatsByHour()
				}
				return locales.StatsByDay()
			}
			pointsFn := func() []usage.StatsPoint {
				r := rep()
				if r.From == r.To {
					return r.Hours
				}
				return r.Days
			}
			m.card("bars", titleFn, nil, func() {
				m.segmented("by", func() int {
					if s.byConns.Get() {
						return 1
					}
					return 0
				}, func(i int) {
					s.byConns.Set(i == 1)
				}, locales.StatsByTraffic, locales.StatsByConns)
			}, func() {
				m.statsBars(pointsFn, hourlyFn)
				ui.Show(func() bool { return rep().Partial }, func() {
					ui.Text(locales.StatsPartial).Style(style.FontSize(11.5), style.TextColor(m.cFaint))
				})
			})

			ui.Row().Style(style.Gap(8), style.Align(style.Center), style.Wrap(true)).Children(func() {
				ui.SearchField(s.filter).Placeholder(locales.StatsFilter).Key("filter").Style(style.Width(260))
				dims := []string{"app", "site", "node", "policy", "rule", "country"}
				for _, d := range dims {
					dim := d
					ui.DynamicOn(func() string {
						_ = s.whereVer.Get()
						return s.where[dim]
					}, func(name string) {
						if name == "" {
							return
						}
						hot := ui.NewSignal(false)
						chip := ui.ButtonBase().Key("w-"+dim).Style(
							style.Direction(style.Horizontal), style.Height(26), style.Padding(0, 10),
							style.Gap(5), style.Radius(13), style.Align(style.Center), style.Background(m.cAccentSoft),
						)
						pressable(chip)
						chip.OnHover(hot.Set)
						chip.Children(func() {
							m.icon(icListFilter, 12, m.cAccentFg, hot)
							ui.Text(func() string { return m.T("stats.dim." + dim) }).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
							ui.Text(func() string { return m.statsLabel(dim, name) }).Style(style.FontSize(12), style.TextColor(m.cAccentFg), style.SingleLine(true))
							m.icon(icX, 12, m.cAccentFg, hot)
						})
						chip.OnClick(func() {
							delete(s.where, dim)
							s.bumpWhere()
						})
					})
				}
				ui.Show(func() bool {
					_ = s.whereVer.Get()
					return len(s.where) > 1
				}, func() {
					m.chip("clear", locales.StatsClearFilters, false).OnClick(func() {
						clear(s.where)
						s.bumpWhere()
					})
				})
				ui.Show(func() bool { return narrowedFn() && onlyHereFn() }, func() {
					ui.Spacer()
					m.button("to-conns", locales.StatsToConnections, nil, "ghost").OnClick(func() {
						q := ""
						for _, k := range []string{"site", "app"} {
							if v := s.where[k]; v != "" && v != statsOther && q == "" {
								q = v
							}
						}
						m.connPage.showClosedFiltered(cmpOr(q, s.applied.Peek()))
						m.goTo("connections", "")
					})
				})
			})

			dims := []struct {
				dim   string
				title func() string
				get   func(*usage.StatsReport) []usage.StatsItem
			}{
				{"app", locales.StatsApps, func(r *usage.StatsReport) []usage.StatsItem { return r.Apps }},
				{"site", locales.StatsSites, func(r *usage.StatsReport) []usage.StatsItem { return r.Sites }},
				{"node", locales.StatsNodes, func(r *usage.StatsReport) []usage.StatsItem { return r.Nodes }},
				{"policy", locales.StatsPolicies, func(r *usage.StatsReport) []usage.StatsItem { return r.Policies }},
				{"rule", locales.StatsRules, func(r *usage.StatsReport) []usage.StatsItem { return r.Rules }},
				{"country", locales.StatsCountries, func(r *usage.StatsReport) []usage.StatsItem { return r.Countries }},
			}
			m.cardGrid("ranks", 300, len(dims), func(i int) {
				d := dims[i]
				m.ranking(d.dim, d.title, func() []usage.StatsItem { return d.get(rep()) }, narrowedFn)
			})
		})
	})
	m.statsSettings()
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// chip is a small rounded button, lit while on.
func (m *mainUI) chip(key any, label any, on any) ui.Element {
	onFn := func() bool { return readBool(on) }
	chip := ui.ButtonBase().Key(key).Style(
		style.Height(26), style.Padding(0, 10), style.Radius(13), style.Align(style.Center),
		style.BorderWidth(1),
		style.Dynamic(func() style.Attr {
			if onFn() {
				return style.Of(
					style.Background(m.cAccentSoft()),
					style.BorderColor(style.Palette.Accent.Alpha(0.5)),
				)
			}
			return style.Attr{}
		}),
		style.When(func() bool { return !onFn() },
			style.BorderColor(style.Palette.Border),
			style.Hover(style.Background(style.Palette.SurfaceHover)),
		),
	)
	pressable(chip)
	chip.Children(func() { ui.Text(readStrFn(label)).Style(style.FontSize(12), style.SingleLine(true)) })
	return chip
}

func (m *mainUI) statsLabel(dim, name string) string {
	switch {
	case name == statsOther:
		return locales.StatsOther()
	case dim == "country":
		return m.countryName(name)
	case dim == "rule":
		typ, rest, ok := strings.Cut(name, ",")
		if ok {
			return ruleTypeName(typ, rest) + " " + rest
		}
		return ruleTypeName(typ, "")
	case dim == "app" && name == "—":
		return locales.StatsUnknownApp()
	}
	return name
}

// statsBars is the traffic over time, stacked down and up, or the
// connections; each bar grows in as the range changes.
func (m *mainUI) statsBars(pointsFn func() []usage.StatsPoint, hourlyFn func() bool) {
	c := ui.Current()
	s := &m.stats
	value := func(pt usage.StatsPoint) float64 {
		if s.byConns.Get() {
			return float64(pt.Conns)
		}
		return float64(pt.Up + pt.Down)
	}
	type metaData struct {
		peak   float64
		every  int
		hourly bool
		points []usage.StatsPoint
	}
	metaMemo := ui.NewMemoFunc(func() metaData {
		points := pointsFn()
		hourly := hourlyFn()
		peak := 1.0
		for _, pt := range points {
			peak = math.Max(peak, value(pt))
		}
		every := 1
		switch {
		case hourly:
			every = 3
		case len(points) > 62:
			every = 14
		case len(points) > 14:
			every = 5
		}
		return metaData{peak: peak, every: every, hourly: hourly, points: points}
	}, nil)

	ui.Row().Style(style.Height(170), style.Gap(2), style.Align(style.Stretch)).Children(func() {
		ui.For(pointsFn, func(pt usage.StatsPoint) string { return pt.Label }, func(initPt usage.StatsPoint) {
			key := initPt.Label
			type ptInfo struct {
				pt     usage.StatsPoint
				i      int
				peak   float64
				every  int
				hourly bool
			}
			ptAt := func() ptInfo {
				md := metaMemo.Get()
				for i, pt := range md.points {
					if pt.Label == key {
						return ptInfo{pt: pt, i: i, peak: md.peak, every: md.every, hourly: md.hourly}
					}
				}
				return ptInfo{pt: initPt, peak: md.peak, every: md.every, hourly: md.hourly}
			}
			labelFn := func() string {
				in := ptAt()
				l := in.pt.Label
				if in.hourly {
					return l + ":00"
				}
				if len(l) > 5 {
					return l[5:]
				}
				return l
			}
			tipFn := func() string {
				in := ptAt()
				l := in.pt.Label
				if in.hourly {
					l = in.pt.Label + ":00"
				}
				return fmt.Sprintf("%s  ↓ %s  ↑ %s  %s", l, fmtBytes(in.pt.Down), fmtBytes(in.pt.Up), locales.StatsConnsN(fmt.Sprint(in.pt.Conns)))
			}
			shareFn := func() float32 {
				in := ptAt()
				return float32(value(in.pt) / in.peak)
			}

			hot := ui.NewSignal(false)
			col := ui.Column().Key(key).Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(4)).Tooltip(tipFn)
			col.OnHover(hot.Set)
			grow := ui.AnimateTo(shareFn, ui.Animation{Duration: 450 * time.Millisecond})
			hover := ui.AnimateTo(func() float32 { return b2f(hot.Get()) }, ui.Animation{Duration: 120 * time.Millisecond, NonMotion: true})
			col.Children(func() {
				barBox := ui.Box().Style(style.Grow(1))
				ui.Effect(func() {
					_ = grow.Get()
					_ = hover.Get()
					_ = s.byConns.Get()
					_ = pointsFn()
					_ = c.Theme()
					barBox.Repaint()
				})
				barBox.Draw(func(pt2 *ui.Painter, r ui.Rect) {
					p := m.palPeek()
					pt := ui.Untrack(func() usage.StatsPoint { return ptAt().pt })
					byC := s.byConns.Peek()
					g := grow.Peek()
					hv := hover.Peek()
					h := r.H * g
					y := r.Y + r.H - h
					if hv > 0 {
						pt2.Fill(ui.Rect{X: r.X - 1, Y: r.Y, W: r.W + 2, H: r.H}, pt2.Theme().Resolve(style.Palette.SurfaceHover).Alpha(0.6*hv), 3)
					}
					if byC {
						pt2.Fill(ui.Rect{X: r.X, Y: y, W: r.W, H: h}, pt2.Theme().Resolve(style.Palette.TextMuted).Alpha(0.7), 2)
						return
					}
					total := float32(pt.Up + pt.Down)
					if total == 0 {
						return
					}
					up := h * float32(pt.Up) / total
					pt2.Fill(ui.Rect{X: r.X, Y: y, W: r.W, H: h}, pt2.Theme().Resolve(style.Palette.Accent), 2)
					pt2.Fill(ui.Rect{X: r.X, Y: y, W: r.W, H: up}, p.Accent2, 2)
				})
				ui.Text(func() string {
					in := ptAt()
					if in.i%in.every == 0 {
						return labelFn()
					}
					return ""
				}).Style(style.FontSize(10), style.TextColor(m.cFaint), style.SingleLine(true), style.Height(12), style.NoWrap(true))
			})
		})
	})
}

// ranking lists what carried the traffic, each row filled to its share of
// the busiest; a row narrows the page to it.
func (m *mainUI) ranking(dim string, title func() string, allFn func() []usage.StatsItem, narrowedFn func() bool) {
	c := ui.Current()
	s := &m.stats
	openFn := func() bool {
		_ = s.expVer.Get()
		return s.expanded[dim]
	}
	weight := func(it usage.StatsItem) float64 {
		if s.byConns.Get() {
			return float64(it.Conns)
		}
		return float64(it.Up + it.Down)
	}
	type rankData struct {
		items []usage.StatsItem
		named int
		peak  float64
	}
	rankMemo := ui.NewMemoFunc(func() rankData {
		all := allFn()
		open := openFn()
		named := 0
		for _, it := range all {
			if !it.Other {
				named++
			}
		}
		items := all
		if !open && named > 10 { // the top ten, the rest folded into Other
			other := usage.StatsItem{Other: true}
			var kept []usage.StatsItem
			n := 0
			for _, it := range all {
				if !it.Other && n < 10 {
					kept = append(kept, it)
					n++
					continue
				}
				other.Up, other.Down, other.Conns = other.Up+it.Up, other.Down+it.Down, other.Conns+it.Conns
			}
			items = append(kept, other)
		}
		peak := 1.0
		for _, it := range items {
			peak = math.Max(peak, weight(it))
		}
		return rankData{items: items, named: named, peak: peak}
	}, nil)

	m.card(dim, title, nil, nil, func() {
		ui.Show(func() bool { return len(rankMemo.Get().items) == 0 }, func() {
			msgFn := func() string {
				if narrowedFn() {
					return locales.StatsNoMatches()
				}
				return locales.StatsNoData()
			}
			ui.Text(msgFn).Style(style.FontSize(12.5), style.TextColor(m.cFaint), style.Padding(8, 0, 8, 0))
		})
		ui.Column().Style(style.Gap(2)).Children(func() {
			itemsFn := func() []usage.StatsItem { return rankMemo.Get().items }
			itemKey := func(it usage.StatsItem) string {
				if it.Other {
					return statsOther
				}
				return it.Name
			}
			ui.For(itemsFn, itemKey, func(initIt usage.StatsItem) {
				key := itemKey(initIt)
				itemAt := func() (usage.StatsItem, float64) {
					rd := rankMemo.Get()
					for _, it := range rd.items {
						if itemKey(it) == key {
							return it, rd.peak
						}
					}
					return initIt, rd.peak
				}
				onFn := func() bool {
					_ = s.whereVer.Get()
					return s.where[dim] == key
				}
				hot := ui.NewSignal(false)
				shareFn := func() float32 {
					it, peak := itemAt()
					return float32(weight(it) / peak)
				}
				row := ui.ButtonBase().Key(key).Style(
					style.Direction(style.Horizontal), style.Height(30), style.Padding(0, 8),
					style.Gap(8), style.Radius(6), style.Align(style.Center),
					style.Dynamic(func() style.Attr {
						if onFn() {
							return style.Background(m.cAccentSoft())
						}
						return style.Attr{}
					}),
					style.When(func() bool { return !onFn() && !initIt.Other },
						style.Hover(style.Background(style.Palette.SurfaceHover.Alpha(0.5)))),
					hoverFade,
				).Disabled(func() bool { return initIt.Other && !onFn() }).Tooltip(func() string {
					it, _ := itemAt()
					return fmt.Sprintf("↓ %s  ↑ %s  %s", fmtBytes(it.Down), fmtBytes(it.Up), locales.StatsConnsN(fmt.Sprint(it.Conns)))
				})
				row.OnHover(hot.Set)
				fill := ui.AnimateTo(shareFn, ui.Animation{Duration: 450 * time.Millisecond})
				ui.Effect(func() {
					_ = fill.Get()
					_ = c.Theme()
					row.Repaint()
				})
				// A sliver of a fill would read as an edge stripe.
				row.Draw(func(pt *ui.Painter, r ui.Rect) {
					p := m.palPeek()
					sh := ui.Untrack(shareFn)
					if sh >= 0.04 {
						pt.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * fill.Peek(), H: r.H}, p.AccentSofter, 6)
					}
				})
				row.Children(func() {
					muted := initIt.Other || initIt.Name == "—"
					if dim == "country" && ccRe.MatchString(initIt.Name) {
						m.flagSmall(initIt.Name)
					}
					ui.Text(func() string { return m.statsLabel(dim, key) }).Style(
						style.FontSize(12.5), style.SingleLine(true), style.Grow(1), style.Basis(0),
						style.When(muted, style.TextColor(style.Palette.TextMuted)),
					)
					ui.Text(func() string {
						it, _ := itemAt()
						if s.byConns.Get() {
							return fmt.Sprint(it.Conns)
						}
						return fmtBytes(it.Up + it.Down)
					}).Style(style.FontSize(12), style.TextColor(m.cText2), style.FontFeatures("tnum")).ContentTransition(numRoll)
					ui.Show(onFn, func() {
						m.icon(icX, 12, style.Palette.TextMuted, hot)
					})
				})
				row.OnClick(func() {
					if ui.Untrack(onFn) {
						delete(s.where, dim)
					} else {
						s.where[dim] = key
					}
					s.bumpWhere()
				})
			})
		})
		ui.Show(func() bool {
			named := rankMemo.Get().named
			open := openFn()
			return (open && named > 10) || (!open && named >= 10)
		}, func() {
			labelFn := func() string {
				if openFn() {
					return locales.StatsShowLess()
				}
				return locales.StatsShowAll()
			}
			m.button("more", labelFn, nil, "ghost").OnClick(func() {
				if ui.Untrack(openFn) {
					delete(s.expanded, dim)
				} else {
					s.expanded[dim] = true
				}
				s.bumpExpanded()
			})
		})
		ui.Show(func() bool {
			all := allFn()
			return dim == "app" && m.settingsRead().Clash.FindProcessMode != "always" &&
				!slices.ContainsFunc(all, func(it usage.StatsItem) bool { return !it.Other && it.Name != "—" }) && len(all) > 0
		}, func() {
			ui.Row().Style(style.Gap(8), style.Align(style.Center), style.Padding(8), style.Radius(8), style.Background(m.cSurface2)).Children(func() {
				ui.Text(locales.StatsAppsHint).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.Grow(1), style.Basis(0))
				m.button("enable", locales.StatsAppsEnable, nil, "").OnClick(func() {
					m.patch(map[string]any{"clash": map[string]any{"findProcessMode": "always"}})
				})
			})
		})
		ui.Spacer()
	}).Style(style.Grow(1))
}

// flagSmall is a country's flag beside its name.
func (m *mainUI) flagSmall(code string) {
	m.flag(code, false)
}

// flagMasked is flagSmall for a place that is private: its block stays as
// the eye shuts, a globe crossfading in over the flag.
func (m *mainUI) flagMasked(code any, masked any) {
	m.flag(code, masked)
}

// devicePicker chooses whose statistics show: this device, or any of
// those that sync theirs.
func (m *mainUI) devicePicker(meFn func() string) {
	s := &m.stats
	labelFn := func() string {
		me := meFn()
		devices := s.devices.Get()
		ids := s.picked.Get()
		if len(ids) == 0 {
			ids = []string{me}
		}
		switch {
		case len(ids) == len(devices):
			return locales.StatsAllDevices()
		case len(ids) == 1 && ids[0] == me:
			return locales.StatsThisDevice()
		case len(ids) == 1:
			for _, d := range devices {
				if d.ID == ids[0] {
					return d.Name
				}
			}
		}
		return locales.StatsNDevices(fmt.Sprint(len(ids)))
	}
	m.button("devices", labelFn, icMonitorSmartphone, "").PopoverMenuButton(func(menu *ui.Menu) {
		me := meFn()
		devices := s.devices.Peek()
		ids := s.picked.Peek()
		if len(ids) == 0 {
			ids = []string{me}
		}
		all := len(ids) == len(devices)
		menu.Item(locales.StatsAllDevices()).Checked(all).OnClick(func() {
			if all {
				s.picked.Set(nil)
				return
			}
			next := make([]string, len(devices))
			for i, d := range devices {
				next[i] = d.ID
			}
			s.picked.Set(next)
		})
		menu.Separator()
		for _, dev := range devices {
			d := dev
			on := slices.Contains(ids, d.ID)
			name := d.Name
			if d.This {
				name += " · " + locales.StatsThisDevice()
			}
			menu.Item(name).Checked(on).OnClick(func() {
				cur := s.picked.Peek()
				if len(cur) == 0 {
					cur = []string{me}
				}
				next := slices.Clone(cur)
				if on {
					next = slices.DeleteFunc(next, func(x string) bool { return x == d.ID })
				} else {
					next = append(next, d.ID)
				}
				if len(next) == 0 { // one at least
					return
				}
				if len(next) == 1 && next[0] == me {
					next = nil
				}
				s.picked.Set(next)
			})
		}
	}, menuOptions(ui.Placement{Side: ui.SideBottom, Align: style.Start}))
}

func (m *mainUI) statsSettings() {
	s := &m.stats
	s.ensure()
	days := []int{30, 90, 180, 365, 0}
	labelsFn := func() []string {
		_ = m.stSig.Get()
		out := make([]string, len(days))
		for i, d := range days {
			if d == 0 {
				out[i] = locales.StatsKeepForever()
			} else {
				out[i] = locales.StatsKeepDays(fmt.Sprint(d))
			}
		}
		return out
	}
	daySel := ui.NewSignal("")
	exLocalSig := ui.NewSignal(false)
	ui.Watch(s.settings.Get, func(open, _ bool) {
		if open {
			st := m.stSig.Peek()
			labels := ui.Untrack(labelsFn)
			daySel.Set(labels[max(0, slices.Index(days, st.Stats.KeepDays))])
			exLocalSig.Set(st.Stats.ExcludeLocal)
		}
	})
	ui.Watch(func() int { return m.settingsRead().Stats.KeepDays }, func(kd, _ int) {
		labels := ui.Untrack(labelsFn)
		daySel.Set(labels[max(0, slices.Index(days, kd))])
	})

	m.modal("stats-settings", s.settings, func() {
		ui.Column().Style(style.Width(420), style.Gap(14)).Children(func() {
			ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
				ui.Icon(icSettings2).Style(style.FontSize(16), style.TextColor(style.Palette.TextMuted))
				ui.Text(locales.StatsSettings).Style(style.FontSize(15), style.FontWeight(650))
			})
			m.field(locales.StatsKeep(), "", "", func() {
				dropdown(daySel, labelsFn).Style(style.Width(160)).OnChange(func() {
					labels := ui.Untrack(labelsFn)
					v := days[max(0, slices.Index(labels, daySel.Peek()))]
					m.st.Stats.KeepDays = v
					m.stSig.Set(m.st)
					m.patch(map[string]any{"stats": map[string]any{"keepDays": v}})
				})
			})
			ui.Row().Style(style.Gap(12), style.Align(style.Center)).Children(func() {
				ui.Text(locales.StatsExcludeLocal).Style(style.FontWeight(550), style.Grow(1))
				ui.Switch(exLocalSig, "").Label(locales.StatsExcludeLocal).OnChange(func() {
					on := exLocalSig.Peek()
					m.st.Stats.ExcludeLocal = on
					m.stSig.Set(m.st)
					m.patch(map[string]any{"stats": map[string]any{"excludeLocal": on}})
				})
			})
			m.field(locales.StatsExclude(), locales.StatsExcludeHint(), "", func() {
				ui.TextArea(s.exclude).Placeholder("example.com\n10.0.0.0/8\nprocess:Steam").Key("exclude").Style(style.Font("ui-monospace"), style.Height(110))
			})
			ui.Row().Style(style.Justify(style.End)).Children(func() {
				m.button("done", locales.CommonDone, nil, "primary").OnClick(func() {
					var list []string
					for _, l := range strings.Split(s.exclude.Peek(), "\n") {
						if l = strings.TrimSpace(l); l != "" {
							list = append(list, l)
						}
					}
					m.patch(map[string]any{"stats": map[string]any{"exclude": list}})
					s.settings.Set(false)
				})
			})
		})
	})
}

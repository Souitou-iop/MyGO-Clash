package app

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mygo-clash/mygo-clash/internal/app/locales"
	"github.com/mygo-clash/mygo-clash/internal/coremgr"
	"github.com/mygo-clash/mygo-clash/internal/tools"
)

// The connectivity page leads with four tiles, each the gist of one check:
// where the traffic leaves, how many sites open, which services work and
// the speed. A press on a tile shows its details below, the sites by
// category.

const (
	ctyExit = iota
	ctySites
	ctyUnlock
	ctySpeed
)

// siteKindOf rates a site's round. A site's test is a whole HTTP request
// through the proxy, so it takes longer than a node's delay test, and the
// node's bounds would call nearly every site slow.
func siteKindOf(d int) delayKind {
	switch {
	case d < 0:
		return delayNone
	case d == 0:
		return delayBad
	case d < 400:
		return delayGood
	case d < 1000:
		return delayOK
	}
	return delayBad
}

func siteColorOf(p *palette, d int) style.Color {
	switch siteKindOf(d) {
	case delayGood:
		return p.Success
	case delayOK:
		return p.Warning
	case delayBad:
		return p.Danger
	}
	return p.Faint
}

func readInts(v any) []int {
	switch x := v.(type) {
	case []int:
		return x
	case func() []int:
		if x != nil {
			return x()
		}
	case *ui.Signal[[]int]:
		if x != nil {
			return x.Get()
		}
	}
	return nil
}

func (m *mainUI) connectivityView() {
	c := ui.Current()
	m.ensure()
	m.ctyInit()
	s, a := m.cty.ensure(), m.a
	runningFn := func() bool { return m.stateRead().Core.Status == coremgr.StatusRunning }

	// Keep lists synced when settings change.
	ui.Watch(m.ctySettingsKey, func(_, _ string) { m.ctyFollow() })

	// Track where checks go out now.
	updateExit := func(key, _ homeKey) {
		if key == s.exitAt || !key.ready || a == nil {
			return
		}
		s.exitAt = key
		win := m.window()
		go func() {
			v, err := (Proxies{a}).View(context.Background())
			if err == nil {
				win.Update(func() {
					s.exit = exitNode(v, key.mode)
					if key.mode == "direct" {
						s.exit = "DIRECT"
					}
					s.bumpExit()
				})
			}
		}()
	}
	c.Post(func() {
		st := m.stateRead()
		cfg := m.settingsRead()
		running := st.Core.Status == coremgr.StatusRunning
		updateExit(homeKey{m.runtime, m.selection, running, cfg.Clash.Mode}, homeKey{})
		m.ctyStart(running)
	})
	ui.Watch(func() homeKey {
		st := m.stateRead()
		cfg := m.settingsRead()
		return homeKey{m.runtimeSig.Get(), m.selectionSig.Get(), st.Core.Status == coremgr.StatusRunning, cfg.Clash.Mode}
	}, updateExit)
	ui.Watch(runningFn, func(running, _ bool) {
		if running {
			m.ctyStart(true)
		}
	})

	busyFn := func() bool {
		_ = s.sitesVer.Get()
		_ = s.roundsVerSig.Get()
		_ = s.unlocksVer.Get()
		_ = s.ipsVer.Get()
		return s.sitesBusy || len(s.checking) > 0 || slices.ContainsFunc(exitViews, func(v string) bool { return s.ips[v] != nil && s.ips[v].loading })
	}
	m.header(locales.NavConnectivity, func() {
		m.button("all", locales.UnlockCheckAll, icPlay, "primary").Disabled(func() bool { return busyFn() || !runningFn() }).OnClick(func() {
			m.loadExitIPs()
			m.testCtySites()
			m.checkUnlock(nil)
		})
	})
	ui.ScrollView().Key("cty").TrackScroll(m.keepScroll("cty")).Style(style.Grow(1), style.Gap(14), style.Padding(4, 22, 22)).Children(func() {
		ui.Show(func() bool { return !runningFn() }, func() {
			m.banner("warning", locales.CommonCoreNotRunning, func() {
				m.button("start", locales.CoreStart, icRotateCw, "").OnClick(func() {
					m.run(locales.CommonFailed(), func() error { return Core{a}.Restart(context.Background()) }, nil)
				})
			})
		})
		m.ctyTiles()
		ui.DynamicOn(s.viewSig.Get, func(view int) {
			dx := float32(16 * s.viewDir)
			if ui.Untrack(func() ui.Direction { return c.Direction() }) == ui.RightToLeft {
				dx = -dx
			}
			detail := ui.Column().Key(fmt.Sprint("detail-", view)).Style(
				style.Gap(10),
				style.Enter(style.X(dx), style.Opacity(0)),
				ui.Animate(&ui.Transition{Position: true, Size: true, Colors: true, Shadow: true, Pose: true, Opacity: true, Animation: ui.Animation{Duration: pageMotion, Ease: easeOut}}),
			)
			detail.Children(func() {
				switch view {
				case ctyExit:
					m.exitDetail(runningFn)
				case ctyUnlock:
					m.unlockDetail(runningFn)
				case ctySpeed:
					m.speedDetail(runningFn)
				default:
					m.sitesDetail(runningFn)
				}
			})
		})
	})
	m.sitesDialog(runningFn)
	m.unlockDialog()
}

// ---- The tiles ----

func (m *mainUI) ctyTiles() {
	s := m.cty.ensure()
	// Four abreast, or two by two when the page is narrow.
	tilesWrap := ui.Column().Key("tiles-wrap")
	wrapSize := tilesWrap.Size()
	colsFn := func() int {
		if w := wrapSize.Get().Width; w > 0 && w < 760 {
			return 2
		}
		return 4
	}
	var tilesFlip *gridFlip[int]
	tile := func(i int, title any, extra func(), body func()) {
		onFn := func() bool { return s.viewSig.Get() == i }
		hot := ui.NewSignal(false)
		bg := ui.AnimateColorTo(func() style.Color {
			p := m.palette()
			switch {
			case onFn():
				return p.AccentSofter
			case hot.Get():
				return p.Surface2
			}
			return p.Card
		}, ui.Animation{Duration: 180 * time.Millisecond})
		t := ui.ButtonBase().Key(i).Style(
			style.Direction(style.Vertical), style.Grow(1), style.Basis(0), style.MinWidth(0), style.Height(150),
			style.Gap(0), style.Padding(16, 16, 14), style.Radius(tileRadius), style.Align(style.Stretch),
			style.Justify(style.Start), style.Overflow(style.Clip), style.Background(bg.Get),
		).Label(readStrFn(title))
		if tilesFlip != nil {
			tilesFlip.attach(i, t)
		}
		t.OnHover(hot.Set)
		pressable(t)
		t.Children(func() {
			ui.Row().Style(style.Gap(8), style.Align(style.Center), style.MinHeight(20)).Children(func() {
				ui.Text(readStrFn(title)).Style(style.FontSize(12), style.FontWeight(600), style.TextColor(func() style.Color {
					p := m.palette()
					if onFn() {
						return p.AccentFg
					}
					return p.TextMuted
				}), style.SingleLine(true), style.Grow(1))
				if extra != nil {
					extra()
				}
			})
			body()
		})
		t.OnClick(func() {
			m.ctySetView(i)
		})
	}
	big := func(value any, of any) {
		ui.Row().Style(style.Gap(4), style.Align(style.Baseline), style.Padding(8, 0, 0)).Children(func() {
			ui.Text(readStrFn(value)).Style(style.FontSize(30), style.FontWeight(700), style.FontFeatures("tnum")).ContentTransition(numRoll)
			if of != nil && of != "" {
				ui.Text(readStrFn(of)).Style(style.FontSize(15), style.FontWeight(600), style.TextColor(style.Palette.TextMuted), style.FontFeatures("tnum"))
			}
		})
	}
	tilesWrap.Children(func() {
		grid := ui.Box().Key("tiles").Style(
			style.Gap(12),
			style.NoShrink(true),
			style.Columns(func() style.TrackList {
				return style.Repeat(colsFn(), style.Fr(1))
			}),
		)
		tilesFlip = newGridFlip[int](tilesWrap, grid, 12)
		grid.Children(func() {
		// Where the traffic leaves.
		tile(ctyExit, locales.ConnectivityIp, func() { m.splitBadge() }, func() {
			ui.DynamicOn(m.ctyIpsVer, func(_ uint64) {
				home, abroad := s.ips["domestic"], s.ips["global"]
				switch {
				case abroad == nil || (abroad.loading && abroad.info == nil):
					ui.Column().Style(style.Padding(12, 0, 0), style.Gap(8)).Children(func() {
						m.skeleton(22).Style(style.Width(120))
						m.skeleton(14).Style(style.Width(150))
					})
				case abroad.info == nil:
					ui.Text(cmp.Or(abroad.err, "—")).Style(style.FontSize(12), style.TextColor(m.cFaint), style.MaxLines(3), style.Padding(12, 0, 0))
				default:
					info := abroad.info
					maskedFn := func() bool { return !m.reveal() }
					ui.Row().Style(style.Gap(10), style.Align(style.Center), style.Padding(12, 0, 0)).Children(func() {
						m.flag(info.CountryCode, maskedFn)
						ui.Text(func() string { return m.ctyMask(cmp.Or(info.Country, "—")) }).ContentTransition(maskRoll(false)).Style(style.FontSize(20), style.FontWeight(700), style.SingleLine(true), style.Shrink(1))
					})
					ui.Text(func() string { return m.ctyMask(info.IP) }).ContentTransition(maskRoll(false)).Style(style.FontSize(12.5), style.Font("ui-monospace"), style.TextColor(m.cText2), style.SingleLine(true), style.Padding(6, 0, 0))
				}
				ui.Spacer()
				if home != nil && home.info != nil {
					maskedFn := func() bool { return !m.reveal() }
					ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
						m.flagMasked(home.info.CountryCode, maskedFn)
						ui.Text(func() string {
							return locales.ConnectivityGroupDomestic() + " " + m.ctyMask(cmp.Or(home.info.ISP, home.info.Country))
						}).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.SingleLine(true), style.Shrink(1))
					})
				}
			})
		})
		// How many sites open, with every round as a cell.
		tile(ctySites, locales.ConnectivitySites, func() { m.siteVerdict() }, func() {
			big(func() string {
				_ = m.ctyRoundsVer()
				_ = m.ctySitesVer()
				d := m.derived()
				if d.done > 0 {
					return fmt.Sprint(d.ok)
				}
				return "—"
			}, func() string {
				_ = m.ctySitesVer()
				return fmt.Sprintf("/%d", len(s.sites))
			})
			ui.Spacer()
			m.siteMosaic()
		})
		// Which services work.
		unlockCountsSnapshot := func() (yes, part, no, checked, total int, busy bool) {
			total = len(s.unlocks)
			busy = len(s.checking) > 0
			for _, u := range s.unlocks {
				r, has := s.results[u.ID]
				if !has || s.checking[u.ID] {
					continue
				}
				checked++
				switch r.Status {
				case "yes":
					yes++
				case "partial":
					part++
				case "no":
					no++
				}
			}
			return
		}
		unlockCounts := func() (yes, part, no, checked, total int, busy bool) {
			_ = m.ctyUnlocksVer()
			return unlockCountsSnapshot()
		}
		tile(ctyUnlock, locales.ConnectivityUnlock, func() {
			ui.DynamicOn(m.ctyUnlocksVer, func(_ uint64) {
				_, part, no, _, _, busy := unlockCountsSnapshot()
				if busy {
					ui.Spinner()
					return
				}
				if no > 0 {
					ui.Textf("✕ %d", no).Style(style.FontSize(12), style.FontWeight(600), style.TextColor(style.Palette.Danger))
				}
				if part > 0 {
					ui.Textf("◐ %d", part).Style(style.FontSize(12), style.FontWeight(600), style.TextColor(style.Palette.Warning))
				}
			})
		}, func() {
			big(func() string {
				yes, part, _, checked, _, _ := unlockCounts()
				if checked > 0 {
					return fmt.Sprint(yes + part)
				}
				return "—"
			}, func() string {
				_, _, _, _, total, _ := unlockCounts()
				return fmt.Sprintf("/%d", total)
			})
			ui.Spacer()
			// The logos share the tile's width, 16 to 20 points each; those
			// that do not fit are counted at the end.
			row := ui.Row().Key("logos").Style(style.Gap(6), style.Align(style.Center))
			rowSize := row.Size()
			row.Children(func() {
				ui.Dynamic(func() {
					_ = m.ctyUnlocksVer()
					w := rowSize.Get().Width
					size, shown := float32(20), len(s.unlocks)
					if n := float32(len(s.unlocks)); w > 0 && n > 0 {
						size = min(20, max(16, (w-6*(n-1))/n))
						if fit := int((w + 6) / (size + 6)); fit < len(s.unlocks) {
							shown = max(1, fit-1)
						}
					}
					for i, u := range s.unlocks {
						u := u
						if i == shown {
							ui.Textf("+%d", len(s.unlocks)-shown).Key("more").Style(style.FontSize(11.5), style.FontWeight(600), style.TextColor(style.Palette.TextMuted), style.FontFeatures("tnum"), style.SingleLine(true))
							break
						}
						stateFn := func() string {
							_ = m.ctyUnlocksVer()
							if s.checking[u.ID] {
								return "checking"
							}
							if r, has := s.results[u.ID]; has {
								return r.Status
							}
							return "pending"
						}
						box := ui.Box().Key(u.ID).Style(style.Width(size), style.Height(size), style.NoShrink(true)).Tooltip(func() string {
							return u.Name + " · " + m.T("unlock."+stateFn())
						})
						box.Children(func() {
							ui.Box().Style(style.Width(size), style.Height(size), style.Opacity(func() float32 {
								st := stateFn()
								if st == "no" || st == "failed" {
									return 0.35
								}
								return 1
							})).Children(func() { m.logo(cmp.Or(u.Site, u.ID), u.Name, size) })
							dotCol := ui.AnimateColorTo(func() style.Color {
								p := m.palette()
								switch stateFn() {
								case "yes":
									return p.Success
								case "partial":
									return p.Warning
								case "no":
									return p.Danger
								}
								return p.BorderStrong
							}, ui.Animation{Duration: 200 * time.Millisecond})
							pulse := pulseWhen(func() bool { return stateFn() == "checking" })
							ui.Box().Style(
								style.Position(style.Absolute), style.Right(-2), style.Bottom(-2), style.Width(8), style.Height(8),
								style.Radius(4), style.BorderWidth(2), style.BorderColor(m.cCard),
								style.Background(dotCol.Get),
								style.Opacity(func() float32 {
									if stateFn() == "checking" {
										return 1 - 0.55*pulse.Get()
									}
									return 1
								}),
							)
						})
					}
				})
			})
		})
		// The speed, from the last test.
		tile(ctySpeed, locales.SpeedTitle, func() {
			ui.Show(func() bool {
				_ = m.ctySpeedVer()
				return s.speedBusy
			}, func() {
				ui.Spinner()
			})
		}, func() {
			vals := func() (down, up, lat string) {
				_ = m.ctySpeedVer()
				down, up, lat = "—", "—", "—"
				if r := s.speed; r != nil && r.Error == "" {
					if r.Download > 0 {
						down = mbps(r.Download)
					}
					if r.Upload > 0 {
						up = mbps(r.Upload)
					}
					if r.Latency > 0 {
						lat = fmt.Sprintf("%.0f", r.Latency)
					}
				}
				return
			}
			big(func() string { d, _, _ := vals(); return d }, "Mbps")
			ui.Spacer()
			ui.Row().Style(style.Gap(14), style.Align(style.Center)).Children(func() {
				ui.Row().Style(style.Gap(3), style.Align(style.Center)).Children(func() {
					ui.Icon(icArrowUp).Style(style.FontSize(12), style.TextColor(m.cAccent2))
					ui.Text(func() string { _, u, _ := vals(); return u }).Style(style.FontSize(12.5), style.FontWeight(600), style.TextColor(m.cText2), style.FontFeatures("tnum")).ContentTransition(numRoll)
				})
				ui.Text(func() string { _, _, l := vals(); return l + " ms" }).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted), style.FontFeatures("tnum")).ContentTransition(numRoll)
			})
		})
		})
	})
	type tilesSnap struct {
		ready bool
		cols  int
	}
	ui.Watch(func() tilesSnap {
		return tilesSnap{ready: wrapSize.Get().Width > 0, cols: colsFn()}
	}, func(cur, prev tilesSnap) {
		if !prev.ready || !cur.ready {
			return
		}
		tilesFlip.glideUniform([]int{ctyExit, ctySites, ctyUnlock, ctySpeed}, cur.cols)
	})
}

func loopWhen(period time.Duration, ease ui.Easing, opts ui.KeyframeOptions, active func() bool) *ui.Animated {
	c := ui.Current()
	anim := ui.NewAnimated(0, ui.Animation{})
	frames := []ui.Keyframe{{Value: 0}, {At: max(period, time.Millisecond), Value: 1, Ease: ease}}
	alive := true
	ui.OnCleanup(func() { alive = false })
	c.Post(func() {
		if alive && ui.Untrack(active) {
			anim.Play(frames, opts)
		}
	})
	ui.Watch(active, func(on, _ bool) {
		if on {
			anim.Play(frames, opts)
		} else {
			anim.Jump(0)
		}
	})
	return anim
}

func pulseWhen(active func() bool) *ui.Animated {
	return loopWhen(time.Second, ui.Bounce(ui.EaseInOut), ui.KeyframeOptions{Repeat: ui.RepeatForever, NonMotion: true}, active)
}

func spinWhen(active func() bool) *ui.Animated {
	return loopWhen(time.Second, ui.Linear, ui.KeyframeOptions{Repeat: ui.RepeatForever}, active)
}

func (m *mainUI) ctyMask(v string) string {
	if m.reveal() || v == "" || v == "—" {
		return v
	}
	return strings.Repeat("•", min(12, max(4, len([]rune(v)))))
}

// splitBadge says whether sites at home and abroad see different
// addresses: whether the rules split them.
func (m *mainUI) splitBadge() {
	s := m.cty.ensure()
	ui.DynamicOn(m.ctyIpsVer, func(_ uint64) {
		home, abroad := s.ips["domestic"], s.ips["global"]
		if home == nil || abroad == nil || home.info == nil || abroad.info == nil {
			return
		}
		if home.info.IP != abroad.info.IP {
			m.badge(locales.ConnectivitySplit, "success")
		} else {
			m.badge(locales.ConnectivityNotSplit, "")
		}
	})
}

// siteVerdict reads the results like MyIP does: whether sites at home and
// abroad open.
func (m *mainUI) siteVerdict() {
	ui.DynamicOn(m.ctyRoundsVer, func(_ uint64) {
		if d := m.derived(); d.verdictKey != "" {
			key, tone := d.verdictKey, d.verdictTone
			m.badge(func() string { return m.T("connectivity.verdict." + key) }, tone)
		}
	})
}

// siteMosaic is every site's every round as a small cell, lit as the
// round lands, as the bars of the sites below are; with more sites than
// would fit so, every site is one cell, lit as its first round lands, in
// the color of its best.
func (m *mainUI) siteMosaic() {
	s := m.cty.ensure()
	const height = 56
	layoutFor := func(w float32, n int) (cell, gap float32, perRow int, rounds bool) {
		if w <= 0 {
			w = 200
		}
		fits := func(cells, tall int, c, g float32) (int, bool) {
			pr := max(1, int((w+g)/(c+g)))
			rows := (cells + pr - 1) / pr
			return pr, float32(rows)*(float32(tall)*c+float32(tall-1)*g)+float32(rows-1)*g*2 <= height
		}
		// Rounds when they fit at a readable size, else a cell a site.
		for _, size := range []float32{7, 6, 5, 4} {
			g := max(1, size/3.5)
			if pr, ok := fits(n, siteRounds, size, g*1.5); ok {
				return size, g, pr, true
			}
		}
		for _, size := range []float32{7, 6, 5, 4, 3, 2} {
			g := max(1, size/3.5)
			pr, ok := fits(n, 1, size, g)
			if ok || size == 2 {
				return size, g, pr, false
			}
		}
		return 2, 1, 1, false
	}
	tipAt := func(x, y, w float32) string {
		n := len(s.sites)
		if n == 0 {
			return ""
		}
		cell, gap, perRow, rounds := layoutFor(w, n)
		if rounds {
			colW := (w - float32(perRow-1)*gap*1.5) / float32(perRow)
			rowH := float32(siteRounds)*cell + float32(siteRounds-1)*gap + gap*1.5
			col, row := int(x/(colW+gap*1.5)), int(y/rowH)
			if i := row*perRow + col; col < perRow && i >= 0 && i < n {
				return s.sites[i].Name
			}
			return ""
		}
		colW := (w - float32(perRow-1)*gap) / float32(perRow)
		col, row := int(x/(colW+gap)), int(y/(cell+gap))
		if i := row*perRow + col; col < perRow && i >= 0 && i < n {
			return s.sites[i].Name
		}
		return ""
	}
	wrap := ui.Box().Key("mosaic").Style(style.Height(height), style.Overflow(style.Clip))
	tip := ui.NewSignal("")
	wrap.Tooltip(tip)
	wrap.OnHover(func(in bool) {
		if !in {
			tip.Set("")
		}
	})
	wrap.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerMove || ev.Kind == ui.PointerPress {
			tip.Set(tipAt(ev.X, ev.Y, wrap.LayoutBounds().W))
		}
	})
	ui.Effect(func() {
		_ = m.ctyRoundsVer()
		_ = m.ctySitesVer()
		wrap.Repaint()
	})
	wrap.Draw(func(pt *ui.Painter, r ui.Rect) {
		n := len(s.sites)
		if n == 0 {
			return
		}
		p := m.palette()
		cell, gap, perRow, rounds := layoutFor(r.W, n)
		now := pt.Now()
		moving := false
		// A cell fills with its color and pops in as its round lands, and a
		// cell waiting for one pulses while the sites are tested.
		paint := func(x, y float32, from, col style.Color, at time.Time, wait bool) {
			size, c := cell, col
			switch {
			case !at.IsZero():
				t := now.Sub(at)
				if t < 360*time.Millisecond {
					moving = true
					size = cell * easeBack(float32(t)/float32(360*time.Millisecond))
				}
				if t < 160*time.Millisecond {
					c = from.Mix(col, float32(t)/float32(160*time.Millisecond))
				}
			case wait:
				moving = true
				phase := float32(now.UnixNano()%int64(time.Second)) / float32(time.Second)
				k := ui.Bounce(ui.EaseInOut)(phase)
				if rounds {
					c = col.Alpha(1 - 0.55*k)
				} else {
					c = col.Alpha(1 - 0.4*k)
				}
			}
			off := (cell - size) / 2
			pt.Fill(ui.Rect{X: r.X + x + off, Y: r.Y + y + off, W: size, H: size}, c, max(0.5, size/3.5))
		}
		if !rounds {
			colW := (r.W - float32(perRow-1)*gap) / float32(perRow)
			for i, st := range s.sites {
				x, y := float32(i%perRow)*(colW+gap), float32(i/perRow)*(cell+gap)
				rs := s.rounds[st.ID]
				col, wait := p.Surface3, false
				switch best := bestRound(rs); {
				case best > 0:
					col = siteColorOf(p, best)
				case best == 0:
					col = p.Danger.Alpha(0.45)
				default:
					wait = s.sitesBusy
				}
				var at time.Time
				if len(rs) > 0 {
					if l := s.landed[st.ID]; l != nil {
						at = l[0]
					}
				}
				paint(x, y, p.Surface3, col, at, wait)
			}
		} else {
			colW := (r.W - float32(perRow-1)*gap*1.5) / float32(perRow)
			rowH := float32(siteRounds)*cell + float32(siteRounds-1)*gap + gap*1.5
			for i, st := range s.sites {
				x, y0 := float32(i%perRow)*(colW+gap*1.5), float32(i/perRow)*rowH
				rs := s.rounds[st.ID]
				l := s.landed[st.ID]
				for k := range siteRounds {
					col, from, wait := p.Surface3, p.Surface3, false
					switch {
					case k < len(rs) && rs[k] > 0:
						col = siteColorOf(p, rs[k])
					case k < len(rs):
						col = p.Danger.Alpha(0.45)
					case s.sitesBusy && k == len(rs):
						col, from, wait = p.BorderStrong, p.BorderStrong, true
					}
					var at time.Time
					if k < len(rs) && l != nil {
						at = l[k]
					}
					paint(x, y0+float32(k)*(cell+gap), from, col, at, wait)
				}
			}
		}
		if moving {
			pt.AnimationFrame()
		}
	})
}

// ---- Sites ----

// siteBars are a site's rounds as bars, on one scale for every site: a
// bar grows from its floor as its round lands and sinks back as the sites
// are tested again.
func (m *mainUI) siteBars(r any, slowest any, h float32) []ui.Element {
	s := m.cty.ensure()
	roundsFn := func() []int {
		_ = m.ctyRoundsVer()
		return readInts(r)
	}
	slowFn := func() int {
		_ = m.ctyRoundsVer()
		return max(1, readInt(slowest))
	}
	bars := make([]ui.Element, 0, siteRounds)
	ui.Row().Style(style.Height(h), style.Gap(4), style.Align(style.End)).Children(func() {
		for k := range siteRounds {
			k := k
			barState := func() (target float32, col style.Color, landed, waiting bool, tip string) {
				p := m.palette()
				rs := roundsFn()
				slow := slowFn()
				target = 30
				col = p.Surface2
				if !p.Dark {
					col = p.Surface3
				}
				switch {
				case k < len(rs) && rs[k] > 0:
					target = float32(30 + 70*math.Sqrt(float64(rs[k])/float64(slow)))
					col = siteColorOf(p, rs[k])
					landed = true
					tip = locales.ConnectivityRound(fmt.Sprint(k+1), fmt.Sprintf("%d ms", rs[k]))
				case k < len(rs):
					col = p.Danger.Alpha(0.45)
					landed = true
					tip = locales.ConnectivityRound(fmt.Sprint(k+1), locales.ConnectivityUnreachable())
				case s.sitesBusy && k == len(rs):
					col = p.BorderStrong
					waiting = true
				}
				return
			}
			ht := ui.AnimateTo(func() float32 { t, _, _, _, _ := barState(); return t }, ui.Animation{Duration: 250 * time.Millisecond, Ease: ui.CubicBezier(0.25, 0.1, 0.25, 1)})
			bg := ui.AnimateColorTo(func() style.Color { _, col, _, _, _ := barState(); return col }, ui.Animation{Duration: 160 * time.Millisecond})
			grow := ui.NewAnimated(1, ui.Animation{})
			ui.Watch(func() uint64 {
				_, _, landed, _, _ := barState()
				if !landed {
					return 0
				}
				return s.sitesRun<<8 | uint64(k+1)
			}, func(run, _ uint64) {
				if run != 0 {
					grow.Jump(0)
					grow.Play([]ui.Keyframe{{Value: 0}, {At: 360 * time.Millisecond, Value: 1, Ease: easeBack}})
				} else {
					grow.Jump(1)
				}
			})
			pulse := pulseWhen(func() bool { _, _, _, waiting, _ := barState(); return waiting })
			hot := ui.NewSignal(false)
			bar := ui.Box().Key(k).Style(
				style.Grow(1), style.Basis(0), style.Radius(3), style.Origin(0.5, 1),
				style.Height(func() style.Length { return style.Percent(ht.Get()) }),
				style.ScaleY(grow.Get),
				style.Background(bg.Get),
				style.Opacity(func() float32 {
					_, _, _, waiting, _ := barState()
					if waiting {
						return 1 - 0.55*pulse.Get()
					}
					return 1
				}),
			)
			bar.OnHover(hot.Set)
			bar.Tooltip(func() string {
				if !hot.Get() {
					return ""
				}
				_, _, _, _, tip := barState()
				return tip
			})
			bars = append(bars, bar)
		}
	})
	return bars
}

// siteDelay is a site's fastest round, in the site's colors.
func (m *mainUI) siteDelay(r any) {
	s := m.cty.ensure()
	roundsFn := func() []int {
		_ = m.ctyRoundsVer()
		return readInts(r)
	}
	bestFn := func() int { return bestRound(roundsFn()) }
	stateFn := func() string {
		best := bestFn()
		switch {
		case s.sitesBusy && best < 0:
			return "busy"
		case best == 0:
			return "bad"
		case best > 0:
			return "ok"
		}
		return "none"
	}
	ui.DynamicOn(stateFn, func(st string) {
		switch st {
		case "busy":
			ui.Spinner()
		case "bad":
			ui.Text(locales.ConnectivityUnreachable).Style(style.FontSize(12), style.TextColor(style.Palette.Danger), style.SingleLine(true), style.NoShrink(true))
		case "ok":
			ui.Text(func() string { return fmt.Sprintf("%d ms", bestFn()) }).Style(
				style.FontSize(12), style.FontWeight(600),
				style.TextColor(func() style.Color { return siteColorOf(m.palette(), bestFn()) }),
				style.FontFeatures("tnum"), style.SingleLine(true), style.NoShrink(true),
			).ContentTransition(numRoll)
		default:
			ui.Text("—").Style(style.FontSize(12), style.TextColor(m.cFaint))
		}
	})
}

func (m *mainUI) catLabel(cat string) string {
	switch cat {
	case tools.CategoryGeneral:
		return locales.ConnectivityCatGeneral()
	case tools.CategoryDomestic:
		return locales.ConnectivityGroupDomestic()
	case tools.CategoryOther:
		return locales.ConnectivityCatOther()
	case tools.CategoryRegion:
		return locales.ConnectivityCatRegion()
	}
	return m.T("connectivity.cat." + cat)
}

// siteTally is how the sites of a category stand: how many, how many
// would not open, and how many wait for their rounds.
type siteTally struct{ n, failed, pending int }

// siteTallies are what the sites stand at, as the page shows it: the tally
// of each category, of each country group, and of 常用; the slowest round
// of any site, which the bars are scaled by; and the median of the best
// rounds.
type siteTallies struct {
	byCat, byRegion map[string]*siteTally
	favorite        *siteTally
	slowest, median int
	// done sites have a round, ok of them one that opened.
	done, ok int
}

// tallySites walks the sites once. It is a frame's cost for every site the
// page has, so it does no more than count; derived keeps what it finds
// until the sites or their rounds change.
func (m *mainUI) tallySites() siteTallies {
	s := &m.cty
	tl := siteTallies{byCat: map[string]*siteTally{}, byRegion: map[string]*siteTally{}, favorite: &siteTally{}, slowest: 1}
	favorites := favoriteSet(s.favoriteOrder)
	var times []int
	for _, st := range s.sites {
		r := s.rounds[st.ID]
		best := bestRound(r)
		count := func(m map[string]*siteTally, key string) {
			t := m[key]
			if t == nil {
				t = &siteTally{}
				m[key] = t
			}
			t.n++
			if best == 0 {
				t.failed++
			}
			if s.sitesBusy && len(r) < siteRounds {
				t.pending++
			}
		}
		count(tl.byCat, tools.SiteCategory(st))
		if favorites[st.ID] {
			tl.favorite.n++
			if best == 0 {
				tl.favorite.failed++
			}
			if s.sitesBusy && len(r) < siteRounds {
				tl.favorite.pending++
			}
		}
		if reg := tools.SiteRegion(st); reg != "" {
			count(tl.byRegion, reg)
		}
		for _, d := range r {
			tl.slowest = max(tl.slowest, d)
		}
		if len(r) > 0 {
			tl.done++
		}
		if best > 0 {
			tl.ok++
			times = append(times, best)
		}
	}
	if len(times) > 0 {
		slices.Sort(times)
		tl.median = times[len(times)/2]
	}
	return tl
}

// ctyDerived is what the page works out of the sites and their rounds:
// their tallies, the categories they are in, and whether sites at home and
// abroad open.
type ctyDerived struct {
	siteTallies
	cats        []string
	verdictKey  string // "" while there is none
	verdictTone string
}

// derivedKey is what ctyDerived was made of.
type derivedKey struct {
	first *tools.Site // the sites, which are made anew whenever they change
	n     int
	busy  bool
	ver   uint64 // s.roundsVer: the rounds landed
	fav   string
}

// derived is the page's numbers for the sites as they are now, worked out
// once for as long as the sites, the favorites and the rounds are as they
// were: a walk of every site, which every frame of a page whose sites are
// being tested would make again.
func (m *mainUI) derived() *ctyDerived {
	s := &m.cty
	k := derivedKey{n: len(s.sites), busy: s.sitesBusy, ver: s.roundsVer, fav: strings.Join(s.favoriteOrder, ",")}
	if len(s.sites) > 0 {
		k.first = &s.sites[0]
	}
	if s.derived != nil && s.derivedKey == k {
		return s.derived
	}
	d := &ctyDerived{siteTallies: m.tallySites(), cats: tools.SiteCategories(s.sites)}
	d.verdictKey, d.verdictTone = m.siteVerdictOf()
	s.derived, s.derivedKey = d, k
	return d
}

// siteVerdictOf says whether the sites at home and abroad open, as MyIP
// does; "" for the key when it cannot yet.
func (m *mainUI) siteVerdictOf() (key, tone string) {
	s := &m.cty
	opens := func(group string) (bool, bool) {
		// The sites of a country's own and the user's say little about
		// whether sites abroad open: the verdict leaves them out.
		of, ok := 0, 0
		for _, st := range s.sites {
			if cat := tools.SiteCategory(st); cmp.Or(st.Group, "global") == group && cat != tools.CategoryRegion && cat != tools.CategoryOther {
				of++
				if len(s.rounds[st.ID]) == 0 {
					return false, false
				}
				if bestRound(s.rounds[st.ID]) > 0 {
					ok++
				}
			}
		}
		if of == 0 {
			return false, false
		}
		return ok*2 >= of, true
	}
	home, k1 := opens("domestic")
	abroad, k2 := opens("global")
	if !k1 || !k2 {
		return "", ""
	}
	switch {
	case home && abroad:
		return "ok", "success"
	case home:
		return "noGlobal", "danger"
	case abroad:
		return "noDomestic", "warning"
	}
	return "none", "danger"
}

// sitesDetail shows the sites of one category at a time, the categories in
// a column beside them, however many there are, each saying how many sites
// it has and marking one with a site that would not open; the country
// groups fold out under their category as it is chosen.
func (m *mainUI) sitesDetail(running any) {
	c := ui.Current()
	s := m.cty.ensure()
	runningFn := func() bool { return readBool(running) }

	// Keep lists synced when settings change (when opened from home sheet too).
	ui.Watch(m.ctySettingsKey, func(_, _ string) { m.ctyFollow() })

	// Normalize category & region when sites/order change.
	validCat := func() string {
		d := m.derived()
		cats := append([]string{tools.CategoryGeneral}, d.cats...)
		cur := s.catSig.Get()
		if slices.Contains(cats, cur) {
			return cur
		}
		return cats[0]
	}
	validRegion := func() string {
		cur := s.regionSig.Get()
		if slices.Contains(s.regionOrder, cur) || len(s.regionOrder) == 0 {
			return cur
		}
		return s.regionOrder[0]
	}
	c.Post(func() {
		d := m.derived()
		cats := append([]string{tools.CategoryGeneral}, d.cats...)
		if !slices.Contains(cats, s.cat) {
			s.cat = cats[0]
			s.catSig.Set(s.cat)
		}
		if !slices.Contains(s.regionOrder, s.region) && len(s.regionOrder) > 0 {
			s.region = s.regionOrder[0]
			s.regionSig.Set(s.region)
		}
	})
	ui.Watch(func() [2]string {
		_ = s.sitesVer.Get()
		_ = s.regionVer.Get()
		return [2]string{validCat(), validRegion()}
	}, func(pair, _ [2]string) {
		if pair[0] != "" && s.cat != pair[0] {
			s.cat = pair[0]
			s.catSig.Set(pair[0])
		}
		if pair[1] != "" && s.region != pair[1] {
			s.region = pair[1]
			s.regionSig.Set(pair[1])
		}
	})

	pick := func(cat, region string) {
		if cat == s.cat && (cat != tools.CategoryRegion || region == s.region) {
			return
		}
		s.cat = cat
		s.regionOpen = cat == tools.CategoryRegion
		if region != "" {
			s.region = region
		}
		s.catSig.Set(s.cat)
		s.regionOpenSig.Set(s.regionOpen)
		s.regionSig.Set(s.region)
		if s.queue != nil {
			s.queue.prefer(s.cat, s.region)
		}
	}
	inRegionFn := func() bool { return s.catSig.Get() == tools.CategoryRegion }
	regionExpandedFn := func() bool { return inRegionFn() && s.regionOpenSig.Get() }

	derivedFn := func() *ctyDerived {
		_ = s.roundsVerSig.Get()
		_ = s.sitesVer.Get()
		return m.derived()
	}

	ui.Row().Key("sites").Style(style.Gap(14), style.Align(style.Start)).Children(func() {
		rail := ui.Column().Key("rail").Style(style.Width(188), style.NoShrink(true), style.Padding(6), style.Gap(2), style.Radius(tileRadius), style.Background(m.cCard))
		thumb := segThumb{rail.ID()}
		item := func(key, label any, tallyFn func() *siteTally, onFn, litFn func() bool, indent float32, lead func(), click func()) {
			hot := ui.NewSignal(false)
			b := ui.ButtonBase().Key(key).Style(
				style.Direction(style.Horizontal), style.Height(34), style.PaddingStart(10+indent), style.PaddingEnd(10),
				style.Gap(8), style.Radius(9), style.Align(style.Center), hoverFade,
				style.Background(func() style.Color {
					if !onFn() && hot.Get() {
						return m.cSurface2()
					}
					return style.Color{}
				}),
			).Label(readStrFn(label))
			b.OnHover(hot.Set)
			b.Children(func() {
				// The soft fill slides from the item chosen before.
				ui.Show(onFn, func() {
					ui.Box().Key("thumb").Style(
						style.Position(style.Absolute), style.Left(0), style.Top(0), style.Right(0), style.Bottom(0),
						style.Radius(9), style.Background(m.cAccentSoft),
						ui.Animate(&ui.Transition{Animation: segSlide, Position: true, Size: true, Colors: true, Shadow: true, Match: thumb}),
					)
				})
				if lead != nil {
					lead()
				}
				fg := ui.AnimateColorTo(func() style.Color {
					p := m.palette()
					if onFn() || (litFn != nil && litFn()) {
						return p.AccentFg
					}
					return p.Text2
				}, ui.Animation{Duration: 200 * time.Millisecond})
				ui.Text(readStrFn(label)).Style(style.FontSize(13), style.FontWeight(560), style.TextColor(fg.Get), style.SingleLine(true), style.Grow(1), style.Basis(0), style.ZIndex(1))
				if tallyFn != nil {
					stateFn := func() string {
						t := tallyFn()
						if t == nil {
							return ""
						}
						if t.failed > 0 {
							return "failed"
						}
						if t.pending > 0 {
							return "pending"
						}
						return ""
					}
					pulse := pulseWhen(func() bool { return stateFn() == "pending" })
					ui.DynamicOn(stateFn, func(st string) {
						switch st {
						case "failed":
							ui.Box().Key("dot").Style(style.Width(6), style.Height(6), style.Radius(3), style.Background(style.Palette.Danger), style.ZIndex(1), checkIn).Tooltip(locales.ConnectivityUnreachable)
						case "pending":
							ui.Box().Key("wait").Style(
								style.Width(6), style.Height(6), style.Radius(3), style.Background(m.cBorderStrong), style.ZIndex(1),
								style.Opacity(func() float32 { return 1 - 0.55*pulse.Get() }),
							)
						}
					})
					ui.Text(func() string {
						if t := tallyFn(); t != nil {
							return fmt.Sprint(t.n)
						}
						return "0"
					}).Style(style.FontSize(11.5), style.TextColor(m.cFaint), style.FontFeatures("tnum"), style.ZIndex(1)).ContentTransition(numRoll)
				}
			})
			b.OnClick(func() {
				click()
			})
		}
		regionToggle := func() {
			if s.cat != tools.CategoryRegion {
				s.cat, s.regionOpen = tools.CategoryRegion, true
			} else {
				s.regionOpen = !s.regionOpen
			}
			s.catSig.Set(s.cat)
			s.regionOpenSig.Set(s.regionOpen)
			if s.queue != nil {
				s.queue.prefer(s.cat, s.region)
			}
		}
		// The countries' rows stand in slots, each gliding to its own on a
		// spring. A row dragged (as soon as it moves, or once held) lifts
		// and follows the pointer, the rows it passes making way for it, a
		// slot up or down, with a little bounce; let go, it springs into the
		// slot it is over, as fast as it was thrown, and the order is kept.
		liftedFn := func() bool { return s.regionPressSig.Get() != "" && s.regionLiftSig.Get() }
		regionTo := func() int {
			n := len(s.regionOrder)
			return max(0, min(n-1, s.regionFromSig.Get()+int(math.Round(float64(s.regionDragYSig.Get()/regionPitch)))))
		}
		regionItem := func(reg string) {
			code := tools.RegionCode(reg)
			idxFn := func() int {
				_ = s.regionVer.Get()
				return slices.Index(s.regionOrder, reg)
			}
			mineFn := func() bool { return s.regionPressSig.Get() == reg }
			draggedFn := func() bool { return mineFn() && s.regionLiftSig.Get() }
			hot := ui.NewSignal(false)
			yAnim := ui.NewAnimated(float32(max(0, ui.Untrack(idxFn)))*regionPitch, ui.Animation{Spring: regionMakeWay})
			targetY := func() (float32, bool, bool) {
				idx := idxFn()
				if idx < 0 {
					return 0, false, false
				}
				n := len(s.regionOrder)
				dragged := draggedFn()
				lifted := liftedFn()
				if dragged {
					lo, hi := -float32(idx)*regionPitch, float32(n-1-idx)*regionPitch
					return float32(idx)*regionPitch + rubberBand(s.regionDragYSig.Get(), lo, hi), true, false
				}
				slot := idx
				if lifted && !mineFn() {
					from, to := s.regionFromSig.Get(), regionTo()
					switch {
					case from < idx && idx <= to:
						slot--
					case to <= idx && idx < from:
						slot++
					}
				}
				return float32(slot) * regionPitch, false, true
			}
			type yState struct {
				y      float32
				jump   bool
				settle bool
			}
			ui.Watch(func() yState {
				y, jump, _ := targetY()
				return yState{y: y, jump: jump}
			}, func(st, _ yState) {
				if st.jump {
					yAnim.Jump(st.y)
				} else {
					yAnim.Animate(st.y, ui.Animation{Spring: regionMakeWay})
				}
			})
			upAnim := ui.Spring(func() float32 { return b2f(draggedFn()) }, regionLiftSpring)
			squashAnim := ui.Spring(func() float32 {
				_ = yAnim.Get()
				return min(abs32(yAnim.Velocity())/6000, 0.05)
			}, regionLiftSpring)

			cursorFn := func() style.CursorShape {
				if draggedFn() {
					return style.CursorGrabbing
				}
				return style.CursorGrab
			}
			row := ui.ButtonBase().Key("r-"+reg).Style(
				style.Direction(style.Horizontal), style.Position(style.Absolute), style.Left(0), style.Right(0),
				style.Height(regionRowH), style.PaddingStart(10), style.PaddingEnd(10), style.Gap(8), style.Radius(9),
				style.Align(style.Center), hoverFade,
				style.Top(yAnim.Get),
				style.ScaleX(func() float32 { return 1 + 0.025*upAnim.Get() - squashAnim.Get()*0.5 }),
				style.ScaleY(func() float32 { return 1 + 0.025*upAnim.Get() + squashAnim.Get() }),
				style.ZIndex(func() int {
					if upAnim.Get() > 0.001 || squashAnim.Get() > 0.001 {
						return 10
					}
					return 0
				}),
				style.Shadow(func() style.BoxShadow {
					up := upAnim.Get()
					if up <= 0.001 && squashAnim.Get() <= 0.001 {
						return style.BoxShadow{}
					}
					return style.BoxShadow{X: 0, Y: 4 * up, Blur: 14 * up, Color: style.RGBA(0, 0, 0, 0.22*up)}
				}),
				style.Cursor(cursorFn),
				style.Background(func() style.Color {
					switch {
					case draggedFn():
						return m.cSurface3()
					case s.regionOpenSig.Get() && s.regionSig.Get() == reg:
						return m.cAccentSoft()
					case !liftedFn() && hot.Get():
						return m.cSurface2()
					}
					return style.Color{}
				}),
			).Label(m.countryName(code))
			row.OnHover(hot.Set)
			row.OnPointer(func(ev ui.PointerEvent) {
				switch ev.Kind {
				case ui.PointerPress:
					if ev.Button != 0 {
						return
					}
					if s.regionHoldStop != nil {
						s.regionHoldStop()
						s.regionHoldStop = nil
					}
					idx := slices.Index(s.regionOrder, reg)
					s.regionAnchorY = ev.Window.Y
					s.regionDragDone = false
					s.regionPress = reg
					s.regionFrom = idx
					s.regionDragY = 0
					s.regionLift = false
					s.regionPressSig.Set(reg)
					s.regionFromSig.Set(idx)
					s.regionDragYSig.Set(0)
					s.regionLiftSig.Set(false)
					s.regionHoldStop = c.After(regionHold, func() {
						if s.regionPressSig.Peek() == reg && !s.regionLiftSig.Peek() {
							s.regionLift = true
							s.regionLiftSig.Set(true)
						}
					})
				case ui.PointerMove:
					if s.regionPressSig.Peek() != reg {
						return
					}
					dy := ev.Window.Y - s.regionAnchorY
					s.regionDragY = dy
					s.regionDragYSig.Set(dy)
					if !s.regionLiftSig.Peek() && abs32(dy) >= 4 {
						if s.regionHoldStop != nil {
							s.regionHoldStop()
							s.regionHoldStop = nil
						}
						s.regionLift = true
						s.regionLiftSig.Set(true)
					}
				case ui.PointerRelease, ui.PointerCancel:
					if s.regionHoldStop != nil {
						s.regionHoldStop()
						s.regionHoldStop = nil
					}
					if s.regionPressSig.Peek() == reg {
						dragged := s.regionLiftSig.Peek()
						from := s.regionFromSig.Peek()
						dragY := s.regionDragYSig.Peek()
						n := len(s.regionOrder)
						to := max(0, min(n-1, from+int(math.Round(float64(dragY/regionPitch)))))
						s.regionPress, s.regionLift, s.regionDragY = "", false, 0
						s.regionPressSig.Set("")
						s.regionLiftSig.Set(false)
						s.regionDragYSig.Set(0)
						if dragged {
							s.regionDragDone = true
							m.moveRegion(from, to)
						}
					}
				}
			})
			row.Children(func() {
				ui.Icon(icGripVertical).Style(style.FontSize(11), style.TextColor(m.cFaint), style.Cursor(cursorFn), style.NoShrink(true))
				m.flagSmall(code)
				ui.Text(m.countryName(code)).Style(style.FontSize(13), style.FontWeight(560), style.SingleLine(true), style.Grow(1), style.Basis(0), style.ZIndex(1))
				ui.Text(func() string {
					if t := derivedFn().byRegion[reg]; t != nil {
						return fmt.Sprint(t.n)
					}
					return "0"
				}).Style(style.FontSize(11.5), style.TextColor(m.cFaint), style.FontFeatures("tnum"), style.ZIndex(1))
			})
			row.OnClick(func() {
				if s.regionDragDone {
					s.regionDragDone = false
					return
				}
				pick(tools.CategoryRegion, reg)
			})
		}

		rail.Children(func() {
			catsKey := func() string {
				_ = s.sitesVer.Get()
				return strings.Join(tools.SiteCategories(s.sites), "|")
			}
			ui.DynamicOn(catsKey, func(_ string) {
				cats := append([]string{tools.CategoryGeneral}, tools.SiteCategories(s.sites)...)
				for _, cat := range cats {
					cat := cat
					if cat != tools.CategoryRegion {
						tFn := func() *siteTally {
							d := derivedFn()
							if cat == tools.CategoryGeneral {
								return d.favorite
							}
							return d.byCat[cat]
						}
						item(cat, m.catLabel(cat), tFn, func() bool { return s.catSig.Get() == cat }, nil, 0, nil, func() { pick(cat, "") })
						continue
					}
					item(cat, m.catLabel(cat), func() *siteTally { return derivedFn().byCat[cat] }, inRegionFn, regionExpandedFn, 0, func() {
						ui.Icon(func() *ui.SVG {
							if s.regionOpenSig.Get() {
								return icChevronDown
							}
							return icChevronRight
						}).Style(style.FontSize(13), style.TextColor(m.cAccentFg), style.NoShrink(true))
					}, regionToggle)
					ui.Show(regionExpandedFn, func() {
						fold := ui.Box().Key("regions").Style(
							style.Height(func() float32 {
								_ = s.regionVer.Get()
								return max(0, float32(len(s.regionOrder))*regionPitch-regionGap)
							}),
							style.When(func() bool { return !liftedFn() }, style.Overflow(style.Clip)),
							style.Enter(style.Opacity(0), style.Collapse(true)),
							style.Exit(style.Opacity(0), style.Collapse(true)),
							ui.Animate(&ui.Transition{Position: true, Size: true, Colors: true, Shadow: true, Opacity: true, Animation: ui.Animation{Duration: 260 * time.Millisecond, Ease: easeOut}}),
						)
						fold.Children(func() {
							ui.For(func() []string {
								_ = s.regionVer.Get()
								return slices.Clone(s.regionOrder)
							}, func(reg string) string { return reg }, func(reg string) {
								regionItem(reg)
							})
						})
					})
				}
			})
		})

		viewSitesSnapshot := func() (of []tools.Site, view, title string) {
			cat := s.catSig.Peek()
			reg := s.regionSig.Peek()
			regOpen := s.regionOpenSig.Peek()
			regExp := cat == tools.CategoryRegion && regOpen
			if cat == tools.CategoryGeneral {
				byID := map[string]tools.Site{}
				for _, st := range s.sites {
					byID[st.ID] = st
				}
				for _, id := range s.favoriteOrder {
					if st, ok := byID[id]; ok {
						of = append(of, st)
					}
				}
			} else {
				for _, st := range s.sites {
					if tools.SiteCategory(st) == cat && (!regExp || tools.SiteRegion(st) == reg) {
						of = append(of, st)
					}
				}
			}
			view = cat
			title = m.catLabel(cat)
			if regExp {
				view, title = "region-"+reg, m.countryName(tools.RegionCode(reg))
			}
			return
		}
		viewSites := func() (of []tools.Site, view, title string) {
			_ = s.sitesVer.Get()
			_ = s.catSig.Get()
			_ = s.regionSig.Get()
			_ = s.regionOpenSig.Get()
			return viewSitesSnapshot()
		}
		viewKeyFn := func() string {
			of, view, _ := viewSites()
			cat := s.catSig.Get()
			if cat == tools.CategoryGeneral {
				if len(of) == 0 {
					return "general#empty"
				}
				return "general#list"
			}
			return fmt.Sprintf("%s#%d#%d", view, len(of), s.sitesVer.Get())
		}

		ui.Column().Key("pane").Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(10)).Children(func() {
			ui.Row().Style(style.Gap(8), style.Align(style.Center), style.MinHeight(30)).Children(func() {
				titleKey := func() string {
					_, view, _ := viewSites()
					return view
				}
				ui.Box().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
					ui.DynamicOn(titleKey, func(view string) {
						of, _, title := viewSitesSnapshot()
						ui.Row().Key("title-"+view).Style(
							style.Gap(8), style.Align(style.Baseline), style.MinWidth(0),
							style.Enter(style.Y(6), style.Opacity(0)),
							ui.Animate(&ui.Transition{Position: true, Size: true, Colors: true, Shadow: true, Pose: true, Opacity: true, Animation: ui.Animation{Duration: 260 * time.Millisecond, Ease: easeOut}}),
						).Children(func() {
							ui.Text(title).Style(style.FontSize(15), style.FontWeight(650), style.SingleLine(true))
							ui.Text(func() string {
								cur, _, _ := viewSites()
								return fmt.Sprint(len(cur))
							}).Style(style.FontSize(12.5), style.TextColor(m.cFaint), style.FontFeatures("tnum"))
						})
						_ = of
					})
				})
				ui.Show(func() bool { return derivedFn().median > 0 }, func() {
					ui.Text(func() string {
						return locales.ConnectivityMedian(fmt.Sprint(derivedFn().median))
					}).Style(style.FontSize(12), style.TextColor(m.cFaint), style.SingleLine(true), style.NoShrink(true)).ContentTransition(numRoll)
				})
				m.iconButton("manage", icCirclePlus, locales.ConnectivityManage).OnClick(func() {
					s.manage, s.tab, s.custErr = true, 0, ""
					s.manageSig.Set(true)
					s.tabSig.Set(0)
					s.custErrSig.Set("")
				})
				m.spinButton("retest", icRefreshCw, locales.CommonRetest, func() bool {
					_ = m.ctySitesVer()
					_ = m.ctyRoundsVer()
					return s.sitesBusy
				}).Disabled(func() bool { return !runningFn() }).OnClick(func() {
					m.testCtySites()
				})
			})
			ui.DynamicOn(viewKeyFn, func(vk string) {
				of, view, _ := viewSitesSnapshot()
				ui.Column().Key("cat-" + view).Style(revealIn).Children(func() {
					card := func(st tools.Site, box ui.Element) {
						m.siteCard(st, func() int { return derivedFn().slowest }, box)
					}
					switch vk {
					case "general#empty":
						m.empty(locales.ConnectivityFavEmpty, nil)
					case "general#list":
						m.favoriteGrid(func() []tools.Site {
							items, _, _ := viewSites()
							return items
						}, card)
					default:
						m.siteGrid("sites-"+view, len(of), func(i int) any { return of[i].ID }, func(i int, box ui.Element) {
							card(of[i], box)
						})
					}
				})
			})
		})
	})
}

// ---- Services ----

// unlockDetail shows the service checks by kind of service, each with
// what it found, where, and the proxy the rules sent it through, which
// may differ from one service to the next.
func (m *mainUI) unlockDetail(running any) {
	s := m.cty.ensure()
	runningFn := func() bool { return readBool(running) }
	looks := map[string]struct {
		icon *ui.SVG
		tone string
	}{"yes": {icCheckCircle2, "success"}, "partial": {icMinusCircle, "warning"}, "no": {icXCircle, "danger"}, "failed": {icHelpCircle, ""}, "pending": {icCircleDashed, ""}, "checking": {icLoader2, ""}}
	whenText := func() string {
		_ = m.ctyUnlocksVer()
		if len(s.checking) > 0 {
			return ""
		}
		var at time.Time
		for _, u := range s.unlocks {
			if r, ok := s.results[u.ID]; ok {
				if t, err := time.Parse(time.RFC3339, r.At); err == nil && t.After(at) {
					at = t
				}
			}
		}
		if at.IsZero() {
			return ""
		}
		return m.relTime(at)
	}
	ui.Row().Style(style.Gap(8), style.Align(style.Center), style.MinHeight(30)).Children(func() {
		ui.Text(whenText).Style(style.FontSize(12), style.TextColor(m.cFaint), style.SingleLine(true), style.Grow(1))
		m.iconButton("choose", icSlidersHorizontal, locales.UnlockManage).OnClick(func() {
			s.unlockMgr = true
			s.unlockMgrSig.Set(true)
		})
		m.spinButton("check", icRefreshCw, locales.UnlockCheckAll, func() bool {
			_ = m.ctyUnlocksVer()
			return len(s.checking) > 0
		}).Disabled(func() bool { return !runningFn() }).OnClick(func() {
			m.checkUnlock(nil)
		})
	})
	unlockListKey := func() string {
		_ = m.ctyUnlocksVer()
		var ids []string
		for _, u := range s.unlocks {
			ids = append(ids, u.ID)
		}
		return strings.Join(ids, ",")
	}
	ui.DynamicOn(unlockListKey, func(_ string) {
		for _, g := range tools.UnlockGroups {
			var items []tools.Unlock
			for _, u := range s.unlocks {
				if u.Group == g {
					items = append(items, u)
				}
			}
			if len(items) == 0 {
				continue
			}
			ui.Column().Key("group-"+g).Style(style.Gap(8), listRow).Children(func() {
				ui.Text(m.unlockGroupLabel(g)).Style(style.FontSize(12), style.FontWeight(600), style.TextColor(style.Palette.TextMuted), style.PaddingStart(2))
				cardGridItems(m, "unlock-"+g, 250, items, func(it tools.Unlock) string { return it.ID }, func(it tools.Unlock) {
					infoFn := func() (state string, r unlockResult, has bool) {
						_ = m.ctyUnlocksVer()
						r, has = s.results[it.ID]
						state = "pending"
						if has {
							state = r.Status
						}
						if s.checking[it.ID] {
							state = "checking"
						}
						return
					}
					hot := ui.NewSignal(false)
					row := ui.Row().Style(style.Grow(1), style.MinHeight(58), style.Padding(10, 10, 10, 14), style.Gap(10), style.Radius(tileRadius), style.Background(m.cCard), style.Align(style.Center))
					row.OnHover(hot.Set)
					row.Children(func() {
						m.logo(cmp.Or(it.Site, it.ID), it.Name, 26)
						ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(1)).Children(func() {
							ui.Text(m.unlockName(it)).Style(style.FontSize(13), style.FontWeight(600), style.SingleLine(true))
							subFn := func() string {
								state, r, has := infoFn()
								var sub []string
								if has && state != "checking" {
									if d := unlockDetailText(r.Detail); d != "" {
										sub = append(sub, d)
									}
									if r.Via != "" {
										sub = append(sub, locales.UnlockVia(r.Via))
									}
								}
								return strings.Join(sub, " · ")
							}
							ui.Show(func() bool { return subFn() != "" }, func() {
								ui.Text(subFn).Style(style.FontSize(11.5), style.TextColor(style.Palette.TextMuted), style.SingleLine(true)).Tooltip(subFn)
							})
						})
						ui.Show(func() bool {
							state, r, has := infoFn()
							return has && r.Region != "" && state != "checking"
						}, func() {
							regFn := func() string {
								_, r, _ := infoFn()
								reg := strings.ToUpper(r.Region)
								if len(reg) == 3 && reg != "HKD" && reg != "USD" && reg != "EUR" && reg != "JPY" && reg != "CNY" {
									if two := iso2(reg); two != "" {
										reg = two
									}
								}
								return reg
							}
							ui.Row().Style(style.Gap(5), style.Align(style.Center), style.NoShrink(true)).Children(func() {
								ui.Show(func() bool { return len(regFn()) == 2 }, func() {
									m.flagMasked(regFn, func() bool { return !m.reveal() })
								})
								ui.Text(func() string {
									if !m.reveal() {
										return "••"
									}
									return regFn()
								}).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted)).ContentTransition(maskRoll(false))
							})
						})
						lookFn := func() (style.Color, style.Color, *ui.SVG, string) {
							p := m.palette()
							st, _, _ := infoFn()
							l := looks[st]
							if l.icon == nil {
								l = looks["pending"]
							}
							bg, fg := p.Surface3, p.Text2
							switch l.tone {
							case "success":
								bg, fg = p.SuccessSoft, p.Success
							case "warning":
								bg, fg = p.WarningSoft, p.Warning
							case "danger":
								bg, fg = p.DangerSoft, p.Danger
							}
							return bg, fg, l.icon, st
						}
						bgAnim := ui.AnimateColorTo(func() style.Color { bg, _, _, _ := lookFn(); return bg }, ui.Animation{Duration: 200 * time.Millisecond})
						fgAnim := ui.AnimateColorTo(func() style.Color { _, fg, _, _ := lookFn(); return fg }, ui.Animation{Duration: 200 * time.Millisecond})
						spin := spinWhen(func() bool { st, _, _ := infoFn(); return st == "checking" })
						badge := ui.Row().Key("badge").Style(
							style.Height(22), style.Padding(0, 8), style.Gap(5), style.Radius(11),
							style.Background(bgAnim.Get), style.Align(style.Center), style.NoShrink(true),
							ui.Animate(&ui.Transition{Colors: true, Animation: ui.Animation{Duration: 200 * time.Millisecond}}),
						)
						badge.Children(func() {
							ui.Icon(func() *ui.SVG { _, _, ic, _ := lookFn(); return ic }).Style(
								style.FontSize(12), style.TextColor(fgAnim.Get),
								style.Rotate(func() float32 {
									st, _, _ := infoFn()
									if st == "checking" {
										return 360 * spin.Get()
									}
									return 0
								}),
							)
							ui.Text(func() string {
								st, _, _ := infoFn()
								return m.T("unlock." + st)
							}).Style(style.FontSize(11.5), style.FontWeight(600), style.TextColor(fgAnim.Get), style.SingleLine(true))
						})
						showOp := ui.AnimateTo(func() float32 { return b2f(hot.Get()) }, ui.Animation{Duration: 120 * time.Millisecond})
						retest := m.iconButton("retest", icRefreshCw, locales.CommonRetest).Disabled(func() bool {
							st, _, _ := infoFn()
							return st == "checking" || !runningFn()
						}).Style(style.Opacity(showOp.Get))
						retest.OnClick(func() {
							m.checkUnlock([]string{it.ID})
						})
					})
				})
			})
		}
	})
}

// iso2 turns the three-letter country codes some checks give into the two
// letters the flags go by.
func iso2(code string) string {
	return map[string]string{
		"JPN": "JP", "USA": "US", "HKG": "HK", "TWN": "TW", "SGP": "SG", "KOR": "KR", "GBR": "GB", "DEU": "DE",
		"FRA": "FR", "CAN": "CA", "AUS": "AU", "NLD": "NL", "IND": "IN", "BRA": "BR", "RUS": "RU", "CHN": "CN",
		"MYS": "MY", "THA": "TH", "VNM": "VN", "PHL": "PH", "IDN": "ID", "TUR": "TR", "ARE": "AE", "MAC": "MO",
	}[code]
}

// ---- Addresses ----

// exitDetail sets the addresses side by side, a value Cloudflare shares
// with the sites abroad said as such.
func (m *mainUI) exitDetail(running any) {
	s := m.cty.ensure()
	runningFn := func() bool { return readBool(running) }
	ui.Row().Style(style.Gap(8), style.Align(style.Center), style.MinHeight(30)).Children(func() {
		ui.Spacer()
		loadingFn := func() bool {
			_ = m.ctyIpsVer()
			return slices.ContainsFunc(exitViews, func(v string) bool { return s.ips[v] != nil && s.ips[v].loading })
		}
		m.spinButton("reload", icRefreshCw, locales.CommonRefresh, loadingFn).Disabled(func() bool { return !runningFn() }).OnClick(func() {
			m.loadExitIPs()
		})
	})
	info := func(v string) *tools.IPInfo {
		if e := s.ips[v]; e != nil {
			return e.info
		}
		return nil
	}
	asn := func(in *tools.IPInfo) string {
		if in.ASN == "" {
			return "—"
		}
		return "AS" + strings.TrimPrefix(in.ASN, "AS")
	}
	type row struct {
		name func() string
		cell func(v string, in *tools.IPInfo)
		same func(a, b *tools.IPInfo) bool
	}
	rows := []row{
		{locales.ConnectivityPlace, func(v string, in *tools.IPInfo) {
			ui.Row().Style(style.Gap(8), style.Align(style.Center), style.MinWidth(0)).Children(func() {
				m.flag(in.CountryCode, func() bool { return !m.reveal() })
				place := in.Country
				if in.City != "" && in.City != in.Country {
					place += " · " + in.City
				}
				ui.Text(func() string { return m.ctyMask(cmp.Or(place, "—")) }).ContentTransition(maskRoll(false)).Style(style.FontSize(13), style.FontWeight(600), style.SingleLine(true), style.Shrink(1))
			})
		}, func(a, b *tools.IPInfo) bool { return a.Country == b.Country && a.City == b.City }},
		{func() string { return "IP" }, func(v string, in *tools.IPInfo) {
			ui.Show(m.reveal, func() {
				ui.Text(in.IP).ContentTransition(maskRoll(false)).Style(style.FontSize(13), style.Font("ui-monospace"), style.SingleLine(true), style.Shrink(1)).Selectable()
			}, func() {
				ui.Text(func() string { return m.ctyMask(in.IP) }).ContentTransition(maskRoll(false)).Style(style.FontSize(13), style.Font("ui-monospace"), style.SingleLine(true), style.Shrink(1))
			})
		}, func(a, b *tools.IPInfo) bool { return a.IP == b.IP }},
		{locales.HomeIsp, func(v string, in *tools.IPInfo) {
			ui.Text(func() string { return m.ctyMask(cmp.Or(in.ISP, "—")) }).ContentTransition(maskRoll(false)).Style(style.FontSize(13), style.SingleLine(true), style.Shrink(1))
		}, func(a, b *tools.IPInfo) bool { return a.ISP == b.ISP }},
		{func() string { return "ASN" }, func(v string, in *tools.IPInfo) {
			ui.Text(func() string { return m.ctyMask(asn(in)) }).ContentTransition(maskRoll(false)).Style(style.FontSize(13), style.SingleLine(true))
		}, func(a, b *tools.IPInfo) bool { return asn(a) == asn(b) }},
		{locales.IpqQuality, func(v string, in *tools.IPInfo) {
			m.ipQualityBadges(in.IP, func() bool { return !m.reveal() })
		}, func(a, b *tools.IPInfo) bool { return a.IP == b.IP }},
		{locales.ConnectivityColo, func(v string, in *tools.IPInfo) {
			ui.Text(func() string { return m.ctyMask(cmp.Or(in.Colo, "—")) }).ContentTransition(maskRoll(false)).Style(style.FontSize(13), style.SingleLine(true))
		}, nil},
	}
	ui.Column().Style(style.Padding(4, 18), style.Radius(tileRadius), style.Background(m.cCard)).Children(func() {
		line := func(key string, name func(), cells func(i int, v string)) {
			ui.Row().Key(key).Style(style.Gap(20), style.MinHeight(44), style.Align(style.Center)).Children(func() {
				ui.Row().Style(style.Width(110), style.NoShrink(true)).Children(name)
				for i, v := range exitViews {
					i, v := i, v
					ui.Row().Key(v).Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(8), style.Align(style.Center)).Children(func() { cells(i, v) })
				}
			})
		}
		line("head", func() {}, func(i int, v string) {
			ui.Text(func() string { return m.T("connectivity.view." + v) }).Style(style.FontSize(12.5), style.FontWeight(650), style.SingleLine(true), style.Grow(1))
			sourceFn := func() string {
				_ = m.ctyIpsVer()
				if in := info(v); in != nil && in.Source != "" && in.Source != m.T("connectivity.view."+v) {
					return in.Source
				}
				return ""
			}
			ui.Show(func() bool { return sourceFn() != "" }, func() {
				ui.Text(sourceFn).Style(style.FontSize(11.5), style.TextColor(m.cFaint), style.SingleLine(true))
			})
		})
		for ri, r := range rows {
			ri, r := ri, r
			ui.Box().Key(fmt.Sprint("rule", ri)).Style(style.Height(1), style.Background(style.Palette.Border))
			line(fmt.Sprint("row", ri), func() {
				ui.Text(r.name).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
			}, func(i int, v string) {
				cellKeyFn := func() string {
					_ = m.ctyIpsVer()
					e := s.ips[v]
					in := info(v)
					abroad := info("global")
					switch {
					case e == nil || (e.loading && in == nil):
						return "loading"
					case in == nil:
						return "err:" + cmp.Or(e.err, "—")
					case v == "cloudflare" && abroad != nil && r.same != nil && r.same(in, abroad):
						return "same"
					}
					return "info:" + in.IP + ":" + in.Colo
				}
				ui.DynamicOn(cellKeyFn, func(k string) {
					state := "info"
					switch {
					case k == "loading":
						state = "loading"
					case strings.HasPrefix(k, "err:"):
						state = "err"
					case k == "same":
						state = "same"
					}
					ui.Row().Key(state).Style(style.Grow(1), style.MinWidth(0), style.Gap(8), style.Align(style.Center), revealIn).Children(func() {
						e := s.ips[v]
						in := info(v)
						switch state {
						case "loading":
							m.skeleton(14).Style(style.Width(90))
						case "err":
							if ri == 0 && e != nil {
								ui.Text(cmp.Or(e.err, "—")).Style(style.FontSize(12), style.TextColor(m.cFaint), style.SingleLine(true)).Tooltip(e.err)
							} else {
								ui.Text("—").Style(style.FontSize(13), style.TextColor(m.cFaint))
							}
						case "same":
							ui.Text(locales.ConnectivitySameAsGlobal).Style(style.FontSize(12.5), style.TextColor(m.cFaint), style.SingleLine(true))
						default:
							if in != nil {
								r.cell(v, in)
							}
						}
					})
				})
			})
		}
	})
}

// ---- Speed ----

func (m *mainUI) startSpeed() {
	s, a := m.cty.ensure(), m.a
	proxy := a.proxyURL()
	if proxy == "" {
		m.notice(Notice{Level: "error", Message: locales.SpeedFailed(), Detail: tr(a, "noRuntime")})
		return
	}
	ctx, cancel := context.WithTimeout(a.ctx, 45*time.Second)
	s.speedBusy, s.speedStop = true, cancel
	s.bumpSpeed()
	via, win := s.exit, m.window()
	last := time.Time{}
	go func() {
		defer cancel()
		tools.SpeedTest(ctx, proxy, func(sm tools.SpeedSample) {
			// Every sample would be a lot of frames; a few a second do.
			if sm.Phase != "done" && time.Since(last) < 100*time.Millisecond && sm.Progress < 1 {
				return
			}
			last = time.Now()
			r := &speedResult{sm, time.Now(), via}
			if sm.Phase == "done" {
				a.saveUICache(func(c *uiCache) { c.Speed = r })
			}
			win.Update(func() {
				s.speed = r
				s.bumpSpeed()
			})
		})
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			m.notice(Notice{Level: "error", Message: locales.SpeedFailed(), Detail: ctx.Err().Error()})
		}
		win.Update(func() {
			s.speedBusy, s.speedStop = false, nil
			s.bumpSpeed()
		})
	}()
}

func (m *mainUI) speedDetail(running any) {
	s := m.cty.ensure()
	runningFn := func() bool { return readBool(running) }
	phaseFn := func() string {
		_ = m.ctySpeedVer()
		if s.speedBusy && s.speed != nil {
			return s.speed.Phase
		}
		return "done"
	}
	ui.Row().Style(style.Gap(8), style.Align(style.Center), style.MinHeight(30)).Children(func() {
		errFn := func() string {
			_ = m.ctySpeedVer()
			if s.speed != nil {
				return s.speed.Error
			}
			return ""
		}
		partsFn := func() string {
			_ = m.ctySpeedVer()
			r := s.speed
			var parts []string
			switch {
			case r == nil:
				parts = append(parts, locales.SpeedHint())
			case r.Error != "":
			default:
				if r.Via != "" {
					parts = append(parts, locales.UnlockVia(r.Via))
				}
				if r.Colo != "" {
					parts = append(parts, "Cloudflare "+r.Colo)
				}
				if !s.speedBusy && !r.At.IsZero() {
					parts = append(parts, m.relTime(r.At))
				}
				if r.Bytes > 0 {
					parts = append(parts, locales.SpeedUsed(fmt.Sprint(int(math.Round(float64(r.Bytes)/1048576)))))
				}
			}
			return strings.Join(parts, " · ")
		}
		ui.Show(func() bool { return errFn() != "" }, func() {
			ui.Text(errFn).Style(style.FontSize(12), style.TextColor(style.Palette.Danger), style.SingleLine(true), style.Grow(1)).Tooltip(errFn)
		}, func() {
			ui.Text(partsFn).Style(style.FontSize(12), style.TextColor(m.cFaint), style.SingleLine(true), style.Grow(1))
		})
		ui.Show(func() bool {
			_ = m.ctySpeedVer()
			return s.speedBusy
		}, func() {
			m.button("stop", locales.SpeedStop, icSquare, "").OnClick(func() {
				if s.speedStop != nil {
					s.speedStop()
				}
			})
		}, func() {
			labelFn := func() string {
				_ = m.ctySpeedVer()
				if s.speed != nil {
					return locales.SpeedAgain()
				}
				return locales.SpeedStart()
			}
			m.button("start", labelFn, icGauge, "").Disabled(func() bool { return !runningFn() }).OnClick(func() {
				m.startSpeed()
			})
		})
	})

	metric := func(key string, label any, icon *ui.SVG, unit string, valsFn func() (value, sub string, prog float64)) {
		liveFn := func() bool { return phaseFn() == key }
		ui.Column().Key(key).Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(6), style.Padding(16, 18, 18), style.Radius(tileRadius), style.Background(m.cCard)).Children(func() {
			ui.Row().Style(style.Gap(5), style.Align(style.Center)).Children(func() {
				if icon != nil {
					ui.Icon(icon).Style(style.FontSize(13), style.TextColor(style.Palette.TextMuted))
				}
				ui.Text(readStrFn(label)).Style(style.FontSize(12), style.TextColor(func() style.Color {
					p := m.palette()
					if liveFn() {
						return p.AccentFg
					}
					return p.TextMuted
				}))
			})
			ui.Row().Style(style.Gap(5), style.Align(style.Baseline), style.Padding(4, 0, 0)).Children(func() {
				ui.Text(func() string { v, _, _ := valsFn(); return v }).Style(style.FontSize(36), style.FontWeight(700), style.FontFeatures("tnum")).ContentTransition(numRoll)
				ui.Text(unit).Style(style.FontSize(13), style.TextColor(m.cFaint))
			})
			track := ui.Box().Style(style.Height(4), style.Radius(2), style.Background(m.cSurface3))
			w := ui.AnimateTo(func() float32 { _, _, pr := valsFn(); return float32(pr) }, ui.Animation{Duration: 200 * time.Millisecond})
			ui.Effect(func() {
				_ = w.Get()
				_ = liveFn()
				track.Repaint()
			})
			track.Draw(func(pt *ui.Painter, rr ui.Rect) {
				if ui.Untrack(liveFn) {
					pt.Fill(ui.Rect{X: rr.X, Y: rr.Y, W: rr.W * w.Peek(), H: rr.H}, m.palette().Accent, 2)
				}
			})
			ui.Text(func() string { _, sub, _ := valsFn(); return sub }).Style(style.FontSize(11.5), style.TextColor(m.cFaint), style.FontFeatures("tnum")).ContentTransition(numRoll)
		})
	}
	ui.Row().Style(style.Gap(12)).Children(func() {
		metric("latency", locales.SpeedLatency, nil, "ms", func() (string, string, float64) {
			phase := phaseFn()
			_ = phase
			r := s.speed
			lat, jitter, prog := "—", " ", 0.0
			if r != nil {
				if r.Latency > 0 {
					lat = fmt.Sprintf("%.0f", r.Latency)
				}
				if r.Jitter > 0 {
					jitter = locales.SpeedJitter(fmt.Sprintf("%.1f", r.Jitter))
				}
				prog = r.Progress
			}
			return lat, jitter, prog
		})
		metric("download", locales.CommonDownload, icArrowDown, "Mbps", func() (string, string, float64) {
			phase := phaseFn()
			r := s.speed
			down, prog := "—", 0.0
			if r != nil {
				if r.Download > 0 || phase == "download" {
					down = mbps(r.Download)
				}
				prog = r.Progress
			}
			return down, " ", prog
		})
		metric("upload", locales.CommonUpload, icArrowUp, "Mbps", func() (string, string, float64) {
			phase := phaseFn()
			r := s.speed
			up, prog := "—", 0.0
			if r != nil {
				if r.Upload > 0 || phase == "upload" {
					up = mbps(r.Upload)
				}
				prog = r.Progress
			}
			return up, " ", prog
		})
	})
}

// The rows of the countries in the rail, and how they move as one is
// dragged to another place.
const (
	regionRowH  = 34
	regionGap   = 2
	regionPitch = regionRowH + regionGap
	regionHold  = 350 * time.Millisecond // held this long, a row lifts unmoved
)

var (
	regionMakeWay    = ui.SpringOptions{Duration: 340 * time.Millisecond, Bounce: 0.32}
	regionSettle     = ui.SpringOptions{Duration: 420 * time.Millisecond, Bounce: 0.28}
	regionLiftSpring = ui.SpringOptions{Duration: 260 * time.Millisecond, Bounce: 0.2}
)

// rubberBand holds v within lo and hi, giving way less and less past
// them, as iOS holds content pulled past its edges.
func rubberBand(v, lo, hi float32) float32 {
	const k = 0.3
	switch {
	case v < lo:
		return lo - (lo-v)*k
	case v > hi:
		return hi + (v-hi)*k
	}
	return v
}

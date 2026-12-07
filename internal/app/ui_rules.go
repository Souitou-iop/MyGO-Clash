package app

import (
	"cmp"
	"context"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mygo-clash/mygo-clash/internal/app/locales"
	"github.com/mygo-clash/mygo-clash/internal/config"
	"github.com/mygo-clash/mygo-clash/internal/coreapi"
	"github.com/mygo-clash/mygo-clash/internal/coremgr"
)

// rulesPage is what the rules page keeps between frames.
type rulesPage struct {
	view       RulesView
	viewSig    *ui.Signal[RulesView]
	groups     map[string]bool
	has        bool
	hasSig     *ui.Signal[bool]
	loadingSig *ui.Signal[bool]
	loaded     homeKey

	tab         *ui.Signal[int] // rules, providers
	search      *ui.Signal[string]
	typ         *ui.Signal[string]
	status      *ui.Signal[int] // all, hit, unhit, off
	byHits      *ui.Signal[bool]
	desc        *ui.Signal[bool]
	busy        map[string]bool
	busyVer     *ui.Signal[uint64]
	restore     *ui.Signal[bool]
	listEl      *ui.ListElement[*coreapi.Rule, int]
	flash       *ui.Signal[int]
	scrollTo    *ui.Signal[int]
	disabledVer *ui.Signal[uint64]

	testing  *ui.Signal[bool]
	target   *ui.Signal[string]
	net      *ui.Signal[int]
	testBusy *ui.Signal[bool]
	testErr  *ui.Signal[string]
	result   *ui.Signal[*coreapi.MatchResult]

	sets    *ui.Signal[bool]
	custom  *ui.Signal[bool]
	setName *ui.Signal[string]
	setURL  *ui.Signal[string]
	setBeh  *ui.Signal[string]
	setFmt  *ui.Signal[string]
	setPol  *ui.Signal[string]
}

func (s *rulesPage) ensure() {
	if s.viewSig == nil {
		s.viewSig = ui.NewSignalFunc(s.view, nil)
	}
	if s.groups == nil {
		s.groups = map[string]bool{}
	}
	if s.hasSig == nil {
		s.hasSig = ui.NewSignal(s.has)
	}
	if s.loadingSig == nil {
		s.loadingSig = ui.NewSignal(false)
	}
	if s.tab == nil {
		s.tab = ui.NewSignal(0)
	}
	if s.search == nil {
		s.search = ui.NewSignal("")
	}
	if s.typ == nil {
		s.typ = ui.NewSignal("")
	}
	if s.status == nil {
		s.status = ui.NewSignal(0)
	}
	if s.byHits == nil {
		s.byHits = ui.NewSignal(false)
	}
	if s.desc == nil {
		s.desc = ui.NewSignal(false)
	}
	if s.busy == nil {
		s.busy = map[string]bool{}
	}
	if s.busyVer == nil {
		s.busyVer = ui.NewSignal[uint64](0)
	}
	if s.restore == nil {
		s.restore = ui.NewSignal(false)
	}
	if s.flash == nil {
		s.flash = ui.NewSignal(-1)
	}
	if s.scrollTo == nil {
		s.scrollTo = ui.NewSignal(-1)
	}
	if s.disabledVer == nil {
		s.disabledVer = ui.NewSignal[uint64](0)
	}
	if s.testing == nil {
		s.testing = ui.NewSignal(false)
	}
	if s.target == nil {
		s.target = ui.NewSignal("")
	}
	if s.net == nil {
		s.net = ui.NewSignal(0)
	}
	if s.testBusy == nil {
		s.testBusy = ui.NewSignal(false)
	}
	if s.testErr == nil {
		s.testErr = ui.NewSignal("")
	}
	if s.result == nil {
		s.result = ui.NewSignalFunc[*coreapi.MatchResult](nil, nil)
	}
	if s.sets == nil {
		s.sets = ui.NewSignal(false)
	}
	if s.custom == nil {
		s.custom = ui.NewSignal(false)
	}
	if s.setName == nil {
		s.setName = ui.NewSignal("")
	}
	if s.setURL == nil {
		s.setURL = ui.NewSignal("")
	}
	if s.setBeh == nil {
		s.setBeh = ui.NewSignal("domain")
	}
	if s.setFmt == nil {
		s.setFmt = ui.NewSignal("mrs")
	}
	if s.setPol == nil {
		s.setPol = ui.NewSignal("PROXY")
	}
}

type rulePreset struct{ id, nameKey, name, url, behavior, format, policy string }

const (
	rulesDat = "https://fastly.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@meta/geo/geosite/"
	loyal    = "https://fastly.jsdelivr.net/gh/Loyalsoldier/clash-rules@release/"
	bm7      = "https://fastly.jsdelivr.net/gh/blackmatrix7/ios_rule_script@master/rule/Clash/"
)

// ruleCatalog is the rule sets the maintainers vouched for, their URLs
// checked to answer, with the policy most people want from each.
var ruleCatalog = []struct {
	key   string
	items []rulePreset
}{
	{"rulesets.catAds", []rulePreset{
		{"ads", "rulesets.pAds", "", rulesDat + "category-ads-all.mrs", "domain", "mrs", "REJECT"},
		{"ads-loyal", "rulesets.pAdsL", "", loyal + "reject.txt", "domain", "yaml", "REJECT"},
		{"ads-bm7", "rulesets.pAdsB", "", bm7 + "Advertising/Advertising.yaml", "classical", "yaml", "REJECT"},
	}},
	{"rulesets.catAI", []rulePreset{
		{"openai", "rulesets.pOpenai", "", rulesDat + "openai.mrs", "domain", "mrs", "PROXY"},
		{"anthropic", "", "Anthropic · Claude", rulesDat + "anthropic.mrs", "domain", "mrs", "PROXY"},
	}},
	{"rulesets.catStream", []rulePreset{
		{"netflix", "", "Netflix", rulesDat + "netflix.mrs", "domain", "mrs", "PROXY"},
		{"disney", "", "Disney", rulesDat + "disney.mrs", "domain", "mrs", "PROXY"},
		{"youtube", "", "YouTube", rulesDat + "youtube.mrs", "domain", "mrs", "PROXY"},
		{"spotify", "", "Spotify", rulesDat + "spotify.mrs", "domain", "mrs", "PROXY"},
	}},
	{"rulesets.catCN", []rulePreset{
		{"cn", "rulesets.pCn", "", rulesDat + "cn.mrs", "domain", "mrs", "DIRECT"},
		{"outbound", "rulesets.pOutbound", "", rulesDat + "geolocation-!cn.mrs", "domain", "mrs", "PROXY"},
		{"proxy-loyal", "rulesets.pProxyList", "", loyal + "proxy.txt", "domain", "yaml", "PROXY"},
		{"gfw", "rulesets.pGfw", "", loyal + "gfw.txt", "domain", "yaml", "PROXY"},
		{"direct-loyal", "rulesets.pDirectL", "", loyal + "direct.txt", "domain", "yaml", "DIRECT"},
	}},
	{"rulesets.catPlatform", []rulePreset{
		{"telegram", "rulesets.pTelegram", "", rulesDat + "telegram.mrs", "domain", "mrs", "PROXY"},
		{"telegram-ip", "rulesets.pTelegramIP", "", loyal + "telegramcidr.txt", "ipcidr", "yaml", "PROXY"},
		{"twitter", "", "Twitter / X", rulesDat + "twitter.mrs", "domain", "mrs", "PROXY"},
		{"facebook", "", "Facebook / Meta", rulesDat + "facebook.mrs", "domain", "mrs", "PROXY"},
		{"github", "", "GitHub", rulesDat + "github.mrs", "domain", "mrs", "PROXY"},
		{"google", "", "Google", rulesDat + "google.mrs", "domain", "mrs", "PROXY"},
		{"microsoft", "rulesets.pMicrosoft", "", rulesDat + "microsoft.mrs", "domain", "mrs", "DIRECT"},
		{"apple", "rulesets.pApple", "", rulesDat + "apple.mrs", "domain", "mrs", "DIRECT"},
	}},
	{"rulesets.catMisc", []rulePreset{
		{"steam", "", "Steam", rulesDat + "steam.mrs", "domain", "mrs", "PROXY"},
		{"bilibili", "", "Bilibili", rulesDat + "bilibili.mrs", "domain", "mrs", "DIRECT"},
		{"apps", "rulesets.pApps", "", loyal + "applications.txt", "classical", "yaml", "DIRECT"},
	}},
}

func ruleLine(r *coreapi.Rule) string {
	t := ruleTypeName(r.Type, r.Payload)
	if t == "MATCH" {
		return t + "," + r.Proxy
	}
	return t + "," + r.Payload + "," + r.Proxy
}

var (
	ipv4Re = regexp.MustCompile(`^(\d{1,3}\.){3}\d{1,3}$`)
	ipv6Re = regexp.MustCompile(`(?i)^[0-9a-f]*:[0-9a-f:]+$`)
	urlRe  = regexp.MustCompile(`(?i)^[a-z]+://`)
)

// draftOf turns a tested target into a rule to start from: a host becomes
// a domain suffix, an address a CIDR of one.
func draftOf(target string) [2]string {
	v := strings.TrimSpace(target)
	v = urlRe.ReplaceAllString(v, "")
	if i := strings.IndexAny(v, "/?#"); i >= 0 {
		v = v[:i]
	}
	if ipv6Re.MatchString(v) {
		return [2]string{"IP-CIDR6", v + "/128"}
	}
	if i := strings.LastIndex(v, ":"); i >= 0 {
		v = v[:i]
	}
	if ipv4Re.MatchString(v) {
		return [2]string{"IP-CIDR", v + "/32"}
	}
	return [2]string{"DOMAIN-SUFFIX", cmp.Or(v, strings.TrimSpace(target))}
}

func (m *mainUI) rulesView() {
	s, a := &m.rules, m.a
	s.ensure()

	runningFn := func() bool { return m.stateRead().Core.Status == coremgr.StatusRunning }
	fetch := func() {
		if !ui.Untrack(runningFn) || s.loadingSig.Peek() {
			return
		}
		s.loadingSig.Set(true)
		win := m.window()
		go func() {
			ctx, cancel := context.WithTimeout(a.ctx, 8*time.Second)
			defer cancel()
			v, err := (Rules{a}).List(ctx)
			pv, _ := (Proxies{a}).View(ctx)
			if win == nil {
				return
			}
			win.Update(func() {
				s.loadingSig.Set(false)
				if err != nil {
					m.notices = append(m.notices, Notice{Level: "error", Message: locales.CommonFailed(), Detail: err.Error()})
					m.noticeVer.Update(func(n uint64) uint64 { return n + 1 })
					return
				}
				s.groups = map[string]bool{}
				for _, g := range pv.Groups {
					s.groups[g.Name] = true
				}
				s.view = v
				s.has = true
				s.viewSig.Set(v)
				s.hasSig.Set(true)
			})
		}()
	}
	reload := func() {
		s.loaded = homeKey{}
		fetch()
	}
	ui.Watch(func() homeKey {
		return homeKey{m.runtimeSig.Get() + 1, 0, runningFn(), ""}
	}, func(key, _ homeKey) {
		if !key.ready || key == s.loaded {
			return
		}
		s.loaded = key
		fetch()
	})

	profileFn := func() string { return m.stateRead().ProfileUID }
	profileNameFn := func() string { return m.stateRead().ProfileName }

	m.header(locales.NavRules, func() {
		ui.Show(s.hasSig, func() {
			ui.Text(func() string {
				return locales.RulesCount(fmt.Sprint(len(s.viewSig.Get().Rules)))
			}).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
		})
		ui.Show(runningFn, func() {
			m.button("test", locales.RulesTest, icCrosshair, "ghost").Tooltip(locales.RulesTestTip).OnClick(func() {
				s.testing.Set(true)
			})
			m.button("quick", locales.RulesQuickRules, icZap, "ghost").Tooltip(locales.RulesQuickTip).OnClick(func() {
				m.openExt("Rules", profileFn(), locales.RulesQuickRules(), "rules", nil)
			})
		})
		m.button("sets", locales.RulesetsTitle, icLayers2, "ghost").Tooltip(locales.RulesetsHint).OnClick(func() {
			s.custom.Set(false)
			s.sets.Set(true)
		})
		ui.Show(func() bool { return runningFn() && profileFn() != "" }, func() {
			m.button("edit", locales.RulesEdit, icPencil, "ghost").Tooltip(locales.RulesEditTip).OnClick(func() {
				p := profileFn()
				m.openExt(p, p, locales.ProfilesExtRules()+" · "+profileNameFn(), "rules", nil)
			})
		})
		m.spinButton("reload", icRefreshCw, locales.CommonRefresh, s.loadingSig).OnClick(func() {
			reload()
		})
	})

	ui.Row().Style(style.Padding(0, 22, 8), style.NoShrink(true)).Children(func() {
		m.tabs("tabs", s.tab, nil, locales.RulesRules, func() string {
			return fmt.Sprintf("%s (%d)", locales.RulesProviders(), len(s.viewSig.Get().Providers))
		})
	})

	// Loading crossfades to the rules, and a tab slides in from its side.
	stateFn := func() string {
		if !runningFn() {
			return "down"
		}
		if !s.hasSig.Get() {
			return "loading"
		}
		return "ready"
	}
	m.swapFill("rules-state", stateFn, func() {
		switch ui.Untrack(stateFn) {
		case "down":
			m.coreDown()
		case "loading":
			ui.Column().Style(style.Grow(1), style.Align(style.Center), style.Justify(style.Center)).Children(func() { ui.Spinner() })
		default:
			m.switchFill("rules-tab", s.tab, func() {
				if ui.Untrack(s.tab.Peek) == 1 {
					m.ruleProviders(reload)
					return
				}
				ui.DynamicOn(func() bool { return len(s.viewSig.Get().Rules) == 0 }, func(empty bool) {
					if empty {
						m.empty(locales.RulesEmpty, func() {
							ui.Text(locales.RulesEmptyHint).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted))
							m.button("go", locales.RulesGoProfiles, nil, "").OnClick(func() {
								m.goTo("profiles", "")
							})
						})
						return
					}
					ui.Column().Key("rule-tile").Style(
						style.Grow(1), style.MinHeight(0), style.Padding(10, 0, 10, 0),
						style.Background(m.cCard), style.Radius(tileRadius), style.Overflow(style.Clip),
						style.Margin(0, 22, 22),
					).Children(func() {
						m.ruleList(profileFn, reload)
					})
				})
			})
		}
	})
	m.ruleTestDialog(profileFn)
	m.ruleSetsDialog()
}

func (m *mainUI) ruleList(profileFn func() string, reload func()) {
	c := ui.Current()
	s, a := &m.rules, m.a

	hits := func(r *coreapi.Rule) uint64 {
		if r.Extra == nil {
			return 0
		}
		return r.Extra.HitCount
	}

	type metaData struct {
		types []string
		off   int
	}
	metaMemo := ui.NewMemoFunc(func() metaData {
		all := s.viewSig.Get().Rules
		_ = s.disabledVer.Get()
		off := 0
		types := map[string]bool{}
		for i := range all {
			types[ruleTypeName(all[i].Type, all[i].Payload)] = true
			if all[i].Extra != nil && all[i].Extra.Disabled {
				off++
			}
		}
		list := make([]string, 1, len(types)+1)
		list[0] = locales.RulesAllTypes()
		for t := range types {
			list = append(list, t)
		}
		slices.Sort(list[1:])
		return metaData{types: list, off: off}
	}, nil)

	rulesMemo := ui.NewMemoFunc(func() []*coreapi.Rule {
		all := s.viewSig.Get().Rules
		_ = s.disabledVer.Get()
		typ := s.typ.Get()
		status := s.status.Get()
		q := strings.ToLower(strings.TrimSpace(s.search.Get()))
		byHits := s.byHits.Get()
		desc := s.desc.Get()
		var out []*coreapi.Rule
		for i := range all {
			r := &all[i]
			syn := ruleTypeName(r.Type, r.Payload)
			if typ != "" && syn != typ {
				continue
			}
			switch status {
			case 1:
				if hits(r) == 0 {
					continue
				}
			case 2:
				if hits(r) > 0 {
					continue
				}
			case 3:
				if r.Extra == nil || !r.Extra.Disabled {
					continue
				}
			}
			if q != "" && !strings.Contains(strings.ToLower(r.Payload), q) && !strings.Contains(strings.ToLower(r.Proxy), q) && !strings.Contains(strings.ToLower(syn), q) {
				continue
			}
			out = append(out, r)
		}
		if byHits {
			slices.SortStableFunc(out, func(x, y *coreapi.Rule) int { return cmp.Or(cmp.Compare(hits(x), hits(y)), y.Index-x.Index) })
		}
		if desc {
			slices.Reverse(out)
		}
		return out
	}, nil)

	byIdx := ui.NewMemoFunc(func() map[int]*coreapi.Rule {
		rules := rulesMemo.Get()
		out := make(map[int]*coreapi.Rule, len(rules))
		for _, r := range rules {
			out[r.Index] = r
		}
		return out
	}, nil)

	ui.Row().Style(style.Padding(0, 22, 8), style.Gap(6), style.Align(style.Center), style.NoShrink(true)).Children(func() {
		ui.Icon(icInfo).Style(style.FontSize(13), style.TextColor(style.Palette.TextMuted))
		ui.Text(locales.RulesIntro).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.Grow(1), style.Basis(0))
	})

	ui.Show(func() bool { return metaMemo.Get().off > 0 }, func() {
		ui.Box().Style(style.Padding(0, 22, 8), style.NoShrink(true)).Children(func() {
			m.banner("info", func() string {
				return locales.RulesOffCount(fmt.Sprint(metaMemo.Get().off))
			}, func() {
				ui.Show(s.restore, func() {
					ui.Spinner()
				}, func() {
					m.button("enable-all", locales.RulesEnableAll, nil, "").OnClick(func() {
						s.restore.Set(true)
						win := m.window()
						go func() {
							n, err := (Rules{a}).EnableAll(context.Background())
							if win == nil {
								return
							}
							win.Update(func() {
								s.restore.Set(false)
								if err != nil {
									m.notices = append(m.notices, Notice{Level: "error", Message: locales.CommonFailed(), Detail: err.Error()})
								} else {
									m.notices = append(m.notices, Notice{Level: "success", Message: locales.RulesEnabledAll(fmt.Sprint(n))})
								}
								m.noticeVer.Update(func(v uint64) uint64 { return v + 1 })
								reload()
							})
						}()
					})
				})
			})
		})
	})

	typeLabelsFn := func() []string { return metaMemo.Get().types }
	typeSel := ui.NewSignal("")
	ui.Watch(func() string {
		list := metaMemo.Get().types
		return cmp.Or(s.typ.Get(), list[0])
	}, func(v, _ string) {
		typeSel.Set(v)
	})

	statusLabelsFn := func() []string {
		_ = m.stSig.Get()
		return []string{locales.RulesStatusAll(), locales.RulesStatusHit(), locales.RulesStatusUnhit(), locales.RulesStatusOff()}
	}
	statusSel := ui.NewSignal("")
	ui.Watch(func() string {
		labels := statusLabelsFn()
		return labels[s.status.Get()]
	}, func(v, _ string) {
		statusSel.Set(v)
	})

	ui.Row().Style(style.Padding(0, 22, 10), style.Gap(8), style.Align(style.Center), style.NoShrink(true)).Children(func() {
		ui.SearchField(s.search).Placeholder(locales.RulesSearch).Key("search").Style(style.Width(260))
		dropdown(typeSel, typeLabelsFn).Style(style.Width(170)).OnChange(func() {
			list := ui.Untrack(typeLabelsFn)
			v := typeSel.Peek()
			if v == list[0] {
				s.typ.Set("")
			} else {
				s.typ.Set(v)
			}
		})
		dropdown(statusSel, statusLabelsFn).Style(style.Width(130)).OnChange(func() {
			labels := ui.Untrack(statusLabelsFn)
			if idx := slices.Index(labels, statusSel.Peek()); idx >= 0 {
				s.status.Set(idx)
			}
		})
		ui.Text(func() string { return locales.RulesShown(fmt.Sprint(len(rulesMemo.Get()))) }).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
	})

	ui.Watch(s.scrollTo.Get, func(idx, _ int) {
		if idx < 0 {
			return
		}
		rules := ui.Untrack(rulesMemo.Get)
		for i, r := range rules {
			if r.Index == idx {
				if s.listEl != nil {
					s.listEl.ScrollTo(i, style.Center)
				}
				s.flash.Set(r.Index)
				break
			}
		}
		s.scrollTo.Set(-1)
	})
	ui.Effect(func() {
		if s.flash.Get() < 0 {
			return
		}
		cancel := c.After(2600*time.Millisecond, func() {
			s.flash.Set(-1)
		})
		ui.OnCleanup(cancel)
	})

	ui.DynamicOn(func() bool { return len(rulesMemo.Get()) == 0 }, func(empty bool) {
		if empty {
			m.empty(locales.RulesNoMatch, func() {
				m.button("clear", locales.RulesClearFilters, nil, "").OnClick(func() {
					s.search.Set("")
					s.typ.Set("")
					s.status.Set(0)
				})
			})
			return
		}
		type col struct {
			title any
			width float32
			sort  int // 0 none, 1 index, 2 hits
		}
		cols := []col{
			{"#", 52, 1}, {locales.RulesType, 150, 0}, {locales.RulesPayload, 0, 0},
			{locales.RulesTarget, 160, 0}, {locales.RulesHits, 80, 2}, {"", 52, 0}, {"", 32, 0},
		}
		cell := func(cl col, fn func()) {
			ui.Row().Style(
				style.Gap(4), style.Align(style.Center), style.MinWidth(0),
				style.When(cl.width > 0, style.Width(cl.width), style.Shrink(0)),
				style.When(cl.width <= 0, style.Grow(1), style.Basis(0)),
			).Children(fn)
		}
		ui.Row().Style(
			style.Padding(0, 22), style.Height(32), style.Gap(10), style.Align(style.Center),
			style.BorderColor(style.Palette.Border), style.NoShrink(true), style.BorderWidth(0, 0, 1, 0),
		).Children(func() {
			for i, cl := range cols {
				cSpec := cl
				cell(cSpec, func() {
					if cSpec.sort == 0 {
						ui.Text(readStrFn(cSpec.title)).Style(style.FontSize(11.5), style.FontWeight(600), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
						return
					}
					sortKind := cSpec.sort
					b := ui.ButtonBase().Key(i).Style(style.Direction(style.Horizontal), style.Gap(3), style.Align(style.Center))
					pressable(b)
					b.Children(func() {
						ui.Text(readStrFn(cSpec.title)).Style(style.FontSize(11.5), style.FontWeight(600), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
						ui.DynamicOn(func() int {
							if s.byHits.Get() != (sortKind == 2) {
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
						if s.byHits.Peek() == (sortKind == 2) {
							s.desc.Set(!s.desc.Peek())
						} else {
							s.byHits.Set(sortKind == 2)
							s.desc.Set(sortKind == 2)
						}
					})
				})
			}
		})

		list := ui.List(rulesMemo, func(r *coreapi.Rule) int { return r.Index }, func(initR *coreapi.Rule, _ ui.ListRow) {
			idx := initR.Index
			ruleFn := func() *coreapi.Rule {
				if r := byIdx.Get()[idx]; r != nil {
					return r
				}
				return initR
			}
			disabledFn := func() bool {
				r := ruleFn()
				return r.Extra != nil && r.Extra.Disabled
			}
			group := s.groups[initR.Proxy]
			syn := ruleTypeName(initR.Type, initR.Payload)
			row := ui.Row().Key(idx).Style(
				style.Padding(0, 22), style.Height(36), style.Gap(10), style.Align(style.Center),
				style.BorderColor(func() style.Color { return style.Palette.Border.Alpha(0.5) }),
				style.BorderWidth(0, 0, 1, 0),
				style.Dynamic(func() style.Attr {
					if s.flash.Get() == idx {
						return style.Background(m.cAccentSoft())
					}
					return style.Attr{}
				}),
				style.Opacity(func() float32 {
					if disabledFn() {
						return 0.5
					}
					return 1
				}),
			)
			row.Children(func() {
				cell(cols[0], func() {
					ui.Text(strconv.Itoa(idx+1)).Style(style.FontSize(12), style.TextColor(m.cFaint), style.FontFeatures("tnum"))
				})
				cell(cols[1], func() { m.badge(syn, "") })
				cell(cols[2], func() {
					spans := []ui.Span{{Text: cmp.Or(initR.Payload, "—")}}
					if initR.Size > 0 {
						spans = append(spans, ui.Span{Text: fmt.Sprintf(" (%d)", initR.Size), Style: style.TextColor(m.cFaint)})
					}
					ui.Spans(spans).Style(style.FontSize(12), style.Font("ui-monospace"), style.SingleLine(true)).Selectable().Tooltip(initR.Payload)
				})
				cell(cols[3], func() {
					if group {
						hot := ui.NewSignal(false)
						b := ui.ButtonBase().Key("go").Tooltip(locales.RulesGoGroup)
						pressable(b)
						b.OnHover(hot.Set)
						b.Children(func() {
							ui.Text(initR.Proxy).Style(
								style.FontSize(12.5), style.FontWeight(560),
								style.TextColor(m.cAccentFg), style.SingleLine(true),
								style.Underline(hot),
							)
						})
						b.OnClick(func() {
							m.proxies.focusGroup(initR.Proxy)
							m.goTo("proxies", "")
						})
					} else {
						ui.Text(initR.Proxy).Style(style.FontSize(12.5), style.FontWeight(560), style.SingleLine(true))
					}
				})
				cell(cols[4], func() {
					ui.Text(func() string { return strconv.FormatUint(hits(ruleFn()), 10) }).Style(
						style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.FontFeatures("tnum"),
					).ContentTransition(numRoll).Tooltip(func() string {
						_ = m.stSig.Get()
						if r := ruleFn(); r.Extra != nil && !r.Extra.HitAt.IsZero() {
							return locales.RulesLastHit(m.relTime(r.Extra.HitAt))
						}
						return ""
					})
				})
				cell(cols[5], func() {
					if initR.Extra == nil {
						return
					}
					onSig := ui.NewSignal(!initR.Extra.Disabled)
					ui.Watch(disabledFn, func(dis, _ bool) { onSig.Set(!dis) })
					ui.Switch(onSig, "").Key("on").Label(locales.RulesEnabled).Tooltip(locales.RulesOffTip).OnChange(func() {
						on := onSig.Peek()
						if r := ui.Untrack(ruleFn); r.Extra != nil {
							r.Extra.Disabled = !on // at once; the core confirms
						}
						s.disabledVer.Update(func(v uint64) uint64 { return v + 1 })
						m.run(locales.CommonFailed(), func() error { return Rules{a}.SetDisabled(context.Background(), idx, !on) }, nil)
					})
				})
				cell(cols[6], func() {
					line := ruleLine(initR)
					prof := ui.Untrack(profileFn)
					draftable := slices.Contains(ruleTypes, syn) && syn != "MATCH" && prof != ""
					m.iconButton("more", icMoreHorizontal, locales.RulesActions).Style(style.Width(24), style.Height(24)).PopoverMenuButton(func(menu *ui.Menu) {
						menu.Item(locales.RulesCopy()).OnClick(func() {
							mygo.Clipboard.WriteText(line)
							c.Toast(locales.CommonCopied())
						})
						if group {
							menu.Item(locales.RulesGoGroup()).OnClick(func() {
								m.proxies.focusGroup(initR.Proxy)
								m.goTo("proxies", "")
							})
						}
						if draftable {
							menu.Item(locales.RulesOverride()).OnClick(func() {
								d := [2]string{syn, initR.Payload}
								p := profileFn()
								m.openExt(p, p, locales.ProfilesExtRules()+" · "+m.stateRead().ProfileName, "rules", &d)
							})
						}
					}, menuOptions())
				})
			})
		})
		list.Style(style.Grow(1)).Key("rules")
		s.listEl = list
	})
}

func (m *mainUI) ruleProviders(reload func()) {
	s, a := &m.rules, m.a
	providersFn := func() []coreapi.RuleProvider { return s.viewSig.Get().Providers }
	if len(ui.Untrack(providersFn)) == 0 {
		m.empty(locales.RulesNoProviders, nil)
		return
	}
	update := func(name string) {
		s.busy[name] = true
		m.bumpMap(s.busyVer)
		m.run(locales.RulesUpdateFailed(), func() error { return Rules{a}.UpdateProvider(context.Background(), name) }, func(error) {
			delete(s.busy, name)
			m.bumpMap(s.busyVer)
			reload()
		})
	}
	ui.ScrollView().Key("providers").Style(style.Grow(1), style.Gap(12), style.Padding(0, 22, 22)).Children(func() {
		ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
			ui.Icon(icInfo).Style(style.FontSize(13), style.TextColor(style.Palette.TextMuted))
			ui.Text(locales.RulesProvidersHint).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.Grow(1), style.Basis(0))
			m.button("update-all", locales.ProxiesUpdateAll, icRefreshCw, "").OnClick(func() {
				for _, pr := range ui.Untrack(providersFn) {
					update(pr.Name)
				}
			})
		})
		byName := ui.NewMemoFunc(func() map[string]coreapi.RuleProvider {
			ps := providersFn()
			out := make(map[string]coreapi.RuleProvider, len(ps))
			for _, pr := range ps {
				out[pr.Name] = pr
			}
			return out
		}, nil)
		cardGridItems(m, "grid", 280, providersFn, func(pr coreapi.RuleProvider) string { return pr.Name }, func(initPr coreapi.RuleProvider) {
			name := initPr.Name
			prFn := func() coreapi.RuleProvider {
				if pr, ok := byName.Get()[name]; ok {
					return pr
				}
				return initPr
			}
			ui.Row().Style(style.Padding(12, 14), style.Gap(8), style.Radius(tileRadius), style.Background(m.cCard), style.Align(style.Center), style.Grow(1)).Children(func() {
				ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(2)).Children(func() {
					ui.Text(name).Style(style.FontWeight(620), style.SingleLine(true))
					ui.Text(func() string {
						_ = m.stSig.Get()
						pr := prFn()
						return pr.Behavior + " · " + cmp.Or(pr.Format, "yaml") + " · " + pr.VehicleType + " · " + locales.RulesRuleCount(fmt.Sprint(pr.RuleCount))
					}).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
					ui.Text(func() string {
						_ = m.stSig.Get()
						pr := prFn()
						updated := "—"
						if pr.UpdatedAt != nil {
							updated = m.relTime(*pr.UpdatedAt)
						}
						return locales.ProfilesUpdatedAgo(updated)
					}).Style(style.FontSize(11.5), style.TextColor(m.cFaint))
				})
				m.spinButton("update", icRefreshCw, locales.ProxiesUpdateProvider, func() bool {
					_ = s.busyVer.Get()
					return s.busy[name]
				}).OnClick(func() {
					update(name)
				})
			})
		})
	})
}

// ruleTestDialog answers which rule a connection to a domain, an address
// or a URL would hit, and the proxy it would go through.
func (m *mainUI) ruleTestDialog(profileFn func() string) {
	s, a := &m.rules, m.a
	s.ensure()
	run := func() {
		target := s.target.Peek()
		if strings.TrimSpace(target) == "" || s.testBusy.Peek() {
			return
		}
		s.testBusy.Set(true)
		s.testErr.Set("")
		req := coreapi.MatchRequest{Target: target, Network: []string{"tcp", "udp"}[s.net.Peek()]}
		win := m.window()
		go func() {
			res, err := (Rules{a}).Test(context.Background(), req)
			if win == nil {
				return
			}
			win.Update(func() {
				s.testBusy.Set(false)
				if err != nil {
					s.result.Set(nil)
					s.testErr.Set(err.Error())
					return
				}
				s.result.Set(&res)
			})
		}()
	}

	m.modal("rule-test", s.testing, func() {
		ui.Column().Style(style.Width(620), style.Gap(12)).Children(func() {
			ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
				ui.Icon(icCrosshair).Style(style.FontSize(16), style.TextColor(style.Palette.TextMuted))
				ui.Text(locales.RulesTest).Style(style.FontSize(15), style.FontWeight(650))
			})
			ui.Text(locales.RulesTestIntro).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
			ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
				ui.TextInput(s.target).Placeholder(locales.RulesTestPlaceholder).OnSubmit(run).Key("target").AutoFocus().Style(style.Grow(1))
				m.segmented("net", s.net, nil, "TCP", "UDP")
				ui.Show(s.testBusy, func() {
					ui.Spinner()
				}, func() {
					m.button("run", locales.RulesTestRun, nil, "primary").Disabled(func() bool {
						return strings.TrimSpace(s.target.Get()) == ""
					}).OnClick(run)
				})
			})
			ui.Show(func() bool { return s.testErr.Get() != "" }, func() {
				m.errorLine(s.testErr)
			})
			ui.DynamicOn(s.result.Get, func(r *coreapi.MatchResult) {
				if r == nil {
					return
				}
				if r.Source == "mode" {
					key := "rules.test.modeDirect"
					if r.Mode == "global" {
						key = "rules.test.modeGlobal"
					}
					m.banner("info", func() string { return m.T(key) }, nil)
				}
				m.kv(func() {
					m.kvRow(locales.RulesTestRule, func() {
						switch r.Source {
						case "rule":
							m.badge(ruleTypeName(r.RuleType, r.Payload), "")
							ui.Text(cmp.Or(r.Payload, "—")).Style(style.FontSize(12.5), style.Font("ui-monospace"), style.SingleLine(true), style.Shrink(1)).Selectable()
							ui.Text("#"+strconv.Itoa(r.Index+1)).Style(style.FontSize(12), style.TextColor(m.cFaint))
							idx := r.Index
							m.button("locate", locales.RulesTestLocate, nil, "ghost").Style(style.Height(24)).OnClick(func() {
								s.search.Set("")
								s.typ.Set("")
								s.status.Set(0)
								s.byHits.Set(false)
								s.desc.Set(false)
								s.tab.Set(0)
								s.testing.Set(false)
								s.scrollTo.Set(idx)
							})
						case "none":
							ui.Text(locales.RulesTestNone).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted))
						default:
							ui.Text("—").Style(style.TextColor(style.Palette.TextMuted))
						}
					})
					m.kvRow(locales.RulesTestPolicy, func() { ui.Text(r.Policy).Style(style.FontSize(12.5), style.FontWeight(600)) })
					m.kvRow(locales.RulesTestChain, func() {
						ui.Row().Style(style.Gap(4), style.Align(style.Center), style.Wrap(true), style.Justify(style.End), style.Shrink(1)).Children(func() {
							for i, h := range r.Chain {
								if i > 0 {
									ui.Icon(icChevronRight).Style(style.FontSize(13), style.TextColor(m.cFaint))
								}
								last := i == len(r.Chain)-1
								bg := m.cSurface2
								if last {
									bg = m.cAccentSoft
								}
								ui.Row().Key(i).Style(style.Gap(4), style.Padding(2, 7), style.Radius(6), style.Background(bg)).Tooltip(h.Type).Children(func() {
									ui.Text(h.Name).Style(style.FontSize(12))
									ui.Text(h.Type).Style(style.FontSize(11), style.TextColor(m.cFaint))
								})
							}
						})
					})
					m.kvRow(locales.RulesTestIps, func() {
						if len(r.IPs) == 0 {
							ui.Text(locales.RulesTestNoIPs).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted))
						} else {
							ui.Text(strings.Join(r.IPs, "  ")).Style(style.FontSize(12.5), style.Font("ui-monospace")).Selectable()
						}
					})
				})
				ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
					footFn := func() string {
						foot := fmt.Sprintf("%s:%d · %s", r.Host, r.Port, strings.ToUpper(r.Network))
						if r.Disabled > 0 {
							foot += " · " + locales.RulesTestSkipped(fmt.Sprint(r.Disabled))
						}
						return foot
					}
					ui.Text(footFn).Style(style.FontSize(11.5), style.TextColor(m.cFaint), style.Grow(1))
					ui.Show(func() bool { return strings.TrimSpace(s.target.Get()) != "" }, func() {
						m.button("add-rule", locales.RulesAddAsRule, icSquarePlus, "ghost").Tooltip(locales.RulesQuickTip).OnClick(func() {
							d := draftOf(s.target.Peek())
							s.testing.Set(false)
							m.openExt("Rules", profileFn(), locales.RulesQuickRules(), "rules", &d)
						})
					})
				})
			})
		})
	})
}

// ruleSetsDialog manages the rule sets the user added: the catalog's
// presets by category, a set of their own, and the ones in place.
func (m *mainUI) ruleSetsDialog() {
	s := &m.rules
	s.ensure()
	setsFn := func() []config.RuleSet { return m.settingsRead().RuleSets }
	save := func(next []config.RuleSet) {
		m.st.RuleSets = next // at once; the settings confirm
		m.stSig.Set(m.st)
		m.patch(map[string]any{"ruleSets": next})
	}
	newID := func() string { return strconv.FormatInt(time.Now().UnixNano(), 36) }
	policies := []string{"PROXY", "DIRECT", "REJECT"}
	policyLabelsFn := func() []string {
		_ = m.stSig.Get()
		return []string{locales.RulesetsPolicyProxy(), "DIRECT", "REJECT"}
	}
	presetName := func(pr rulePreset) string {
		if pr.nameKey != "" {
			return m.T(pr.nameKey)
		}
		return cmp.Or(pr.name, pr.id)
	}
	host := func(u string) string {
		if v, err := url.Parse(u); err == nil && v.Host != "" {
			return v.Host
		}
		return u
	}

	customPol := ui.NewSignal("PROXY")
	ui.Watch(func() string {
		labels := policyLabelsFn()
		return labels[max(0, slices.Index(policies, s.setPol.Get()))]
	}, func(v, _ string) {
		customPol.Set(v)
	})

	m.modal("rulesets", s.sets, func() {
		ui.Column().Style(style.Width(640), style.MaxHeight(640), style.Gap(12)).Children(func() {
			ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
				ui.Icon(icLayers2).Style(style.FontSize(16), style.TextColor(style.Palette.TextMuted))
				ui.Text(locales.RulesetsTitle).Style(style.FontSize(15), style.FontWeight(650))
			})
			ui.Text(locales.RulesetsHint).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))

			ui.For(setsFn, func(x config.RuleSet) string { return x.ID }, func(initX config.RuleSet) {
				id := initX.ID
				findIdx := func(sets []config.RuleSet) (config.RuleSet, int) {
					for i, x := range sets {
						if x.ID == id {
							return x, i
						}
					}
					return initX, -1
				}
				onSig := ui.NewSignal(initX.Enabled)
				polSig := ui.NewSignal("")
				ui.Watch(func() bool {
					x, _ := findIdx(setsFn())
					return x.Enabled
				}, func(en, _ bool) { onSig.Set(en) })
				ui.Watch(func() string {
					x, _ := findIdx(setsFn())
					labels := policyLabelsFn()
					return labels[max(0, slices.Index(policies, x.Policy))]
				}, func(pol, _ string) { polSig.Set(pol) })

				ui.Row().Key(id).Style(style.Padding(8, 10), style.Gap(10), style.Radius(12), style.Background(m.cSurface2), style.Align(style.Center)).Children(func() {
					ui.Switch(onSig, "").OnChange(func() {
						sets := slices.Clone(m.st.RuleSets)
						if _, idx := findIdx(sets); idx >= 0 {
							sets[idx].Enabled = onSig.Peek()
							save(sets)
						}
					})
					ui.Row().Style(style.Gap(7), style.Align(style.Center), style.Grow(1), style.Basis(0), style.MinWidth(0)).Children(func() {
						ui.Text(initX.Name).Style(style.FontWeight(600), style.SingleLine(true), style.Shrink(1))
						m.badge(initX.Behavior, "")
						ui.Text(host(initX.URL)).Style(style.FontSize(12), style.TextColor(m.cFaint), style.SingleLine(true), style.Shrink(1))
					})
					dropdown(polSig, policyLabelsFn).Style(style.Width(150)).OnChange(func() {
						labels := ui.Untrack(policyLabelsFn)
						sets := slices.Clone(m.st.RuleSets)
						if _, idx := findIdx(sets); idx >= 0 {
							if pi := slices.Index(labels, polSig.Peek()); pi >= 0 {
								sets[idx].Policy = policies[pi]
								save(sets)
							}
						}
					})
					m.iconButton("del", icTrash2, locales.CommonDelete).OnClick(func() {
						sets := slices.Clone(m.st.RuleSets)
						if _, idx := findIdx(sets); idx >= 0 {
							save(slices.Delete(sets, idx, idx+1))
						}
					})
				})
			})

			gutter(ui.ScrollView().Key("catalog").Style(style.Grow(1), style.Basis(0), style.MinHeight(160), style.Gap(12)), 14).Children(func() {
				for _, g := range ruleCatalog {
					grp := g
					ui.Column().Key(grp.key).Style(style.Gap(2)).Children(func() {
						ui.Text(func() string { return m.T(grp.key) }).Style(style.FontSize(12), style.FontWeight(600), style.TextColor(style.Palette.TextMuted), style.Padding(4, 0, 4, 0))
						for _, pItem := range grp.items {
							pr := pItem
							inPlaceFn := func() bool {
								return slices.ContainsFunc(setsFn(), func(x config.RuleSet) bool { return x.URL == pr.url })
							}
							ui.Row().Key(pr.id).Style(style.Padding(5, 8), style.Gap(8), style.Align(style.Center)).Children(func() {
								ui.Text(func() string { return presetName(pr) }).Style(style.SingleLine(true), style.Grow(1), style.Basis(0))
								ui.Text(func() string {
									labels := policyLabelsFn()
									return labels[slices.Index(policies, pr.policy)]
								}).Style(style.FontSize(11), style.TextColor(m.cFaint))
								ui.Show(inPlaceFn, func() {
									m.badge(locales.RulesetsInPlace, "")
								}, func() {
									m.button("add", locales.CommonAdd, icPlus, "ghost").Style(style.Height(26)).OnClick(func() {
										save(append(slices.Clone(m.st.RuleSets), config.RuleSet{
											ID: newID(), Name: presetName(pr), URL: pr.url, Behavior: pr.behavior, Format: pr.format, Policy: pr.policy, Enabled: true,
										}))
									})
								})
							})
						}
					})
				}
			})

			ui.Show(func() bool { return !s.custom.Get() }, func() {
				ui.Row().Children(func() {
					m.button("custom", locales.RulesetsCustom, icPlus, "ghost").OnClick(func() {
						s.setName.Set("")
						s.setURL.Set("")
						s.setBeh.Set("domain")
						s.setFmt.Set("mrs")
						s.setPol.Set("PROXY")
						s.custom.Set(true)
					})
				})
			}, func() {
				validFn := func() bool {
					u := strings.TrimSpace(s.setURL.Get())
					return strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "https://")
				}
				ui.Row().Style(style.Gap(8)).Children(func() {
					ui.TextInput(s.setName).Placeholder(locales.RulesetsName).Key("name").Style(style.Width(150))
					ui.TextInput(s.setURL).Placeholder(locales.RulesetsUrl).Key("url").Style(style.Grow(1))
				})
				ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
					dropdown(s.setBeh, []string{"domain", "ipcidr", "classical"}).Style(style.Width(130))
					dropdown(s.setFmt, []string{"mrs", "yaml", "text"}).Style(style.Width(110))
					dropdown(customPol, policyLabelsFn).Style(style.Width(180)).OnChange(func() {
						labels := ui.Untrack(policyLabelsFn)
						if pi := slices.Index(labels, customPol.Peek()); pi >= 0 {
							s.setPol.Set(policies[pi])
						}
					})
					m.button("add", locales.CommonAdd, icPlus, "primary").Disabled(func() bool { return !validFn() }).OnClick(func() {
						u := strings.TrimSpace(s.setURL.Peek())
						name := strings.TrimSpace(s.setName.Peek())
						if name == "" {
							name = u[strings.LastIndex(u, "/")+1:]
						}
						save(append(slices.Clone(m.st.RuleSets), config.RuleSet{
							ID: newID(), Name: cmp.Or(name, u), URL: u, Behavior: s.setBeh.Peek(), Format: s.setFmt.Peek(), Policy: s.setPol.Peek(), Enabled: true,
						}))
						s.custom.Set(false)
					})
					m.button("cancel", locales.CommonCancel, nil, "ghost").OnClick(func() {
						s.custom.Set(false)
					})
				})
			})
		})
	})
}

package app

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mygo-clash/mygo-clash/internal/app/locales"
	"github.com/mygo-clash/mygo-clash/internal/coremgr"
	"github.com/mygo-clash/mygo-clash/internal/usage"
)

// The home page is a control surface: tiles filled a step above the
// window, parted by the gaps between them and pressed like keys. The
// app's compass is the switch that takes traffic over; beside it, the node
// the traffic leaves through, the mode, and the speed now; below, the
// other routes, who moves the most, and today's traffic. The cards the
// user chooses wait under the board.

// dashState is what the home page keeps besides homePage.
type dashState struct {
	today     int64
	month     int64
	week      []int64 // the traffic of the last seven days, today last
	totalsAt  time.Time
	totalsVer *ui.Signal[uint64]
	autoBusy    bool
	autoBusySig *ui.Signal[bool]
	method      string // how the compass takes traffic over: "sys" or "tun"
	methodSig   *ui.Signal[string]
	hotApp      string // the app under the pointer, lit in the share
	hotAppSig   *ui.Signal[string]

	// The sheet a tile opens into: the tile asked for (none while it
	// closes), and the one it grows from and shrinks back to, kept while
	// it closes.
	sheet, sheetKey string
	sheetSig        *ui.Signal[string]
	sheetKeySig     *ui.Signal[string]
	tiles           map[string]ui.Rect   // where each tile is, as last laid out
	tileEls         map[string]ui.Element // elements whose LayoutBounds seed sheet growth
	report          *usage.StatsReport   // today's traffic, for its sheet
	reportAt        time.Time
	reportVer       *ui.Signal[uint64]

	// open goes to 1 as the sheet opens, full as it grows on into the
	// page of its tile; toPlace and toTab are that page, while it grows.
	open, full     tween
	openVal        *ui.Signal[float32]
	fullVal        *ui.Signal[float32]
	toPlace, toTab string
	toPlaceSig     *ui.Signal[string]
	backing        bool // back from that page: shrinking to the sheet, then into the tile
	backingSig     *ui.Signal[bool]
	backStart      bool
	growAfter      bool // grow on into the page once open
	leftFull       bool // the page grown into took the home page's place
	animTick       *ui.Signal[uint64]

	nodeOrder    int // how a group's sheet orders its nodes: as listed, by delay, by region
	nodeOrderSig *ui.Signal[int]

	hist   uiCache // what the sheets show over days, as last read
	histAt time.Time

	hour       string // the hour today's traffic sheet narrows to, "" for all day
	hourSig    *ui.Signal[string]
	reportHour string             // the hour the report was made for
	allDay     *usage.StatsReport // today's report for all day, which the hours and yesterday come from
	closed     []usage.Closed
	closedAt   time.Time
	closedVer  *ui.Signal[uint64]
}

func (d *dashState) ensure() {
	if d.totalsVer == nil {
		d.totalsVer = ui.NewSignal[uint64](0)
	}
	if d.autoBusySig == nil {
		d.autoBusySig = ui.NewSignalFunc(d.autoBusy, nil)
	}
	if d.methodSig == nil {
		d.methodSig = ui.NewSignalFunc(d.method, nil)
	}
	if d.hotAppSig == nil {
		d.hotAppSig = ui.NewSignalFunc(d.hotApp, nil)
	}
	if d.sheetSig == nil {
		d.sheetSig = ui.NewSignalFunc(d.sheet, nil)
	}
	if d.sheetKeySig == nil {
		d.sheetKeySig = ui.NewSignalFunc(d.sheetKey, nil)
	}
	if d.reportVer == nil {
		d.reportVer = ui.NewSignal[uint64](0)
	}
	if d.openVal == nil {
		d.openVal = ui.NewSignalFunc(d.open.to, nil)
	}
	if d.fullVal == nil {
		d.fullVal = ui.NewSignalFunc(d.full.to, nil)
	}
	if d.toPlaceSig == nil {
		d.toPlaceSig = ui.NewSignalFunc(d.toPlace, nil)
	}
	if d.backingSig == nil {
		d.backingSig = ui.NewSignalFunc(d.backing, nil)
	}
	if d.animTick == nil {
		d.animTick = ui.NewSignal[uint64](0)
	}
	if d.nodeOrderSig == nil {
		d.nodeOrderSig = ui.NewSignalFunc(d.nodeOrder, nil)
	}
	if d.hourSig == nil {
		d.hourSig = ui.NewSignalFunc(d.hour, nil)
	}
	if d.closedVer == nil {
		d.closedVer = ui.NewSignal[uint64](0)
	}
}

func (m *mainUI) setSheet(key string) {
	d := &m.dash
	d.ensure()
	d.sheet = key
	d.sheetSig.Set(key)
	d.animTick.Update(func(v uint64) uint64 { return v + 1 })
}

func (m *mainUI) setDashSheet(key string, grow bool) {
	d := &m.dash
	d.ensure()
	switch key {
	case "card:ip":
		m.ctySetView(ctyExit)
	case "card:test":
		m.ctySetView(ctySites)
	}
	d.sheet, d.sheetKey, d.growAfter = key, key, grow
	d.sheetSig.Set(key)
	d.sheetKeySig.Set(key)
	d.animTick.Update(func(v uint64) uint64 { return v + 1 })
}

func (m *mainUI) registerTileEl(key string, el ui.Element) {
	d := &m.dash
	if d.tileEls == nil {
		d.tileEls = map[string]ui.Element{}
	}
	d.tileEls[key] = el
}

func (m *mainUI) postUI(c *ui.Context, fn func()) {
	if win := m.window(); win != nil {
		win.Update(fn)
	} else if c != nil {
		c.Post(fn)
	}
}

// placeCodes name the places node names often use instead of a country
// code: "Tokyo" is what an airport calls its nodes, and the node has no
// reason to say JP. Airport codes are here too, as providers often name
// nodes NRT or LAX.
var placeCodes = map[string]string{
	"TOKYO": "JP", "OSAKA": "JP", "NAGOYA": "JP", "FUKUOKA": "JP", "SAPPORO": "JP", "JAPAN": "JP",
	"NRT": "JP", "HND": "JP", "KIX": "JP", "ITM": "JP", "CTS": "JP", "FUK": "JP", "OKA": "JP", "NGO": "JP",
	"HONGKONG": "HK", "HONG": "HK", "KONG": "HK", "KOWLOON": "HK", "HKG": "HK",
	"TAIPEI": "TW", "TAIWAN": "TW", "TPE": "TW", "TSA": "TW", "KHH": "TW",
	"SINGAPORE": "SG", "SIN": "SG", "SEOUL": "KR", "KOREA": "KR", "INCHEON": "KR", "ICN": "KR", "GMP": "KR",
	"LOSANGELES": "US", "SANJOSE": "US", "SANFRANCISCO": "US", "SILICONVALLEY": "US", "ASHBURN": "US",
	"NEWYORK": "US", "SEATTLE": "US", "DALLAS": "US", "CHICAGO": "US",
	"MIAMI": "US", "WASHINGTON": "US", "ATLANTA": "US", "PHOENIX": "US", "DENVER": "US", "BOSTON": "US", "USA": "US",
	"LAX": "US", "SJC": "US", "SEA": "US", "JFK": "US", "EWR": "US", "DFW": "US", "ORD": "US",
	"MIA": "US", "IAD": "US", "ATL": "US", "SFO": "US", "DEN": "US", "BOS": "US", "PHX": "US",
	"LONDON": "GB", "MANCHESTER": "GB", "UK": "GB", "LHR": "GB", "LGW": "GB", "MAN": "GB", "STN": "GB",
	"FRANKFURT": "DE", "GERMANY": "DE", "BERLIN": "DE", "MUNICH": "DE", "FRA": "DE", "MUC": "DE", "BER": "DE", "DUS": "DE",
	"PARIS": "FR", "CDG": "FR", "ORY": "FR", "AMSTERDAM": "NL", "AMS": "NL",
	"ZURICH": "CH", "ZRH": "CH", "MILAN": "IT", "MXP": "IT", "FCO": "IT", "LIN": "IT",
	"MADRID": "ES", "BCN": "ES", "BARCELONA": "ES",
	"STOCKHOLM": "SE", "ARN": "SE", "OSLO": "NO", "OSL": "NO", "HELSINKI": "FI", "HEL": "FI",
	"COPENHAGEN": "DK", "CPH": "DK", "VIENNA": "AT", "VIE": "AT",
	"BRUSSELS": "BE", "BRU": "BE", "DUBLIN": "IE", "DUB": "IE", "LISBON": "PT", "LIS": "PT",
	"WARSAW": "PL", "WAW": "PL", "PRAGUE": "CZ", "PRG": "CZ",
	"BUDAPEST": "HU", "BUD": "HU", "BUCHAREST": "RO", "OTP": "RO", "KYIV": "UA", "KIEV": "UA", "KBP": "UA",
	"SYDNEY": "AU", "MELBOURNE": "AU", "AUSTRALIA": "AU", "SYD": "AU", "MEL": "AU", "BNE": "AU",
	"TORONTO": "CA", "VANCOUVER": "CA", "MONTREAL": "CA", "CANADA": "CA", "YYZ": "CA", "YVR": "CA", "YUL": "CA",
	"MOSCOW": "RU", "RUSSIA": "RU", "SVO": "RU", "DME": "RU",
	"ISTANBUL": "TR", "IST": "TR", "DUBAI": "AE", "DXB": "AE", "TELAVIV": "IL", "TLV": "IL",
	"BANGKOK": "TH", "BKK": "TH", "JAKARTA": "ID", "CGK": "ID", "MANILA": "PH", "MNL": "PH",
	"MUMBAI": "IN", "DELHI": "IN", "BANGALORE": "IN", "BOM": "IN", "DEL": "IN", "BLR": "IN",
	"KUALALUMPUR": "MY", "KUL": "MY", "HANOI": "VN", "SAIGON": "VN", "HAN": "VN", "SGN": "VN",
	"GRU": "BR", "MEX": "MX", "JNB": "ZA", "AKL": "NZ", "CAI": "EG", "RUH": "SA", "JED": "SA",
}

// countryCodes3 are the three-letter codes providers use instead of the
// two-letter ones: JPN, USA, HKG.
var countryCodes3 = map[string]string{
	"JPN": "JP", "USA": "US", "HKG": "HK", "SGP": "SG", "KOR": "KR", "TWN": "TW",
	"GBR": "GB", "DEU": "DE", "FRA": "FR", "NLD": "NL", "AUS": "AU", "CAN": "CA",
	"RUS": "RU", "TUR": "TR", "ARE": "AE", "THA": "TH", "IDN": "ID", "PHL": "PH",
	"IND": "IN", "MYS": "MY", "VNM": "VN", "CHE": "CH", "ITA": "IT", "ESP": "ES",
	"SWE": "SE", "NOR": "NO", "FIN": "FI", "DNK": "DK", "AUT": "AT", "BEL": "BE",
	"IRL": "IE", "PRT": "PT", "POL": "PL", "CZE": "CZ", "HUN": "HU", "ROU": "RO",
	"UKR": "UA", "ISR": "IL", "BRA": "BR", "MEX": "MX", "ARG": "AR", "CHL": "CL",
	"ZAF": "ZA", "EGY": "EG", "SAU": "SA", "IRN": "IR", "PAK": "PK", "BGD": "BD",
	"LKA": "LK", "NZL": "NZ",
}

// extraCountryCodes are two-letter codes the map in ui_viz.go has no
// coordinates for, which nodes still use: GR, HR, RS and the like. Codes
// that read as English words (TO, TV, AS, PM, ME) are left out.
var extraCountryCodes = map[string]bool{
	"GR": true, "IS": true, "HR": true, "RS": true, "BG": true,
	"EE": true, "LV": true, "LT": true, "SI": true, "SK": true,
	"AL": true, "AM": true, "AZ": true, "BA": true, "BY": true, "CY": true,
	"GE": true, "MD": true, "MK": true, "MT": true, "LB": true, "JO": true,
	"KW": true, "QA": true, "OM": true, "BH": true, "IQ": true, "NP": true,
	"LK": true, "KH": true, "MM": true, "MN": true, "BN": true, "NZ": true,
	"PR": true, "UY": true, "PY": true, "PE": true, "MA": true, "TN": true,
	"KE": true, "NG": true,
}

// placeNamesZH are the Chinese names providers write on their nodes.
var placeNamesZH = map[string]string{
	"东京": "JP", "大阪": "JP", "名古屋": "JP", "福冈": "JP", "札幌": "JP", "日本": "JP",
	"香港": "HK", "九龙": "HK", "台北": "TW", "台湾": "TW", "新加坡": "SG",
	"首尔": "KR", "韩国": "KR", "洛杉矶": "US", "圣何塞": "US", "旧金山": "US",
	"西雅图": "US", "纽约": "US", "达拉斯": "US", "芝加哥": "US", "迈阿密": "US", "美国": "US",
	"伦敦": "GB", "英国": "GB", "法兰克福": "DE", "德国": "DE", "巴黎": "FR",
	"阿姆斯特丹": "NL", "悉尼": "AU", "多伦多": "CA", "莫斯科": "RU",
	"伊斯坦布尔": "TR", "迪拜": "AE", "曼谷": "TH", "雅加达": "ID",
	"马尼拉": "PH", "孟买": "IN", "吉隆坡": "MY", "河内": "VN", "胡志明": "VN",
}

// flagOf finds the country of a node in its name: an emoji flag, a code
// as "HK" or "US" standing alone, the place the name gives as "Tokyo", or
// its Chinese name.
func flagOf(name string) string {
	rs := []rune(name)
	for i := 0; i+1 < len(rs); i++ {
		if rs[i] >= 0x1F1E6 && rs[i] <= 0x1F1FF && rs[i+1] >= 0x1F1E6 && rs[i+1] <= 0x1F1FF {
			return string([]rune{'A' + (rs[i] - 0x1F1E6), 'A' + (rs[i+1] - 0x1F1E6)})
		}
	}
	if hasHan(rs) {
		for zh, code := range placeNamesZH {
			if strings.Contains(name, zh) {
				return code
			}
		}
	}
	up := strings.ToUpper(name)
	// The name without separators, so "Los Angeles" and "losangeles" both
	// find the one entry.
	var letters strings.Builder
	for _, r := range up {
		if r >= 'A' && r <= 'Z' {
			letters.WriteRune(r)
		}
	}
	if code, ok := placeCodes[letters.String()]; ok {
		return code
	}
	if code, ok := countryCodes3[letters.String()]; ok {
		return code
	}
	for _, f := range strings.FieldsFunc(up, func(r rune) bool { return r < 'A' || r > 'Z' }) {
		if code, ok := placeCodes[f]; ok {
			return code
		}
		if code, ok := countryCodes3[f]; ok {
			return code
		}
		if len(f) == 2 {
			if _, ok := countryCenters[f]; ok {
				return f
			}
			if extraCountryCodes[f] {
				return f
			}
		}
	}
	return ""
}

func hasHan(rs []rune) bool {
	for _, r := range rs {
		if r >= 0x4E00 && r <= 0x9FFF {
			return true
		}
	}
	return false
}

// stripFlag takes an emoji flag off the front of a name.
func stripFlag(name string) string {
	rs := []rune(strings.TrimSpace(name))
	if len(rs) >= 2 && rs[0] >= 0x1F1E6 && rs[0] <= 0x1F1FF && rs[1] >= 0x1F1E6 && rs[1] <= 0x1F1FF {
		return strings.TrimSpace(string(rs[2:]))
	}
	return string(rs)
}

var (
	// tileEnter brings a tile of the board in as the page opens.
	tileEnter = style.Transform{Y: 10, Scale: 0.98}
)

// tile builds the tile key of the board in place, which holds the tile's
// place and brings it in n tiles after the first. The tile is filled a
// step above the window, lightens under the pointer and gives under a
// press, which opens its sheet out of it. fn fills it.
func (m *mainUI) tile(key string, place ui.Element, n int, fn func(t ui.Element)) ui.Element {
	place.Style(style.MinWidth(0), style.MinHeight(0))
	m.registerTileEl(key, place)
	var t ui.Element
	place.Children(func() {
		wrap := ui.Column().Key("enter").Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.MinHeight(0))
		enterPose(wrap, tileEnter, ui.Animation{Duration: 460 * time.Millisecond, Ease: easeOut, Delay: time.Duration(n) * 40 * time.Millisecond})
		wrap.Children(func() {
			t = ui.ButtonBase().Key("tile").Style(
				style.Direction(style.Vertical),
				style.Grow(1), style.Basis(0), style.MinWidth(0), style.MinHeight(0),
				style.Radius(tileRadius), style.Padding(20, 22),
				style.Align(style.Stretch), style.Overflow(style.Clip),
				style.Background(m.cCard),
				style.Hover(style.Background(style.Palette.SurfaceHover)),
				style.Pressed(style.Scale(0.985)),
				ui.Animate(&ui.Transition{Animation: pressSpring, Colors: true, Shadow: true, Pose: true}),
			)
			fn(t)
			t.OnClick(func() {
				m.noteTile(key, place)
				m.openSheet(key)
			})
		})
	})
	return place
}

func (m *mainUI) homeView() {
	c := ui.Current()
	h, d, a := &m.home, &m.dash, m.a
	h.ensure()
	d.ensure()
	loop := ui.OnFrame(func(f ui.Frame) bool { return m.stepSheet(f.Now) })
	ui.Watch(func() uint64 { return d.animTick.Get() }, func(_, _ uint64) { loop.Start() })
	m.watchDash(c)
	// The stage holds the page and, over it, the sheet a tile opens into,
	// which may grow on into a page of its own.
	stage := ui.Column().Key("stage").Style(style.Grow(1), style.Basis(0), style.MinHeight(0), style.Overflow(style.Clip))
	sb := stage.Size()
	winSize := c.Size()
	stage.Children(func() {
		m.header(locales.NavHome, func() {
			m.button("customize", locales.HomeCustomize, icLayoutGrid, "ghost").OnClick(func() {
				h.draft = slices.Clone(m.st.UI.HomeCards)
				h.draftSig.Set(h.draft)
				for _, card := range h.draft {
					h.draftVisSig(card.ID, card.Visible).Set(card.Visible)
				}
				h.editing = true
				h.editingSig.Set(true)
			})
		})
		scroll := ui.ScrollView().Key("home").TrackScroll(m.keepScroll("home")).Style(style.Grow(1), style.Gap(12), style.Padding(0, 22, 22))
		scrollSize := scroll.Size()
		scroll.Children(func() {
			ui.Show(func() bool { return m.stateRead().ConfigError != "" }, func() {
				m.banner("danger", func() string { return locales.HomeConfigError() + " " + m.stateRead().ConfigError }, func() {
					ui.Show(h.retryingSig.Get, func() {
						ui.Spinner()
					}, func() {
						m.button("retry", locales.ProfilesRetry, nil, "").OnClick(func() {
							h.retrying = true
							h.retryingSig.Set(true)
							m.run(locales.HomeConfigError(), func() error { return Core{a}.Reapply(context.Background()) }, func(error) {
								h.retrying = false
								h.retryingSig.Set(false)
							})
						})
					})
				})
			})
			// The board: four tiles whose places the code works out for
			// the width, held absolutely, so that the tree stays one tree
			// at every width and a tile is never rebuilt as the layout
			// changes; across a change of layout every tile glides, box and
			// all, to its new place.
			board := ui.Box().Key("board")
			boardSize := board.Size()
			hasRoutesFn := func() bool {
				_ = h.viewSig.Get()
				hero, _ := m.heroGroup()
				for i := range h.view.Groups {
					g := &h.view.Groups[i]
					if g != hero && !g.Hidden && (g.Type == "Selector" || g.Type == "URLTest" || g.Type == "Fallback") {
						return true
					}
				}
				return false
			}
			type boardBox struct {
				places map[string]ui.Rect
				height float32
				layout string
			}
			layoutMemo := ui.NewMemoFunc(func() boardBox {
				bw := boardSize.Get().Width
				if bw <= 0 {
					if w := scrollSize.Get().Width; w > 44 {
						bw = w - 44
					} else if w := winSize.Get().Width; w > 260 {
						bw = w - 260
					} else {
						bw = 860
					}
				}
				more := float32(0)
				if hasRoutesFn() {
					more = max(0, h.pillsHSig.Get()-pillH)
				}
				places, height, layout := boardLayout(bw, more)
				return boardBox{places: places, height: height, layout: layout}
			}, nil)
			boardAnim := ui.NewAnimated(1, ui.Animation{Duration: boardGlide, Ease: easeStd})
			var fromPlaces map[string]ui.Rect
			var fromH float32
			lerpRect := func(a, b ui.Rect, k float32) ui.Rect {
				return ui.Rect{X: lerp(a.X, b.X, k), Y: lerp(a.Y, b.Y, k), W: lerp(a.W, b.W, k), H: lerp(a.H, b.H, k)}
			}
			curBox := func() (map[string]ui.Rect, float32) {
				to := layoutMemo.Get()
				k := boardAnim.Get()
				if k >= 1 || fromPlaces == nil {
					return to.places, to.height
				}
				out := make(map[string]ui.Rect, len(to.places))
				for key, r := range to.places {
					out[key] = lerpRect(fromPlaces[key], r, k)
				}
				return out, lerp(fromH, to.height, k)
			}
			type boardKey struct {
				ready  bool
				layout string
			}
			ui.Watch(func() boardKey {
				return boardKey{ready: boardSize.Get().Width > 0, layout: layoutMemo.Get().layout}
			}, func(cur, prev boardKey) {
				if !prev.ready || !cur.ready || c.Preferences().ReduceMotion {
					return
				}
				snap := ui.Untrack(func() boardBox {
					places, ht := curBox()
					return boardBox{places: places, height: ht}
				})
				fromPlaces = snap.places
				fromH = snap.height
				boardAnim.Jump(0)
				boardAnim.Set(1)
			})
			board.Style(
				style.NoShrink(true),
				style.Height(func() float32 { _, ht := curBox(); return ht }),
			)
			board.Children(func() {
				for i, tl := range []struct {
					key string
					fn  func(t ui.Element)
				}{{"compass", m.compassTile}, {"exit", m.exitTile}, {"speed", m.trafficTile}, {"today", m.todayTile}} {
					key := tl.key
					rectFn := func() ui.Rect { places, _ := curBox(); return places[key] }
					place := ui.Column().Key(key).Style(
						style.Position(style.Absolute),
						style.Left(func() float32 { return rectFn().X }),
						style.Top(func() float32 { return rectFn().Y }),
						style.Width(func() float32 { return rectFn().W }),
						style.Height(func() float32 { return rectFn().H }),
					)
					m.tile(key, place, i, tl.fn)
				}
			})
			// What people look at less.
			m.homeCards()
		})
		// The sheet grows out of its tile over the page, and back.
		activeSheetFn := func() string {
			sk := d.sheetKeySig.Get()
			if sk == "" {
				return ""
			}
			if d.openVal.Get() > 0.001 || d.fullVal.Get() > 0.001 || d.sheetSig.Get() != "" {
				return sk
			}
			return ""
		}
		ui.DynamicOn(activeSheetFn, func(sk string) {
			if sk != "" {
				m.homeSheet(stage, sb, sk)
			}
		})
	})
	ui.Show(func() bool { return d.sheetSig.Get() != "" && d.toPlaceSig.Get() == "" && !d.backingSig.Get() }, func() {
		ui.Shortcut(0, ui.KeyEscape, func() { m.setSheet("") })
	})
	m.sheetDialogs()
	m.customizeHome()
}

// homeCards are the cards the user chooses, under the board, in rows that
// pack themselves; as the rows rearrange, the cards glide to their places.
func (m *mainUI) homeCards() {
	cards := map[string]func(){
		"profile": func() { m.profileCard() }, "ip": func() { m.ipCard() },
		"tailscale": func() { m.tailscaleCard() }, "test": func() { m.testCard() },
		"core": func() { m.coreCard() }, "system": func() { m.systemCard() },
	}
	idsMemo := ui.NewMemoFunc(func() []string {
		var ids []string
		for _, card := range m.settingsRead().UI.HomeCards {
			if card.Visible && cards[card.ID] != nil {
				ids = append(ids, card.ID)
			}
		}
		return ids
	}, nil)
	ui.Show(func() bool { return len(idsMemo.Get()) > 0 }, func() {
		wrap := ui.Column().Key("cards").Style(style.NoShrink(true))
		wrapSize := wrap.Size()
		spanMemo := ui.NewMemoFunc(func() map[string]int {
			w := wrapSize.Get().Width
			if w <= 0 {
				w = 1000
			}
			rows := packHome(idsMemo.Get(), w)
			out := make(map[string]int, len(idsMemo.Get()))
			for _, r := range rows {
				for _, cell := range r {
					out[cell.id] = cell.span
				}
			}
			return out
		}, nil)
		type homeSnap struct {
			ready bool
			sig   string
			rows  [][]gridSpanCell[string]
		}
		var flip *gridFlip[string]
		wrap.Children(func() {
			grid := ui.Box().Key("grid").Style(
				style.Columns(style.Repeat(12, style.Fr(1))),
				style.Gap(12),
				style.Align(style.Stretch),
				style.NoShrink(true),
			)
			flip = newGridFlip[string](wrap, grid, 12)
			grid.Children(func() {
				ui.For(idsMemo.Get, func(id string) string { return id }, func(id string) {
					key := "card:" + id
					spanFn := func() int {
						if s := spanMemo.Get()[id]; s > 0 {
							return s
						}
						return 4
					}
					box := ui.ButtonBase().Key(id).Style(
						style.Direction(style.Vertical),
						style.ColumnSpan(spanFn),
						style.MinWidth(0),
						style.Radius(tileRadius),
						style.Align(style.Stretch),
						style.Justify(style.Start),
						style.Pressed(style.Scale(0.985)),
						gridReflowOut,
					)
					flip.attach(id, box)
					m.registerTileEl(key, box)
					box.Children(func() {
						m.fillCard = true
						defer func() { m.fillCard = false }()
						cards[id]()
					})
					box.OnClick(func() {
						m.noteTile(key, box)
						m.openSheet(key)
					})
				})
			})
		})
		ui.WatchFunc(func() homeSnap {
			w := wrapSize.Get().Width
			ids := idsMemo.Get()
			packW := w
			if packW <= 0 {
				packW = 1000
			}
			raw := packHome(ids, packW)
			rows := make([][]gridSpanCell[string], len(raw))
			var b strings.Builder
			for ri, r := range raw {
				rows[ri] = make([]gridSpanCell[string], len(r))
				for ci, cell := range r {
					rows[ri][ci] = gridSpanCell[string]{key: cell.id, span: cell.span}
					b.WriteString(cell.id)
					b.WriteByte(':')
					b.WriteString(strconv.Itoa(cell.span))
					b.WriteByte(',')
				}
				b.WriteByte(';')
			}
			return homeSnap{ready: w > 0, sig: b.String(), rows: rows}
		}, func(cur, prev homeSnap) {
			if !prev.ready || !cur.ready {
				return
			}
			flip.glideSpans(cur.rows, 12)
		}, func(a, b homeSnap) bool {
			return a.ready == b.ready && a.sig == b.sig
		})
	})
}

func (m *mainUI) watchDash(c *ui.Context) {
	c.Post(func() { m.loadDash(c) })
	ui.Watch(func() homeKey {
		ready := m.stateRead().Core.Status == coremgr.StatusRunning
		mode := m.settingsRead().Clash.Mode
		return homeKey{m.runtimeSig.Get(), m.selectionSig.Get(), ready, mode}
	}, func(_, _ homeKey) {
		m.loadDash(c)
	})
	var cancel func()
	var tick func()
	tick = func() {
		cancel = c.After(30*time.Second, func() {
			m.loadTotals(c)
			tick()
		})
	}
	tick()
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
}

// loadDash loads what the board shows besides the app's state: the
// proxies, where the traffic leaves, and the totals.
func (m *mainUI) loadDash(c *ui.Context) {
	h, a := &m.home, m.a
	h.ensure()
	ready := m.state.Core.Status == coremgr.StatusRunning
	mode := m.st.Clash.Mode
	if key := (homeKey{m.runtime, m.selection, ready, mode}); key != h.loaded && !h.viewLoading {
		h.loaded = key
		if ready {
			h.viewLoading = true
			h.viewLoadingSig.Set(true)
			go func() {
				ctx, cancel := context.WithTimeout(a.ctx, 5*time.Second)
				defer cancel()
				v, err := (Proxies{a}).View(ctx)
				m.postUI(c, func() {
					h.viewLoading = false
					h.viewLoadingSig.Set(false)
					if err != nil {
						h.loaded = homeKey{}
						return
					}
					h.view, h.pending = v, ""
					h.viewSig.Set(v)
					h.pendingSig.Set("")
				})
			}()
		} else {
			h.view = ProxiesView{}
			h.viewSig.Set(ProxiesView{})
		}
	}
	if h.ipFor != m.runtime+1 {
		h.ipFor = m.runtime + 1
		m.loadIP()
	}
	m.loadTotals(c)
}

func (m *mainUI) loadTotals(c *ui.Context) {
	d, a := &m.dash, m.a
	d.ensure()
	if time.Since(d.totalsAt) <= 30*time.Second {
		return
	}
	d.totalsAt = time.Now()
	go func() {
		t, err1 := (Stats{a}).Query(context.Background(), usage.StatsQuery{Range: "today", Top: 1})
		mo, err2 := (Stats{a}).Query(context.Background(), usage.StatsQuery{Range: "30d", Top: 1})
		m.postUI(c, func() {
			if err1 == nil {
				d.today = t.Up + t.Down
			}
			if err2 == nil {
				d.month = mo.Up + mo.Down
				d.week = d.week[:0]
				for _, day := range mo.Days[max(0, len(mo.Days)-7):] {
					d.week = append(d.week, day.Up+day.Down)
				}
			}
			d.totalsVer.Update(func(v uint64) uint64 { return v + 1 })
		})
	}()
}

// loadIP looks up where the traffic really leaves.
func (m *mainUI) loadIP() {
	c := ui.Current()
	h, a := &m.home, m.a
	h.ensure()
	h.ipLoading, h.ipErr = true, ""
	h.ipLoadingSig.Set(true)
	h.ipErrSig.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(a.ctx, 15*time.Second)
		defer cancel()
		info, err := (Tools{a}).IPInfo(ctx, false)
		m.postUI(c, func() {
			h.ipLoading = false
			h.ipLoadingSig.Set(false)
			if err != nil {
				h.ipErr = err.Error()
				h.ipErrSig.Set(h.ipErr)
				return
			}
			h.ip = &info
			h.ipSig.Set(h.ip)
		})
	}()
}

// ---- The compass ----

// compassTile is the switch that takes traffic over: the app's star on a
// disc, grey and turned aside while traffic goes its own way, turning
// upright in the band's blue as the app takes it over. Under it, what is
// true now, and the two ways of taking over.
func (m *mainUI) compassTile(t ui.Element) {
	h, d, a := &m.home, &m.dash, m.a
	h.ensure()
	d.ensure()
	onFn := func() bool {
		s := m.stateRead()
		return s.Core.Status == coremgr.StatusRunning && (s.SystemProxy || s.Tun)
	}
	setTakeover := func(sys, tun bool) {
		m.setHomeBusy("takeover")
		m.run(locales.CommonFailed(), func() error {
			_, err := (SettingsService{a}).Patch(context.Background(), map[string]any{
				"systemProxy": map[string]any{"enabled": sys}, "tun": map[string]any{"enabled": tun},
			})
			return err
		}, func(error) { m.setHomeBusy("") })
	}
	useTun := func() bool {
		s := m.state
		if s.TunAvailable {
			return true
		}
		if s.Service.Supported && h.busy == "" {
			m.setHomeBusy("svc")
			m.run("", func() error { a.installServiceForTun(); return nil }, func(error) { m.setHomeBusy("") })
		}
		return false
	}
	// Side by side on a wide tile, the dial before what it says and does;
	// on a narrow one the dial, small, beside what is true, and the two
	// choices under them.
	boxSize := t.Size()
	sideFn := func() bool { w := boxSize.Get().Width; return w == 0 || w >= 330 }
	drawDial := func(size any) { m.takeoverDial(size) }
	stateText := func() {
		// What is true now.
		stateFn := func() string {
			s := m.stateRead()
			switch {
			case s.Core.Status == coremgr.StatusStarting:
				return locales.HomeStateStarting()
			case s.Core.Status == coremgr.StatusError:
				return locales.HomeStateError()
			case s.Core.Status != coremgr.StatusRunning:
				return locales.HomeStateStopped()
			case s.SystemProxy || s.Tun:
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
		ui.Box().Style(style.Height(30), style.NoShrink(true)).Children(func() {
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
	}
	ways := func() {
		// The two ways of taking over.
		selFn := func() int {
			s := m.stateRead()
			on := s.Core.Status == coremgr.StatusRunning && (s.SystemProxy || s.Tun)
			md := d.methodSig.Get()
			if md == "" {
				if m.settingsRead().Tun.Enabled {
					md = "tun"
				} else {
					md = "sys"
				}
			}
			if (on && s.Tun) || (!on && md == "tun") {
				return 1
			}
			return 0
		}
		dim := ui.AnimateTo(func() float32 { return map[bool]float32{true: 1, false: 0.55}[onFn()] }, ui.Animation{Duration: 200 * time.Millisecond, NonMotion: true})
		ui.Box().Key("ways").Style(ui.LiveOpacity(dim)).Children(func() {
			m.segmented("way", selFn, func(i int) {
				if h.busy != "" || m.state.Core.Status != coremgr.StatusRunning {
					return
				}
				if i == 1 {
					d.method = "tun"
					d.methodSig.Set("tun")
					if useTun() {
						setTakeover(false, true)
					}
				} else {
					d.method = "sys"
					d.methodSig.Set("sys")
					setTakeover(true, false)
				}
			}, locales.SettingsSystemProxy, "TUN")
		})
	}
	modes := func() {
		// How the traffic is routed, which was a tile of its own.
		modeKeys := []string{"rule", "global", "direct"}
		curFn := func() int { return slices.Index(modeKeys, m.settingsRead().Clash.Mode) }
		m.segmented("mode", curFn, func(i int) {
			if i >= 0 && i < len(modeKeys) && modeKeys[i] != m.st.Clash.Mode {
				md := modeKeys[i]
				st := m.st
				st.Clash.Mode = md // at once; the settings confirm
				m.setSettings(st)
				m.run(locales.CommonFailed(), func() error { return Core{a}.SetMode(context.Background(), md) }, nil)
			}
		}, locales.ModeRule, locales.ModeGlobal, locales.ModeDirect)
	}
	t.Children(func() {
		ui.DynamicOn(sideFn, func(side bool) {
			if side {
				sizeFn := func() float32 {
					sz := boxSize.Get()
					if sz.Height > 0 {
						// The dial takes what the controls beside it leave.
						return max(96, min(176, sz.Height-40, (sz.Width-44-26)*0.42))
					}
					return 160
				}
				ui.Row().Key("lay").Style(style.Grow(1), style.Basis(0), style.MinHeight(0), style.Gap(26), style.Align(style.Center)).Children(func() {
					drawDial(sizeFn)
					ui.Column().Key("controls").Style(style.Gap(12), style.Grow(1), style.Basis(0), style.MinWidth(0), style.Align(style.Start)).Children(func() {
						stateText()
						ways()
						modes()
					})
				})
			} else {
				ui.Column().Key("lay").Style(style.Grow(1), style.Basis(0), style.MinHeight(0), style.Gap(12), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
					ui.Row().Key("head").Style(style.Gap(14), style.Align(style.Center)).Children(func() {
						drawDial(float32(64))
						stateText()
					})
					ways()
					modes()
				})
			}
		})
		ui.Show(func() bool {
			b := h.busySig.Get()
			return b == "svc" || b == "takeover" || b == "core"
		}, func() {
			ui.Spinner().Style(style.Position(style.Absolute), style.Top(16), style.InsetEnd(16))
		})
	})
}

// bigChip is a large filled button of the board, with an icon before its
// label: the accent when primary, a step of grey otherwise.
func (m *mainUI) bigChip(key any, label any, icon *ui.SVG, primary bool, busy any) ui.Element {
	labelFn := readStrFn(label)
	busyFn := func() bool { return readBool(busy) }
	hovered := ui.NewSignal(false)
	bgFn := func() style.Color {
		p := m.palette()
		if hovered.Get() {
			if primary {
				return p.AccentHover
			}
			return p.Surface3
		}
		if primary {
			return p.Accent
		}
		return p.Surface2
	}
	fgFn := func() style.Color {
		p := m.palette()
		if primary {
			return p.AccentText
		}
		return p.Text2
	}
	b := ui.ButtonBase().Key(key).Style(
		style.Direction(style.Horizontal), style.Height(36),
		style.Padding(0, 14), style.Gap(7), style.Radius(11),
		style.Align(style.Center), style.NoShrink(true),
		style.Background(bgFn),
		style.Pressed(style.Scale(0.96)),
		ui.Animate(&ui.Transition{Animation: pressSpring, Colors: true, Pose: true}),
	).Label(labelFn)
	b.OnHover(hovered.Set)
	b.Children(func() {
		if icon != nil {
			ui.Show(busyFn, func() {
				ui.Spinner()
			}, func() {
				m.icon(icon, 15, fgFn, hovered)
			})
		} else {
			ui.Show(busyFn, func() {
				ui.Spinner()
			})
		}
		ui.Text(labelFn).Style(style.FontSize(13.5), style.FontWeight(620), style.TextColor(fgFn), style.SingleLine(true))
	})
	return b
}

// exitTile is the node the traffic leaves through, as large as it
// matters, how far it is, and what to do about it. A press opens the node
// sheet out of it.
func (m *mainUI) exitTile(t ui.Element) {
	c := ui.Current()
	h, d := &m.home, &m.dash
	h.ensure()
	d.ensure()
	modeKeyFn := func() string {
		s := m.stateRead()
		mode := m.settingsRead().Clash.Mode
		_ = h.viewSig.Get()
		g, _ := m.heroGroup()
		switch {
		case s.Core.Status != coremgr.StatusRunning:
			return "stopped"
		case mode == "direct":
			return "direct"
		case g == nil:
			return "none"
		}
		return "exit"
	}
	ui.Watch(modeKeyFn, func(mk, _ string) {
		if mk != "exit" {
			m.notePills(c, 0)
		}
	})
	t.Children(func() {
		ui.DynamicOn(modeKeyFn, func(mk string) {
			big := func(titleFn, subFn func() string, colFn func() style.Color) {
				t.Style(style.Justify(style.Center), style.Gap(6))
				ui.Column().Style(style.Grow(1), style.Justify(style.Center), style.Gap(6)).Children(func() {
					ui.Text(titleFn).Style(style.FontSize(26), style.FontWeight(680), style.TextColor(colFn), style.SingleLine(true))
					ui.Show(func() bool { return subFn() != "" }, func() {
						ui.Text(subFn).Style(style.FontSize(13.5), style.TextColor(m.cTextMuted))
					})
				})
			}
			switch mk {
			case "stopped":
				big(locales.CommonCoreNotRunning, locales.CoreStoppedHint, m.cTextMuted)
				return
			case "direct":
				big(locales.ModeDirect, locales.ModeDirectDesc, func() style.Color { return m.palette().Text })
				return
			case "none":
				big(locales.HomeNoGroups, func() string { return "" }, m.cTextMuted)
				return
			}
			type exitInfo struct {
				g      *ProxyGroup
				byName map[string]*ProxyGroup
				exit   string
				delay  int
				cc     string
				facts  string
			}
			exitMemo := ui.NewMemoFunc(func() exitInfo {
				_ = h.viewSig.Get()
				_ = h.delaysVer.Get()
				pending := h.pendingSig.Get()
				ip := h.ipSig.Get()
				s := m.stateRead()
				g, byName := m.heroGroup()
				if g == nil {
					return exitInfo{delay: -1}
				}
				now := g.Now
				if pending != "" {
					now = pending
				}
				path := proxyChain(g, byName, now)
				exit := path[len(path)-1]
				var item *ProxyItem
				for _, x := range []*ProxyGroup{g, byName[path[max(0, len(path)-2)]]} {
					if x == nil {
						continue
					}
					for i := range x.All {
						if x.All[i].Name == exit {
							item = &x.All[i]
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
				cc := flagOf(exit)
				if cc == "" && ip != nil && exit != "DIRECT" {
					cc = ip.CountryCode
				}
				var facts []string
				if ip != nil && exit != "DIRECT" {
					facts = append(facts, cmp.Or(ip.City, ip.Country))
				}
				if item != nil && item.Type != "" {
					facts = append(facts, item.Type)
				}
				if len(path) > 2 {
					facts = append(facts, strings.Join(path[1:len(path)-1], " → "))
				}
				if s.ProfileName != "" {
					facts = append(facts, s.ProfileName)
				}
				return exitInfo{g: g, byName: byName, exit: exit, delay: delay, cc: cc, facts: strings.Join(facts, " · ")}
			}, nil)
			t.Style(style.Justify(style.Start), style.Gap(14))
			ui.Column().Style(style.Grow(1), style.Gap(14)).Children(func() {
				ui.Row().Style(style.Gap(16), style.Align(style.Center)).Children(func() {
					ui.Row().Style(style.Width(58), style.Height(58), style.Radius(16), style.Background(m.cSurface2), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
						ui.DynamicOn(func() string { return exitMemo.Get().cc }, func(cc string) {
							if svg := svgImage("assets/flags/" + strings.ToLower(cc) + ".svg"); cc != "" && svg != nil {
								ui.Box().Style(style.Width(36), style.Height(27), style.Radius(5), style.Overflow(style.Clip)).Children(func() {
									ui.Image(svg).Style(style.Width(style.Fill), style.Height(style.Fill))
								})
							} else {
								ui.Icon(icGlobe2).Style(style.FontSize(24), style.TextColor(m.cTextMuted))
							}
						})
					})
					names := ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(4))
					namesSize := names.Size()
					names.Children(func() {
						// The name is as large as its place lets it be: a long one
						// steps down, to the least that still reads, before it is cut.
						ui.DynamicOn(func() string { return exitMemo.Get().exit }, func(exitName string) {
							name := stripFlag(exitName)
							sizeFn := func() float32 {
								size := float32(26)
								if room := namesSize.Get().Width; room > 0 {
									for size > 19 {
										if l := ui.ShapeText(name, style.Of(style.FontSize(size), style.FontWeight(680)), 0); l.Width <= room {
											break
										}
										size -= 0.5
									}
								}
								return size
							}
							ui.Text(name).Key("name-"+exitName).Style(
								style.FontSize(sizeFn), style.FontWeight(680),
								style.LetterSpacing(-0.3), style.SingleLine(true),
								ui.Animate(&ui.Transition{Pose: true, Colors: true, Animation: ui.Animation{Duration: 340 * time.Millisecond, Ease: easeOut}}),
								style.Enter(style.Opacity(0), style.Y(10)),
							)
						})
						ui.Show(func() bool { return exitMemo.Get().facts != "" }, func() {
							ui.Text(func() string { return exitMemo.Get().facts }).Style(style.FontSize(13.5), style.TextColor(m.cTextMuted), style.SingleLine(true))
						})
					})
					ui.Column().Style(style.Align(style.End), style.Gap(6), style.NoShrink(true)).Children(func() {
						bars := ui.Box().Style(style.Width(23), style.Height(16))
						ui.Effect(func() {
							_ = exitMemo.Get()
							bars.Repaint()
						})
						bars.Draw(func(pt *ui.Painter, r ui.Rect) {
							p := m.palette()
							delay := exitMemo.Peek().delay
							lit := 0
							switch {
							case delay <= 0:
							case delay < 120:
								lit = 4
							case delay < 250:
								lit = 3
							case delay < 500:
								lit = 2
							default:
								lit = 1
							}
							for i := 0; i < 4; i++ {
								bh := float32(5 + i*11/3)
								col := p.Surface3
								if i < lit {
									col = p.Text2
								}
								pt.Fill(ui.Rect{X: r.X + float32(i)*6, Y: r.Y + r.H - bh, W: 4, H: bh}, col, 2)
							}
						})
						ui.Row().Style(style.Gap(3), style.Align(style.Baseline)).Children(func() {
							delayKindFn := func() string {
								if h.testingSig.Get() {
									return "testing"
								}
								dl := exitMemo.Get().delay
								switch {
								case dl > 0:
									return "ms"
								case dl == 0:
									return "timeout"
								default:
									return "none"
								}
							}
							ui.DynamicOn(delayKindFn, func(kind string) {
								switch kind {
								case "testing":
									ui.Text("…").Style(style.FontSize(40), style.FontWeight(680), style.TextColor(m.cTextMuted))
								case "ms":
									ui.Text(func() string { return fmt.Sprint(exitMemo.Get().delay) }).Style(style.FontSize(44), style.FontWeight(680), style.LetterSpacing(-0.8), style.FontFeatures("tnum")).ContentTransition(numRoll)
									ui.Text("ms").Style(style.FontSize(15), style.TextColor(m.cTextMuted))
								case "timeout":
									ui.Text(locales.CommonTimeout).Style(style.FontSize(24), style.FontWeight(650), style.TextColor(m.cDanger))
								default:
									ui.Text("—").Style(style.FontSize(30), style.FontWeight(500), style.TextColor(m.cFaint))
								}
							})
						})
					})
				})
				ui.Spacer()
				m.routePills()
				ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
					m.bigChip("change", locales.HomeChangeNode, icLayoutGrid, true, false).OnClick(func() {
						m.noteTile("exit", t)
						m.openSheet("exit")
					})
					m.bigChip("auto", locales.HomeAutoFastest, icZap, false, d.autoBusySig).OnClick(func() {
						g, _ := m.heroGroup()
						if !d.autoBusy && g != nil && g.Type == "Selector" {
							m.autoFastest(g)
						}
					})
				})
			})
		})
	})
}

// modeTile is the three modes, one under another, the soft fill behind the
// one in use sliding to the one chosen.
func (m *mainUI) modeTile(t ui.Element) {
	a := m.a
	curFn := func() string { return m.settingsRead().Clash.Mode }
	t.Style(style.Padding(12), style.Gap(4))
	thumb := segThumb{t.ID()}
	t.Children(func() {
		for _, md := range []string{"rule", "global", "direct"} {
			onFn := func() bool { return curFn() == md }
			labelFn := func() string { return m.T("mode." + md) }
			hotMode := ui.NewSignal(false)
			b := ui.ButtonBase().Key(md).Style(
				style.Direction(style.Horizontal), style.Grow(1), style.Basis(0),
				style.MinHeight(36), style.Padding(0, 16), style.Gap(10),
				style.Radius(13), style.Align(style.Center),
				style.Background(func() style.Color {
					if hotMode.Get() && !onFn() {
						return m.cSurface2()
					}
					return style.Color{}
				}),
				hoverFade,
			).Label(labelFn)
			b.OnHover(hotMode.Set)
			fg := ui.AnimateColorTo(func() style.Color {
				p := m.palette()
				if onFn() {
					return p.AccentFg
				}
				return p.TextMuted
			}, ui.Animation{Duration: 200 * time.Millisecond})
			b.Children(func() {
				ui.Show(onFn, func() {
					ui.Box().Key("thumb").Style(
						style.Position(style.Absolute), style.Left(0), style.Top(0), style.Right(0), style.Bottom(0),
						style.Radius(13), style.Background(m.cAccentSoft),
						ui.Animate(&ui.Transition{Animation: segSlide, Position: true, Size: true, Colors: true, Shadow: true, Match: thumb}),
					)
				})
				ui.Text(labelFn).Style(
					style.FontSize(17), style.FontWeight(620), style.SingleLine(true),
					style.Grow(1), style.ZIndex(1), style.TextColor(fg.Get),
				)
				ui.Show(onFn, func() {
					ui.Icon(icCheck).Key("check").Style(style.FontSize(17), style.TextColor(m.cAccentFg), style.ZIndex(1), checkIn)
				})
			})
			// The mode in use, pressed again, opens the sheet of the modes.
			b.OnClick(func() {
				if onFn() {
					m.noteTile("mode", t)
					m.openSheet("mode")
					return
				}
				st := m.st
				st.Clash.Mode = md // at once; the settings confirm
				m.setSettings(st)
				m.run(locales.CommonFailed(), func() error { return Core{a}.SetMode(context.Background(), md) }, nil)
			})
		}
	})
}

// speedTile is the speed now, large, over the last half minute in bars
// that slide in from the end.
func (m *mainUI) speedTile(t ui.Element) {
	c := ui.Current()
	t.Style(style.Gap(2))
	t.Children(func() {
		line := func(icon *ui.SVG, colFn func() style.Color, vFn func() int64, size float32) {
			weight := style.Weight(600)
			if size > 24 {
				weight = style.Weight(680)
			}
			ui.Row().Style(style.Gap(6), style.Align(style.Baseline)).Children(func() {
				ui.Icon(icon).Style(style.FontSize(size*0.55), style.TextColor(colFn))
				ui.Text(func() string { num, _, _ := strings.Cut(fmtRate(vFn()), " "); return num }).Style(
					style.FontSize(size), style.FontWeight(weight),
					style.LetterSpacing(-0.4), style.FontFeatures("tnum"),
				).ContentTransition(numRoll)
				ui.Text(func() string { _, unit, _ := strings.Cut(fmtRate(vFn()), " "); return unit }).Style(style.FontSize(13.5), style.TextColor(m.cTextMuted))
			})
		}
		line(icArrowDown, func() style.Color { return m.palette().Accent }, func() int64 { return m.nowSig.Get().Down }, 32)
		line(icArrowUp, m.cAccent2, func() int64 { return m.nowSig.Get().Up }, 20)
		chart := ui.Box().Style(style.Grow(1), style.MinHeight(36), style.Margin(10, 0, 0))
		ui.Effect(func() {
			_ = m.trafficVer.Get()
			chart.Repaint()
		})
		chart.Draw(func(pt *ui.Painter, r ui.Rect) {
			p := m.palette()
			rtl := c.Direction() == ui.RightToLeft
			_ = m.trafficVer.Peek()
			const n = 26
			down := m.down[len(m.down)-n-1:]
			var peak int64 = 64 * 1024
			for _, v := range down {
				peak = max(peak, v)
			}
			frac := float32(pt.Now().Sub(m.sampleAt).Seconds())
			if frac < 1 && frac >= 0 {
				pt.RepaintNext()
			} else {
				frac = 1
			}
			bw := r.W / n
			pt.Clip(r, 0, func() {
				for k := 0; k < len(down); k++ {
					v := down[len(down)-1-k]
					bh := max(3, r.H*float32(math.Sqrt(float64(v)/float64(peak))))
					x := r.X + r.W - (float32(k)+frac)*bw
					if rtl {
						x = r.X + (float32(k)+frac-1)*bw
					}
					col := p.Surface3
					if k == 0 {
						col = p.Accent
					}
					pt.Fill(ui.Rect{X: x + 1.5, Y: r.Y + r.H - bh, W: bw - 3, H: bh}, col, 2)
				}
			})
		})
	})
}

// routesTile is the other groups and where each leaves, as keys that
// open a menu of their nodes.
func (m *mainUI) routesTile(t ui.Element) {
	h := &m.home
	h.ensure()
	groupsMemo := ui.NewMemoFunc(func() []*ProxyGroup {
		_ = h.viewSig.Get()
		hero, _ := m.heroGroup()
		var gs []*ProxyGroup
		for i := range h.view.Groups {
			g := &h.view.Groups[i]
			if g != hero && !g.Hidden && (g.Type == "Selector" || g.Type == "URLTest" || g.Type == "Fallback") && len(gs) < 4 {
				gs = append(gs, g)
			}
		}
		return gs
	}, nil)
	type routeInfoData struct {
		exit, cc string
		delay    int
	}
	quiet := ui.AnimateTo(func() float32 { return map[bool]float32{true: 0.45, false: 1}[m.settingsRead().Clash.Mode != "rule"] }, ui.Animation{Duration: 250 * time.Millisecond, NonMotion: true})
	t.Style(style.Padding(10), style.Gap(6), ui.LiveOpacity(quiet))
	t.Children(func() {
		ui.Show(func() bool { return len(groupsMemo.Get()) == 0 }, func() {
			ui.Column().Style(style.Grow(1), style.Justify(style.Center), style.Align(style.Center)).Children(func() {
				ui.Text(locales.HomeNoOtherRoutes).Style(style.FontSize(13.5), style.TextColor(m.cTextMuted))
			})
		}, func() {
			colsFn := func() style.TrackList { return style.Repeat(2, style.Fr(1)) }
			ui.Box().Style(style.Grow(1), style.Columns(colsFn), style.Gap(6), style.Align(style.Stretch)).Children(func() {
				ui.For(groupsMemo.Get, func(g *ProxyGroup) string { return g.Name }, func(initG *ProxyGroup) {
					gName := initG.Name
					routeInfo := ui.NewMemoFunc(func() routeInfoData {
						_ = h.viewSig.Get()
						_ = h.delaysVer.Get()
						_, byName := m.heroGroup()
						g := byName[gName]
						if g == nil {
							return routeInfoData{delay: -1}
						}
						path := proxyChain(g, byName, g.Now)
						exit := path[len(path)-1]
						delay := -1
						for _, it := range g.All {
							if it.Name == g.Now {
								delay = it.Delay
							}
						}
						if v, ok := h.delays[exit]; ok {
							delay = v
						}
						return routeInfoData{exit: exit, cc: flagOf(exit), delay: delay}
					}, nil)
					b := ui.ButtonBase().Key(gName).Style(
						style.Direction(style.Vertical), style.Grow(1), style.Basis(0),
						style.MinWidth(0), style.Justify(style.Center), style.Align(style.Stretch),
						style.Gap(5), style.Padding(0, 16), style.Radius(14),
						style.Background(m.cSurface2),
						style.Hover(style.Background(style.Palette.SurfaceHover)),
						style.Pressed(style.Scale(0.975)),
						ui.Animate(&ui.Transition{Animation: pressSpring, Colors: true, Pose: true}),
					).Label(gName)
					b.Children(func() {
						ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
							ui.Text(gName).Style(style.FontSize(13.5), style.TextColor(m.cTextMuted), style.SingleLine(true), style.Grow(1), style.Basis(0))
							ui.DynamicOn(func() int {
								d := routeInfo.Get().delay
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
									ui.Text(func() string { return fmt.Sprintf("%d ms", routeInfo.Get().delay) }).Style(style.FontSize(13), style.TextColor(m.cTextMuted), style.FontFeatures("tnum")).ContentTransition(numRoll)
								case 0:
									ui.Text(locales.CommonTimeout).Style(style.FontSize(13), style.TextColor(m.cDanger))
								}
							})
						})
						ui.Row().Style(style.Gap(7), style.Align(style.Center)).Children(func() {
							ui.DynamicOn(func() string { return routeInfo.Get().cc }, func(cc string) {
								if cc != "" {
									m.flagSmall(cc)
								}
							})
							ui.DynamicOn(func() string { return routeInfo.Get().exit }, func(ex string) {
								ui.Text(stripFlag(ex)).Key("n-"+ex).Style(
									style.FontSize(17), style.FontWeight(650), style.SingleLine(true), style.Shrink(1),
									ui.Animate(&ui.Transition{Pose: true, Colors: true, Animation: ui.Animation{Duration: 300 * time.Millisecond, Ease: easeOut}}),
									style.Enter(style.Opacity(0), style.Y(8)),
								)
							})
						})
					})
					key := "group:" + gName
					m.registerTileEl(key, b)
					b.OnClick(func() {
						m.noteTile(key, b)
						m.openSheet(key)
					})
				})
			})
		})
	})
}

// selectIn chooses a node of a group other than the one the page leads
// with.
func (m *mainUI) selectIn(group, name string) {
	h, a := &m.home, m.a
	h.ensure()
	m.run(locales.ProxiesSelectFailed(), func() error { return Proxies{a}.Select(context.Background(), group, name) }, func(error) {
		h.loaded = homeKey{}
		m.loadDash(nil)
	})
}

// appsTile is who moves the most now: their shares in one bar, the one
// under the pointer lit, and the first four by name.
func (m *mainUI) appsTile(t ui.Element) {
	d := &m.dash
	d.ensure()
	type appEntry struct {
		name string
		rate int64
		n    int
	}
	type appsData struct {
		list   []*appEntry
		shares []*appEntry
		top4   []*appEntry
		total  int64
	}
	appsMemo := ui.NewMemoFunc(func() appsData {
		_ = m.connsVer.Get()
		byName := map[string]*appEntry{}
		var order []*appEntry
		for _, cn := range m.connList {
			name := cmp.Or(cn.Metadata.Process, cn.Metadata.Host, cn.Metadata.DestinationIP)
			a := byName[name]
			if a == nil {
				a = &appEntry{name: name}
				byName[name] = a
				order = append(order, a)
			}
			a.rate += cn.DownloadSpeed + cn.UploadSpeed
			a.n++
		}
		list := slices.Clone(order)
		sort.SliceStable(list, func(i, j int) bool {
			return cmp.Or(cmp.Compare(list[j].rate, list[i].rate), cmp.Compare(list[j].n, list[i].n), strings.Compare(list[i].name, list[j].name)) < 0
		})
		shares := slices.Clone(list[:min(8, len(list))])
		slices.SortStableFunc(shares, func(x, y *appEntry) int { return strings.Compare(x.name, y.name) })
		var total int64
		for _, a := range shares {
			total += a.rate
		}
		return appsData{list: list, shares: shares, top4: list[:min(4, len(list))], total: total}
	}, nil)
	t.Style(style.Gap(12))
	t.Children(func() {
		ui.Show(func() bool { return len(appsMemo.Get().list) == 0 }, func() {
			ui.Column().Style(style.Grow(1), style.Justify(style.Center), style.Align(style.Center)).Children(func() {
				ui.Text(locales.ConnEmpty).Style(style.FontSize(13.5), style.TextColor(m.cTextMuted))
			})
		}, func() {
			ui.Row().Key("share").Style(style.Height(12), style.Gap(2), style.Radius(6), style.Overflow(style.Clip), style.NoShrink(true)).Children(func() {
				ui.For(func() []*appEntry { return appsMemo.Get().shares }, func(a *appEntry) string { return a.name }, func(initA *appEntry) {
					name := initA.name
					shareAnim := ui.AnimateTo(func() float32 {
						data := appsMemo.Get()
						rate := int64(0)
						for _, x := range data.shares {
							if x.name == name {
								rate = x.rate
								break
							}
						}
						return float32(rate+1) / float32(data.total+int64(len(data.shares)))
					}, ui.Animation{Duration: 900 * time.Millisecond, Ease: easeStd})
					bg := ui.AnimateColorTo(func() style.Color {
						p := m.palette()
						if d.hotAppSig.Get() == name {
							return p.Accent
						}
						data := appsMemo.Get()
						for i, x := range data.shares {
							if x.name == name && i%2 == 1 {
								return p.BorderStrong
							}
						}
						return p.Surface3
					}, ui.Animation{Duration: 160 * time.Millisecond})
					ui.Box().Key(name).Style(style.Basis(0), style.MinWidth(3), style.Grow(shareAnim.Get), style.Background(bg.Get))
				})
			})
			ui.Column().Style(style.Gap(2), style.Margin(0, -8, 0, -8)).Children(func() {
				ui.For(func() []*appEntry { return appsMemo.Get().top4 }, func(a *appEntry) string { return a.name }, func(initA *appEntry) {
					name := initA.name
					rateFn := func() int64 {
						for _, x := range appsMemo.Get().top4 {
							if x.name == name {
								return x.rate
							}
						}
						return 0
					}
					row := ui.Row().Key(name).Style(
						style.Gap(8), style.Padding(5, 8), style.Radius(9), style.Align(style.Baseline),
						style.Hover(style.Background(style.Palette.SurfaceHover)), hoverFade,
					)
					row.OnHover(func(in bool) {
						if in {
							d.hotApp = name
							d.hotAppSig.Set(name)
						} else if d.hotApp == name {
							d.hotApp = ""
							d.hotAppSig.Set("")
						}
					})
					row.Children(func() {
						ui.Text(name).Style(style.FontSize(14.5), style.FontWeight(600), style.SingleLine(true), style.Grow(1), style.Basis(0))
						ui.Text(func() string { return fmtRate(rateFn()) }).Style(style.FontSize(13), style.TextColor(m.cTextMuted), style.FontFeatures("tnum"), style.SingleLine(true)).ContentTransition(numRoll)
					})
				})
			})
		})
	})
}

// todayTile is today's traffic, large, and the last seven days in bars,
// today's in the accent.
func (m *mainUI) todayTile(t ui.Element) {
	c := ui.Current()
	d := &m.dash
	d.ensure()
	t.Style(style.Gap(2))
	t.Children(func() {
		ui.Row().Style(style.Gap(4), style.Align(style.Baseline)).Children(func() {
			ui.Text(func() string {
				_ = d.totalsVer.Get()
				num, _, _ := strings.Cut(fmtBytes(d.today), " ")
				return num
			}).Style(style.FontSize(32), style.FontWeight(680), style.LetterSpacing(-0.4), style.FontFeatures("tnum")).ContentTransition(numRoll)
			ui.Text(func() string {
				_ = d.totalsVer.Get()
				_, unit, _ := strings.Cut(fmtBytes(d.today), " ")
				return unit
			}).Style(style.FontSize(14), style.TextColor(m.cTextMuted))
		})
		ui.Text(func() string {
			_ = d.totalsVer.Get()
			return locales.HomeMonth(fmtBytes(d.month))
		}).Style(style.FontSize(13.5), style.TextColor(m.cTextMuted), style.SingleLine(true))
		weekChart := ui.Box().Style(style.Grow(1), style.MinHeight(36), style.Margin(12, 0, 0))
		ui.Effect(func() {
			_ = d.totalsVer.Get()
			weekChart.Repaint()
		})
		weekChart.Draw(func(pt *ui.Painter, r ui.Rect) {
			p := m.palette()
			rtl := c.Direction() == ui.RightToLeft
			_ = d.totalsVer.Peek()
			week := slices.Clone(d.week)
			if len(week) == 0 {
				week = []int64{d.today}
			}
			week[len(week)-1] = max(week[len(week)-1], d.today)
			var peak int64 = 1
			for _, v := range week {
				peak = max(peak, v)
			}
			bw := r.W / 7
			off := 7 - len(week)
			for i, v := range week {
				bh := max(4, r.H*float32(v)/float32(peak))
				col := p.Surface3
				if i == len(week)-1 {
					col = p.Accent
				}
				x := r.X + float32(i+off)*bw + 4
				if rtl {
					x = r.X + r.W - float32(i+off+1)*bw + 4
				}
				pt.Fill(ui.Rect{X: x, Y: r.Y + r.H - bh, W: bw - 8, H: bh}, col, 4)
			}
		})
	})
}

// nodeTile is a node as a key: its flag and how far it is along the top,
// what it is and its name below; the accent's soft fill when chosen. The
// delay is a button of its own, which tests the node; it is returned too.
func (m *mainUI) nodeTile(key any, it *ProxyItem, delay any, active any, testing any) (ui.Element, ui.Element) {
	delayFn := func() int { return readInt(delay) }
	activeFn := func() bool { return readBool(active) }
	testingFn := func() bool { return readBool(testing) }
	hotNode := ui.NewSignal(false)
	b := ui.ButtonBase().Key(key).Style(
		style.Direction(style.Vertical), style.Height(104),
		style.Padding(12, 14), style.Radius(16), style.MinWidth(0),
		style.Align(style.Stretch),
		style.Background(func() style.Color {
			if activeFn() {
				return m.cAccentSoft()
			}
			if hotNode.Get() {
				return m.cSurface3()
			}
			return m.cSurface2()
		}),
		style.Pressed(style.Scale(0.965)),
		ui.Animate(&ui.Transition{Animation: pressSpring, Colors: true, Pose: true}),
	).Tooltip(it.Name)
	b.OnHover(hotNode.Set)
	var test ui.Element
	b.Children(func() {
		ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
			if cc := flagOf(it.Name); cc != "" {
				m.flagSmall(cc)
			} else if it.IsGroup {
				ui.Icon(icLayers).Style(style.FontSize(14), style.TextColor(m.cTextMuted))
			}
			ui.Spacer()
			test = ui.ButtonBase().Key("delay").Style(
				style.Direction(style.Horizontal), style.Height(24),
				style.Padding(0, 6), style.MarginEnd(-6), style.Radius(7),
				style.Align(style.Baseline), style.Justify(style.Center), style.NoShrink(true),
				style.Hover(style.Background(style.Palette.SurfacePressed)),
				hoverFade,
			)
			freshDelay(test, delayFn, testingFn)
			test.Children(func() {
				kindFn := func() string {
					if testingFn() {
						return "testing"
					}
					d := delayFn()
					switch {
					case d > 0:
						return "ms"
					case d == 0:
						return "timeout"
					default:
						return "none"
					}
				}
				ui.DynamicOn(kindFn, func(kind string) {
					switch kind {
					case "testing":
						ui.Spinner()
					case "ms":
						ui.Text(func() string { return fmt.Sprint(delayFn()) }).Style(style.FontSize(15), style.FontWeight(650), style.FontFeatures("tnum")).ContentTransition(numRoll)
						ui.Text("ms").Style(style.FontSize(11.5), style.TextColor(m.cTextMuted), style.MarginStart(1))
					case "timeout":
						ui.Text(locales.CommonTimeout).Style(style.FontSize(12.5), style.FontWeight(600), style.TextColor(m.cDanger))
					default:
						ui.Text("—").Style(style.FontSize(14), style.TextColor(m.cFaint))
					}
				})
			})
		})
		ui.Spacer()
		// Its last tests, as a trail: how steady it is, beside how fast.
		if len(it.History) >= 2 {
			m.trail("trail", historyVals(it.History), 0, 14, func() style.Color { return m.palette().Accent.Alpha(0.85) }).Style(style.Margin(0, 0, 4))
		} else {
			ui.Box().Style(style.Height(14), style.Margin(0, 0, 4))
		}
		sub := it.Type
		if it.IsGroup && it.Now != "" {
			sub = "→ " + it.Now
		}
		ui.Text(sub).Style(style.FontSize(12), style.TextColor(m.cTextMuted), style.SingleLine(true))
		ui.Text(stripFlag(it.Name)).Style(
			style.FontSize(15), style.FontWeight(620), style.SingleLine(true), style.Margin(2, 0, 0),
			style.TextColor(func() style.Color {
				p := m.palette()
				if activeFn() {
					return p.AccentFg
				}
				return p.Text
			}),
		)
	})
	return b, test
}

// historyVals is delay tests as a trail draws them.
func historyVals(h []int) []float64 {
	out := make([]float64, len(h))
	for i, d := range h {
		out[i] = float64(d)
	}
	return out
}

// takeoverDial is the switch that takes traffic over, size wide: the
// app's star on a disc, grey and turned aside while traffic goes its own
// way, upright in the band's blue as the app takes it over. A press takes
// traffic over the way chosen, or lets it go; it starts a stopped core.
func (m *mainUI) takeoverDial(size any) {
	h, d, a := &m.home, &m.dash, m.a
	h.ensure()
	d.ensure()
	onFn := func() bool {
		s := m.stateRead()
		return s.Core.Status == coremgr.StatusRunning && (s.SystemProxy || s.Tun)
	}
	setTakeover := func(sys, tun bool) {
		m.setHomeBusy("takeover")
		m.run(locales.CommonFailed(), func() error {
			_, err := (SettingsService{a}).Patch(context.Background(), map[string]any{
				"systemProxy": map[string]any{"enabled": sys}, "tun": map[string]any{"enabled": tun},
			})
			return err
		}, func(error) { m.setHomeBusy("") })
	}
	useTun := func() bool {
		s := m.state
		if s.TunAvailable {
			return true
		}
		if s.Service.Supported && h.busy == "" {
			m.setHomeBusy("svc")
			m.run("", func() error { a.installServiceForTun(); return nil }, func(error) { m.setHomeBusy("") })
		}
		return false
	}
	var szWidth, szHeight, szRadius style.Attr
	switch size.(type) {
	case float32, float64, int:
		f := readFloat(size)
		szWidth, szHeight, szRadius = style.Width(f), style.Height(f), style.Radius(f/2)
	default:
		sz := ui.AnimateTo(func() float32 { return readFloat(size) }, ui.Animation{Duration: 280 * time.Millisecond, Ease: easeStd})
		szWidth = style.Width(sz.Get)
		szHeight = style.Height(sz.Get)
		szRadius = style.Radius(func() float32 { return sz.Get() / 2 })
	}
	lit := ui.AnimateTo(func() float32 { return b2f(onFn()) }, ui.Animation{Spring: ui.SpringOptions{Stiffness: 110, Damping: 11}})
	hovered := ui.NewSignal(false)
	hover := ui.AnimateTo(func() float32 { return b2f(hovered.Get()) }, ui.Animation{Duration: 140 * time.Millisecond, NonMotion: true})
	dial := ui.ButtonBase().Key("dial").Style(
		style.NoShrink(true), style.Cursor(style.CursorPointer),
		szWidth, szHeight, szRadius,
		style.Pressed(style.Scale(0.96)),
		ui.Animate(&ui.Transition{Animation: pressSpring, Pose: true}),
	).Label(locales.HomeTakeover)
	dial.OnHover(hovered.Set)
	ui.Effect(func() {
		_ = m.stateRead()
		_ = lit.Get()
		_ = hover.Get()
		dial.Repaint()
	})
	dial.Draw(func(pt *ui.Painter, r ui.Rect) {
		p := m.palette()
		s := ui.Untrack(m.stateRead)
		litVal := lit.Peek()
		hovVal := hover.Peek()
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		l := float32(math.Max(0, math.Min(1, float64(litVal))))
		bg := p.Surface2.Mix(p.Surface3, hovVal).Mix(p.Card.Mix(p.Accent, 0.16+0.04*hovVal), l)
		pt.FillPath((&ui.Path{}).Circle(cx, cy, r.W/2), bg)
		switch s.Core.Status {
		case coremgr.StatusError:
			pt.StrokePath((&ui.Path{}).Circle(cx, cy, r.W/2-1), 1.5, p.Danger.Alpha(0.8))
		case coremgr.StatusRunning:
		default:
			pt.StrokePath((&ui.Path{}).Circle(cx, cy, r.W/2-1).Dash(0, 3, 5), 1.5, p.Warning.Alpha(0.9))
		}
		turn := (1 - litVal) * -38
		star := r.W * 0.62
		pt.Transform(ui.Translation(-cx, -cy).Then(ui.Scaling(0.92+0.08*l, 0.92+0.08*l)).Then(ui.Translation(cx, cy)).Around(0, 0), func() {
			if l < 0.999 {
				drawCompass(pt, cx, cy, star, monoLook(p.Faint, turn))
			}
			if l > 0.01 {
				drawCompass(pt, cx, cy, star, compassLook{Turn: turn, Alpha: l})
			}
		})
	})
	dial.OnClick(func() {
		s := m.state
		running := s.Core.Status == coremgr.StatusRunning
		on := running && (s.SystemProxy || s.Tun)
		switch {
		case h.busy != "":
		case !running:
			m.setHomeBusy("core")
			m.run(locales.CommonFailed(), func() error { return Core{a}.Restart(context.Background()) }, func(error) { m.setHomeBusy("") })
		case on:
			setTakeover(false, false)
		case d.method == "tun" || (d.method == "" && m.st.Tun.Enabled):
			if useTun() {
				setTakeover(false, true)
			}
		default:
			setTakeover(true, false)
		}
	})
}

// heroGroup is the group whose exit leads the page: the global one in
// global mode, else the first that chooses.
func (m *mainUI) heroGroup() (*ProxyGroup, map[string]*ProxyGroup) {
	v := &m.home.view
	byName := map[string]*ProxyGroup{}
	var first *ProxyGroup
	for i := range v.Groups {
		g := &v.Groups[i]
		byName[g.Name] = g
		if first == nil && !g.Hidden && (g.Type == "Selector" || g.Type == "URLTest" || g.Type == "Fallback") {
			first = g
		}
	}
	if v.Global != nil {
		byName[v.Global.Name] = v.Global
		if m.st.Clash.Mode == "global" {
			return v.Global, byName
		}
	}
	return first, byName
}

func (m *mainUI) homeSelect(group, name string) {
	h, a := &m.home, m.a
	h.ensure()
	h.pending = name
	h.pendingSig.Set(name)
	m.run(locales.ProxiesSelectFailed(), func() error { return Proxies{a}.Select(context.Background(), group, name) }, func(err error) {
		if err != nil {
			h.pending = ""
			h.pendingSig.Set("")
		}
		h.loaded = homeKey{}
		m.loadDash(nil)
	})
}

// homeTest tests a group's delays, then does what follows, if anything.
func (m *mainUI) homeTest(g *ProxyGroup, then func(res map[string]int)) {
	h, a := &m.home, m.a
	h.ensure()
	h.testing = true
	h.testingSig.Set(true)
	group, url, members := g.Name, g.TestURL, g.All
	win := m.window()
	go func() {
		res, err := (Proxies{a}).GroupDelay(context.Background(), group, url)
		if err != nil {
			m.notice(Notice{Level: "error", Message: locales.ProxiesTestFailed(), Detail: err.Error()})
		}
		apply := func() {
			h.testing = false
			h.testingSig.Set(false)
			if err == nil {
				h.delays = map[string]int{}
				for _, it := range members {
					h.delays[it.Name] = res[it.Name]
				}
				h.delaysVer.Update(func(v uint64) uint64 { return v + 1 })
				if then != nil {
					then(res)
				}
			}
			h.loaded = homeKey{}
			m.loadDash(nil)
		}
		if win != nil {
			win.Update(apply)
		} else {
			apply()
		}
	}()
}

// autoFastest tests the group and chooses its fastest node.
func (m *mainUI) autoFastest(g *ProxyGroup) {
	d := &m.dash
	d.ensure()
	d.autoBusy = true
	d.autoBusySig.Set(true)
	group := g.Name
	m.homeTest(g, func(res map[string]int) {
		d.autoBusy = false
		d.autoBusySig.Set(false)
		best, bd := "", math.MaxInt
		for name, v := range res {
			if v > 0 && v < bd {
				best, bd = name, v
			}
		}
		if best != "" {
			m.homeSelect(group, best)
		}
	})
}

// boardGlide is how long the board's tiles take to their places in a new
// layout.
const boardGlide = 420 * time.Millisecond

// boardLayout places the board's tiles for a board w wide: the switch and
// the exit side by side, then the traffic and today's total, in two rows of
// two on a narrower board too, and one under another on a narrow one. Heights follow what a tile holds, not the window, so
// that no tile stands large and empty.
//
// more is how much taller than one line the exit tile's route pills stand,
// wrapped to its width: its row grows by that, so that no line of pills
// is cut.
func boardLayout(w, more float32) (places map[string]ui.Rect, height float32, layout string) {
	const gap = 12
	places = map[string]ui.Rect{}
	y := float32(0)
	row := func(h float32, keys []string, weights []float32) {
		total := float32(0)
		for _, v := range weights {
			total += v
		}
		free := w - gap*float32(len(keys)-1)
		x := float32(0)
		for i, key := range keys {
			cw := free * weights[i] / total
			places[key] = ui.Rect{X: x, Y: y, W: cw, H: h}
			x += cw + gap
		}
		y += h + gap
	}
	switch {
	case w >= 880:
		layout = "wide"
		row(232+more, []string{"compass", "exit"}, []float32{5.4, 6.6})
		row(184, []string{"speed", "today"}, []float32{8.6, 3.4})
	case w >= 560:
		layout = "mid"
		row(252+more, []string{"compass", "exit"}, []float32{1, 1})
		row(184, []string{"speed", "today"}, []float32{1.8, 1})
	default:
		layout = "narrow"
		row(262, []string{"compass"}, []float32{1})
		row(252+more, []string{"exit"}, []float32{1})
		row(188, []string{"speed"}, []float32{1})
		row(176, []string{"today"}, []float32{1})
	}
	// A change of the pills' lines glides the tiles as a new layout does.
	return places, y - gap, fmt.Sprint(layout, "/", more)
}

// trafficTile is the traffic now: the speed, large, over its last half
// minute, and beside it who moves the most, a region of its own that
// opens the connections out of it. On a narrow tile the speed has it all.
func (m *mainUI) trafficTile(t ui.Element) {
	tileSize := t.Size()
	t.Children(func() {
		ui.Row().Style(style.Grow(1), style.Basis(0), style.MinHeight(0), style.Gap(16), style.Align(style.Stretch)).Children(func() {
			m.speedTile(ui.Column().Key("rate").Style(style.Grow(1), style.Basis(0), style.MinWidth(0)))
			showAppsFn := func() bool {
				w := tileSize.Get().Width
				return w == 0 || w >= 380
			}
			ui.Show(showAppsFn, func() {
				widthFn := func() float32 {
					w := tileSize.Get().Width
					return max(170, min(300, w*0.42))
				}
				apps := ui.ButtonBase().Key("apps").Style(
					style.Direction(style.Vertical), style.Width(widthFn),
					style.NoShrink(true), style.Padding(12, 14), style.Margin(-8, -10, -8, 0),
					style.Radius(14), style.Align(style.Stretch),
					style.Hover(style.Background(style.Palette.SurfaceHover)),
					style.Pressed(style.Scale(0.98)),
					ui.Animate(&ui.Transition{Animation: pressSpring, Colors: true, Pose: true}),
				).Label(locales.HomeWhoUses)
				m.registerTileEl("apps", apps)
				m.appsTile(apps)
				apps.OnClick(func() {
					m.noteTile("apps", apps)
					m.openSheet("apps")
				})
			})
		})
	})
}

// pillH is the height of a route pill.
const pillH = 30

// notePills keeps how tall the route pills were laid out, for the board
// to size the exit tile by.
func (m *mainUI) notePills(c *ui.Context, h float32) {
	if h != m.home.pillsH {
		m.home.pillsH = h
		m.home.ensure()
		m.home.pillsHSig.Set(h)
	}
}

// routePills are the other groups and where each leaves, small, under the
// exit they share its tile with: each opens its group's sheet out of it.
// Out of the rule mode they recede, as the rules no longer pick them.
func (m *mainUI) routePills() {
	c := ui.Current()
	h := &m.home
	h.ensure()
	groupsMemo := ui.NewMemoFunc(func() []*ProxyGroup {
		_ = h.viewSig.Get()
		hero, _ := m.heroGroup()
		var gs []*ProxyGroup
		for i := range h.view.Groups {
			g := &h.view.Groups[i]
			if g != hero && !g.Hidden && (g.Type == "Selector" || g.Type == "URLTest" || g.Type == "Fallback") && len(gs) < 6 {
				gs = append(gs, g)
			}
		}
		return gs
	}, nil)
	type pillInfoData struct {
		exit, cc string
		delay    int
	}
	ui.Show(func() bool { return len(groupsMemo.Get()) > 0 }, func() {
		quiet := ui.AnimateTo(func() float32 { return map[bool]float32{true: 0.45, false: 1}[m.settingsRead().Clash.Mode != "rule"] }, ui.Animation{Duration: 250 * time.Millisecond, NonMotion: true})
		// The pills keep their lines whole: the board makes the tile as tall
		// as they wrap to, three lines at most, and any further line is left out whole.
		row := ui.Row().Key("routes").Style(
			style.Gap(6), style.Wrap(true), style.Overflow(style.Clip),
			style.NoShrink(true), style.MaxHeight(3*pillH+2*6), ui.LiveOpacity(quiet),
		)
		rowSize := row.Size()
		ui.Watch(func() float32 { return rowSize.Get().Height }, func(hh, _ float32) {
			m.notePills(c, hh)
		})
		row.Children(func() {
			ui.For(groupsMemo.Get, func(g *ProxyGroup) string { return g.Name }, func(initG *ProxyGroup) {
				gName := initG.Name
				pillInfo := ui.NewMemoFunc(func() pillInfoData {
					_ = h.viewSig.Get()
					_ = h.delaysVer.Get()
					_, byName := m.heroGroup()
					g := byName[gName]
					if g == nil {
						return pillInfoData{delay: -1}
					}
					path := proxyChain(g, byName, g.Now)
					exit := path[len(path)-1]
					delay := -1
					for _, it := range g.All {
						if it.Name == g.Now {
							delay = it.Delay
						}
					}
					if v, ok := h.delays[exit]; ok {
						delay = v
					}
					return pillInfoData{exit: exit, cc: flagOf(exit), delay: delay}
				}, nil)
				b := ui.ButtonBase().Key(gName).Style(
					style.Direction(style.Horizontal), style.Height(pillH),
					style.Padding(0, 10), style.Gap(6), style.Radius(10),
					style.Align(style.Center), style.NoShrink(true),
					style.Background(m.cSurface2),
					style.Hover(style.Background(style.Palette.SurfaceHover)),
					style.Pressed(style.Scale(0.96)),
					ui.Animate(&ui.Transition{Animation: pressSpring, Colors: true, Pose: true}),
				).Label(gName)
				b.Children(func() {
					ui.Text(gName).Style(style.FontSize(12.5), style.TextColor(m.cTextMuted), style.SingleLine(true))
					ui.DynamicOn(func() string { return pillInfo.Get().cc }, func(cc string) {
						if cc != "" {
							m.flagSmall(cc)
						}
					})
					ui.DynamicOn(func() string { return pillInfo.Get().exit }, func(ex string) {
						ui.Text(stripFlag(ex)).Key("n-"+ex).Style(
							style.FontSize(13), style.FontWeight(620), style.SingleLine(true),
							ui.Animate(&ui.Transition{Pose: true, Colors: true, Animation: ui.Animation{Duration: 280 * time.Millisecond, Ease: easeOut}}),
							style.Enter(style.Opacity(0), style.Y(6)),
						)
					})
					ui.DynamicOn(func() int {
						d := pillInfo.Get().delay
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
							ui.Text(func() string { return fmt.Sprint(pillInfo.Get().delay) }).Style(style.FontSize(12), style.TextColor(m.cTextMuted), style.FontFeatures("tnum")).ContentTransition(numRoll)
						case 0:
							ui.Text(locales.CommonTimeout).Style(style.FontSize(12), style.TextColor(m.cDanger))
						}
					})
				})
				key := "group:" + gName
				m.registerTileEl(key, b)
				b.OnClick(func() {
					m.noteTile(key, b)
					m.openSheet(key)
				})
			})
		})
	})
}

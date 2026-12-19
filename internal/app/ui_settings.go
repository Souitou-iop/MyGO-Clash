package app

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/mygo-clash/mygo-clash/internal/app/locales"
	"github.com/mygo-clash/mygo-clash/internal/config"
	"github.com/mygo-clash/mygo-clash/internal/uwp"
)

// settingsPage is what the settings keep between frames.
type settingsPage struct {
	dialog string  // the dialog open, by name
	tabDir float32 // 1: the tab shown came from further along; -1 back

	// Drafts of the dialogs, saved together.
	bindings  map[string]string
	recording string
	font      string
	sp        config.SystemProxy
	spNow     *string // the system's proxy as it is, described
	spBypass  string
	pacOpen   bool
	pac       *editor.State
	tun       config.Tun
	hijack    string
	exclude   string
	mtu       string
	guard     string
	lan       config.LANAuth
	lanEnable bool
	lanShown  bool
	clash     config.Clash
	ports     map[string]string
	inUse     map[string]bool
	ctrl      config.Controller
	origins   string
	uis       []string
	newUI     string
	dns       *editor.State
	testURL   string
	urlSet    bool
	nums      map[string]string // numbers being typed, by setting

	ifaces   []NetIface
	geo      []GeoFile
	loaded   bool
	geoBusy  bool
	busy     string
	uwpApps  []uwp.StoreApp
	uwpErr   string
	uwpOn    map[string]bool
	uwpQ     string
	autoOpen bool
	autoKnow bool

	dialogSig          *ui.Signal[string]
	bindingsVer        *ui.Signal[uint64]
	recordingSig       *ui.Signal[string]
	fontSig            *ui.Signal[string]
	spHostSig          *ui.Signal[string]
	spGuardSig         *ui.Signal[bool]
	spPACSig           *ui.Signal[bool]
	spUseDefBypassSig  *ui.Signal[bool]
	spNowSig           *ui.Signal[*string]
	spBypassSig        *ui.Signal[string]
	guardSig           *ui.Signal[string]
	pacOpenSig         *ui.Signal[bool]
	tunStackSig        *ui.Signal[string]
	tunDevSig          *ui.Signal[string]
	tunAutoRouteSig    *ui.Signal[bool]
	tunStrictRouteSig  *ui.Signal[bool]
	tunAutoDetectSig   *ui.Signal[bool]
	tunAutoRedirectSig *ui.Signal[bool]
	hijackSig          *ui.Signal[string]
	excludeSig         *ui.Signal[string]
	mtuSig             *ui.Signal[string]
	lanUserSig         *ui.Signal[string]
	lanPassSig         *ui.Signal[string]
	lanShownSig        *ui.Signal[bool]
	clashSocksOnSig    *ui.Signal[bool]
	clashHttpOnSig     *ui.Signal[bool]
	clashRedirOnSig    *ui.Signal[bool]
	clashTproxyOnSig   *ui.Signal[bool]
	portsVer           *ui.Signal[uint64]
	inUseVer           *ui.Signal[uint64]
	ctrlEnabledSig     *ui.Signal[bool]
	ctrlAddrSig        *ui.Signal[string]
	ctrlSecretSig      *ui.Signal[string]
	ctrlPrivSig        *ui.Signal[bool]
	originsSig         *ui.Signal[string]
	uisSig             *ui.Signal[[]string]
	newUISig           *ui.Signal[string]
	testURLSig         *ui.Signal[string]
	ifacesSig          *ui.Signal[[]NetIface]
	geoSig             *ui.Signal[[]GeoFile]
	geoBusySig         *ui.Signal[bool]
	busySig            *ui.Signal[string]
	uwpVer             *ui.Signal[uint64]
	uwpErrSig          *ui.Signal[string]
	uwpQSig            *ui.Signal[string]
	uwpAppsSig         *ui.Signal[[]uwp.StoreApp]
	autoOpenSig        *ui.Signal[bool]
	updVer             *ui.Signal[uint64]
}

func (s *settingsPage) ensure() *settingsPage {
	if s.dialogSig == nil {
		s.dialogSig = ui.NewSignal(s.dialog)
		s.bindingsVer = ui.NewSignal[uint64](0)
		s.recordingSig = ui.NewSignal(s.recording)
		s.fontSig = ui.NewSignal(s.font)
		s.spHostSig = ui.NewSignal(s.sp.Host)
		s.spGuardSig = ui.NewSignal(s.sp.Guard)
		s.spPACSig = ui.NewSignal(s.sp.PAC)
		s.spUseDefBypassSig = ui.NewSignal(s.sp.UseDefaultBypass)
		s.spNowSig = ui.NewSignal(s.spNow)
		s.spBypassSig = ui.NewSignal(s.spBypass)
		s.guardSig = ui.NewSignal(s.guard)
		s.pacOpenSig = ui.NewSignal(s.pacOpen)
		s.tunStackSig = ui.NewSignal(s.tun.Stack)
		s.tunDevSig = ui.NewSignal(s.tun.Device)
		s.tunAutoRouteSig = ui.NewSignal(s.tun.AutoRoute)
		s.tunStrictRouteSig = ui.NewSignal(s.tun.StrictRoute)
		s.tunAutoDetectSig = ui.NewSignal(s.tun.AutoDetectInterface)
		s.tunAutoRedirectSig = ui.NewSignal(s.tun.AutoRedirect)
		s.hijackSig = ui.NewSignal(s.hijack)
		s.excludeSig = ui.NewSignal(s.exclude)
		s.mtuSig = ui.NewSignal(s.mtu)
		s.lanUserSig = ui.NewSignal(s.lan.Username)
		s.lanPassSig = ui.NewSignal(s.lan.Password)
		s.lanShownSig = ui.NewSignal(s.lanShown)
		s.clashSocksOnSig = ui.NewSignal(s.clash.SocksEnabled)
		s.clashHttpOnSig = ui.NewSignal(s.clash.HTTPEnabled)
		s.clashRedirOnSig = ui.NewSignal(s.clash.RedirEnabled)
		s.clashTproxyOnSig = ui.NewSignal(s.clash.TProxyEnabled)
		s.portsVer = ui.NewSignal[uint64](0)
		s.inUseVer = ui.NewSignal[uint64](0)
		s.ctrlEnabledSig = ui.NewSignal(s.ctrl.Enabled)
		s.ctrlAddrSig = ui.NewSignal(s.ctrl.Address)
		s.ctrlSecretSig = ui.NewSignal(s.ctrl.Secret)
		s.ctrlPrivSig = ui.NewSignal(s.ctrl.AllowPrivateNetwork)
		s.originsSig = ui.NewSignal(s.origins)
		s.uisSig = ui.NewSignalFunc(s.uis, nil)
		s.newUISig = ui.NewSignal(s.newUI)
		s.testURLSig = ui.NewSignal(s.testURL)
		s.ifacesSig = ui.NewSignalFunc(s.ifaces, nil)
		s.geoSig = ui.NewSignalFunc(s.geo, nil)
		s.geoBusySig = ui.NewSignal(s.geoBusy)
		s.busySig = ui.NewSignal(s.busy)
		s.uwpVer = ui.NewSignal[uint64](0)
		s.uwpErrSig = ui.NewSignal(s.uwpErr)
		s.uwpQSig = ui.NewSignal(s.uwpQ)
		s.uwpAppsSig = ui.NewSignalFunc(s.uwpApps, nil)
		s.autoOpenSig = ui.NewSignal(s.autoOpen)
		s.updVer = ui.NewSignal[uint64](0)
	}
	return s
}

func (s *settingsPage) openDlg(name string) {
	s.ensure()
	s.dialog = name
	s.dialogSig.Set(name)
}

func (s *settingsPage) closeDlg(name string) {
	s.ensure()
	if name == "" || s.dialogSig.Peek() == name || s.dialog == name {
		s.dialog = ""
		s.dialogSig.Set("")
	}
}

func (s *settingsPage) setBusy(key string) {
	s.ensure()
	s.busy = key
	s.busySig.Set(key)
}

var settingsTabs = []string{"general", "network", "clash", "sync", "advanced"}

// patchPath turns "ui.trafficGraph" and a value into the nested patch the
// settings take.
func patchPath(path string, v any) map[string]any {
	parts := strings.Split(path, ".")
	var out any = v
	for i := len(parts) - 1; i >= 0; i-- {
		out = map[string]any{parts[i]: out}
	}
	return out.(map[string]any)
}

// mergePatch applies a patch to settings as the app will, so that the view
// shows it at once, before the app answers.
func mergePatch(st *config.Settings, patch map[string]any) {
	cur, err := json.Marshal(st)
	if err != nil {
		return
	}
	var m map[string]any
	if json.Unmarshal(cur, &m) != nil {
		return
	}
	var merge func(dst, src map[string]any)
	merge = func(dst, src map[string]any) {
		for k, v := range src {
			if sv, ok := v.(map[string]any); ok {
				if dv, ok := dst[k].(map[string]any); ok {
					merge(dv, sv)
					continue
				}
			}
			dst[k] = v
		}
	}
	// Values of other types (structs, slices of structs) merge as JSON does.
	data, _ := json.Marshal(patch)
	var p map[string]any
	_ = json.Unmarshal(data, &p)
	merge(m, p)
	if data, err := json.Marshal(m); err == nil {
		var next config.Settings
		if json.Unmarshal(data, &next) == nil {
			*st = next
		}
	}
}

// set changes one setting.
func (m *mainUI) set(path string, v any) { m.patch(patchPath(path, v)) }

// section is a titled box of settings.
func (m *mainUI) section(key, title any, rows func()) {
	ui.Column().Key(key).Style(style.Gap(8)).Children(func() {
		ui.Text(readStrFn(title)).Style(style.FontSize(12), style.FontWeight(600), style.TextColor(style.Palette.TextMuted), style.PaddingStart(2))
		m.rows("rows", rows)
	})
}

// swRow is a setting turned on and off.
func (m *mainUI) swRow(key, label, desc any, on any, path string) {
	m.setting(key, label, desc, func() {
		onFn := func() bool { return readBool(on) }
		sw := ui.NewSignal(ui.Untrack(onFn))
		ui.Watch(onFn, setVal(sw))
		ui.Switch(sw, "").Key("sw").Label(readStrFn(label)).OnChange(func() {
			m.set(path, sw.Peek())
		})
	})
}

func readAny(v any) any {
	switch x := v.(type) {
	case func() string:
		if x != nil {
			return x()
		}
	case func() int:
		if x != nil {
			return x()
		}
	case func() bool:
		if x != nil {
			return x()
		}
	case *ui.Signal[string]:
		if x != nil {
			return x.Get()
		}
	case *ui.Signal[int]:
		if x != nil {
			return x.Get()
		}
	case *ui.Signal[bool]:
		if x != nil {
			return x.Get()
		}
	}
	return v
}

func readStrList(v any) []string {
	switch x := v.(type) {
	case []string:
		return x
	case func() []string:
		if x != nil {
			return x()
		}
	case *ui.Signal[[]string]:
		if x != nil {
			return x.Get()
		}
	}
	return nil
}

func selRow(m *mainUI, key, label, desc any, cur any, values any, labels any, path string, width float32) {
	m.setting(key, label, desc, func() {
		m.selectOf(cur, values, labels, width, func(v any) { m.set(path, v) })
	})
}

// selectOf is a drop-down of values shown by their labels.
func (m *mainUI) selectOf(cur any, values any, labels any, width float32, pick any) {
	valsFn := func() []any {
		if fn, ok := values.(func() []string); ok && fn != nil {
			return toAnySlice(fn())
		}
		if fn, ok := values.(func() []int); ok && fn != nil {
			return toAnySlice(fn())
		}
		return toAnySlice(values)
	}
	labelsFn := func() []string { return readStrList(labels) }
	shownFn := func() string {
		c := readAny(cur)
		vals := valsFn()
		lbls := labelsFn()
		i := slices.IndexFunc(vals, func(v any) bool { return v == c })
		if i >= 0 && i < len(lbls) {
			return lbls[i]
		}
		if len(lbls) > 0 {
			return lbls[0]
		}
		return ""
	}
	shown := ui.NewSignal(ui.Untrack(shownFn))
	ui.Watch(shownFn, setVal(shown))
	dropdown(shown, labelsFn).Style(style.Width(width)).OnChange(func() {
		lbls := ui.Untrack(labelsFn)
		vals := ui.Untrack(valsFn)
		if j := slices.Index(lbls, shown.Peek()); j >= 0 && j < len(vals) {
			callPick(pick, vals[j])
		}
	})
}

func toAnySlice(v any) []any {
	switch s := v.(type) {
	case []string:
		out := make([]any, len(s))
		for i := range s {
			out[i] = s[i]
		}
		return out
	case []int:
		out := make([]any, len(s))
		for i := range s {
			out[i] = s[i]
		}
		return out
	case []bool:
		out := make([]any, len(s))
		for i := range s {
			out[i] = s[i]
		}
		return out
	}
	return nil
}

func callPick(pick, v any) {
	switch f := pick.(type) {
	case func(string):
		f(v.(string))
	case func(int):
		f(v.(int))
	case func(any):
		f(v)
	}
}

// numberIn is a field of a whole number in a range, saved when it is left
// or Enter is pressed.
func (m *mainUI) numberIn(key string, cur any, lo, hi int, width float32, save func(int)) {
	curFn := func() int { return readInt(cur) }
	text := ui.NewSignal(strconv.Itoa(ui.Untrack(curFn)))
	focused := false
	ui.Watch(curFn, func(v, _ int) {
		if !focused {
			text.Set(strconv.Itoa(v))
		}
	})
	commit := func() {
		if n, err := strconv.Atoi(strings.TrimSpace(text.Peek())); err == nil && n >= lo && n <= hi && n != ui.Untrack(curFn) {
			save(n)
		}
	}
	in := ui.TextInput(text).OnSubmit(commit)
	in.Key("num-" + key).Style(style.Width(width), style.FontFeatures("tnum"))
	in.OnFocus(func(f bool) {
		focused = f
		if !f {
			commit()
		}
	})
}

func (m *mainUI) settingsTabRead() string {
	if m.tabSig != nil {
		return m.tabSig.Get()
	}
	return m.tab
}

func (m *mainUI) settingsView() {
	c := ui.Current()
	m.ensure()
	s := m.settings.ensure()
	m.header(locales.NavSettings, nil)
	tabIdxFn := func() int {
		return max(0, slices.Index(settingsTabs, m.settingsTabRead()))
	}
	syncLabelFn := func() string {
		if n := len(m.syRead().Conflicts); n > 0 {
			return locales.SettingsTabSync() + fmt.Sprintf(" (%d)", n)
		}
		return locales.SettingsTabSync()
	}
	// The tabs line up with the column of settings under them.
	ui.Row().Style(style.Padding(0, 22, 6), style.NoShrink(true), style.Justify(style.Center)).Children(func() {
		ui.Row().Style(style.Grow(1), style.MaxWidth(formWidth)).Children(func() {
			m.tabs("tabs", tabIdxFn, func(tab int) {
				if tab < 0 || tab >= len(settingsTabs) {
					return
				}
				was := max(0, slices.Index(settingsTabs, m.tab))
				s.tabDir = 1
				if tab < was {
					s.tabDir = -1
				}
				m.setTab(settingsTabs[tab])
			}, locales.SettingsTabGeneral, locales.SettingsTabNetwork, locales.SettingsTabClash, syncLabelFn, locales.SettingsTabAdvanced)
		})
	})
	// A tab comes in from the side of the tabs it lies on.
	host := ui.Box().Key("settings-tabs").Style(style.Grow(1), style.Basis(0), style.MinHeight(0)).ChildExit(style.Dynamic(func() style.Attr {
		dx := 14 * s.tabDir
		if c.Direction() == ui.RightToLeft {
			dx = -dx
		}
		return style.Of(style.X(-dx), style.Opacity(0))
	}))
	host.Children(func() {
		ui.DynamicOn(m.settingsTabRead, func(tab string) {
			if tab == "" {
				tab = settingsTabs[0]
			}
			dx := 14 * s.tabDir
			if ui.Untrack(func() ui.Direction { return c.Direction() }) == ui.RightToLeft {
				dx = -dx
			}
			ui.ScrollView().Key("settings-"+tab).TrackScroll(m.keepScroll("settings-"+tab)).Style(
				style.Position(style.Absolute), style.Left(0), style.Top(0), style.Right(0), style.Bottom(0),
				style.Padding(8, 22, 26),
				style.Enter(style.X(dx), style.Opacity(0)),
				style.Exit(style.X(-dx), style.Opacity(0)),
				ui.Animate(&ui.Transition{Position: true, Size: true, Colors: true, Shadow: true, Pose: true, Opacity: true, Animation: ui.Animation{Duration: pageMotion, Ease: easeOut}}),
			).Children(func() {
				formColumn().Children(func() {
					switch tab {
					case "network":
						m.networkTab()
					case "clash":
						m.clashTab()
					case "sync":
						m.syncTab()
					case "advanced":
						m.advancedTab()
					default:
						m.generalTab()
					}
				})
			})
		})
	})
}

// ---- General ----

// accents are MyGO's own, which follows the theme, then one per member,
// toned to read in both themes.
var accents = []struct{ value, name string }{
	{"", "accent.mygo"}, {"#4fa3d1", "accent.tomori"}, {"#f07891", "accent.anon"},
	{"#4fbf6b", "accent.raana"}, {"#e8b84a", "accent.soyo"}, {"#7d7bc0", "accent.taki"},
}

var languageNames = []struct{ value, label string }{
	{"en", "English"}, {"zh-CN", "简体中文"}, {"zh-TW", "繁體中文"}, {"ja", "日本語"}, {"ko", "한국어"}, {"ru", "Русский"},
	{"es", "Español"}, {"pt-BR", "Português (Brasil)"}, {"de", "Deutsch"}, {"fr", "Français"}, {"tr", "Türkçe"},
	{"id", "Bahasa Indonesia"}, {"vi", "Tiếng Việt"}, {"fa", "فارسی"}, {"ar", "العربية"},
}

func (m *mainUI) generalTab() {
	s, a := m.settings.ensure(), m.a
	m.section("interface", locales.SettingsInterface, func() {
		langs := []string{""}
		langLabelsFn := func() []string {
			names := []string{locales.SettingsFollowSystem()}
			for _, l := range languageNames {
				names = append(names, l.label)
			}
			return names
		}
		for _, l := range languageNames {
			langs = append(langs, l.value)
		}
		selRow(m, "language", locales.SettingsLanguage, "", func() string { return m.settingsRead().Language }, langs, langLabelsFn, "language", 190)
		themes := []string{"system", "light", "dark"}
		m.setting("theme", locales.SettingsTheme, "", func() {
			m.segmented("theme", func() int { return max(0, slices.Index(themes, m.settingsRead().Theme)) }, func(i int) {
				m.set("theme", themes[i])
			}, locales.SettingsFollowSystem, locales.SettingsLight, locales.SettingsDark)
		})
		m.setting("oled", locales.SettingsOled, locales.SettingsOledDesc, func() {
			sw := ui.NewSignal(ui.Untrack(func() bool { return m.settingsRead().OLED }))
			ui.Watch(func() bool { return m.settingsRead().OLED }, setVal(sw))
			ui.Switch(sw, "").Key("sw").Label(locales.SettingsOled).Disabled(func() bool { return m.settingsRead().Theme == "light" }).OnChange(func() {
				m.set("oled", sw.Peek())
			})
		})
		m.setting("accent", locales.SettingsAccent, "", func() {
			ui.Row().Style(style.Gap(7), style.Align(style.Center)).Children(func() {
				for _, ac := range accents {
					ac := ac
					onFn := func() bool { return strings.EqualFold(m.settingsRead().Accent, ac.value) }
					colFn := func() style.Color {
						if v, ok := parseHex(ac.value); ok {
							return v
						}
						return mainPalette(m.palette().Dark, false, "", "").Accent
					}
					sw := ui.ButtonBase().Key(ac.name).Style(
						style.Width(22), style.Height(22), style.Radius(11), style.Background(colFn),
						style.When(onFn, style.BorderWidth(2), style.BorderColor(style.Palette.Text)),
						style.When(func() bool { return !onFn() }, style.Hover(style.Scale(1.1))),
					).Tooltip(func() string { return m.T(ac.name) }).Label(func() string { return m.T(ac.name) })
					pressable(sw)
					sw.OnClick(func() {
						m.set("accent", ac.value)
					})
				}
				pickColorFn := func() style.Color {
					cur, _ := parseHex(cmp.Or(m.settingsRead().Accent, "#0b88bb"))
					return cur
				}
				pick := ui.NewSignal(ui.Untrack(pickColorFn))
				ui.Watch(pickColorFn, setVal(pick))
				ui.ColorWell(pick).Key("custom").Tooltip(locales.AccentCustom).OnChange(func() {
					c := pick.Peek()
					m.set("accent", fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B))
				})
			})
		})
		startLabelsFn := func() []string {
			names := make([]string, 0, len(pages))
			for _, pg := range pages {
				names = append(names, m.T("nav."+pg))
			}
			return names
		}
		selRow(m, "start", locales.SettingsStartPage, "", func() string { return m.settingsRead().StartPage }, pages, startLabelsFn, "startPage", 150)
		m.setting("layout", locales.SettingsLayout, locales.SettingsLayoutDesc, func() {
			m.button("edit", locales.CommonEdit, nil, "").OnClick(func() {
				s.openDlg("layout")
			})
		})
		m.setting("font", locales.SettingsFont, locales.SettingsAppearanceDesc, func() {
			focused := false
			ui.Current().Post(func() {
				s.font = m.settingsRead().FontFamily
				s.fontSig.Set(s.font)
			})
			ui.Watch(func() string { return m.settingsRead().FontFamily }, func(f, _ string) {
				if !focused {
					s.font = f
					s.fontSig.Set(f)
				}
			})
			commit := func() {
				f := s.fontSig.Peek()
				if f != m.settingsRead().FontFamily {
					s.font = f
					m.set("fontFamily", f)
				}
			}
			in := ui.TextInput(s.fontSig).Placeholder("Inter, system-ui").OnSubmit(commit)
			in.Key("font").Style(style.Width(220))
			in.OnFocus(func(f bool) {
				focused = f
				if !f {
					commit()
				}
			})
		})
	})
	m.section("startup", locales.SettingsStartup, func() {
		ui.Current().Post(func() {
			if !s.autoKnow {
				s.autoKnow, s.autoOpen = true, appOpenAtLogin()
				s.autoOpenSig.Set(s.autoOpen)
			}
		})
		m.setting("autolaunch", locales.SettingsAutoLaunch, locales.SettingsAutoLaunchDesc, func() {
			ui.Switch(s.autoOpenSig, "").Key("sw").Label(locales.SettingsAutoLaunch).OnChange(func() {
				v := s.autoOpenSig.Peek()
				s.autoOpen = v
				m.run(locales.SettingsSaveFailed(), func() error { return mygo.App.SetOpenAtLogin(v) }, func(err error) {
					if err != nil {
						s.autoOpen = appOpenAtLogin()
						s.autoOpenSig.Set(s.autoOpen)
					}
				})
			})
		})
		m.swRow("silent", locales.SettingsSilentStart, locales.SettingsSilentStartDesc, func() bool { return m.settingsRead().SilentStart }, "silentStart")
		m.swRow("notify", locales.SettingsNotifications, locales.SettingsNotificationsDesc, func() bool { return m.settingsRead().Notifications }, "notifications")
	})
	m.section("subs", locales.SubsTitle, func() {
		m.swRow("quota", locales.SubsQuotaAlert, locales.SubsQuotaAlertDesc, func() bool { return m.settingsRead().Subscriptions.QuotaAlert }, "subscriptions.quotaAlert")
		m.collapseRows("quota-more", func() bool { return m.settingsRead().Subscriptions.QuotaAlert }, func() {
			selRow(m, "pct", locales.SubsQuotaPercent, "", func() int { return m.settingsRead().Subscriptions.QuotaPercent }, []int{5, 10, 20, 30}, []string{"5%", "10%", "20%", "30%"}, "subscriptions.quotaPercent", 110)
			days := []int{1, 3, 7, 14}
			dayLabelsFn := func() []string {
				var labels []string
				for _, d := range days {
					labels = append(labels, locales.SubsDays(fmt.Sprint(d)))
				}
				return labels
			}
			selRow(m, "expire", locales.SubsExpireDays, "", func() int { return m.settingsRead().Subscriptions.ExpireDays }, days, dayLabelsFn, "subscriptions.expireDays", 110)
		})
		m.swRow("rollback", locales.SubsRollback, locales.SubsRollbackDesc, func() bool { return m.settingsRead().Subscriptions.Rollback }, "subscriptions.rollback")
	})
	m.section("tray", locales.SettingsTray, func() {
		selRow(m, "click", locales.SettingsTrayClick, "", func() string { return m.settingsRead().TrayClick }, []string{"menu", "panel", "window", "none"},
			func() []string {
				return []string{locales.SettingsTrayMenu(), locales.SettingsTrayPanel(), locales.SettingsTrayWindow(), locales.CommonNone()}
			}, "trayClick", 170)
		selRow(m, "groups", locales.SettingsTrayGroups, "", func() string { return m.settingsRead().Tray.Groups }, []string{"submenu", "inline", "off"},
			func() []string {
				return []string{locales.SettingsTraySubmenu(), locales.SettingsTrayInline(), locales.SettingsTrayOff()}
			}, "tray.groups", 170)
		m.swRow("modes", locales.SettingsTrayModes, locales.SettingsTrayModesDesc, func() bool { return m.settingsRead().Tray.InlineModes }, "tray.inlineModes")
		if m.info.OS == "darwin" {
			m.swRow("speed", locales.SettingsTraySpeed, locales.SettingsTraySpeedDesc, func() bool { return m.settingsRead().Tray.ShowSpeed }, "tray.showSpeed")
		}
	})
	m.section("shortcuts", locales.SettingsShortcuts, func() {
		m.setting("hotkeys", locales.SettingsHotkeysEnabled, locales.SettingsHotkeysDesc, func() {
			m.button("edit", locales.CommonEdit, nil, "").OnClick(func() {
				s.bindings, s.recording = map[string]string{}, ""
				for k, v := range m.settingsRead().Hotkeys.Bindings {
					s.bindings[k] = v
				}
				s.recordingSig.Set("")
				s.bindingsVer.Update(incU64)
				s.openDlg("hotkeys")
			})
			sw := ui.NewSignal(ui.Untrack(func() bool { return m.settingsRead().Hotkeys.Enabled }))
			ui.Watch(func() bool { return m.settingsRead().Hotkeys.Enabled }, setVal(sw))
			ui.Switch(sw, "").Key("sw").Label(locales.SettingsHotkeysEnabled).OnChange(func() {
				m.set("hotkeys.enabled", sw.Peek())
			})
		})
		m.setting("env", locales.SettingsCopyEnv, locales.SettingsCopyEnvDesc, func() {
			m.selectOf(func() string { return m.settingsRead().CopyEnvType }, []string{"posix", "fish", "powershell", "cmd", "nushell"}, []string{"bash / zsh", "fish", "PowerShell", "cmd", "Nushell"}, 140, func(v string) { m.set("copyEnvType", v) })
			m.button("copy", locales.CommonCopy, nil, "").OnClick(func() {
				cmd := (AppService{a}).CopyEnv()
				m.notice(Notice{Level: "success", Message: locales.CommonCopied(), Detail: cmd})
			})
		})
	})
	m.layoutDialog()
	m.hotkeysDialog()
}

func (m *mainUI) layoutDialog() {
	s := m.settings.ensure()
	open := ui.NewSignal(ui.Untrack(func() bool { return s.dialogSig.Get() == "layout" }))
	ui.Watch(func() bool { return s.dialogSig.Get() == "layout" }, setVal(open))
	m.modal("layout", open, func() {
		ui.Watch(open.Get, func(on, _ bool) {
			if !on && s.dialogSig.Peek() == "layout" {
				s.closeDlg("layout")
			}
		})
		ui.Column().Style(style.Width(520), style.MaxHeight(620), style.Gap(12)).Children(func() {
			ui.Text(locales.SettingsLayout).Style(style.FontSize(15), style.FontWeight(650))
			gutter(ui.ScrollView().Style(style.Grow(1), style.Gap(12)), 14).Children(func() {
				m.rows("rows", func() {
					m.swRow("graph", locales.SettingsTrafficGraph, locales.SettingsTrafficGraphDesc, func() bool { return m.settingsRead().UI.TrafficGraph }, "ui.trafficGraph")
					m.swRow("mem", locales.SettingsMemoryUsage, locales.SettingsMemoryUsageDesc, func() bool { return m.settingsRead().UI.MemoryUsage }, "ui.memoryUsage")
					m.swRow("icons", locales.SettingsGroupIcons, locales.SettingsGroupIconsDesc, func() bool { return m.settingsRead().UI.GroupIcons }, "ui.groupIcons")
					m.swRow("nav", locales.SettingsCollapseNav, "", func() bool { return m.settingsRead().UI.CollapseNav }, "ui.collapseNav")
					cols := []int{0, 1, 2, 3, 4, 5, 6}
					selRow(m, "cols", locales.SettingsProxyColumns, locales.SettingsProxyColumnsHint, func() int { return m.settingsRead().UI.ProxyColumns }, cols, func() []string {
						return []string{locales.SettingsAuto(), "1", "2", "3", "4", "5", "6"}
					}, "ui.proxyColumns", 110)
					selRow(m, "toastPos", locales.SettingsToastPosition, "", func() string { return m.settingsRead().UI.ToastPosition },
						[]string{"top-right", "top-left", "bottom-right", "bottom-left"},
						func() []string {
							return []string{locales.SettingsPosTopRight(), locales.SettingsPosTopLeft(), locales.SettingsPosBottomRight(), locales.SettingsPosBottomLeft()}
						}, "ui.toastPosition", 140)
					m.swRow("pause", locales.SettingsPauseOnBlur, locales.SettingsPauseOnBlurDesc, func() bool { return m.settingsRead().UI.PauseOnBlur }, "ui.pauseOnBlur")
				})
				ui.Text(locales.SettingsNavItems).Style(style.FontSize(12), style.FontWeight(600), style.TextColor(style.Palette.TextMuted))
				// The navigation shows places; the setting keeps the pages
				// they hold, by the names they always had.
				ui.Row().Style(style.Wrap(true), style.Gap(6)).Children(func() {
					for _, pl := range places {
						pl := pl
						onFn := func() bool {
							nav := m.navPages()
							return slices.ContainsFunc(placePages(pl), func(pg string) bool { return slices.Contains(nav, pg) })
						}
						chip := m.chip(pl, func() string { return m.T("nav." + pl) }, onFn).Disabled(pl == "settings")
						chip.OnClick(func() {
							nav := ui.Untrack(m.navPages)
							on := slices.ContainsFunc(placePages(pl), func(pg string) bool { return slices.Contains(nav, pg) })
							var next []string
							for _, x := range pages {
								mine, _ := placeOf(x)
								if mine == pl && on {
									continue
								}
								if slices.Contains(nav, x) || mine == pl {
									next = append(next, x)
								}
							}
							m.set("ui.nav", next)
						})
					}
				})
			})
			ui.Row().Style(style.Justify(style.End)).Children(func() {
				m.button("done", locales.CommonDone, nil, "primary").OnClick(func() {
					s.closeDlg("layout")
				})
			})
		})
	})
}

var hotkeyActions = []string{"toggle-window", "quick-panel", "toggle-system-proxy", "toggle-tun", "mode-rule", "mode-global", "mode-direct", "lightweight", "reactivate-profile"}

// keyName names a key as accelerators write it.
func keyName(k ui.Key) string {
	switch {
	case k >= ui.KeyA && k <= ui.KeyA+25:
		return string(rune('A' + int(k-ui.KeyA)))
	case k >= ui.Key0 && k <= ui.Key0+9:
		return string(rune('0' + int(k-ui.Key0)))
	case k >= ui.KeyF1 && k <= ui.KeyF1+11:
		return fmt.Sprintf("F%d", int(k-ui.KeyF1)+1)
	}
	names := map[ui.Key]string{ui.KeySpace: "Space", ui.KeyEnter: "Enter", ui.KeyTab: "Tab", ui.KeyUp: "Up", ui.KeyDown: "Down",
		ui.KeyLeft: "Left", ui.KeyRight: "Right", ui.KeyHome: "Home", ui.KeyEnd: "End", ui.KeyPageUp: "PageUp", ui.KeyPageDown: "PageDown",
		ui.KeyMinus: "-", ui.KeyEqual: "=", ui.KeyComma: ",", ui.KeyPeriod: ".", ui.KeySlash: "/", ui.KeySemicolon: ";",
		ui.KeyQuote: "'", ui.KeyBracketLeft: "[", ui.KeyBracketRight: "]", ui.KeyBackslash: "\\", ui.KeyBackquote: "`"}
	return names[k]
}

func (m *mainUI) hotkeysDialog() {
	s := m.settings.ensure()
	open := ui.NewSignal(ui.Untrack(func() bool { return s.dialogSig.Get() == "hotkeys" }))
	ui.Watch(func() bool { return s.dialogSig.Get() == "hotkeys" }, setVal(open))
	m.modal("hotkeys", open, func() {
		ui.Watch(open.Get, func(on, _ bool) {
			if !on && s.dialogSig.Peek() == "hotkeys" {
				s.closeDlg("hotkeys")
			}
		})
		ui.Column().Style(style.Width(480), style.Gap(12)).Children(func() {
			ui.Text(locales.SettingsHotkeys).Style(style.FontSize(15), style.FontWeight(650))
			ui.Text(locales.SettingsHotkeysHint).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted))
			m.rows("rows", func() {
				for _, act := range hotkeyActions {
					act := act
					m.setting(act, func() string { return m.T("hotkey." + act) }, "", func() {
						recFn := func() bool { return s.recordingSig.Get() == act }
						labelFn := func() string {
							_ = s.bindingsVer.Get()
							if recFn() {
								return locales.SettingsPressKeys()
							}
							return cmp.Or(s.bindings[act], locales.SettingsNotSet())
						}
						b := ui.ButtonBase().Key("rec").Style(
							style.Height(28), style.MinWidth(140), style.Padding(0, 10), style.Radius(14),
							style.BorderWidth(1), style.BorderColor(func() style.Color {
								if recFn() {
									return m.palette().Accent
								}
								return m.palette().Border
							}),
							style.Background(func() style.Color {
								if recFn() {
									return m.cAccentSoft()
								}
								return style.Color{}
							}),
							style.Align(style.Center), style.Justify(style.Center),
						).Focusable()
						pressable(b)
						b.Children(func() { ui.Text(labelFn).Style(style.FontSize(12), style.Font("ui-monospace")) })
						b.OnClick(func() {
							s.recording = act
							s.recordingSig.Set(act)
							b.Focus()
						})
						b.OnKey(func(ev ui.KeyEvent) bool {
							if s.recordingSig.Peek() != act {
								return false
							}
							switch ev.Key {
							case ui.KeyEscape:
								s.recording = ""
								s.recordingSig.Set("")
								return true
							case ui.KeyBackspace, ui.KeyDelete:
								s.bindings[act], s.recording = "", ""
								s.recordingSig.Set("")
								s.bindingsVer.Update(incU64)
								return true
							}
							var mods []string
							if ev.Mods&(ui.Super|ui.Ctrl) != 0 {
								mods = append(mods, "CmdOrCtrl")
							}
							if ev.Mods&ui.Alt != 0 {
								mods = append(mods, "Alt")
							}
							if ev.Mods&ui.Shift != 0 {
								mods = append(mods, "Shift")
							}
							name := keyName(ev.Key)
							if len(mods) == 0 || name == "" {
								return true
							}
							s.bindings[act], s.recording = strings.Join(append(mods, name), "+"), ""
							s.recordingSig.Set("")
							s.bindingsVer.Update(incU64)
							return true
						})
					})
				}
			})
			ui.Row().Style(style.Gap(8), style.Justify(style.End)).Children(func() {
				m.button("cancel", locales.CommonCancel, nil, "").OnClick(func() {
					s.closeDlg("hotkeys")
				})
				m.button("save", locales.CommonSave, nil, "primary").OnClick(func() {
					m.set("hotkeys.bindings", s.bindings)
					s.closeDlg("hotkeys")
				})
			})
		})
	})
}

// ---- Network ----

func splitList(v string) []string {
	var out []string
	for _, f := range strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == ' ' || r == '\n' || r == '\t' }) {
		if f = strings.TrimSpace(f); f != "" {
			out = append(out, f)
		}
	}
	return out
}

func (m *mainUI) networkTab() {
	s, a := m.settings.ensure(), m.a
	ui.Show(func() bool { return m.stateRead().SystemProxyError != "" }, func() {
		m.banner("danger", func() string { return m.stateRead().SystemProxyError }, nil)
	})
	m.section("proxy", locales.SettingsProxy, func() {
		m.setting("sys", locales.SettingsSystemProxy, locales.SettingsSystemProxyDesc, func() {
			m.button("conf", locales.CommonConfigure, nil, "").OnClick(func() {
				curSp := m.settingsRead().SystemProxy
				s.sp, s.spNow = curSp, nil
				s.guard, s.spBypass = strconv.Itoa(curSp.GuardInterval), curSp.Bypass
				s.spHostSig.Set(curSp.Host)
				s.spGuardSig.Set(curSp.Guard)
				s.spPACSig.Set(curSp.PAC)
				s.spUseDefBypassSig.Set(curSp.UseDefaultBypass)
				s.spNowSig.Set(nil)
				s.guardSig.Set(s.guard)
				s.spBypassSig.Set(s.spBypass)
				s.openDlg("sysproxy")
				win := m.window()
				go func() {
					cur, err := (SettingsService{a}).SystemProxy()
					text := locales.CommonOff()
					switch {
					case err != nil:
						text = err.Error()
					case cur.Enabled && cur.PAC != "":
						text = locales.CommonOn() + " · PAC " + cur.PAC
					case cur.Enabled:
						text = fmt.Sprintf("%s · %s:%d", locales.CommonOn(), cur.Host, cur.Port)
					}
					win.Update(func() {
						s.spNow = &text
						s.spNowSig.Set(s.spNow)
					})
				}()
			})
			ui.Show(func() bool { return s.busySig.Get() == "sys" }, func() {
				ui.Spinner()
			}, func() {
				sw := ui.NewSignal(ui.Untrack(func() bool { return m.settingsRead().SystemProxy.Enabled }))
				ui.Watch(func() bool { return m.settingsRead().SystemProxy.Enabled }, setVal(sw))
				ui.Switch(sw, "").Key("sw").Label(locales.SettingsSystemProxy).OnChange(func() {
					v := sw.Peek()
					s.setBusy("sys")
					m.run(locales.SettingsSaveFailed(), func() error {
						_, err := (SettingsService{a}).Patch(context.Background(), patchPath("systemProxy.enabled", v))
						return err
					}, func(error) { s.setBusy("") })
				})
			})
		})
		tunDescFn := func() string {
			state := m.stateRead()
			switch {
			case state.TunAvailable:
				return locales.SettingsTunDesc()
			case state.Service.Updating:
				return locales.ServiceUpdating()
			case state.Service.Outdated:
				return locales.HomeTunServiceOutdated()
			}
			return locales.SettingsTunNeedsService()
		}
		m.setting("tun", locales.SettingsTun, tunDescFn, func() {
			m.button("conf", locales.CommonConfigure, nil, "").OnClick(func() {
				tun := m.settingsRead().Tun
				s.tun = tun
				s.hijack = strings.Join(tun.DNSHijack, ", ")
				s.exclude = strings.Join(tun.RouteExcludeAddress, "\n")
				s.mtu = strconv.Itoa(tun.MTU)
				s.tunStackSig.Set(tun.Stack)
				s.tunDevSig.Set(tun.Device)
				s.tunAutoRouteSig.Set(tun.AutoRoute)
				s.tunStrictRouteSig.Set(tun.StrictRoute)
				s.tunAutoDetectSig.Set(tun.AutoDetectInterface)
				s.tunAutoRedirectSig.Set(tun.AutoRedirect)
				s.hijackSig.Set(s.hijack)
				s.excludeSig.Set(s.exclude)
				s.mtuSig.Set(s.mtu)
				s.openDlg("tun")
			})
			ui.Show(func() bool {
				state := m.stateRead()
				return s.busySig.Get() == "tun" || (state.Service.Updating && !state.TunAvailable)
			}, func() {
				ui.Spinner()
			}, func() {
				tunOnFn := func() bool {
					return m.settingsRead().Tun.Enabled && m.stateRead().TunAvailable
				}
				sw := ui.NewSignal(ui.Untrack(tunOnFn))
				ui.Watch(tunOnFn, setVal(sw))
				ui.Switch(sw, "").Key("sw").Label(locales.SettingsTun).OnChange(func() {
					v := sw.Peek()
					if v && !m.stateRead().TunAvailable {
						go a.installServiceForTun()
						return
					}
					s.setBusy("tun")
					m.run(locales.SettingsSaveFailed(), func() error {
						_, err := (SettingsService{a}).Patch(context.Background(), patchPath("tun.enabled", v))
						return err
					}, func(error) { s.setBusy("") })
				})
			})
		})
		m.swRow("lan", locales.SettingsAllowLan, locales.SettingsAllowLanDesc, func() bool { return m.settingsRead().Clash.AllowLAN }, "clash.allowLan")
		m.collapseRows("lanauth", func() bool { return m.settingsRead().Clash.AllowLAN }, func() {
			openLanDlg := func(enable bool) {
				lan := m.settingsRead().Clash.LANAuth
				s.lan, s.lanEnable, s.lanShown = lan, enable, false
				s.lanUserSig.Set(lan.Username)
				s.lanPassSig.Set(lan.Password)
				s.lanShownSig.Set(false)
				s.openDlg("lanauth")
			}
			m.setting("lanauth", locales.SettingsLanAuth, locales.SettingsLanAuthDesc, func() {
				m.button("conf", locales.CommonConfigure, nil, "").OnClick(func() {
					openLanDlg(false)
				})
				sw := ui.NewSignal(ui.Untrack(func() bool { return m.settingsRead().Clash.LANAuth.Enabled }))
				ui.Watch(func() bool { return m.settingsRead().Clash.LANAuth.Enabled }, setVal(sw))
				ui.Switch(sw, "").Key("sw").Label(locales.SettingsLanAuth).OnChange(func() {
					v := sw.Peek()
					cur := m.settingsRead().Clash.LANAuth
					// Without a login there is nothing to ask for yet.
					if v && (cur.Username == "" || cur.Password == "") {
						openLanDlg(true)
						return
					}
					m.set("clash.lanAuth.enabled", v)
				})
			})
		})
	})
	m.section("wifi", locales.SettingsWifi, func() {
		save := func(next []config.WiFiRule) { m.set("wifiRules", next) }
		wifiCount := func() int { return len(m.settingsRead().WiFiRules) }
		ui.DynamicOn(wifiCount, func(n int) {
			for i := range n {
				i := i
				ruleFn := func() config.WiFiRule {
					rs := m.settingsRead().WiFiRules
					if i >= len(rs) {
						return config.WiFiRule{}
					}
					return rs[i]
				}
				ui.Column().Key(i).Style(style.Padding(10, 14), style.Gap(8)).Children(func() {
					ui.Row().Style(style.Gap(8)).Children(func() {
						ssid := ui.NewSignal(ui.Untrack(func() string { return ruleFn().SSID }))
						focused := false
						ui.Watch(func() string { return ruleFn().SSID }, func(v, _ string) {
							if !focused {
								ssid.Set(v)
							}
						})
						commit := func() {
							cur := m.settingsRead().WiFiRules
							if i >= len(cur) {
								return
							}
							v := ssid.Peek()
							if v != cur[i].SSID {
								next := slices.Clone(cur)
								next[i].SSID = v
								save(next)
							}
						}
						in := ui.TextInput(ssid).Placeholder(locales.SettingsWifiSSID).OnSubmit(commit)
						in.Key("ssid").Style(style.Grow(1))
						in.OnFocus(func(f bool) {
							focused = f
							if !f {
								commit()
							}
						})
						m.iconButton("del", icTrash2, locales.CommonDelete).OnClick(func() {
							cur := m.settingsRead().WiFiRules
							if i < len(cur) {
								save(slices.Delete(slices.Clone(cur), i, i+1))
							}
						})
					})
					ui.Row().Style(style.Gap(8), style.Wrap(true)).Children(func() {
						type profListsData struct{ u, nm []string }
						profLists := func() (uids, names []string) {
							uids = []string{""}
							names = []string{locales.SettingsWifiProfile()}
							for _, pr := range m.pvRead().Items {
								uids, names = append(uids, pr.UID), append(names, pr.Name)
							}
							return
						}
						m.selectOf(func() string { return ruleFn().ProfileUID }, func() []string { u, _ := profLists(); return u }, func() []string { _, nm := profLists(); return nm }, 170, func(v string) {
							cur := m.settingsRead().WiFiRules
							if i >= len(cur) {
								return
							}
							p := ui.Untrack(func() profListsData { u, nm := profLists(); return profListsData{u, nm} })
							uids, names := p.u, p.nm
							next := slices.Clone(cur)
							next[i].ProfileUID, next[i].ProfileName = v, ""
							if j := slices.Index(uids, v); j > 0 {
								next[i].ProfileName = names[j]
							}
							save(next)
						})
						tri := func(key string, label func() string, get func(config.WiFiRule) *bool, put func(*config.WiFiRule, *bool)) {
							vals := []string{"keep", "on", "off"}
							labelsFn := func() []string {
								l := label()
								return []string{l + " · " + locales.SettingsWifiKeep(), l + " · " + locales.SettingsWifiOn(), l + " · " + locales.SettingsWifiOff()}
							}
							nowFn := func() string {
								cur := get(ruleFn())
								if cur == nil {
									return "keep"
								}
								if *cur {
									return "on"
								}
								return "off"
							}
							ui.Box().Key(key).Children(func() {
								m.selectOf(nowFn, vals, labelsFn, 190, func(v string) {
									cur := m.settingsRead().WiFiRules
									if i >= len(cur) {
										return
									}
									next := slices.Clone(cur)
									var b *bool
									if v != "keep" {
										on := v == "on"
										b = &on
									}
									put(&next[i], b)
									save(next)
								})
							})
						}
						tri("sys", locales.SettingsWifiSys, func(w config.WiFiRule) *bool { return w.SysProxy }, func(w *config.WiFiRule, b *bool) { w.SysProxy = b })
						tri("tun", locales.SettingsWifiTun, func(w config.WiFiRule) *bool { return w.Tun }, func(w *config.WiFiRule, b *bool) { w.Tun = b })
						ui.Box().Key("mode").Children(func() {
							m.selectOf(func() string { return ruleFn().Mode }, []string{"", "rule", "global", "direct"},
								func() []string {
									return []string{locales.SettingsWifiMode() + " · " + locales.SettingsWifiKeep(), locales.ModeRule(), locales.ModeGlobal(), locales.ModeDirect()}
								}, 190, func(v string) {
									cur := m.settingsRead().WiFiRules
									if i >= len(cur) {
										return
									}
									next := slices.Clone(cur)
									next[i].Mode = v
									save(next)
								})
						})
					})
				})
			}
		})
		m.setting("add", locales.SettingsWifiDesc, "", func() {
			m.button("add", locales.SettingsWifiAdd, icPlus, "ghost").OnClick(func() {
				save(append(slices.Clone(m.settingsRead().WiFiRules), config.WiFiRule{}))
			})
		})
	})
	if m.info.OS == "windows" {
		m.section("leak", locales.SettingsLeakProtection, func() {
			m.swRow("dns", locales.SettingsDnsLeak, locales.SettingsDnsLeakDesc, func() bool { return m.settingsRead().Tun.StrictRoute }, "tun.strictRoute")
			m.swRow("webrtc", locales.SettingsWebrtcGuard, locales.SettingsWebrtcGuardDesc, func() bool { return m.settingsRead().WebRTCGuard }, "webrtcGuard")
		})
	}
	ui.Show(func() bool { return m.stateRead().Service.Supported }, func() {
		m.section("service", locales.ServiceTitle, func() {
			svcDescFn := func() string {
				svc := m.stateRead().Service
				switch {
				case svc.Updating:
					return locales.ServiceUpdating()
				case svc.Installed && svc.Error != "":
					return svc.Error
				case svc.Installed && svc.Outdated:
					return locales.ServiceOutdated(cmp.Or(svc.Version, "?"))
				case svc.Installed:
					return locales.ServiceOk(svc.Version)
				}
				return locales.ServiceNotInstalled()
			}
			m.setting("status", locales.ServiceStatus, svcDescFn, func() {
				act := func(key, ok, fail string, fn func() error) {
					s.setBusy(key)
					m.run(fail, fn, func(err error) {
						s.setBusy("")
						if err == nil {
							m.notice(Notice{Level: "success", Message: ok})
						}
					})
				}
				svcStateKey := func() string {
					svc := m.stateRead().Service
					if strings.HasPrefix(s.busySig.Get(), "svc") || svc.Updating {
						return "busy"
					}
					if !svc.Installed {
						return "install"
					}
					if svc.Outdated || svc.Behind {
						return "update"
					}
					return "ok"
				}
				ui.DynamicOn(svcStateKey, func(k string) {
					switch k {
					case "busy":
						ui.Spinner()
					case "install":
						m.button("install", locales.ServiceInstall, icShieldCheck, "primary").OnClick(func() {
							act("svc-install", locales.ServiceInstalled(), locales.ServiceInstallFailed(), func() error { return System{a}.InstallService(context.Background(), false) })
						})
					default:
						label := locales.ServiceRepair
						if k == "update" {
							label = locales.ServiceUpdate
						}
						m.button("repair", label, icWrench, "").OnClick(func() {
							act("svc-repair", locales.ServiceInstalled(), locales.ServiceInstallFailed(), func() error { return System{a}.InstallService(context.Background(), false) })
						})
						m.button("remove", locales.ServiceUninstall, nil, "danger").OnClick(func() {
							m.confirm(locales.ServiceUninstall(), locales.ServiceUninstallMsg(), locales.ServiceUninstall(), func() {
								act("svc-remove", locales.ServiceUninstalled(), locales.ServiceUninstallFailed(), func() error { return System{a}.UninstallService(context.Background()) })
							})
						})
					}
				})
			})
			coreDescFn := func() string {
				if m.stateRead().Core.Mode == "service" {
					return locales.ServiceCoreInService()
				}
				return locales.ServiceCoreInSidecar()
			}
			m.setting("core", locales.ServiceCoreRuns, coreDescFn, func() {
				ui.Show(func() bool { return m.stateRead().Core.Privileged }, func() {
					m.stateBadge("priv", locales.ServicePrivileged, "success")
				}, func() {
					m.stateBadge("priv", locales.ServiceUnprivileged, "")
				})
			})
		})
	})
	m.sysProxyDialog()
	m.tunDialog()
	m.lanAuthDialog()
}

// dialogFrame is a dialog of settings: its title, its body, and Cancel and
// Save, or Done alone when save is nil.
func (m *mainUI) dialogFrame(key string, title any, width float32, body func(), save func() bool) {
	s := m.settings.ensure()
	open := ui.NewSignal(ui.Untrack(func() bool { return s.dialogSig.Get() == key }))
	ui.Watch(func() bool { return s.dialogSig.Get() == key }, setVal(open))
	m.modal("dlg-"+key, open, func() {
		ui.Watch(open.Get, func(on, _ bool) {
			if !on && s.dialogSig.Peek() == key {
				s.closeDlg(key)
			}
		})
		ui.Column().Style(style.Width(width), style.MaxHeight(660), style.Gap(14)).Children(func() {
			ui.Text(readStrFn(title)).Style(style.FontSize(15), style.FontWeight(650))
			// Grow alone: the column is as tall as its content, up to its
			// maximum, and a body told to start from nothing (Basis 0)
			// has no room to grow into there and shows as an empty dialog.
			gutter(ui.ScrollView().Style(style.Grow(1), style.Gap(14)), 14).Children(body)
			ui.Row().Style(style.Gap(8), style.Justify(style.End)).Children(func() {
				if save == nil {
					m.button("done", locales.CommonDone, nil, "primary").OnClick(func() {
						s.closeDlg(key)
					})
					return
				}
				m.button("cancel", locales.CommonCancel, nil, "").OnClick(func() {
					s.closeDlg(key)
				})
				m.button("save", locales.CommonSave, nil, "primary").OnClick(func() {
					if save() {
						s.closeDlg(key)
					}
				})
			})
		})
	})
}

func (m *mainUI) sysProxyDialog() {
	s, a := m.settings.ensure(), m.a
	m.dialogFrame("sysproxy", locales.SettingsSysproxySettings, 620, func() {
		ui.Column().Style(style.Padding(12, 14), style.Gap(6), style.Radius(8), style.Background(m.cSurface2)).Children(func() {
			ui.Text(locales.SettingsOsProxyNow).Style(style.FontSize(12), style.FontWeight(600), style.TextColor(style.Palette.TextMuted))
			ui.Show(func() bool { return s.spNowSig.Get() == nil }, func() {
				ui.Spinner()
			}, func() {
				ui.Text(func() string {
					if p := s.spNowSig.Get(); p != nil {
						return *p
					}
					return ""
				}).Style(style.FontSize(12.5), style.Font("ui-monospace"))
			})
		})
		ui.Row().Style(style.Gap(12)).Children(func() {
			m.rowField(locales.SettingsProxyHost, locales.SettingsProxyHostHint, "", func() {
				ui.TextInput(s.spHostSig).Key("host")
			})
			m.rowField(locales.SettingsGuardInterval, locales.SettingsGuardHint, "", func() {
				ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
					ui.Switch(s.spGuardSig, "").Key("guard").Label(locales.SettingsGuardInterval)
					ui.TextInput(s.guardSig).Key("interval").Style(style.Width(90))
					ui.Text(locales.CommonSeconds).Style(style.TextColor(style.Palette.TextMuted))
				})
			})
		})
		m.rows("opts", func() {
			m.setting("pac", locales.SettingsPacMode, locales.SettingsPacDesc, func() {
				m.button("edit", locales.SettingsEditPac, nil, "").OnClick(func() {
					s.pac = newCode(s.sp.PACScript, "proxy.pac.js", false)
					s.pacOpen = true
					s.pacOpenSig.Set(true)
				})
				ui.Switch(s.spPACSig, "").Key("sw").Label(locales.SettingsPacMode)
			})
			m.setting("def", locales.SettingsDefaultBypass, strings.Join((SettingsService{a}).DefaultBypass(), ", "), func() {
				ui.Switch(s.spUseDefBypassSig, "").Key("sw").Label(locales.SettingsDefaultBypass)
			})
		})
		m.field(locales.SettingsBypass, locales.SettingsBypassHint, "", func() {
			ui.TextArea(s.spBypassSig).Placeholder("*.example.com, 10.0.0.0/8").Key("bypass").Style(style.Font("ui-monospace"), style.Height(80))
		})
		m.modal("pac", s.pacOpenSig, func() {
			ui.Watch(s.pacOpenSig.Get, func(open, _ bool) { s.pacOpen = open })
			ui.Show(func() bool { return s.pac != nil }, func() {
				ui.Column().Style(style.Width(640), style.Height(460), style.Gap(10)).Children(func() {
					ui.Text(locales.SettingsEditPac).Style(style.FontSize(15), style.FontWeight(650))
					ui.Column().Style(style.Grow(1), style.Radius(8), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Overflow(style.Clip)).Children(func() {
						editor.View(s.pac).Key("ed").Style(style.Grow(1), style.Width(style.Fill))
					})
					ui.Text(locales.SettingsPacPlaceholders).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
					ui.Row().Style(style.Justify(style.End)).Children(func() {
						m.button("done", locales.CommonDone, nil, "primary").OnClick(func() {
							s.sp.PACScript = s.pac.Buffer.String()
							s.pacOpen = false
							s.pacOpenSig.Set(false)
						})
					})
				})
			})
		})
	}, func() bool {
		sp := s.sp
		sp.Host = s.spHostSig.Peek()
		sp.Guard = s.spGuardSig.Peek()
		sp.PAC = s.spPACSig.Peek()
		sp.UseDefaultBypass = s.spUseDefBypassSig.Peek()
		sp.Enabled = m.settingsRead().SystemProxy.Enabled
		sp.Bypass = s.spBypassSig.Peek()
		if n, err := strconv.Atoi(strings.TrimSpace(s.guardSig.Peek())); err == nil && n > 0 {
			sp.GuardInterval = n
		}
		m.set("systemProxy", sp)
		return true
	})
}

func (m *mainUI) tunDialog() {
	s := m.settings.ensure()
	m.dialogFrame("tun", locales.SettingsTunSettings, 620, func() {
		m.field(locales.SettingsStack, locales.SettingsStackHint, "", func() {
			stacks := []string{"mixed", "gvisor", "system"}
			ui.Row().Children(func() {
				m.segmented("stack", func() int { return max(0, slices.Index(stacks, s.tunStackSig.Get())) }, func(i int) {
					s.tun.Stack = stacks[i]
					s.tunStackSig.Set(stacks[i])
				}, "Mixed", "gVisor", "System")
			})
		})
		ui.Row().Style(style.Gap(12)).Children(func() {
			ph := "mygo0"
			switch m.info.OS {
			case "darwin":
				ph = "utun1024"
			case "windows":
				ph = "MyGO"
			}
			m.rowField(locales.SettingsDevice, locales.SettingsDeviceHint, "", func() {
				ui.TextInput(s.tunDevSig).Placeholder(ph).Key("dev")
			})
			m.rowField("MTU", "", "", func() {
				ui.TextInput(s.mtuSig).Key("mtu").Style(style.Width(120))
			})
		})
		m.rows("opts", func() {
			m.setting("route", locales.SettingsAutoRoute, locales.SettingsAutoRouteDesc, func() {
				ui.Switch(s.tunAutoRouteSig, "").Key("sw").Label(locales.SettingsAutoRoute)
			})
			m.setting("strict", locales.SettingsStrictRoute, locales.SettingsStrictRouteDesc, func() {
				ui.Switch(s.tunStrictRouteSig, "").Key("sw").Label(locales.SettingsStrictRoute)
			})
			m.setting("detect", locales.SettingsAutoDetect, locales.SettingsAutoDetectDesc, func() {
				ui.Switch(s.tunAutoDetectSig, "").Key("sw").Label(locales.SettingsAutoDetect)
			})
			if m.info.OS == "linux" {
				m.setting("redirect", locales.SettingsAutoRedirect, locales.SettingsAutoRedirectDesc, func() {
					ui.Switch(s.tunAutoRedirectSig, "").Key("sw").Label(locales.SettingsAutoRedirect)
				})
			}
		})
		m.field(locales.SettingsDnsHijack, locales.SettingsDnsHijackHint, "", func() {
			ui.TextInput(s.hijackSig).Key("hijack").Style(style.Font("ui-monospace"))
		})
		m.field(locales.SettingsExcludeRoutes, locales.SettingsExcludeRoutesHint, "", func() {
			ui.TextArea(s.excludeSig).Placeholder("192.168.0.0/16").Key("exclude").Style(style.Font("ui-monospace"), style.Height(70))
		})
	}, func() bool {
		t := s.tun
		t.Stack = s.tunStackSig.Peek()
		t.Device = s.tunDevSig.Peek()
		t.AutoRoute = s.tunAutoRouteSig.Peek()
		t.StrictRoute = s.tunStrictRouteSig.Peek()
		t.AutoDetectInterface = s.tunAutoDetectSig.Peek()
		t.AutoRedirect = s.tunAutoRedirectSig.Peek()
		t.Enabled = m.settingsRead().Tun.Enabled
		t.DNSHijack, t.RouteExcludeAddress = splitList(s.hijackSig.Peek()), splitList(s.excludeSig.Peek())
		if n, err := strconv.Atoi(strings.TrimSpace(s.mtuSig.Peek())); err == nil && n >= 576 && n <= 65535 {
			t.MTU = n
		}
		m.set("tun", t)
		return true
	})
}

func (m *mainUI) lanAuthDialog() {
	s, a := m.settings.ensure(), m.a
	m.dialogFrame("lanauth", locales.SettingsLanAuthTitle, 440, func() {
		errTextFn := func() string {
			if strings.Contains(s.lanUserSig.Get(), ":") {
				return ":"
			}
			return ""
		}
		m.field(locales.SettingsLanAuthUser, "", errTextFn, func() {
			ui.TextInput(s.lanUserSig).Key("user").Style(style.Font("ui-monospace"))
		})
		m.field(locales.SettingsLanAuthPass, locales.SettingsLanAuthHint, "", func() {
			ui.Row().Style(style.Gap(6)).Children(func() {
				ui.TextInput(s.lanPassSig).Password(func() bool { return !s.lanShownSig.Get() }).Key("pass").Style(style.Font("ui-monospace"), style.Grow(1))
				tipFn := func() string {
					if s.lanShownSig.Get() {
						return locales.CommonHide()
					}
					return locales.CommonShow()
				}
				hotEye := ui.NewSignal(false)
				eyeBtn := ui.ButtonBase().Key("eye").Style(
					style.Width(32), style.Height(32), style.Radius(8),
					style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true),
					style.Hover(style.Background(style.Palette.SurfaceHover)),
				).Label(tipFn).Tooltip(tipFn)
				pressable(eyeBtn)
				eyeBtn.OnHover(hotEye.Set)
				eyeBtn.Children(func() {
					ui.DynamicOn(s.lanShownSig.Get, func(shown bool) {
						ic := icEye
						if shown {
							ic = icEyeOff
						}
						m.icon(ic, 15, style.Palette.TextMuted, hotEye)
					})
				})
				eyeBtn.OnClick(func() {
					next := !s.lanShownSig.Peek()
					s.lanShown = next
					s.lanShownSig.Set(next)
				})
				m.iconButton("dice", icDices, locales.SettingsLanAuthRandom).Style(style.Width(32), style.Height(32)).OnClick(func() {
					pw := (SettingsService{a}).RandomSecret()
					s.lan.Password, s.lanShown = pw, true
					s.lanPassSig.Set(pw)
					s.lanShownSig.Set(true)
				})
			})
		})
	}, func() bool {
		u, pw := s.lanUserSig.Peek(), s.lanPassSig.Peek()
		if strings.TrimSpace(u) == "" || pw == "" || strings.Contains(u, ":") {
			return false
		}
		l := s.lan
		l.Username = strings.TrimSpace(u)
		l.Password = pw
		l.Enabled = l.Enabled || s.lanEnable
		m.set("clash.lanAuth", l)
		return true
	})
}

// ---- The core ----

func (m *mainUI) clashTab() {
	s, a := m.settings.ensure(), m.a
	ui.Current().Post(func() {
		if !s.loaded && a != nil {
			s.loaded = true
			win := m.window()
			go func() {
				ifaces := (AppService{a}).NetworkInterfaces()
				geo, _ := (Core{a}).GeoFiles(context.Background())
				win.Update(func() {
					s.ifaces, s.geo = ifaces, geo
					s.ifacesSig.Set(ifaces)
					s.geoSig.Set(geo)
				})
			}()
		}
	})
	act := func(key, ok string, fn func() error) {
		s.setBusy(key)
		m.run(locales.CommonFailed(), fn, func(err error) {
			s.setBusy("")
			if err == nil {
				m.notice(Notice{Level: "success", Message: ok})
			}
		})
	}
	m.section("core", locales.SettingsCore, func() {
		portsSummaryFn := func() string {
			cl := m.settingsRead().Clash
			ports := []string{fmt.Sprintf("mixed %d", cl.MixedPort)}
			if cl.SocksEnabled {
				ports = append(ports, fmt.Sprintf("socks %d", cl.SocksPort))
			}
			if cl.HTTPEnabled {
				ports = append(ports, fmt.Sprintf("http %d", cl.HTTPPort))
			}
			if cl.RedirEnabled && m.info.OS != "windows" {
				ports = append(ports, fmt.Sprintf("redir %d", cl.RedirPort))
			}
			if cl.TProxyEnabled && m.info.OS == "linux" {
				ports = append(ports, fmt.Sprintf("tproxy %d", cl.TProxyPort))
			}
			return strings.Join(ports, " · ")
		}
		m.setting("ports", locales.SettingsPorts, portsSummaryFn, func() {
			m.button("edit", locales.CommonEdit, nil, "").OnClick(func() {
				cl := m.settingsRead().Clash
				s.clash, s.inUse = cl, map[string]bool{}
				s.ports = map[string]string{
					"mixed": strconv.Itoa(cl.MixedPort), "socks": strconv.Itoa(cl.SocksPort),
					"http": strconv.Itoa(cl.HTTPPort), "redir": strconv.Itoa(cl.RedirPort), "tproxy": strconv.Itoa(cl.TProxyPort),
				}
				s.clashSocksOnSig.Set(cl.SocksEnabled)
				s.clashHttpOnSig.Set(cl.HTTPEnabled)
				s.clashRedirOnSig.Set(cl.RedirEnabled)
				s.clashTproxyOnSig.Set(cl.TProxyEnabled)
				s.portsVer.Update(incU64)
				s.inUseVer.Update(incU64)
				s.openDlg("ports")
			})
		})
		m.swRow("ipv6", "IPv6", locales.SettingsIpv6Desc, func() bool { return m.settingsRead().Clash.IPv6 }, "clash.ipv6")
		m.swRow("unified", locales.SettingsUnifiedDelay, locales.SettingsUnifiedDelayDesc, func() bool { return m.settingsRead().Clash.UnifiedDelay }, "clash.unifiedDelay")
		m.swRow("tcpc", locales.SettingsTcpConcurrent, locales.SettingsTcpConcurrentDesc, func() bool { return m.settingsRead().Clash.TCPConcurrent }, "clash.tcpConcurrent")
		selRow(m, "find", locales.SettingsFindProcess, locales.SettingsFindProcessDesc, func() string { return m.settingsRead().Clash.FindProcessMode }, []string{"", "strict", "always", "off"},
			func() []string {
				return []string{locales.SettingsFollowProfile(), locales.SettingsFindProcessStrict(), locales.SettingsFindProcessAlways(), locales.SettingsFindProcessOff()}
			}, "clash.findProcessMode", 150)
		ifaceOptsFn := func() (names, labels []string) {
			names = []string{""}
			labels = []string{locales.SettingsAuto()}
			for _, i := range s.ifacesSig.Get() {
				names = append(names, i.Name)
				l := i.Name
				if len(i.Addrs) > 0 {
					l += " " + i.Addrs[0]
				}
				labels = append(labels, l)
			}
			return
		}
		selRow(m, "iface", locales.SettingsInterface, locales.SettingsInterfaceDesc, func() string { return m.settingsRead().Clash.Interface },
			func() []string { nm, _ := ifaceOptsFn(); return nm }, func() []string { _, lb := ifaceOptsFn(); return lb }, "clash.interface", 200)
		levels := []string{"debug", "info", "warning", "error", "silent"}
		levelLabelsFn := func() []string {
			labels := make([]string, 0, len(levels))
			for _, l := range levels {
				labels = append(labels, m.T("logs."+l))
			}
			return labels
		}
		selRow(m, "level", locales.SettingsLogLevel, locales.SettingsLogLevelDesc, func() string { return m.settingsRead().Clash.LogLevel }, levels, levelLabelsFn, "clash.logLevel", 130)
		ctrlDescFn := func() string {
			cl := m.settingsRead().Clash
			if cl.Controller.Enabled {
				return cl.Controller.Address
			}
			return locales.SettingsControllerOff()
		}
		m.setting("ctrl", locales.SettingsController, ctrlDescFn, func() {
			m.button("conf", locales.CommonConfigure, nil, "").OnClick(func() {
				st := m.settingsRead()
				cl := st.Clash
				s.ctrl = cl.Controller
				s.origins = strings.Join(cl.Controller.AllowOrigins, "\n")
				s.uis = slices.Clone(st.WebUIs)
				s.newUI = ""
				s.ctrlEnabledSig.Set(s.ctrl.Enabled)
				s.ctrlAddrSig.Set(s.ctrl.Address)
				s.ctrlSecretSig.Set(s.ctrl.Secret)
				s.ctrlPrivSig.Set(s.ctrl.AllowPrivateNetwork)
				s.originsSig.Set(s.origins)
				s.uisSig.Set(s.uis)
				s.newUISig.Set("")
				s.openDlg("controller")
			})
		})
	})
	m.section("geo", locales.SettingsGeo, func() {
		selRow(m, "src", locales.SettingsGeoSource, locales.SettingsGeoSourceDesc, func() bool { return m.settingsRead().Clash.GeoMirror }, []bool{true, false},
			func() []string { return []string{locales.SettingsGeoMirror(), locales.SettingsGeoOfficial()} }, "clash.geoMirror", 170)
		m.swRow("auto", locales.SettingsGeoAuto, locales.SettingsGeoAutoDesc, func() bool { return m.settingsRead().Clash.GeoAutoUpdate }, "clash.geoAutoUpdate")
		m.collapseRows("geo-interval", func() bool { return m.settingsRead().Clash.GeoAutoUpdate }, func() {
			m.setting("interval", locales.SettingsGeoInterval, locales.SettingsGeoIntervalDesc, func() {
				m.numberIn("geo", func() int { return cmp.Or(m.settingsRead().Clash.GeoUpdateInterval, 24) }, 1, 168, 110, func(n int) { m.set("clash.geoUpdateInterval", n) })
			})
		})
		geoDescFn := func() string {
			var files []string
			for _, f := range s.geoSig.Get() {
				files = append(files, f.Name+" · "+fmtBytes(f.Size))
			}
			if len(files) > 0 {
				return strings.Join(files, "  ·  ")
			}
			return locales.SettingsGeoNone()
		}
		m.setting("files", locales.SettingsGeoFiles, geoDescFn, func() {
			ui.Show(s.geoBusySig, func() {
				ui.Spinner()
			}, func() {
				m.button("update", locales.SettingsGeoUpdateNow, nil, "").OnClick(func() {
					s.geoBusy = true
					s.geoBusySig.Set(true)
					m.run(locales.SettingsGeoUpdateFailed(), func() error { return Core{a}.UpdateGeo(context.Background()) }, func(err error) {
						s.geoBusy, s.loaded = false, false
						s.geoBusySig.Set(false)
						if err == nil {
							m.notice(Notice{Level: "success", Message: locales.SettingsGeoUpdated()})
						}
					})
				})
			})
		})
	})
	m.section("chain", locales.SettingsChain, func() { m.chainsEditor() })
	m.section("dns", "DNS", func() {
		m.setting("override", locales.SettingsDnsOverrideDefault, locales.SettingsDnsOverrideDesc, func() {
			m.button("edit", locales.CommonEdit, nil, "").OnClick(func() {
				s.dns = newCode(m.settingsRead().DNS.Config, "dns.yaml", false)
				s.openDlg("dns")
			})
			sw := ui.NewSignal(ui.Untrack(func() bool { return m.settingsRead().DNS.DefaultOverride }))
			ui.Watch(func() bool { return m.settingsRead().DNS.DefaultOverride }, setVal(sw))
			ui.Switch(sw, "").Key("sw").Label(locales.SettingsDnsOverrideDefault).OnChange(func() {
				m.set("dns.defaultOverride", sw.Peek())
			})
		})
		m.setting("flush", locales.SettingsFlushDns, locales.SettingsFlushDnsDesc, func() {
			ui.Show(func() bool { return s.busySig.Get() == "dns" }, func() {
				ui.Spinner()
			}, func() {
				m.button("dns", "DNS", nil, "").OnClick(func() {
					act("dns", locales.SettingsFlushed(), func() error { return Core{a}.FlushDNS(context.Background()) })
				})
			})
			ui.Show(func() bool { return s.busySig.Get() == "fakeip" }, func() {
				ui.Spinner()
			}, func() {
				m.button("fakeip", "Fake IP", nil, "").OnClick(func() {
					act("fakeip", locales.SettingsFlushed(), func() error { return Core{a}.FlushFakeIP(context.Background()) })
				})
			})
		})
	})
	m.section("latency", locales.SettingsLatency, func() {
		m.setting("url", locales.SettingsTestUrl, locales.SettingsTestUrlDesc, func() {
			focused := false
			ui.Current().Post(func() {
				if !s.urlSet {
					s.urlSet, s.testURL = true, m.settingsRead().Latency.URL
					s.testURLSig.Set(s.testURL)
				}
			})
			ui.Watch(func() string { return m.settingsRead().Latency.URL }, func(u, _ string) {
				if !focused {
					s.testURL = u
					s.testURLSig.Set(u)
				}
			})
			commit := func() {
				u := s.testURLSig.Peek()
				if u != m.settingsRead().Latency.URL {
					s.testURL = u
					m.set("latency.url", u)
				}
			}
			in := ui.TextInput(s.testURLSig).OnSubmit(commit)
			in.Key("in").Style(style.Font("ui-monospace"), style.Width(280))
			in.OnFocus(func(f bool) {
				focused = f
				if !f {
					commit()
				}
			})
		})
		m.setting("timeout", locales.SettingsTestTimeout, locales.SettingsTestTimeoutDesc, func() {
			m.numberIn("timeout", func() int { return m.settingsRead().Latency.TimeoutMs }, 100, 60000, 100, func(n int) { m.set("latency.timeoutMs", n) })
			ui.Text("ms").Style(style.TextColor(style.Palette.TextMuted))
		})
		m.setting("auto", locales.SettingsAutoCheck, locales.SettingsAutoCheckDesc, func() {
			m.collapseInline("autocheck", func() bool { return m.settingsRead().Latency.AutoCheck }, func() {
				m.numberIn("autocheck", func() int { return m.settingsRead().Latency.AutoCheckMinutes }, 1, 1440, 80, func(n int) { m.set("latency.autoCheckMinutes", n) })
				ui.Text(locales.CommonMinutes).Style(style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
			})
			sw := ui.NewSignal(ui.Untrack(func() bool { return m.settingsRead().Latency.AutoCheck }))
			ui.Watch(func() bool { return m.settingsRead().Latency.AutoCheck }, setVal(sw))
			ui.Switch(sw, "").Key("sw").Label(locales.SettingsAutoCheck).OnChange(func() {
				m.set("latency.autoCheck", sw.Peek())
			})
		})
	})
	m.section("behavior", locales.SettingsBehavior, func() {
		m.swRow("autoclose", locales.SettingsAutoClose, locales.SettingsAutoCloseDesc, func() bool { return m.settingsRead().AutoCloseConnections }, "autoCloseConnections")
		m.swRow("builtin", locales.SettingsBuiltin, locales.SettingsBuiltinDesc, func() bool { return m.settingsRead().BuiltinEnhanced }, "builtinEnhanced")
		if m.info.OS == "windows" {
			m.setting("uwp", locales.SettingsUwp, locales.SettingsUwpDesc, func() {
				m.button("conf", locales.CommonConfigure, nil, "").OnClick(func() {
					s.uwpApps, s.uwpErr, s.uwpQ, s.uwpOn = nil, "", "", map[string]bool{}
					s.uwpAppsSig.Set(nil)
					s.uwpErrSig.Set("")
					s.uwpQSig.Set("")
					s.uwpVer.Update(incU64)
					s.openDlg("uwp")
					win := m.window()
					go func() {
						apps, err := (System{a}).UWPApps(context.Background())
						win.Update(func() {
							if err != nil {
								s.uwpErr = err.Error()
								s.uwpErrSig.Set(s.uwpErr)
								return
							}
							s.uwpApps = cmpSlice(apps)
							for _, ap := range apps {
								if ap.Exempt {
									s.uwpOn[ap.SID] = true
								}
							}
							s.uwpAppsSig.Set(s.uwpApps)
							s.uwpVer.Update(incU64)
						})
					}()
				})
			})
		}
	})
	m.portsDialog()
	m.controllerDialog()
	m.dnsDialog()
	m.uwpDialog()
}

func cmpSlice[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

func (m *mainUI) portsDialog() {
	s, a := m.settings.ensure(), m.a
	type port struct {
		key   string
		label func() string
		on    *ui.Signal[bool]
		show  bool
	}
	ports := []port{
		{"mixed", locales.SettingsMixedPort, nil, true},
		{"socks", locales.SettingsSocksPort, s.clashSocksOnSig, true},
		{"http", locales.SettingsHttpPort, s.clashHttpOnSig, true},
		{"redir", locales.SettingsRedirPort, s.clashRedirOnSig, m.info.OS != "windows"},
		{"tproxy", locales.SettingsTproxyPort, s.clashTproxyOnSig, m.info.OS == "linux"},
	}
	check := func(key string) {
		if s.ports == nil {
			return
		}
		n, err := strconv.Atoi(strings.TrimSpace(s.ports[key]))
		if err != nil {
			return
		}
		win := m.window()
		go func() {
			used := (Core{a}).PortInUse(n)
			win.Update(func() {
				if s.inUse == nil {
					s.inUse = map[string]bool{}
				}
				s.inUse[key] = used
				s.inUseVer.Update(incU64)
			})
		}()
	}
	m.dialogFrame("ports", locales.SettingsPorts, 480, func() {
		m.rows("ports", func() {
			for _, pt := range ports {
				pt := pt
				if !pt.show {
					continue
				}
				ui.Row().Key(pt.key).Style(style.Padding(8, 14), style.Gap(8), style.Align(style.Center)).Children(func() {
					ui.Column().Style(style.Grow(1), style.Basis(0), style.Gap(2)).Children(func() {
						ui.Text(pt.label).Style(style.FontWeight(550))
						ui.Show(func() bool {
							_ = s.inUseVer.Get()
							return s.inUse[pt.key]
						}, func() {
							ui.Text(locales.SettingsPortInUse).Style(style.FontSize(12), style.TextColor(style.Palette.Danger))
						})
					})
					valSig := ui.NewSignal(ui.Untrack(func() string { return s.ports[pt.key] }))
					ui.Watch(func() string {
						_ = s.portsVer.Get()
						return s.ports[pt.key]
					}, setVal(valSig))
					ui.Watch(valSig.Get, func(v, _ string) {
						if s.ports == nil {
							s.ports = map[string]string{}
						}
						s.ports[pt.key] = v
					})
					in := ui.TextInput(valSig).OnSubmit(func() {
						check(pt.key)
					})
					in.Key("port").Style(style.Width(90), style.FontFeatures("tnum"))
					in.OnFocus(func(f bool) {
						if !f {
							check(pt.key)
						}
					})
					m.iconButton("dice", icDices, locales.SettingsRandomPort).OnClick(func() {
						v := strconv.Itoa(20000 + rand.IntN(40000))
						if s.ports == nil {
							s.ports = map[string]string{}
						}
						s.ports[pt.key] = v
						valSig.Set(v)
						check(pt.key)
					})
					if pt.on != nil {
						ui.Switch(pt.on, "").Key("on").Label(pt.label)
					} else {
						ui.Box().Style(style.Width(36))
					}
				})
			}
		})
	}, func() bool {
		cl := s.clash
		cl.SocksEnabled = s.clashSocksOnSig.Peek()
		cl.HTTPEnabled = s.clashHttpOnSig.Peek()
		cl.RedirEnabled = s.clashRedirOnSig.Peek()
		cl.TProxyEnabled = s.clashTproxyOnSig.Peek()
		set := func(key string, dst *int) {
			if n, err := strconv.Atoi(strings.TrimSpace(s.ports[key])); err == nil && n > 0 && n < 65536 {
				*dst = n
			}
		}
		set("mixed", &cl.MixedPort)
		set("socks", &cl.SocksPort)
		set("http", &cl.HTTPPort)
		set("redir", &cl.RedirPort)
		set("tproxy", &cl.TProxyPort)
		m.set("clash", map[string]any{"mixedPort": cl.MixedPort, "socksPort": cl.SocksPort, "socksEnabled": cl.SocksEnabled, "httpPort": cl.HTTPPort,
			"httpEnabled": cl.HTTPEnabled, "redirPort": cl.RedirPort, "redirEnabled": cl.RedirEnabled, "tproxyPort": cl.TProxyPort, "tproxyEnabled": cl.TProxyEnabled})
		return true
	})
}

func (m *mainUI) controllerDialog() {
	s, a := m.settings.ensure(), m.a
	m.dialogFrame("controller", locales.SettingsController, 640, func() {
		m.rows("en", func() {
			m.setting("en", locales.SettingsControllerEnable, locales.SettingsControllerDesc, func() {
				ui.Switch(s.ctrlEnabledSig, "").Key("sw").Label(locales.SettingsControllerEnable)
			})
		})
		ui.Row().Style(style.Gap(12)).Children(func() {
			m.rowField(locales.SettingsAddress, locales.SettingsAddressHint, "", func() {
				ui.TextInput(s.ctrlAddrSig).Key("addr").Style(style.Font("ui-monospace"))
			})
			m.rowField(locales.SettingsSecret, "", "", func() {
				ui.Row().Style(style.Gap(6)).Children(func() {
					ui.TextInput(s.ctrlSecretSig).Key("secret").Style(style.Font("ui-monospace"), style.Grow(1))
					m.iconButton("dice", icDices, locales.SettingsRandomSecret).Style(style.Width(32), style.Height(32)).OnClick(func() {
						sec := (SettingsService{a}).RandomSecret()
						s.ctrl.Secret = sec
						s.ctrlSecretSig.Set(sec)
					})
				})
			})
		})
		m.field(locales.SettingsOrigins, locales.SettingsOriginsHint, "", func() {
			ui.TextArea(s.originsSig).Key("origins").Style(style.Font("ui-monospace"), style.Height(64))
		})
		m.rows("pn", func() {
			m.setting("pn", locales.SettingsPrivateNetwork, locales.SettingsPrivateNetworkDesc, func() {
				ui.Switch(s.ctrlPrivSig, "").Key("sw").Label(locales.SettingsPrivateNetwork)
			})
		})
		ui.Text(locales.SettingsWebUis).Style(style.FontSize(12), style.FontWeight(600), style.TextColor(style.Palette.TextMuted))
		m.rows("uis", func() {
			ui.Dynamic(func() {
				for i, u := range s.uisSig.Get() {
					i, u := i, u
					ui.Row().Key(i).Style(style.Padding(8, 14), style.Gap(6), style.Align(style.Center)).Children(func() {
						ui.Text(u).Style(style.FontSize(12), style.Font("ui-monospace"), style.SingleLine(true), style.Grow(1), style.Basis(0)).TruncateMiddle()
						m.iconButton("open", icExternalLink, locales.CommonOpen).Disabled(func() bool { return !m.settingsRead().Clash.Controller.Enabled }).OnClick(func() {
							m.run(locales.CommonFailed(), func() error { return Core{a}.OpenWebUI(u) }, nil)
						})
						m.iconButton("del", icTrash2, locales.CommonDelete).OnClick(func() {
							next := slices.Delete(slices.Clone(s.uisSig.Peek()), i, i+1)
							s.uis = next
							s.uisSig.Set(next)
						})
					})
				}
			})
			ui.Row().Key("new").Style(style.Padding(8, 14), style.Gap(6), style.Align(style.Center)).Children(func() {
				ui.TextInput(s.newUISig).Placeholder("https://…?hostname=%host&port=%port&secret=%secret").Key("url").Style(style.Font("ui-monospace"), style.Grow(1))
				okFn := func() bool {
					u := s.newUISig.Get()
					return strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "https://")
				}
				m.button("add", locales.CommonAdd, icPlus, "").Disabled(func() bool { return !okFn() }).OnClick(func() {
					next := append(slices.Clone(s.uisSig.Peek()), s.newUISig.Peek())
					s.uis, s.newUI = next, ""
					s.uisSig.Set(next)
					s.newUISig.Set("")
				})
			})
		})
	}, func() bool {
		ctrl := s.ctrl
		ctrl.Enabled = s.ctrlEnabledSig.Peek()
		ctrl.Address = s.ctrlAddrSig.Peek()
		ctrl.Secret = s.ctrlSecretSig.Peek()
		ctrl.AllowPrivateNetwork = s.ctrlPrivSig.Peek()
		ctrl.AllowOrigins = strings.Fields(s.originsSig.Peek())
		s.uis = s.uisSig.Peek()
		m.patch(map[string]any{"clash": map[string]any{"controller": ctrl}, "webUis": s.uis})
		return true
	})
}

func (m *mainUI) dnsDialog() {
	s := m.settings.ensure()
	m.dialogFrame("dns", locales.SettingsDnsOverride, 860, func() {
		if s.dns == nil {
			return
		}
		m.banner("warning", locales.SettingsDnsWarn, func() {
			m.button("reset", locales.SettingsResetDefault, nil, "ghost").OnClick(func() {
				s.dns.Buffer.Set(config.Defaults().DNS.Config)
			})
		})
		ui.Column().Style(style.Height(420), style.Radius(8), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Overflow(style.Clip)).Children(func() {
			editor.View(s.dns).Key("ed").Style(style.Grow(1), style.Width(style.Fill))
		})
	}, func() bool {
		if s.dns != nil {
			m.set("dns.config", s.dns.Buffer.String())
		}
		return true
	})
}

// uwpDialog chooses which Microsoft Store apps may reach the proxy on the
// loopback, as Clash Verge's loopback tool does: all, none, or some.
func (m *mainUI) uwpDialog() {
	s, a := m.settings.ensure(), m.a
	shownFn := func() []uwp.StoreApp {
		q := strings.ToLower(strings.TrimSpace(s.uwpQSig.Get()))
		var shown []uwp.StoreApp
		for _, ap := range s.uwpAppsSig.Get() {
			if q == "" || strings.Contains(strings.ToLower(ap.DisplayName), q) || strings.Contains(strings.ToLower(ap.Name), q) {
				shown = append(shown, ap)
			}
		}
		return shown
	}
	allOnFn := func() bool {
		_ = s.uwpVer.Get()
		shown := shownFn()
		return len(shown) > 0 && !slices.ContainsFunc(shown, func(ap uwp.StoreApp) bool { return !s.uwpOn[ap.SID] })
	}
	m.dialogFrame("uwp", locales.SettingsUwp, 520, func() {
		ui.Text(locales.SettingsUwpHint).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted))
		ui.Row().Style(style.Gap(8)).Children(func() {
			ui.SearchField(s.uwpQSig).Placeholder(locales.CommonSearch).Key("q").Style(style.Grow(1))
			labelFn := func() string {
				if allOnFn() {
					return locales.SettingsUwpNone()
				}
				return locales.SettingsUwpAll()
			}
			m.button("all", labelFn, nil, "").Disabled(func() bool { return len(shownFn()) == 0 }).OnClick(func() {
				allOn := ui.Untrack(allOnFn)
				for _, ap := range ui.Untrack(shownFn) {
					s.uwpOn[ap.SID] = !allOn
				}
				s.uwpVer.Update(incU64)
			})
		})
		stateFn := func() string {
			if s.uwpErrSig.Get() != "" {
				return "err"
			}
			if s.uwpAppsSig.Get() == nil {
				return "loading"
			}
			if len(shownFn()) == 0 {
				return "empty"
			}
			return "list"
		}
		ui.DynamicOn(stateFn, func(st string) {
			switch st {
			case "err":
				m.banner("danger", s.uwpErrSig, nil)
			case "loading":
				ui.Spinner()
			case "empty":
				m.empty(locales.SettingsUwpEmpty, nil)
			default:
				ui.Column().Style(style.Gap(2)).Children(func() {
					ui.For(shownFn, func(ap uwp.StoreApp) string { return ap.SID }, func(ap uwp.StoreApp) {
						cb := ui.NewSignal(ui.Untrack(func() bool { return s.uwpOn[ap.SID] }))
						ui.Watch(func() bool {
							_ = s.uwpVer.Get()
							return s.uwpOn[ap.SID]
						}, setVal(cb))
						ui.Checkbox(cb, ap.DisplayName).Key(ap.SID).OnChange(func() {
							s.uwpOn[ap.SID] = cb.Peek()
							s.uwpVer.Update(incU64)
						})
					})
				})
			}
		})
		ui.Show(func() bool { return s.uwpAppsSig.Get() != nil }, func() {
			ui.Text(func() string {
				_ = s.uwpVer.Get()
				n := 0
				for _, on := range s.uwpOn {
					if on {
						n++
					}
				}
				return locales.SettingsUwpCount(fmt.Sprint(n), fmt.Sprint(len(s.uwpAppsSig.Get())))
			}).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
		})
	}, func() bool {
		var sids []string
		for sid, on := range s.uwpOn {
			if on {
				sids = append(sids, sid)
			}
		}
		m.run(locales.CommonFailed(), func() error { return System{a}.SetUWPLoopback(context.Background(), sids) }, func(err error) {
			if err == nil {
				m.notice(Notice{Level: "success", Message: locales.SettingsUwpDone()})
			}
		})
		return true
	})
}

// chainsEditor lists the proxy chains, each with its switch, what it
// matches and what it goes through, and the way to add one.
func (m *mainUI) chainsEditor() {
	save := func(next []config.ProxyChain) { m.set("proxyChains", next) }
	chainCount := func() int { return len(m.settingsRead().ProxyChains) }
	ui.DynamicOn(chainCount, func(n int) {
		for i := range n {
			i := i
			chainFn := func() config.ProxyChain {
				chs := m.settingsRead().ProxyChains
				if i >= len(chs) {
					return config.ProxyChain{}
				}
				return chs[i]
			}
			ui.Row().Key(i).Style(style.Padding(8, 14), style.Gap(8), style.Align(style.Center)).Children(func() {
				sw := ui.NewSignal(ui.Untrack(func() bool { return chainFn().Enabled }))
				ui.Watch(func() bool { return chainFn().Enabled }, setVal(sw))
				ui.Switch(sw, "").Key("on").Label(locales.SettingsChain).OnChange(func() {
					cur := m.settingsRead().ProxyChains
					if i < len(cur) {
						next := slices.Clone(cur)
						next[i].Enabled = sw.Peek()
						save(next)
					}
				})
				match := ui.NewSignal(ui.Untrack(func() string { return chainFn().Match }))
				through := ui.NewSignal(ui.Untrack(func() string { return chainFn().Through }))
				foc1, foc2 := false, false
				ui.Watch(func() string { return chainFn().Match }, func(v, _ string) {
					if !foc1 {
						match.Set(v)
					}
				})
				ui.Watch(func() string { return chainFn().Through }, func(v, _ string) {
					if !foc2 {
						through.Set(v)
					}
				})
				commit := func() {
					cur := m.settingsRead().ProxyChains
					if i >= len(cur) {
						return
					}
					mv, tv := match.Peek(), through.Peek()
					if mv != cur[i].Match || tv != cur[i].Through {
						next := slices.Clone(cur)
						next[i].Match, next[i].Through = mv, tv
						save(next)
					}
				}
				in1 := ui.TextInput(match).Placeholder(locales.SettingsChainMatch).OnSubmit(commit)
				in2 := ui.TextInput(through).Placeholder(locales.SettingsChainThrough).OnSubmit(commit)
				in1.Key("match").Style(style.Grow(1))
				in2.Key("through").Style(style.Width(190))
				in1.OnFocus(func(f bool) {
					foc1 = f
					if !foc1 && !foc2 {
						commit()
					}
				})
				in2.OnFocus(func(f bool) {
					foc2 = f
					if !foc1 && !foc2 {
						commit()
					}
				})
				m.iconButton("del", icTrash2, locales.CommonDelete).OnClick(func() {
					cur := m.settingsRead().ProxyChains
					if i < len(cur) {
						save(slices.Delete(slices.Clone(cur), i, i+1))
					}
				})
			})
		}
	})
	m.setting("add", locales.SettingsChainDesc, "", func() {
		m.button("add", locales.SettingsChainAdd, icPlus, "ghost").OnClick(func() {
			save(append(slices.Clone(m.settingsRead().ProxyChains), config.ProxyChain{Enabled: true}))
		})
	})
}

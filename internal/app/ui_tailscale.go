package app

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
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

// tailscalePage is what the Tailscale page keeps between frames.
type tailscalePage struct {
	sys        *coreapi.TailscaleStatus
	sysMode    string
	loginURL   string
	authKey    string
	share      bool
	busy       string
	shared     *bool
	sharedAt   string
	shareKey   string
	online     int // online, all
	search     string
	pings      map[string]*coreapi.TailscalePingResult
	pinging    map[string]bool
	groups     []string
	groupsAt   int
	host       string
	control    string
	port       string
	edited     bool
	profile    string // the active profile the fields above were read from
	profOpen   bool
	profNew    bool
	profID     string
	profName   string
	profCtrl   string
	profKey    string
	profHasKey bool
	profClear  bool
	profErr    string
	qr         *ui.SVG
	qrFor      string
	qrWait     time.Time // since when the login card waits for its link
	qrBusy     bool      // a new link is being asked for
	qrAsked    bool      // one was asked for as the card first showed
	pingedAt   time.Time // when the home page's sheet last pinged the peers

	pingsVer      *ui.Signal[uint64]
	sysSig        *ui.Signal[*coreapi.TailscaleStatus]
	loginURLSig   *ui.Signal[string]
	authKeySig    *ui.Signal[string]
	shareSig      *ui.Signal[bool]
	busySig       *ui.Signal[string]
	sharedSig     *ui.Signal[*bool]
	shareKeySig   *ui.Signal[string]
	onlineSig     *ui.Signal[int]
	searchSig     *ui.Signal[string]
	groupsSig     *ui.Signal[[]string]
	hostSig       *ui.Signal[string]
	controlSig    *ui.Signal[string]
	portSig       *ui.Signal[string]
	profOpenSig   *ui.Signal[bool]
	profNewSig    *ui.Signal[bool]
	profIDSig     *ui.Signal[string]
	profNameSig   *ui.Signal[string]
	profCtrlSig   *ui.Signal[string]
	profKeySig    *ui.Signal[string]
	profHasKeySig *ui.Signal[bool]
	profClearSig  *ui.Signal[bool]
	profErrSig    *ui.Signal[string]
	qrBusySig     *ui.Signal[bool]
	qrExpiredSig  *ui.Signal[bool]
	qrWaitCancel  func()
}

// qrWaitMax is how long the login card holds the place of a QR code whose
// link has not come.
const qrWaitMax = 15 * time.Second

func (s *tailscalePage) ensure() *tailscalePage {
	if s.pingsVer == nil {
		s.pingsVer = ui.NewSignal[uint64](0)
		s.sysSig = ui.NewSignal(s.sys)
		s.loginURLSig = ui.NewSignal(s.loginURL)
		s.authKeySig = ui.NewSignal(s.authKey)
		s.shareSig = ui.NewSignal(s.share)
		s.busySig = ui.NewSignal(s.busy)
		s.sharedSig = ui.NewSignal(s.shared)
		s.shareKeySig = ui.NewSignal(s.shareKey)
		s.onlineSig = ui.NewSignal(s.online)
		s.searchSig = ui.NewSignal(s.search)
		s.groupsSig = ui.NewSignalFunc(s.groups, nil)
		s.hostSig = ui.NewSignal(s.host)
		s.controlSig = ui.NewSignal(s.control)
		s.portSig = ui.NewSignal(s.port)
		s.profOpenSig = ui.NewSignal(s.profOpen)
		s.profNewSig = ui.NewSignal(s.profNew)
		s.profIDSig = ui.NewSignal(s.profID)
		s.profNameSig = ui.NewSignal(s.profName)
		s.profCtrlSig = ui.NewSignal(s.profCtrl)
		s.profKeySig = ui.NewSignal(s.profKey)
		s.profHasKeySig = ui.NewSignal(s.profHasKey)
		s.profClearSig = ui.NewSignal(s.profClear)
		s.profErrSig = ui.NewSignal(s.profErr)
		s.qrBusySig = ui.NewSignal(s.qrBusy)
		s.qrExpiredSig = ui.NewSignal(false)
	}
	return s
}

func (m *mainUI) tsInit() {
	s := &m.tsPage
	st := m.st
	if m.stSig != nil {
		st = m.stSig.Peek()
	}
	if s.pings == nil {
		s.pings, s.pinging, s.share = map[string]*coreapi.TailscalePingResult{}, map[string]bool{}, true
		s.profile = st.Tailscale.Active
	}
	if !s.edited {
		s.edited = true
		s.host = st.Tailscale.Hostname
		s.control = st.Tailscale.ControlURL
		s.port = strconv.Itoa(st.Tailscale.ShareProxyPort)
	}
	s.ensure()
}

func (m *mainUI) tsPingsVer() uint64 {
	return m.tsPage.ensure().pingsVer.Get()
}

func (m *mainUI) tsBumpPings() {
	s := m.tsPage.ensure()
	s.pingsVer.Update(incU64)
}

func (m *mainUI) tsStatus() (*coreapi.TailscaleStatus, string) {
	mode := cmp.Or(m.settingsRead().Tailscale.Mode, "off")
	ts := m.tsRead()
	if ts.Source == mode || (ts.Source == "" && ts.BackendState != "") {
		return &ts, mode
	}
	return nil, mode
}

func (m *mainUI) tailscaleView() {
	c := ui.Current()
	m.ensure()
	m.tsInit()
	s, a := m.tsPage.ensure(), m.a

	resetProfile := func(active, _ string) {
		if s.profile == active {
			return
		}
		s.profile = active
		s.edited = false
		s.loginURL, s.qrAsked, s.qrFor, s.qr = "", false, "", nil
		s.authKey, s.busy, s.sharedAt, s.shareKey = "", "", "", ""
		s.shared, s.pings, s.pinging = nil, map[string]*coreapi.TailscalePingResult{}, map[string]bool{}
		st := m.settingsRead()
		s.edited = true
		s.host = st.Tailscale.Hostname
		s.control = st.Tailscale.ControlURL
		s.port = strconv.Itoa(st.Tailscale.ShareProxyPort)
		s.loginURLSig.Set("")
		s.authKeySig.Set("")
		s.busySig.Set("")
		s.shareKeySig.Set("")
		s.sharedSig.Set(nil)
		s.hostSig.Set(s.host)
		s.controlSig.Set(s.control)
		s.portSig.Set(s.port)
		m.tsBumpPings()
	}
	ui.Watch(func() string { return m.settingsRead().Tailscale.Active }, resetProfile)

	fetchSysStatus := func(mode, _ string) {
		if s.sysMode == mode || a == nil {
			return
		}
		s.sysMode = mode
		win := m.window()
		go func() {
			st := (Tailscale{a}).SystemStatus(context.Background())
			win.Update(func() {
				s.sys = &st
				s.sysSig.Set(s.sys)
			})
		}()
	}
	c.Post(func() {
		fetchSysStatus(cmp.Or(m.settingsRead().Tailscale.Mode, "off"), "")
	})
	ui.Watch(func() string { return cmp.Or(m.settingsRead().Tailscale.Mode, "off") }, fetchSysStatus)

	modeFn := func() string { return cmp.Or(m.settingsRead().Tailscale.Mode, "off") }
	setMode := func(v string) {
		if m.stSig != nil {
			cur := m.stSig.Peek()
			cur.Tailscale.Mode = v
			m.st = cur
			m.stSig.Set(cur)
		} else {
			m.st.Tailscale.Mode = v
		}
		m.patch(map[string]any{"tailscale": map[string]any{"mode": v}})
	}
	m.header("Tailscale", func() {
		// No state, as of a system app not found: no badge, rather than
		// the name of the missing state's text.
		badgeKey := func() string {
			st, _ := m.tsStatus()
			if st == nil || st.BackendState == "" {
				return ""
			}
			return st.BackendState
		}
		ui.DynamicOn(badgeKey, func(state string) {
			if state == "" {
				return
			}
			tone := ""
			switch state {
			case "Running":
				tone = "success"
			case "NeedsLogin", "NeedsMachineAuth", "Starting":
				tone = "warning"
			case "Stopped":
				tone = "danger"
			}
			m.stateBadge("state", cmp.Or(m.T("ts.state."+state), state), tone)
		})
		m.segmented("mode", func() int { return slices.Index(tsModes, modeFn()) }, func(i int) {
			if i >= 0 && i < len(tsModes) {
				setMode(tsModes[i])
			}
		}, locales.TsModeOff, locales.TsModeEmbedded, locales.TsModeSystem)
	})
	coreRunningFn := func() bool { return m.stateRead().Core.Status == coremgr.StatusRunning }
	// The page of the mode chosen slides in from the side of its segment,
	// and within a mode the cards of each state crossfade as it goes.
	ui.ScrollView().Key("ts").TrackScroll(m.keepScroll("ts")).Style(style.Grow(1), style.Padding(4, 22, 22)).Children(func() {
		m.switchPane("mode", func() int { return slices.Index(tsModes, modeFn()) }, 12, func() {
			ui.DynamicOn(modeFn, func(mode string) {
				switch mode {
				case "off":
					m.tsProfiles()
					m.tsChoose(setMode)
				case "embedded":
					ui.Show(func() bool { return !coreRunningFn() }, func() {
						m.banner("warning", locales.CommonCoreNotRunning, func() {
							m.button("start", locales.CoreStart, icRotateCw, "").OnClick(func() {
								m.run(locales.CommonFailed(), func() error { return Core{a}.Restart(context.Background()) }, nil)
							})
						})
					})
					m.tsProfiles()
					stateFn := func() string {
						st, _ := m.tsStatus()
						switch {
						case st != nil && (st.BackendState == "NeedsLogin" || st.BackendState == "NeedsMachineAuth"):
							return "login"
						case st != nil && st.BackendState == "Starting":
							// Only as the node says so. Before its first status
							// (st is nil: the page was just chosen) the card would
							// show for a moment and go as the status that comes,
							// stopped or running, takes its place, with the
							// settings below it jumping up and down.
							return "starting"
						case st != nil && st.BackendState == "Running":
							return "running"
						}
						return ""
					}
					m.swapPane("state", stateFn, 12, func() {
						ui.DynamicOn(stateFn, func(state string) {
							switch state {
							case "login":
								m.tsLogin()
							case "starting":
								m.card("starting", locales.TsStarting, icSettings2, nil, func() {
									ui.Text(locales.TsStartingHint).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted))
								})
							case "running":
								m.tsRunning()
							}
						})
					})
					m.tsEmbeddedSettings()
				case "system":
					stateFn := func() string {
						st, _ := m.tsStatus()
						switch {
						case st == nil:
							// Not heard from yet, as the page is just chosen: no
							// card of a missing app to give way to the real one.
							return ""
						case !st.Available:
							return "missing"
						case st.BackendState != "Running":
							return "stopped"
						}
						return "running"
					}
					m.swapPane("state", stateFn, 12, func() {
						ui.DynamicOn(stateFn, func(state string) {
							switch state {
							case "":
							case "missing":
								st, _ := m.tsStatus()
								m.card("missing", locales.TsNotDetected, icAppWindow, nil, func() {
									ui.Text(locales.TsInstallHint).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted))
									if st != nil && st.Error != "" {
										ui.Text(st.Error).Style(style.FontSize(11.5), style.Font("ui-monospace"), style.TextColor(m.cFaint))
									}
									ui.Row().Children(func() {
										m.button("download", locales.TsDownload, icExternalLink, "").OnClick(func() {
											go mygo.Shell.OpenExternal("https://tailscale.com/download")
										})
									})
								})
							case "stopped":
								st, _ := m.tsStatus()
								bState := ""
								if st != nil {
									bState = st.BackendState
								}
								m.banner("warning", locales.TsSystemNotRunning(m.T("ts.state."+bState)), func() {
									m.button("connect", locales.TsConnect, nil, "").OnClick(func() {
										m.run(locales.CommonFailed(), func() error { return Tailscale{a}.SetRunning(context.Background(), true) }, nil)
									})
								})
							default:
								m.tsRunning()
							}
						})
					})
					ui.Show(func() bool { st, _ := m.tsStatus(); return st != nil }, func() {
						m.tsSystemSettings()
					})
				}
			})
		})
	})
	m.tsProfileDialog()
}

// tsModes are the Tailscale page's modes, in the order of their segments.
var tsModes = []string{"off", "embedded", "system"}

// tsChoose is the page while Tailscale is off: what it is, and the two
// ways to have it.
func (m *mainUI) tsChoose(setMode func(string)) {
	s := m.tsPage.ensure()
	ui.Column().Style(style.Gap(14), style.MaxWidth(900)).Children(func() {
		ui.Row().Style(style.Padding(18), style.Gap(16), style.Radius(tileRadius), style.Background(m.cCard), style.Align(style.Center)).Children(func() {
			ui.Box().Style(style.Width(52), style.Height(52), style.Radius(14), style.Background(m.cAccentSoft), style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true)).Children(func() {
				ui.Icon(icWaypoints).Style(style.FontSize(26), style.TextColor(style.Palette.Accent))
			})
			ui.Column().Style(style.Grow(1), style.Basis(0), style.Gap(4)).Children(func() {
				ui.Text(locales.TsHeroTitle).Style(style.FontSize(17), style.FontWeight(650))
				ui.Text(locales.TsHeroDesc).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted))
			})
		})
		choice := func(key string, icon *ui.SVG, iconCol func() style.Color, title any, badge func(), desc any, points []func() string, button func()) {
			ui.Column().Key(key).Style(style.Grow(1), style.Padding(16), style.Gap(10), style.Radius(tileRadius), style.Background(m.cCard)).Children(func() {
				ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
					ui.Icon(icon).Style(style.FontSize(18), style.TextColor(iconCol))
					ui.Text(readStrFn(title)).Style(style.FontSize(14), style.FontWeight(650))
					badge()
				})
				ui.Text(readStrFn(desc)).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted))
				ui.Column().Style(style.Gap(5)).Children(func() {
					for i, pt := range points {
						ui.Row().Key(i).Style(style.Gap(8), style.Align(style.Start)).Children(func() {
							ui.Icon(icCheck).Style(style.FontSize(13), style.TextColor(style.Palette.Success))
							ui.Text(pt).Style(style.FontSize(12.5), style.Grow(1), style.Basis(0))
						})
					}
				})
				ui.Spacer()
				ui.Row().Children(button)
			})
		}
		m.cardGrid("choices", 300, 2, func(i int) {
			if i == 0 {
				choice("embedded", icActivity, m.cAccentFg, locales.TsModeEmbedded, func() { m.badge(locales.TsRecommended, "info") },
					locales.TsEmbeddedDesc, []func() string{locales.TsEmbeddedP1, locales.TsEmbeddedP2, locales.TsEmbeddedP3}, func() {
						m.button("use", locales.TsUseEmbedded, nil, "primary").OnClick(func() {
							setMode("embedded")
						})
					})
				return
			}
			choice("system", icAppWindow, func() style.Color { return m.palette().Accent }, locales.TsModeSystem, func() {
				ui.Show(func() bool {
					sys := s.sysSig.Get()
					return sys != nil && sys.Available
				}, func() {
					m.badge(locales.TsDetected, "success")
				}, func() {
					m.badge(locales.TsNotDetected, "")
				})
			}, locales.TsSystemDesc, []func() string{locales.TsSystemP1, locales.TsSystemP2, locales.TsSystemP3}, func() {
				m.button("use", locales.TsUseSystem, nil, "").OnClick(func() {
					setMode("system")
				})
			})
		})
	})
}

// qrImage is a QR code of text, kept while the text stays the same.
func (m *mainUI) qrImage(text string) *ui.SVG {
	s := &m.tsPage
	if s.qrFor != text {
		s.qrFor, s.qr = text, nil
		if svg, err := qrSVG(text); err == nil {
			s.qr, _ = ui.ParseSVG([]byte(svg))
		}
	}
	return s.qr
}

func (m *mainUI) tsLogin() {
	c := ui.Current()
	s, a := m.tsPage.ensure(), m.a
	shownFn := func() string {
		st, _ := m.tsStatus()
		auth := ""
		if st != nil {
			auth = st.AuthURL
		}
		return cmp.Or(s.loginURLSig.Get(), auth)
	}
	refresh := func() {
		if s.qrBusySig.Peek() {
			return
		}
		s.qrBusy, s.qrWait = true, time.Now()
		s.qrBusySig.Set(true)
		s.qrExpiredSig.Set(false)
		if s.qrWaitCancel != nil {
			s.qrWaitCancel()
		}
		s.qrWaitCancel = c.After(qrWaitMax, func() {
			s.qrExpiredSig.Set(true)
		})
		win := m.window()
		go func() {
			u, err := (Tailscale{a}).Login(context.Background(), "")
			win.Update(func() {
				s.qrBusy, s.qrWait = false, time.Now()
				s.qrBusySig.Set(false)
				if err != nil {
					m.notice(Notice{Level: "error", Message: locales.TsLoginFailed(), Detail: err.Error()})
					return
				}
				if u != "" {
					s.loginURL = u
					s.loginURLSig.Set(u)
				}
			})
		}()
	}
	ui.OnCleanup(func() {
		if s.qrWaitCancel != nil {
			s.qrWaitCancel()
			s.qrWaitCancel = nil
		}
	})
	m.card("login", locales.TsSignIn, icLogIn, nil, func() {
		ui.Show(func() bool {
			st, _ := m.tsStatus()
			return st != nil && st.ControlProbe != nil && !st.ControlProbe.Reachable
		}, func() {
			ui.Column().Style(style.Padding(10, 12), style.Gap(4), style.Radius(8), style.Background(m.cWarningSoft)).Children(func() {
				ui.Text(locales.TsControlUnreachable).Style(style.FontSize(12.5), style.TextColor(style.Palette.Warning), style.FontWeight(600))
				ui.Text(locales.TsControlUnreachableHint).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
				errFn := func() string {
					st, _ := m.tsStatus()
					if st != nil && st.ControlProbe != nil {
						return st.ControlProbe.Error
					}
					return ""
				}
				ui.Show(func() bool { return errFn() != "" }, func() {
					ui.Text(errFn).Style(style.FontSize(11.5), style.Font("ui-monospace"), style.TextColor(m.cFaint)).Selectable()
				})
			})
		})
		ui.Row().Style(style.Gap(24), style.Align(style.Start), style.Wrap(true)).Children(func() {
			ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(260), style.Gap(12)).Children(func() {
				ui.Text(func() string {
					st, _ := m.tsStatus()
					if st != nil && st.BackendState == "NeedsMachineAuth" {
						return locales.TsNeedsApproval()
					}
					return locales.TsSignInHint()
				}).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted))
				ui.Row().Children(func() {
					ui.Show(func() bool { return s.busySig.Get() == "browser" }, func() {
						ui.Spinner()
					}, func() {
						m.button("browser", locales.TsSignInBrowser, icGlobe, "primary").OnClick(func() {
							s.busy = "browser"
							s.busySig.Set("browser")
							win := m.window()
							go func() {
								u, err := (Tailscale{a}).Login(context.Background(), "")
								win.Update(func() {
									s.busy = ""
									s.busySig.Set("")
									if err != nil {
										m.notice(Notice{Level: "error", Message: locales.TsLoginFailed(), Detail: err.Error()})
										return
									}
									if u != "" {
										s.loginURL = u
										s.loginURLSig.Set(u)
										go mygo.Shell.OpenExternal(u)
									}
								})
							}()
						})
					})
				})
				ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
					ui.Box().Style(style.Height(1), style.Grow(1), style.Background(style.Palette.Border))
					ui.Text(locales.CommonOr).Style(style.FontSize(11.5), style.TextColor(m.cFaint))
					ui.Box().Style(style.Height(1), style.Grow(1), style.Background(style.Palette.Border))
				})
				// field takes its share of a row's width (Basis(0)); set
				// straight in this column it gets no height of its own, and
				// the card ends at its label until the QR code beside it
				// stretches the column.
				ui.Row().Children(func() {
					m.rowField(locales.TsAuthKey, locales.TsAuthKeyHint, "", func() {
						ui.Row().Style(style.Gap(8)).Children(func() {
							ui.TextInput(s.authKeySig).Password(true).Placeholder("tskey-auth-…").Key("key").Style(style.Grow(1))
							ui.Show(func() bool { return s.busySig.Get() == "key" }, func() {
								ui.Spinner()
							}, func() {
								m.button("use-key", locales.TsUseKey, icKeyRound, "").Disabled(func() bool {
									return strings.TrimSpace(s.authKeySig.Get()) == ""
								}).OnClick(func() {
									s.busy = "key"
									s.busySig.Set("key")
									key, share := s.authKeySig.Peek(), s.shareSig.Peek()
									m.run(locales.TsLoginFailed(), func() error {
										if _, err := (Tailscale{a}).Login(context.Background(), key); err != nil {
											return err
										}
										if share {
											return Tailscale{a}.ShareAuthKey(context.Background(), key)
										}
										return nil
									}, func(error) {
										s.busy, s.authKey = "", ""
										s.busySig.Set("")
										s.authKeySig.Set("")
									})
								})
							})
						})
						ui.Row().Style(style.Gap(8), style.Align(style.Center), style.Padding(4, 0, 4, 0)).Children(func() {
							ui.Switch(s.shareSig, "").Key("share").Label(locales.TsShareKey).OnChange(func() {
								s.share = s.shareSig.Peek()
							})
							ui.Text(locales.TsShareKey).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.Grow(1), style.Basis(0))
						})
					})
				})
			})
			// The QR code of the link to sign in by. Its place stays while
			// the node waits to be signed in: breathing while a link is on its
			// way (one is asked for as the card first shows, without opening
			// the browser), the code once it comes, and the way to ask for
			// another where none came. A press asks for a new one any time.
			needsLogin := func() bool {
				st, _ := m.tsStatus()
				return st != nil && st.BackendState == "NeedsLogin"
			}
			c.Post(func() {
				if !needsLogin() {
					return
				}
				st := m.tsRead()
				shown := cmp.Or(s.loginURLSig.Peek(), st.AuthURL)
				if shown == "" && !s.qrAsked {
					s.qrAsked = true
					refresh()
				} else if shown == "" && s.qrWait.IsZero() {
					s.qrWait = time.Now()
					if s.qrWaitCancel != nil {
						s.qrWaitCancel()
					}
					s.qrWaitCancel = c.After(qrWaitMax, func() {
						s.qrExpiredSig.Set(true)
					})
				}
			})
			ui.Show(needsLogin, func() {
				qrStateFn := func() string {
					st, _ := m.tsStatus()
					shown := shownFn()
					busy := s.qrBusySig.Get()
					expired := s.qrExpiredSig.Get()
					reachable := st == nil || st.ControlProbe == nil || st.ControlProbe.Reachable
					waiting := shown == "" && (busy || (reachable && !expired))
					switch {
					case shown != "" && !busy:
						return "code:" + shown
					case waiting || busy:
						return "wait"
					}
					return "none"
				}
				ui.Column().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
					ui.Box().Key("qr").Style(style.Width(168), style.Height(168), style.Radius(8), style.Overflow(style.Clip)).Children(func() {
						ui.DynamicOn(qrStateFn, func(fullState string) {
							state := fullState
							if strings.HasPrefix(fullState, "code:") {
								state = "code"
							}
							ui.Box().Key(state).Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Right(0), style.Bottom(0), style.Align(style.Center), style.Justify(style.Center), revealIn).Children(func() {
								switch state {
								case "code":
									if q := m.qrImage(strings.TrimPrefix(fullState, "code:")); q != nil {
										ui.Image(q).Style(style.Width(style.Fill), style.Height(style.Fill))
									}
								case "wait":
									m.skeleton(168).Style(style.Width(168))
								default:
									ui.Box().Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Right(0), style.Bottom(0), style.Background(m.cSurface2))
									m.iconButton("again", icRefreshCw, locales.CommonRefresh).Style(style.Width(44), style.Height(44)).OnClick(func() {
										refresh()
									})
								}
							})
						})
					})
					ui.Text(locales.TsScanHint).Style(style.FontSize(11.5), style.TextColor(m.cFaint), style.TextAlign(style.Center), style.MaxWidth(180))
					ui.Row().Style(style.Gap(6)).Children(func() {
						m.button("open", locales.CommonOpen, icExternalLink, "").Disabled(func() bool { return shownFn() == "" }).OnClick(func() {
							if u := shownFn(); u != "" {
								go mygo.Shell.OpenExternal(u)
							}
						})
						m.button("copy", locales.CommonCopy, icCopy, "").Disabled(func() bool { return shownFn() == "" }).OnClick(func() {
							if u := shownFn(); u != "" {
								mygo.Clipboard.WriteText(u)
								c.Toast(locales.CommonCopied())
							}
						})
						m.spinButton("refresh", icRefreshCw, locales.CommonRefresh, s.qrBusySig).OnClick(func() {
							refresh()
						})
					})
				})
			})
		})
	})
}

func (m *mainUI) tsRunning() {
	ui.Row().Style(style.Gap(12), style.Align(style.Stretch), style.Wrap(true)).Children(func() {
		ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(320)).Children(func() { m.tsSelf() })
		ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(280)).Children(func() { m.tsExitNode() })
	})
	m.tsRouting()
	m.tsPeers()
}

func (m *mainUI) tsSelf() {
	c := ui.Current()
	s, a := m.tsPage.ensure(), m.a
	checkShared := func() {
		st, mode := m.tsStatus()
		if st == nil || st.Self == nil || mode != "embedded" || s.sharedAt == st.BackendState || a == nil {
			return
		}
		s.sharedAt = st.BackendState
		win := m.window()
		go func() {
			v := (Tailscale{a}).AuthKeyShared()
			win.Update(func() {
				s.shared = &v
				s.sharedSig.Set(s.shared)
			})
		}()
	}
	c.Post(checkShared)
	ui.Watch(func() string {
		st, mode := m.tsStatus()
		if st == nil {
			return mode + ":"
		}
		return mode + ":" + st.BackendState
	}, func(_, _ string) { checkShared() })

	selfKeyFn := func() string {
		st, mode := m.tsStatus()
		if st == nil || st.Self == nil {
			return ""
		}
		user := ""
		if st.User != nil {
			user = st.User.LoginName
		}
		return strings.Join([]string{
			mode, st.Self.HostName, strings.Join(st.Self.TailscaleIPs, ","), st.Self.DNSName,
			user, st.TailnetName, st.ShareProxy, strings.Join(st.Health, "|"),
		}, "#")
	}
	ui.Show(func() bool { st, _ := m.tsStatus(); return st != nil && st.Self != nil }, func() {
		m.card("self", locales.TsThisDevice, icMonitor, func() {
			m.button("admin", locales.TsAdmin, icExternalLink, "ghost").Style(style.Height(26)).OnClick(func() {
				go func() { _ = Tailscale{a}.OpenAdmin() }()
			})
			ui.Show(func() bool { _, mode := m.tsStatus(); return mode == "embedded" }, func() {
				m.button("logout", locales.TsLogout, icLogOut, "danger").Style(style.Height(26)).OnClick(func() {
					m.confirm(locales.TsLogoutTitle(), locales.TsLogoutMsg(), locales.TsLogout(), func() {
						m.run(locales.CommonFailed(), func() error { return Tailscale{a}.Logout(context.Background(), true) }, nil)
					})
				})
			})
		}, func() {
			ui.DynamicOn(selfKeyFn, func(k string) {
				if k == "" {
					return
				}
				st, mode := m.tsStatus()
				if st == nil || st.Self == nil {
					return
				}
				self := st.Self
				m.kv(func() {
					m.kvText(locales.TsDeviceName, self.HostName)
					m.kvRow(locales.TsAddress, func() {
						for _, ip := range self.TailscaleIPs {
							ip := ip
							m.chip(ip, ip, false).Tooltip(locales.CommonCopy).OnClick(func() {
								mygo.Clipboard.WriteText(ip)
								c.Toast(locales.TsIpCopied())
							})
						}
					})
					m.kvText("MagicDNS", cmp.Or(self.DNSName, "—")).Style(style.Font("ui-monospace")).Selectable()
					user := "—"
					if st.User != nil {
						user = st.User.LoginName
					}
					m.kvText(locales.TsAccount, user)
					m.kvText(locales.TsTailnet, cmp.Or(st.TailnetName, "—"))
					if st.ShareProxy != "" {
						m.kvText(locales.TsSharedProxy, st.ShareProxy).Style(style.Font("ui-monospace"))
					}
				})
				ui.Show(func() bool {
					_, md := m.tsStatus()
					return md == "embedded" && s.sharedSig.Get() != nil
				}, func() {
					ui.Show(func() bool {
						sh := s.sharedSig.Get()
						return sh != nil && !*sh
					}, func() {
						ui.Row().Style(style.Gap(8)).Children(func() {
							ui.TextInput(s.shareKeySig).Password(true).Placeholder("tskey-auth-…").Key("share-key").Style(style.Grow(1))
							m.button("share", locales.TsShareBtn, icKeyRound, "").Disabled(func() bool {
								return strings.TrimSpace(s.shareKeySig.Get()) == ""
							}).OnClick(func() {
								key := s.shareKeySig.Peek()
								m.run(locales.CommonFailed(), func() error { return Tailscale{a}.ShareAuthKey(context.Background(), key) }, func(error) {
									s.shareKey, s.sharedAt = "", ""
									s.shareKeySig.Set("")
								})
							})
						})
					}, func() {
						ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
							ui.Text(locales.TsKeyShared).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.Grow(1))
							m.button("stop", locales.TsStopSharing, nil, "").Style(style.Height(26)).OnClick(func() {
								m.run(locales.CommonFailed(), func() error { return Tailscale{a}.StopSharingAuthKey(context.Background()) }, func(error) { s.sharedAt = "" })
							})
						})
					})
				})
				_ = mode
				for i, h := range st.Health {
					ui.Text("⚠ "+h).Key(i).Style(style.FontSize(12), style.TextColor(style.Palette.Warning))
				}
			})
			ui.Spacer()
		}).Style(style.Grow(1))
	})
}

func (m *mainUI) tsExitNode() {
	s, a := m.tsPage.ensure(), m.a
	type exitOptsData struct {
		labels, ids []string
		curLabel    string
		count       int
	}
	buildOpts := func() exitOptsData {
		st, _ := m.tsStatus()
		labels := []string{locales.CommonNone()}
		ids := []string{""}
		if st == nil {
			return exitOptsData{labels: labels, ids: ids, curLabel: labels[0]}
		}
		count := 0
		for _, pe := range st.Peers {
			if pe.ExitNodeOption {
				count++
				l := pe.HostName
				if !pe.Online {
					l += " (" + locales.TsOffline() + ")"
				}
				labels = append(labels, l)
				ids = append(ids, pe.ID)
			}
		}
		curLabel := labels[max(0, slices.Index(ids, st.ExitNodeID))]
		return exitOptsData{labels: labels, ids: ids, curLabel: curLabel, count: count}
	}
	selSig := ui.NewSignal(ui.Untrack(func() string { return buildOpts().curLabel }))
	ui.Watch(func() string { return buildOpts().curLabel }, setVal(selSig))

	m.card("exit", locales.TsExitNode, icRouter, nil, func() {
		ui.Text(func() string {
			if _, mode := m.tsStatus(); mode == "embedded" {
				return locales.TsExitHintEmbedded()
			}
			return locales.TsExitHintSystem()
		}).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted))

		dropdown(selSig, func() []string { return buildOpts().labels }).Disabled(func() bool { return s.busySig.Get() == "exit" }).OnChange(func() {
			opts := ui.Untrack(buildOpts)
			if idx := slices.Index(opts.labels, selSig.Peek()); idx >= 0 {
				id := opts.ids[idx]
				s.busy = "exit"
				s.busySig.Set("exit")
				m.run(locales.CommonFailed(), func() error { return Tailscale{a}.SetExitNode(context.Background(), id) }, func(error) {
					s.busy = ""
					s.busySig.Set("")
				})
			}
		})
		ui.Show(func() bool { return buildOpts().count == 0 }, func() {
			ui.Text(locales.TsNoExitNodes).Style(style.FontSize(12), style.TextColor(m.cFaint))
		})
		ui.Show(func() bool { _, mode := m.tsStatus(); return mode == "embedded" }, func() {
			ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
				ui.Text(locales.TsAllowLan).Style(style.Grow(1))
				sw := ui.NewSignal(ui.Untrack(func() bool { return m.settingsRead().Tailscale.ExitNodeAllowLAN }))
				ui.Watch(func() bool { return m.settingsRead().Tailscale.ExitNodeAllowLAN }, setVal(sw))
				ui.Switch(sw, "").Key("lan").Label(locales.TsAllowLan).OnChange(func() {
					v := sw.Peek()
					m.run(locales.CommonFailed(), func() error {
						return Tailscale{a}.SetPrefs(context.Background(), coreapi.TailscalePrefs{ExitNodeAllowLAN: &v})
					}, nil)
				})
			})
		})
		ui.Spacer()
	}).Style(style.Grow(1))
}

func (m *mainUI) tsRouting() {
	m.card("routing", locales.TsRouting, icWaypoints, nil, func() {
		ui.Text(func() string {
			_, mode := m.tsStatus()
			ts := m.settingsRead().Tailscale
			switch {
			case mode == "embedded":
				return locales.TsRoutingEmbedded(ts.ProxyName)
			case ts.Coexist:
				return locales.TsRoutingSystem()
			}
			return locales.TsRoutingSystemOff()
		}).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted))

		ui.Show(func() bool {
			_, mode := m.tsStatus()
			return mode == "embedded" || m.settingsRead().Tailscale.Coexist
		}, func() {
			rowsFn := func() [][2]string {
				st, mode := m.tsStatus()
				ts := m.settingsRead().Tailscale
				via := "DIRECT"
				if mode == "embedded" {
					via = ts.ProxyName
				}
				dns := "*.ts.net"
				if st != nil && st.MagicDNSSuffix != "" {
					dns += ", *." + st.MagicDNSSuffix
				}
				rows := [][2]string{{"100.64.0.0/10", via}, {"fd7a:115c:a1e0::/48", via}, {dns, via}}
				if mode == "embedded" && ts.RouteSubnets && ts.AcceptRoutes && st != nil {
					for _, r := range st.Routes {
						rows = append(rows, [2]string{r, via})
					}
				}
				return rows
			}
			rowsKeyFn := func() string {
				var b strings.Builder
				for _, r := range rowsFn() {
					b.WriteString(r[0])
					b.WriteByte('=')
					b.WriteString(r[1])
					b.WriteByte('\n')
				}
				return b.String()
			}
			ui.DynamicOn(rowsKeyFn, func(_ string) {
				rows := ui.Untrack(rowsFn)
				m.rows("routes", func() {
					for _, r := range rows {
						ui.Row().Key(r[0]).Style(style.Padding(8, 12), style.Gap(10), style.Align(style.Center)).Children(func() {
							ui.Text(r[0]).Style(style.FontSize(12.5), style.Font("ui-monospace"), style.SingleLine(true), style.Grow(1), style.Basis(0))
							ui.Text("→").Style(style.TextColor(m.cFaint))
							tone := "info"
							if r[1] == "DIRECT" {
								tone = ""
							}
							m.badge(r[1], tone)
						})
					}
				})
			})
		})
	})
}

func (m *mainUI) tsPeers() {
	c := ui.Current()
	s, a := m.tsPage.ensure(), m.a
	relTick := ui.NewSignal(0)
	var stopTick func()
	var armTick func()
	armTick = func() {
		stopTick = c.After(15*time.Second, func() {
			relTick.Update(incInt)
			armTick()
		})
	}
	armTick()
	ui.OnCleanup(func() {
		if stopTick != nil {
			stopTick()
		}
	})

	type peersData struct {
		online, total int
		peers         []coreapi.TailscalePeer
	}
	peersMemo := ui.NewMemoFunc(func() peersData {
		st, _ := m.tsStatus()
		if st == nil {
			return peersData{}
		}
		q := strings.ToLower(strings.TrimSpace(s.searchSig.Get()))
		onlineSel := s.onlineSig.Get()
		total := len(st.Peers)
		var online int
		var peers []coreapi.TailscalePeer
		for _, pe := range st.Peers {
			if pe.Online {
				online++
			}
			if onlineSel == 0 && !pe.Online {
				continue
			}
			if q != "" && !slices.ContainsFunc(append([]string{pe.HostName, pe.DNSName, pe.OS, pe.User}, pe.TailscaleIPs...), func(v string) bool { return strings.Contains(strings.ToLower(v), q) }) {
				continue
			}
			peers = append(peers, pe)
		}
		return peersData{online: online, total: total, peers: peers}
	}, nil)

	m.card("peers", locales.TsPeers, icNetwork, func() {
		ui.SearchField(s.searchSig).Placeholder(locales.CommonSearch).Key("q").Style(style.Width(180))
		m.segmented("filter", s.onlineSig, func(i int) {
			s.online = i
			s.onlineSig.Set(i)
		}, func() string {
			return fmt.Sprintf("%s %d", locales.TsOnline(), peersMemo.Get().online)
		}, func() string {
			return fmt.Sprintf("%s %d", locales.CommonAll(), peersMemo.Get().total)
		})
	}, func() {
		// Peers filtered in and out fold in and away, the rest gliding
		// to their places.
		stateFn := func() string {
			if len(peersMemo.Get().peers) == 0 {
				return "empty"
			}
			return "list"
		}
		m.swapPane("list", stateFn, 0, func() {
			ui.Show(func() bool { return stateFn() == "empty" }, func() {
				m.empty(locales.TsNoPeers, nil)
			}, func() {
				ui.Column().Dividers(style.Rule{Width: 1, Color: style.Palette.Border.Alpha(0.6)}).Style(style.Gap(1)).Children(func() {
					ui.For(func() []coreapi.TailscalePeer {
						return peersMemo.Get().peers
					}, func(pe coreapi.TailscalePeer) string { return pe.ID }, func(initPe coreapi.TailscalePeer) {
						id := initPe.ID
						peFn := func() (coreapi.TailscalePeer, bool) {
							for _, x := range peersMemo.Get().peers {
								if x.ID == id {
									return x, true
								}
							}
							return initPe, false
						}
						ui.Row().Key(id).Style(style.Padding(8, 0, 8, 0), style.Gap(10), style.Align(style.Center), listRow).Children(func() {
							ui.Box().Style(style.Width(8), style.Height(8), style.Radius(4), style.Background(func() style.Color {
								pe, _ := peFn()
								if pe.Online {
									return m.palette().Success
								}
								return m.palette().Faint
							}), style.NoShrink(true))
							ui.Icon(func() *ui.SVG {
								pe, _ := peFn()
								os := strings.ToLower(pe.OS)
								switch {
								case strings.Contains(os, "ios") || strings.Contains(os, "android"):
									return icSmartphone
								case strings.Contains(os, "linux"):
									return icServer
								}
								return icMonitor
							}).Style(style.FontSize(15), style.TextColor(style.Palette.TextMuted))
							ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(2)).Children(func() {
								tagKeyFn := func() string {
									pe, _ := peFn()
									return fmt.Sprintf("%s|%v|%v|%d|%v|%s", pe.HostName, pe.ExitNode, pe.ExitNodeOption, len(pe.PrimaryRoutes), pe.Expired, strings.Join(pe.Tags, ","))
								}
								ui.DynamicOn(tagKeyFn, func(_ string) {
									pe, _ := peFn()
									ui.Row().Style(style.Gap(6), style.Align(style.Center), style.Wrap(true)).Children(func() {
										ui.Text(pe.HostName).Style(style.FontWeight(600), style.SingleLine(true))
										if pe.ExitNode {
											m.badge(locales.TsUsingExit, "info")
										} else if pe.ExitNodeOption {
											m.badge(locales.TsExitCapable, "")
										}
										if len(pe.PrimaryRoutes) > 0 {
											m.badge(locales.TsSubnets(fmt.Sprint(len(pe.PrimaryRoutes))), "info")
										}
										if pe.Expired {
											m.badge(locales.TsKeyExpired, "danger")
										}
										for _, tag := range pe.Tags {
											m.badge(strings.Replace(tag, "tag:", "#", 1), "")
										}
									})
								})
								ui.Text(func() string {
									_ = relTick.Get()
									pe, _ := peFn()
									line := cmp.Or(pe.OS, "—")
									if pe.User != "" {
										line += " · " + pe.User
									}
									switch {
									case pe.Online && pe.Active:
										how := locales.TsRelay() + " " + pe.Relay
										if pe.CurAddr != "" {
											how = locales.TsDirect()
										}
										line += " · " + how + " · ↓" + fmtBytes(pe.RxBytes) + " ↑" + fmtBytes(pe.TxBytes)
									case pe.Online:
										line += " · " + locales.TsIdle()
									case pe.LastSeen != nil:
										line += " · " + locales.TsLastSeen(m.relTime(*pe.LastSeen))
									}
									return line
								}).Style(style.FontSize(11.5), style.TextColor(m.cFaint), style.SingleLine(true))
							})
							ipFn := func() string {
								pe, _ := peFn()
								if len(pe.TailscaleIPs) > 0 {
									return pe.TailscaleIPs[0]
								}
								return ""
							}
							ui.Show(func() bool { return ipFn() != "" }, func() {
								m.chip("ip", ipFn, false).Tooltip(locales.CommonCopy).OnClick(func() {
									if ip := ui.Untrack(ipFn); ip != "" {
										mygo.Clipboard.WriteText(ip)
										c.Toast(locales.TsIpCopied())
									}
								})
							})
							ui.DynamicOn(m.tsPingsVer, func(_ uint64) {
								if r := s.pings[id]; r != nil {
									if r.Err != "" {
										ui.Text(locales.CommonFailed).Style(style.FontSize(12), style.TextColor(style.Palette.Danger))
									} else {
										arrow := "⇢"
										if r.Endpoint != "" {
											arrow = "↔"
										}
										ui.Textf("%.0f ms %s", r.LatencyMs, arrow).Style(style.FontSize(12), style.TextColor(style.Palette.Success), style.FontFeatures("tnum")).ContentTransition(numRoll).Tooltip(cmp.Or(r.Endpoint, r.DERP))
									}
								}
							})
							canFn := func() bool {
								pe, _ := peFn()
								_, mode := m.tsStatus()
								return pe.Online && len(pe.TailscaleIPs) > 0 && mode != "off"
							}
							m.spinButton("ping", icRadar, locales.TsPing, func() bool {
								_ = m.tsPingsVer()
								return s.pinging[id]
							}).Disabled(func() bool { return !canFn() }).OnClick(func() {
								pe, _ := peFn()
								if len(pe.TailscaleIPs) == 0 {
									return
								}
								s.pinging[id] = true
								m.tsBumpPings()
								ip := pe.TailscaleIPs[0]
								win := m.window()
								go func() {
									r, err := (Tailscale{a}).Ping(context.Background(), ip)
									if err != nil {
										r = coreapi.TailscalePingResult{Err: err.Error()}
									}
									win.Update(func() {
										delete(s.pinging, id)
										s.pings[id] = &r
										m.tsBumpPings()
									})
								}()
							})
						})
					})
				})
			})
		})
	})
}

// tsSwitch is a line of settings whose switch patches a field of the
// Tailscale settings.
func (m *mainUI) tsSwitch(key, label, desc any, onFn func() bool) {
	m.setting(key, label, desc, func() {
		sw := ui.NewSignal(ui.Untrack(onFn))
		ui.Watch(onFn, setVal(sw))
		ui.Switch(sw, "").Key("sw").Label(readStrFn(label)).OnChange(func() {
			m.patch(map[string]any{"tailscale": map[string]any{key.(string): sw.Peek()}})
		})
	})
}

// tsProfileSwitch is tsSwitch for a field of the active profile.
func (m *mainUI) tsProfileSwitch(key, label, desc any, onFn func() bool) {
	m.setting(key, label, desc, func() {
		sw := ui.NewSignal(ui.Untrack(onFn))
		ui.Watch(onFn, setVal(sw))
		ui.Switch(sw, "").Key("sw").Label(readStrFn(label)).OnChange(func() {
			m.patchTSProfile(map[string]any{key.(string): sw.Peek()})
		})
	})
}

// patchTSProfile changes the active profile, which keeps the compatibility
// fields in step for the rest of the page.
func (m *mainUI) patchTSProfile(fields map[string]any) {
	cur := m.st
	if m.stSig != nil {
		cur = m.stSig.Peek()
	}
	ts := cur.Tailscale
	i := slices.IndexFunc(ts.Profiles, func(p config.TailscaleProfile) bool { return p.ID == ts.Active })
	if i < 0 {
		return
	}
	profiles := slices.Clone(ts.Profiles)
	raw, _ := json.Marshal(profiles[i])
	var doc any
	_ = json.Unmarshal(raw, &doc)
	raw, _ = json.Marshal(config.MergePatch(doc, fields))
	_ = json.Unmarshal(raw, &profiles[i])
	ts.Profiles = profiles
	ts.SyncActive()
	cur.Tailscale = ts
	m.st = cur
	if m.stSig != nil {
		m.stSig.Set(cur)
	}
	m.patch(map[string]any{"tailscale": map[string]any{"profiles": profiles}})
}

// tsProfiles is the picker of Tailscale and Headscale configurations,
// above the node's state so that switching is possible while signed out.
func (m *mainUI) tsProfiles() {
	s := m.tsPage.ensure()
	type profListData struct {
		names, ids         []string
		cur, activeControl string
		count              int
	}
	buildList := func() profListData {
		ts := m.settingsRead().Tailscale
		count := len(ts.Profiles)
		if count == 0 {
			return profListData{}
		}
		names := make([]string, 0, count)
		ids := make([]string, 0, count)
		for _, profile := range ts.Profiles {
			names, ids = append(names, profile.Name), append(ids, profile.ID)
		}
		cur := names[max(0, slices.Index(ids, ts.Active))]
		return profListData{names: names, ids: ids, cur: cur, activeControl: ts.ActiveProfile().Control, count: count}
	}
	curSig := ui.NewSignal(ui.Untrack(func() string { return buildList().cur }))
	ui.Watch(func() string { return buildList().cur }, setVal(curSig))

	ui.Show(func() bool { return buildList().count > 0 }, func() {
		ui.Row().Key("ts-profiles").Style(style.Padding(10, 12), style.Gap(10), style.Radius(12), style.Background(m.cCard), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Align(style.Center)).Children(func() {
			ui.Icon(icWaypoints).Style(style.FontSize(17), style.TextColor(style.Palette.Accent))
			ui.Row().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(8), style.Align(style.Center)).Children(func() {
				dropdown(curSig, func() []string { return buildList().names }).Style(style.Width(260)).OnChange(func() {
					d := ui.Untrack(buildList)
					if idx := slices.Index(d.names, curSig.Peek()); idx >= 0 {
						id := d.ids[idx]
						cur := m.st
						if m.stSig != nil {
							cur = m.stSig.Peek()
						}
						cur.Tailscale.Active = id
						cur.Tailscale.SyncActive()
						m.st = cur
						if m.stSig != nil {
							m.stSig.Set(cur)
						}
						m.run(locales.CommonFailed(), func() error {
							return (Tailscale{m.a}).SetActiveProfile(context.Background(), id)
						}, func(err error) {
							if err != nil {
								m.notice(Notice{Level: "error", Message: locales.CommonFailed(), Detail: err.Error()})
								return
							}
							s.edited, s.profile = false, ""
						})
					}
				})
				ui.Show(func() bool { return buildList().activeControl != "" }, func() {
					m.badge("Headscale", "")
				})
			})
			m.iconButton("add", icPlus, locales.CommonAdd).OnClick(func() {
				m.openTSProfile("")
			})
			m.iconButton("edit", icPencil, locales.CommonEdit).OnClick(func() {
				ts := m.st.Tailscale
				if m.stSig != nil {
					ts = m.stSig.Peek().Tailscale
				}
				m.openTSProfile(ts.Active)
			})
			ui.Show(func() bool { return buildList().count > 1 }, func() {
				m.iconButton("delete", icTrash2, locales.CommonDelete).OnClick(func() {
					ts := m.st.Tailscale
					if m.stSig != nil {
						ts = m.stSig.Peek().Tailscale
					}
					id := ts.Active
					m.confirm(locales.CommonDelete(), ts.ActiveProfile().Name, locales.CommonDelete(), func() {
						m.run(locales.CommonFailed(), func() error {
							return (Tailscale{m.a}).DeleteProfile(context.Background(), id)
						}, func(err error) {
							if err == nil {
								s.edited, s.profile = false, ""
							}
						})
					})
				})
			})
		})
	})
}

// openTSProfile opens the editor of a profile; "" adds one.
func (m *mainUI) openTSProfile(id string) {
	s := m.tsPage.ensure()
	s.profOpen, s.profErr = true, ""
	s.profKey, s.profClear, s.profHasKey = "", false, false
	s.profOpenSig.Set(true)
	s.profErrSig.Set("")
	s.profKeySig.Set("")
	s.profClearSig.Set(false)
	s.profHasKeySig.Set(false)
	if id == "" {
		s.profNew, s.profID, s.profName, s.profCtrl = true, "", "", ""
		s.profNewSig.Set(true)
		s.profIDSig.Set("")
		s.profNameSig.Set("")
		s.profCtrlSig.Set("")
		return
	}
	ts := m.st.Tailscale
	if m.stSig != nil {
		ts = m.stSig.Peek().Tailscale
	}
	p := ts.ActiveProfile()
	s.profNew, s.profID, s.profName, s.profCtrl = false, p.ID, p.Name, p.Control
	s.profHasKey = (Tailscale{m.a}).ProfileAuthKeySaved(id)
	s.profNewSig.Set(false)
	s.profIDSig.Set(p.ID)
	s.profNameSig.Set(p.Name)
	s.profCtrlSig.Set(p.Control)
	s.profHasKeySig.Set(s.profHasKey)
}

func (m *mainUI) tsProfileDialog() {
	s := m.tsPage.ensure()
	m.modal("ts-profile", s.profOpenSig, func() {
		ui.Watch(s.profOpenSig.Get, func(open, _ bool) { s.profOpen = open })
		titleFn := func() string {
			if s.profNewSig.Get() {
				return locales.CommonAdd()
			}
			return locales.CommonEdit()
		}
		ui.Column().Style(style.Width(520), style.Gap(14)).Children(func() {
			ui.Text(titleFn).Style(style.FontSize(17), style.FontWeight(650), style.Padding(2, 4, 0, 4))
			m.field(locales.ProfilesName, "", "", func() {
				ui.TextInput(s.profNameSig).Placeholder("Tailscale / Headscale").Key("name")
			})
			m.field(locales.TsControlUrl, locales.TsControlUrlHint, "", func() {
				ui.TextInput(s.profCtrlSig).Placeholder("https://controlplane.tailscale.com").Key("control")
			})
			m.field(locales.TsAuthKey, locales.TsAuthKeyHint, "", func() {
				ui.Row().Style(style.Gap(8)).Children(func() {
					phFn := func() string {
						if s.profHasKeySig.Get() && !s.profClearSig.Get() {
							return "••••••••"
						}
						return "tskey-auth-…"
					}
					ui.TextInput(s.profKeySig).Password(true).Placeholder(phFn).Key("key").Style(style.Grow(1))
					ui.Show(func() bool { return s.profHasKeySig.Get() && !s.profClearSig.Get() }, func() {
						m.button("clear-key", locales.CommonClear, nil, "ghost").Style(style.Height(26)).OnClick(func() {
							s.profClear, s.profHasKey = true, false
							s.profClearSig.Set(true)
							s.profHasKeySig.Set(false)
						})
					})
				})
			})
			ui.Show(func() bool { return s.profErrSig.Get() != "" }, func() {
				ui.Text(s.profErrSig).Style(style.FontSize(12), style.TextColor(style.Palette.Danger)).Selectable()
			})
			ui.Row().Style(style.Gap(8), style.Justify(style.End)).Children(func() {
				m.button("cancel", locales.CommonCancel, nil, "").OnClick(func() {
					s.profOpen = false
					s.profOpenSig.Set(false)
				})
				m.button("save", locales.CommonSave, nil, "primary").OnClick(func() {
					m.saveTSProfile()
				})
			})
		})
	})
}

func (m *mainUI) saveTSProfile() {
	s := m.tsPage.ensure()
	s.profName = s.profNameSig.Peek()
	s.profCtrl = s.profCtrlSig.Peek()
	s.profKey = s.profKeySig.Peek()
	s.profClear = s.profClearSig.Peek()
	s.profNew = s.profNewSig.Peek()
	name, control := strings.TrimSpace(s.profName), strings.TrimSpace(s.profCtrl)
	if name == "" {
		if control == "" {
			name = "Tailscale"
		} else {
			name = "Headscale"
		}
	}
	profile := config.TailscaleProfile{}
	if !s.profNew {
		ts := m.st.Tailscale
		if m.stSig != nil {
			ts = m.stSig.Peek().Tailscale
		}
		profile = ts.ActiveProfile()
	} else {
		profile = config.TailscaleProfile{
			AcceptRoutes: true, RouteSubnets: true,
			ProxyName: "Tailscale", ShareProxyPort: 7890,
		}
	}
	profile.Name, profile.Control = name, control
	key, clear := s.profKey, s.profClear
	m.run(locales.CommonFailed(), func() error {
		_, err := (Tailscale{m.a}).SaveProfile(context.Background(), profile, key, clear)
		return err
	}, func(err error) {
		if err != nil {
			s.profErr = err.Error()
			s.profErrSig.Set(s.profErr)
			return
		}
		s.profOpen, s.profErr, s.profKey = false, "", ""
		s.profOpenSig.Set(false)
		s.profErrSig.Set("")
		s.profKeySig.Set("")
		s.edited, s.profile = false, ""
	})
}

func (m *mainUI) tsEmbeddedSettings() {
	s, a := m.tsPage.ensure(), m.a
	loadGroups := func() {
		st := m.stateRead()
		rt := m.runtimeSig.Get()
		if s.groupsAt == rt+1 || st.Core.Status != coremgr.StatusRunning || a == nil {
			return
		}
		s.groupsAt = rt + 1
		win := m.window()
		go func() {
			v, err := (Proxies{a}).View(context.Background())
			if err != nil {
				return
			}
			var names []string
			for _, g := range v.Groups {
				names = append(names, g.Name)
			}
			win.Update(func() {
				s.groups = names
				s.groupsSig.Set(names)
			})
		}()
	}
	ui.Current().Post(func() { loadGroups() })
	ui.Watch(func() int {
		if m.stateRead().Core.Status == coremgr.StatusRunning {
			return m.runtimeSig.Get() + 1
		}
		return 0
	}, func(_, _ int) { loadGroups() })

	ui.Text(locales.TsNodeSettings).Style(style.FontSize(12), style.FontWeight(600), style.TextColor(style.Palette.TextMuted), style.Padding(6, 0, 6, 0))
	m.rows("settings", func() {
		m.setting("hostname", locales.TsDeviceName, locales.TsDeviceNameHint, func() {
			commit := func() {
				h := s.hostSig.Peek()
				ts := m.st.Tailscale
				if m.stSig != nil {
					ts = m.stSig.Peek().Tailscale
				}
				if h != ts.Hostname {
					s.host = h
					m.patchTSProfile(map[string]any{"hostname": h})
				}
			}
			in := ui.TextInput(s.hostSig).Placeholder(locales.TsDeviceNameAuto).OnSubmit(commit)
			in.Key("in").Style(style.Width(200))
			in.OnFocus(func(focused bool) {
				if !focused {
					commit()
				}
			})
		})
		m.setting("controlUrl", locales.TsControlUrl, locales.TsControlUrlHint, func() {
			commit := func() {
				ctrl := s.controlSig.Peek()
				ts := m.st.Tailscale
				if m.stSig != nil {
					ts = m.stSig.Peek().Tailscale
				}
				if ctrl != ts.ControlURL {
					s.control = ctrl
					m.patchTSProfile(map[string]any{"controlUrl": ctrl})
				}
			}
			in := ui.TextInput(s.controlSig).Placeholder("https://controlplane.tailscale.com").OnSubmit(commit)
			in.Key("in").Style(style.Width(260))
			in.OnFocus(func(focused bool) {
				if !focused {
					commit()
				}
			})
		})
		m.setting("controlVia", locales.TsControlVia, locales.TsControlViaHint, func() {
			type viaData struct {
				labels, values []string
				cur            string
			}
			buildVia := func() viaData {
				groups := s.groupsSig.Get()
				ts := m.settingsRead().Tailscale
				labels := append([]string{locales.TsDirect()}, groups...)
				values := append([]string{""}, groups...)
				cur := labels[max(0, slices.Index(values, ts.ControlVia))]
				return viaData{labels: labels, values: values, cur: cur}
			}
			curSig := ui.NewSignal(ui.Untrack(func() string { return buildVia().cur }))
			ui.Watch(func() string { return buildVia().cur }, setVal(curSig))
			dropdown(curSig, func() []string { return buildVia().labels }).Style(style.Width(200)).OnChange(func() {
				vd := ui.Untrack(buildVia)
				if idx := slices.Index(vd.labels, curSig.Peek()); idx >= 0 {
					m.patchTSProfile(map[string]any{"controlVia": vd.values[idx]})
				}
			})
		})
		m.tsProfileSwitch("acceptRoutes", locales.TsAcceptRoutes, locales.TsAcceptRoutesHint, func() bool { return m.settingsRead().Tailscale.AcceptRoutes })
		m.tsProfileSwitch("routeSubnets", locales.TsRouteSubnets, locales.TsRouteSubnetsHint, func() bool { return m.settingsRead().Tailscale.RouteSubnets })
		m.tsSwitch("magicDns", "MagicDNS", locales.TsMagicDnsHint, func() bool { return m.settingsRead().Tailscale.MagicDNS })
		m.tsProfileSwitch("joinSelector", locales.TsJoinSelector, func() string {
			return locales.TsJoinSelectorHint(m.settingsRead().Tailscale.ProxyName)
		}, func() bool { return m.settingsRead().Tailscale.JoinSelector })
		m.setting("shareProxy", locales.TsShareProxy, locales.TsShareProxyHint, func() {
			m.collapseInline("ts-share-port", func() bool { return m.settingsRead().Tailscale.ShareProxy }, func() {
				commit := func() {
					pStr := s.portSig.Peek()
					ts := m.st.Tailscale
					if m.stSig != nil {
						ts = m.stSig.Peek().Tailscale
					}
					if n, err := strconv.Atoi(strings.TrimSpace(pStr)); err == nil && n != ts.ShareProxyPort && n > 0 && n < 65536 {
						s.port = pStr
						m.patchTSProfile(map[string]any{"shareProxyPort": n})
					}
				}
				in := ui.TextInput(s.portSig).OnSubmit(commit)
				in.Key("port").Style(style.Width(90))
				in.OnFocus(func(focused bool) {
					if !focused {
						commit()
					}
				})
			})
			sw := ui.NewSignal(ui.Untrack(func() bool { return m.settingsRead().Tailscale.ShareProxy }))
			ui.Watch(func() bool { return m.settingsRead().Tailscale.ShareProxy }, setVal(sw))
			ui.Switch(sw, "").Key("sw").Label(locales.TsShareProxy).OnChange(func() {
				m.patchTSProfile(map[string]any{"shareProxy": sw.Peek()})
			})
		})
		m.tsProfileSwitch("ephemeral", locales.TsEphemeral, locales.TsEphemeralHint, func() bool { return m.settingsRead().Tailscale.Ephemeral })
	})
}

func (m *mainUI) tsSystemSettings() {
	a := m.a
	ui.Text(locales.TsCoexistence).Style(style.FontSize(12), style.FontWeight(600), style.TextColor(style.Palette.TextMuted), style.Padding(6, 0, 6, 0))
	m.rows("system", func() {
		m.setting("connected", locales.TsConnected, locales.TsConnectedHint, func() {
			connectedFn := func() bool {
				st, _ := m.tsStatus()
				return st != nil && st.BackendState == "Running"
			}
			sw := ui.NewSignal(ui.Untrack(connectedFn))
			ui.Watch(connectedFn, setVal(sw))
			ui.Switch(sw, "").Key("sw").Label(locales.TsConnected).OnChange(func() {
				v := sw.Peek()
				m.run(locales.CommonFailed(), func() error { return Tailscale{a}.SetRunning(context.Background(), v) }, nil)
			})
		})
		m.tsSwitch("coexist", locales.TsCoexist, locales.TsCoexistHint, func() bool { return m.settingsRead().Tailscale.Coexist })
		m.tsSwitch("magicDns", "MagicDNS", locales.TsMagicDnsSystemHint, func() bool { return m.settingsRead().Tailscale.MagicDNS })
		m.setting("acceptRoutes", locales.TsAcceptRoutes, locales.TsAcceptRoutesHint, func() {
			routesFn := func() bool {
				st, _ := m.tsStatus()
				return st != nil && st.AcceptRoutes
			}
			sw := ui.NewSignal(ui.Untrack(routesFn))
			ui.Watch(routesFn, setVal(sw))
			ui.Switch(sw, "").Key("sw").Label(locales.TsAcceptRoutes).OnChange(func() {
				v := sw.Peek()
				m.run(locales.CommonFailed(), func() error {
					return Tailscale{a}.SetPrefs(context.Background(), coreapi.TailscalePrefs{AcceptRoutes: &v})
				}, nil)
			})
		})
	})
}

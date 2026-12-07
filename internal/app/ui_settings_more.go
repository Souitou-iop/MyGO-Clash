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
	"github.com/mygo-clash/mygo-clash/internal/cloudsync"
)

// syncPage is what the sync tab keeps between frames.
type syncPage struct {
	devices    []DeviceInfo
	acts       []SyncActivity
	hist       []cloudsync.Event
	backups    []cloudsync.BackupInfo
	backupsErr string
	loadedFor  string
	busy       string
	from       string // the device whose backups show
	scope      int    // the activity of all devices, or of this one
	who        string
	more       bool

	// The setup.
	setup   bool
	step    int
	su      SyncSetup
	probe   *SyncProbe
	pass2   string
	suBusy  bool
	removed []DeviceInfo
	revoke  bool
	rmPass  string
	rmPass2 string

	// A question that wants a word: a password, a name.
	asking   bool
	askTitle string
	askLabel string
	askText  string
	askPass  bool
	askDo    func(string)

	dataVer      *ui.Signal[uint64]
	busySig      *ui.Signal[string]
	fromSig      *ui.Signal[string]
	scopeSig     *ui.Signal[int]
	whoSig       *ui.Signal[string]
	moreSig      *ui.Signal[bool]
	setupSig     *ui.Signal[bool]
	stepSig      *ui.Signal[int]
	suURLSig     *ui.Signal[string]
	suUserSig    *ui.Signal[string]
	suPassSig    *ui.Signal[string]
	suDirSig     *ui.Signal[string]
	suSecretSig  *ui.Signal[string]
	pass2Sig     *ui.Signal[string]
	suInsecure   *ui.Signal[bool]
	suPlainSig   *ui.Signal[bool]
	suPinSig     *ui.Signal[bool]
	probeSig     *ui.Signal[*SyncProbe]
	suBusySig    *ui.Signal[bool]
	removedSig   *ui.Signal[[]DeviceInfo]
	revokeSig    *ui.Signal[bool]
	rmPassSig    *ui.Signal[string]
	rmPass2Sig   *ui.Signal[string]
	askingSig    *ui.Signal[bool]
	askTitleSig  *ui.Signal[string]
	askLabelSig  *ui.Signal[string]
	askTextSig   *ui.Signal[string]
	askPassSig   *ui.Signal[bool]
}

func (s *syncPage) ensure() *syncPage {
	if s.dataVer == nil {
		s.dataVer = ui.NewSignal[uint64](0)
		s.busySig = ui.NewSignal(s.busy)
		s.fromSig = ui.NewSignal(s.from)
		s.scopeSig = ui.NewSignal(s.scope)
		s.whoSig = ui.NewSignal(s.who)
		s.moreSig = ui.NewSignal(s.more)
		s.setupSig = ui.NewSignal(s.setup)
		s.stepSig = ui.NewSignal(s.step)
		s.suURLSig = ui.NewSignal(s.su.URL)
		s.suUserSig = ui.NewSignal(s.su.Username)
		s.suPassSig = ui.NewSignal(s.su.Password)
		s.suDirSig = ui.NewSignal(s.su.Dir)
		s.suSecretSig = ui.NewSignal(s.su.Passphrase)
		s.pass2Sig = ui.NewSignal(s.pass2)
		s.suInsecure = ui.NewSignal(s.su.AllowInsecure)
		s.suPlainSig = ui.NewSignal(s.su.Plain)
		s.suPinSig = ui.NewSignal(s.su.PinnedKey != "")
		s.probeSig = ui.NewSignal(s.probe)
		s.suBusySig = ui.NewSignal(s.suBusy)
		s.removedSig = ui.NewSignalFunc(s.removed, nil)
		s.revokeSig = ui.NewSignal(s.revoke)
		s.rmPassSig = ui.NewSignal(s.rmPass)
		s.rmPass2Sig = ui.NewSignal(s.rmPass2)
		s.askingSig = ui.NewSignal(s.asking)
		s.askTitleSig = ui.NewSignal(s.askTitle)
		s.askLabelSig = ui.NewSignal(s.askLabel)
		s.askTextSig = ui.NewSignal(s.askText)
		s.askPassSig = ui.NewSignal(s.askPass)
	}
	return s
}

func (s *syncPage) setBusy(key string) {
	s.ensure()
	s.busy = key
	s.busySig.Set(key)
}

// ask asks for a word in a dialog, a password when secret.
func (m *mainUI) ask(title, label, value string, secret bool, do func(string)) {
	s := m.syncPg.ensure()
	s.asking, s.askTitle, s.askLabel, s.askText, s.askPass, s.askDo = true, title, label, value, secret, do
	s.askTitleSig.Set(title)
	s.askLabelSig.Set(label)
	s.askTextSig.Set(value)
	s.askPassSig.Set(secret)
	s.askingSig.Set(true)
}

func (m *mainUI) askDialog() {
	s := m.syncPg.ensure()
	m.modal("ask", s.askingSig, func() {
		ui.Watch(s.askingSig.Get, func(open, _ bool) { s.asking = open })
		ui.Column().Style(style.Width(400), style.Gap(12)).Children(func() {
			ui.Text(s.askTitleSig).Style(style.FontSize(15), style.FontWeight(650))
			submit := func() {
				val := s.askTextSig.Peek()
				s.asking, s.askText = false, val
				s.askingSig.Set(false)
				if s.askDo != nil {
					s.askDo(val)
				}
			}
			m.field(readStrFn(s.askLabelSig), "", "", func() {
				in := ui.TextInput(s.askTextSig).Password(s.askPassSig).OnSubmit(submit)
				in.Key("in")
				in.AutoFocus()
			})
			ui.Row().Style(style.Gap(8), style.Justify(style.End)).Children(func() {
				m.button("cancel", locales.CommonCancel, nil, "").OnClick(func() {
					s.asking = false
					s.askingSig.Set(false)
				})
				m.button("ok", locales.CommonOk, nil, "primary").OnClick(submit)
			})
		})
	})
}

// strength scores a passphrase from 0 to 4.
func strength(p string) int {
	if len(p) < 8 {
		return 0
	}
	score := 1
	if len(p) >= 12 {
		score = 2
	}
	lower, upper, digit, other := false, false, false, false
	for _, r := range p {
		switch {
		case r >= 'a' && r <= 'z':
			lower = true
		case r >= 'A' && r <= 'Z':
			upper = true
		case r >= '0' && r <= '9':
			digit = true
		case r != '_':
			other = true
		}
	}
	if lower && upper {
		score++
	}
	if digit && other {
		score++
	}
	if len(p) >= 20 {
		score++
	}
	return min(4, score)
}

func (m *mainUI) loadSync() {
	s, a := m.syncPg.ensure(), m.a
	if a == nil {
		return
	}
	sy := m.sy
	if m.sySig != nil {
		sy = m.sySig.Peek()
	}
	key := fmt.Sprint(sy.Configured, sy.LastSync)
	if s.loadedFor == key {
		return
	}
	s.loadedFor = key
	win, configured := m.window(), sy.Configured
	go func() {
		ctx := context.Background()
		var devices []DeviceInfo
		var acts []SyncActivity
		if configured {
			devices, _ = (Sync{a}).Devices(ctx)
			acts, _ = (Sync{a}).Activity(ctx)
		}
		hist, _ := (Sync{a}).History(ctx)
		backups, err := (Sync{a}).Backups(ctx)
		win.Update(func() {
			s.devices, s.acts, s.hist, s.backups = devices, acts, hist, backups
			s.backupsErr = ""
			if err != nil {
				s.backupsErr = err.Error()
			}
			s.dataVer.Update(incU64)
		})
	}()
}

func (m *mainUI) syncTab() {
	c := ui.Current()
	s, a := m.syncPg.ensure(), m.a
	c.Post(func() { m.loadSync() })
	ui.Watch(func() string {
		sy := m.syRead()
		return fmt.Sprint(sy.Configured, sy.LastSync)
	}, func(_, _ string) {
		m.loadSync()
	})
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

	ui.Show(func() bool {
		sy := m.syRead()
		return !sy.Configured && sy.RemovedBy != ""
	}, func() {
		msgFn := func() string {
			by := m.syRead().RemovedBy
			if by == "?" {
				return locales.SyncRemovedBannerAnon()
			}
			return locales.SyncRemovedBanner(by)
		}
		m.banner("warning", msgFn, nil)
	})
	ui.Show(func() bool { return !m.syRead().Configured }, func() {
		ui.Row().Style(style.Padding(18), style.Gap(16), style.Radius(tileRadius), style.Background(m.cCard), style.Align(style.Center)).Children(func() {
			ui.Box().Style(style.Width(44), style.Height(44), style.Radius(12), style.Background(m.cAccentSoft), style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true)).Children(func() {
				ui.Icon(icCloud).Style(style.FontSize(20), style.TextColor(style.Palette.Accent))
			})
			ui.Column().Style(style.Grow(1), style.Basis(0), style.Gap(4)).Children(func() {
				ui.Text(locales.SyncHeroTitle).Style(style.FontSize(16), style.FontWeight(650))
				ui.Text(locales.SyncHeroDesc).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted))
				ui.Text(func() string {
					return strings.Join([]string{locales.SyncPoint1(), locales.SyncPoint2(), locales.SyncPoint3()}, " · ")
				}).Style(style.FontSize(12), style.TextColor(m.cFaint))
			})
			m.button("setup", locales.SyncSetUp, nil, "primary").OnClick(func() {
				m.openSyncSetup()
			})
		})
	}, func() {
		errBannerKey := func() string {
			sy := m.syRead()
			switch {
			case sy.NeedPassphrase:
				return "passphrase"
			case sy.LastError != "":
				return "err:" + sy.LastError
			}
			return ""
		}
		ui.DynamicOn(errBannerKey, func(k string) {
			switch {
			case k == "passphrase":
				m.banner("warning", locales.SyncKeyReplaced, func() {
					m.button("rejoin", locales.SyncEnterNewPass, nil, "").OnClick(func() {
						m.ask(locales.SyncEnterNewPass(), locales.SyncPassphrase(), "", true, func(v string) {
							m.run(locales.CommonFailed(), func() error { return Sync{a}.Rejoin(context.Background(), v) }, func(err error) {
								if err == nil {
									m.notice(Notice{Level: "success", Message: locales.SyncRejoined()})
								}
							})
						})
					})
				})
			case strings.HasPrefix(k, "err:"):
				m.banner("danger", strings.TrimPrefix(k, "err:"), nil)
			}
		})

		m.card("status", locales.SyncTitle, icCloud, func() {
			m.button("edit", locales.SyncEdit, nil, "ghost").OnClick(func() {
				m.openSyncSetup()
			})
			ui.Show(func() bool { return s.busySig.Get() == "now" || m.syRead().Running }, func() {
				ui.Spinner()
			}, func() {
				m.button("now", locales.SyncNow, icRefreshCw, "primary").OnClick(func() {
					s.setBusy("now")
					win := m.window()
					go func() {
						r, err := (Sync{a}).Now(context.Background())
						win.Update(func() {
							s.setBusy("")
							if err != nil {
								m.notice(Notice{Level: "error", Message: locales.SyncFailed(), Detail: err.Error()})
								return
							}
							m.notice(Notice{Level: "success", Message: locales.SyncDone(), Detail: locales.SyncReport(fmt.Sprint(len(r.Pushed)), fmt.Sprint(len(r.Pulled)), fmt.Sprint(len(r.Merged)))})
							s.loadedFor = ""
							m.loadSync()
						})
					}()
				})
			})
		}, func() {
			ui.Row().Style(style.Gap(14)).Children(func() {
				stat := func(label any, value func() string) {
					ui.Column().Key(readStrFn(label)).Style(style.Grow(1), style.Basis(0), style.Gap(3)).Children(func() {
						ui.Text(readStrFn(label)).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
						ui.Text(value).Style(style.FontWeight(620), style.SingleLine(true))
					})
				}
				stat(locales.SyncStatus, func() string {
					sy := m.syRead()
					switch {
					case sy.Running:
						return locales.SyncRunning()
					case sy.Enabled && sy.Pending:
						return locales.SyncPending()
					case sy.Enabled:
						return locales.SyncUpToDate()
					}
					return locales.SyncPaused()
				})
				stat(locales.SyncLast, func() string {
					_ = relTick.Get()
					sy := m.syRead()
					if sy.LastSync.IsZero() {
						return locales.SyncNever()
					}
					return m.relTime(sy.LastSync)
				})
				stat(locales.SyncNext, func() string {
					_ = relTick.Get()
					sy := m.syRead()
					if sy.NextSync.IsZero() {
						return "—"
					}
					return m.relTime(sy.NextSync)
				})
				stat(locales.SyncDevices, func() string {
					_ = s.dataVer.Get()
					n := m.syRead().Devices
					if len(s.devices) > 0 {
						n = len(s.devices)
					}
					return fmt.Sprint(n)
				})
			})
			ui.Show(func() bool { return m.syRead().Report != nil }, func() {
				ui.Text(func() string {
					r := m.syRead().Report
					if r == nil {
						return ""
					}
					return locales.SyncReport(fmt.Sprint(len(r.Pushed)), fmt.Sprint(len(r.Pulled)), fmt.Sprint(len(r.Merged)))
				}).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
			})
		})
		ui.DynamicOn(func() string {
			sy := m.syRead()
			var paths []string
			for _, cf := range sy.Conflicts {
				paths = append(paths, cf.Path)
			}
			return strings.Join(paths, "\n")
		}, func(k string) {
			if k == "" {
				return
			}
			sy := m.syRead()
			m.section("conflicts", locales.SyncConflicts(fmt.Sprint(len(sy.Conflicts))), func() {
				for _, cf := range sy.Conflicts {
					cf := cf
					path := cf.Path
					descFn := func() string {
						_ = relTick.Get()
						return locales.SyncConflictDesc(m.relTime(cf.LocalModified), cmp.Or(cf.RemoteName, cf.RemoteDevice), m.relTime(cf.RemoteModified))
					}
					m.setting(path, m.pathLabel(path, sy.Labels[path]), descFn, func() {
						for _, ch := range []struct {
							key     string
							label   func() string
							variant string
						}{{"local", locales.SyncKeepLocal, ""}, {"remote", locales.SyncKeepRemote, ""}, {"both", locales.SyncKeepBoth, "primary"}} {
							choice := ch.key
							m.button(ch.key, ch.label, nil, ch.variant).OnClick(func() {
								m.run(locales.CommonFailed(), func() error { return Sync{a}.Resolve(context.Background(), path, choice) }, nil)
							})
						}
					})
				}
			})
		})
		m.section("options", locales.SyncOptions, func() {
			m.swRow("enabled", locales.SyncEnabled, locales.SyncEnabledDesc, func() bool { return m.settingsRead().Sync.Enabled }, "sync.enabled")
			mins := []int{0, 15, 30, 60, 180, 720}
			intervalLabelsFn := func() []string {
				var labels []string
				for _, n := range mins {
					if n == 0 {
						labels = append(labels, locales.SyncManual())
					} else {
						labels = append(labels, locales.SyncEveryMinutes(fmt.Sprint(n)))
					}
				}
				return labels
			}
			selRow(m, "interval", locales.SyncInterval, "", func() int { return m.settingsRead().Sync.IntervalMinutes }, mins, intervalLabelsFn, "sync.intervalMinutes", 150)
			m.swRow("onchange", locales.SyncOnChange, locales.SyncOnChangeDesc, func() bool { return m.settingsRead().Sync.OnChange }, "sync.onChange")
			tailnetDescFn := func() string {
				ts := m.settingsRead().Tailscale
				if ts.Mode == "off" || ts.Mode == "" {
					return locales.SyncTailnetOff()
				}
				return locales.SyncTailnetDesc()
			}
			m.swRow("tailnet", locales.SyncTailnet, tailnetDescFn, func() bool { return m.settingsRead().Sync.Tailnet }, "sync.tailnet")
			pols := []string{"ask", "newest", "local", "remote"}
			polLabelsFn := func() []string {
				var labels []string
				for _, pl := range pols {
					labels = append(labels, m.T("sync.policy."+pl))
				}
				return labels
			}
			selRow(m, "policy", locales.SyncPolicy, locales.SyncPolicyDesc, func() string { return m.settingsRead().Sync.ConflictPolicy }, pols, polLabelsFn, "sync.conflictPolicy", 170)
			whatDescFn := func() string {
				desc := locales.SyncWhatDesc()
				if slices.Contains(m.settingsRead().Sync.Categories, "tailscale") {
					desc += " · " + locales.SyncTsNote()
				}
				return desc
			}
			m.setting("what", locales.SyncWhat, whatDescFn, func() {
				ui.Row().Style(style.Gap(6), style.Wrap(true)).Children(func() {
					for _, cat := range []string{"profiles", "settings", "dns", "tailscale", "stats"} {
						cat := cat
						onFn := func() bool { return slices.Contains(m.settingsRead().Sync.Categories, cat) }
						m.chip(cat, func() string { return m.T("sync.cat." + cat) }, onFn).OnClick(func() {
							curCats := m.settingsRead().Sync.Categories
							on := slices.Contains(curCats, cat)
							next := slices.DeleteFunc(slices.Clone(curCats), func(x string) bool { return x == cat })
							if !on {
								next = append(next, cat)
							}
							m.set("sync.categories", next)
						})
					}
				})
			})
		})
		m.section("security", locales.SyncSecurity, func() {
			ui.Show(func() bool { return m.syRead().Plain }, func() {
				m.setting("enc", locales.SyncEncryption, locales.SyncEncryptionPlainDesc, func() { m.badge(locales.SyncPlainBadge, "warning") })
			}, func() {
				m.setting("enc", locales.SyncEncryption, locales.SyncEncryptionDesc, func() {
					ui.Box().Tooltip(func() string { return "key " + m.syRead().KeyID }).Children(func() { m.badge("E2EE", "success") })
				})
			})
			trMetaFn := func() (tr, tone, label string) {
				st := m.settingsRead()
				switch {
				case st.Sync.AllowInsecure:
					return locales.SyncTransportHttp(), "warning", "HTTP"
				case st.Sync.PinnedKey != "":
					return locales.SyncTransportPinned(), "success", "TLS · pinned"
				}
				return locales.SyncTransportTls(), "success", "TLS"
			}
			m.setting("transport", locales.SyncTransport, func() string { tr, _, _ := trMetaFn(); return tr }, func() {
				m.stateBadge("tr", func() string { _, _, l := trMetaFn(); return l }, func() string { _, tn, _ := trMetaFn(); return tn })
			})
			ui.Show(func() bool { return !m.syRead().Plain }, func() {
				m.setting("pass", locales.SyncChangePass, locales.SyncChangePassDesc, func() {
					m.button("change", locales.CommonChange, nil, "").OnClick(func() {
						m.ask(locales.SyncChangePass(), locales.SyncNewPass(), "", true, func(p1 string) {
							if strength(p1) < 1 {
								m.notice(Notice{Level: "warning", Message: locales.SyncTooShort()})
								return
							}
							m.ask(locales.SyncChangePass(), locales.SyncPassphrase2(), "", true, func(p2 string) {
								if p1 != p2 {
									m.notice(Notice{Level: "warning", Message: locales.SyncMismatch()})
									return
								}
								m.run(locales.CommonFailed(), func() error { return Sync{a}.ChangePassphrase(context.Background(), p1) }, func(err error) {
									if err == nil {
										m.notice(Notice{Level: "success", Message: locales.SyncPassChanged()})
									}
								})
							})
						})
					})
				})
			})
			m.setting("disconnect", locales.SyncDisconnect, locales.SyncDisconnectDesc, func() {
				m.button("disconnect", locales.SyncDisconnect, nil, "danger").OnClick(func() {
					m.confirm(locales.SyncDisconnect(), locales.SyncDisconnectMsg(), locales.SyncDisconnect(), func() {
						m.run(locales.CommonFailed(), func() error { return Sync{a}.Disable(context.Background(), true) }, nil)
					})
				})
			})
		})
		ui.Show(func() bool {
			_ = s.dataVer.Get()
			return len(s.devices) > 0
		}, func() {
			m.deviceList(relTick)
		})
		m.activityList(relTick)
	})
	m.backupsSection()
	m.syncSetupDialog()
	m.removeDevicesDialog()
	m.askDialog()
}

// pathLabel names a path of the vault for people.
func (m *mainUI) pathLabel(path, label string) string {
	switch {
	case label != "":
		return label
	case path == "settings", path == "dns", path == "tailscale":
		return m.T("sync.cat." + path)
	case path == "tailscale/authkey":
		return locales.SyncPathTsKey()
	case path == "profiles/order":
		return locales.SyncPathOrder()
	case strings.HasPrefix(path, "usage/"):
		return locales.SyncCatStats()
	}
	return path
}

// listOf joins the first few names and says how many more.
func (m *mainUI) listOf(names []string) string {
	var uniq []string
	for _, n := range names {
		if !slices.Contains(uniq, n) {
			uniq = append(uniq, n)
		}
	}
	shown := strings.Join(uniq[:min(3, len(uniq))], locales.SyncListSep())
	if len(uniq) > 3 {
		return locales.SyncAndMore(shown, fmt.Sprint(len(uniq)-3))
	}
	return shown
}

func (m *mainUI) deviceList(relTick *ui.Signal[int]) {
	s, a := m.syncPg.ensure(), m.a
	dupsFn := func() []DeviceInfo {
		_ = s.dataVer.Get()
		var dups []DeviceInfo
		for _, d := range s.devices {
			if d.Duplicate {
				dups = append(dups, d)
			}
		}
		return dups
	}
	osName := map[string]string{"darwin": "macOS", "windows": "Windows", "linux": "Linux"}
	ui.Column().Key("devices").Style(style.Gap(8)).Children(func() {
		ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
			ui.Text(locales.SyncDeviceList).Style(style.FontSize(12), style.FontWeight(600), style.TextColor(style.Palette.TextMuted), style.Grow(1))
			ui.Show(func() bool { return len(dupsFn()) > 0 }, func() {
				m.button("clean", func() string {
					return locales.SyncCleanDuplicates(fmt.Sprint(len(dupsFn())))
				}, icTrash2, "").OnClick(func() {
					m.openRemove(ui.Untrack(dupsFn))
				})
			})
		})
		m.rows("rows", func() {
			ui.DynamicOn(s.dataVer.Get, func(_ uint64) {
				for _, d := range s.devices {
					d := d
					icon := icLaptop
					switch d.OS {
					case "windows":
						icon = icMonitor
					case "linux":
						icon = icServer
					}
					stale := !d.This && time.Since(d.LastSync) > 30*24*time.Hour
					row := ui.Row().Key(d.ID).Style(
						style.Padding(10, 14), style.Gap(12), style.Align(style.Center),
						style.When(stale || d.Duplicate, style.Opacity(0.6)),
					)
					row.Children(func() {
						ui.Icon(icon).Style(style.FontSize(16), style.TextColor(style.Palette.TextMuted))
						ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(2)).Children(func() {
							ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
								ui.Text(cmp.Or(d.Label, d.Name)).Style(style.FontWeight(550), style.SingleLine(true))
								if d.This {
									m.badge(locales.SyncThisDevice, "info")
								}
								if d.Duplicate {
									ui.Box().Tooltip(locales.SyncDuplicateTip).Children(func() { m.badge(locales.SyncDuplicate, "warning") })
								}
								if d.Tailnet {
									ui.Icon(icWaypoints).Style(style.FontSize(12), style.TextColor(m.cAccentFg)).Tooltip(locales.SyncTailnetTip)
								}
							})
							ui.Text(func() string {
								_ = relTick.Get()
								facts := []string{cmp.Or(osName[d.OS], d.OS)}
								if d.Arch != "" {
									facts = append(facts, d.Arch)
								}
								if d.Version != "" {
									facts = append(facts, "v"+d.Version)
								}
								facts = append(facts, locales.SyncLastSeen(m.relTime(d.LastSync)))
								line := strings.Join(facts, " · ")
								if d.Label != "" && d.Label != d.Name {
									line = d.Name + " · " + line
								}
								return line
							}).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
						})
						dev := d
						m.iconButton("more", icMoreHorizontal, locales.SyncManage).PopoverMenuButton(func(menu *ui.Menu) {
							menu.Item(locales.SyncRename()).OnClick(func() {
								m.ask(locales.SyncRenameTitle(), locales.SyncRenameLabel(), cmp.Or(dev.Label, dev.Name), false, func(v string) {
									label := strings.TrimSpace(v)
									if label == dev.Name {
										label = ""
									}
									m.run(locales.CommonFailed(), func() error { return Sync{a}.RenameDevice(context.Background(), dev.ID, label) }, func(error) {
										s.loadedFor = ""
										m.loadSync()
									})
								})
							})
							if !dev.This {
								menu.Separator()
								menu.Item(locales.SyncRemove()).OnClick(func() {
									m.openRemove([]DeviceInfo{dev})
								})
							}
						}, menuOptions())
					})
				}
			})
		})
	})
}

func (m *mainUI) openRemove(devices []DeviceInfo) {
	s := m.syncPg.ensure()
	s.removed, s.revoke, s.rmPass, s.rmPass2 = devices, false, "", ""
	s.removedSig.Set(devices)
	s.revokeSig.Set(false)
	s.rmPassSig.Set("")
	s.rmPass2Sig.Set("")
}

// removeDevicesDialog takes devices out of sync, and with them, optionally,
// the key they hold.
func (m *mainUI) removeDevicesDialog() {
	s, a := m.syncPg.ensure(), m.a
	open := ui.NewSignal(ui.Untrack(func() bool { return len(s.removedSig.Get()) > 0 }))
	ui.Watch(func() bool { return len(s.removedSig.Get()) > 0 }, setVal(open))
	m.modal("remove", open, func() {
		ui.Watch(open.Get, func(on, _ bool) {
			if !on && len(s.removedSig.Peek()) > 0 {
				s.removed = nil
				s.removedSig.Set(nil)
			}
		})
		removedFn := s.removedSig.Get
		idsFn := func() map[string]bool {
			ids := map[string]bool{}
			for _, d := range removedFn() {
				ids[d.ID] = true
			}
			return ids
		}
		behindFn := func() []string {
			_ = s.dataVer.Get()
			ids := idsFn()
			var behind []string
			for _, d := range s.devices {
				if !ids[d.ID] && !d.This && !d.HasKey {
					behind = append(behind, cmp.Or(d.Label, d.Name))
				}
			}
			return behind
		}
		okFn := func() bool {
			if !s.revokeSig.Get() {
				return true
			}
			p1, p2 := s.rmPassSig.Get(), s.rmPass2Sig.Get()
			return len(p1) >= 8 && p1 == p2
		}
		titleFn := func() string {
			rem := removedFn()
			if len(rem) == 1 {
				return locales.SyncRemoveTitle(cmp.Or(rem[0].Label, rem[0].Name))
			}
			return locales.SyncRemoveTitleN(fmt.Sprint(len(rem)))
		}
		ui.Column().Style(style.Width(420), style.Gap(12)).Children(func() {
			ui.Text(titleFn).Style(style.FontSize(15), style.FontWeight(650))
			ui.Text(locales.SyncRemoveMsg).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted))
			ui.Show(func() bool { return !m.syRead().Plain }, func() {
				ui.Row().Style(style.Gap(12), style.Align(style.Center)).Children(func() {
					ui.Column().Style(style.Grow(1), style.Basis(0), style.Gap(2)).Children(func() {
						ui.Text(locales.SyncRevoke).Style(style.FontWeight(550))
						ui.Text(locales.SyncRevokeDesc).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
					})
					ui.Switch(s.revokeSig, "").Key("revoke").Label(locales.SyncRevoke)
				})
				m.collapse("revoke", s.revokeSig, func() {
					m.field(locales.SyncNewPass, "", "", func() {
						ui.TextInput(s.rmPassSig).Password(true).Key("p1")
					})
					errTextFn := func() string {
						p1, p2 := s.rmPassSig.Get(), s.rmPass2Sig.Get()
						switch {
						case p2 != "" && p1 != p2:
							return locales.SyncMismatch()
						case p1 != "" && len(p1) < 8:
							return locales.SyncTooShort()
						}
						return ""
					}
					m.field(locales.SyncPassphrase2, "", errTextFn, func() {
						ui.TextInput(s.rmPass2Sig).Password(true).Key("p2")
					})
					ui.Show(func() bool { return len(behindFn()) > 0 }, func() {
						m.banner("warning", func() string {
							return locales.SyncRevokeBehind(strings.Join(behindFn(), locales.SyncListSep()))
						}, nil)
					})
				})
			})
			ui.Row().Style(style.Gap(8), style.Justify(style.End)).Children(func() {
				m.button("cancel", locales.CommonCancel, nil, "").OnClick(func() {
					s.removed = nil
					s.removedSig.Set(nil)
				})
				ui.Show(func() bool { return s.busySig.Get() == "remove" }, func() {
					ui.Spinner()
				}, func() {
					m.button("remove", locales.SyncRemove, nil, "danger").Disabled(func() bool { return !okFn() }).OnClick(func() {
						ids := ui.Untrack(idsFn)
						var list []string
						for id := range ids {
							list = append(list, id)
						}
						revoke, pass := s.revokeSig.Peek(), s.rmPassSig.Peek()
						s.setBusy("remove")
						m.run(locales.CommonFailed(), func() error { return Sync{a}.RemoveDevices(context.Background(), list, revoke, pass) }, func(err error) {
							s.setBusy("")
							if err == nil {
								msg := locales.SyncDevicesRemoved()
								if revoke {
									msg = locales.SyncRevoked()
								}
								m.notice(Notice{Level: "success", Message: msg})
								s.removed, s.loadedFor = nil, ""
								s.removedSig.Set(nil)
								m.loadSync()
							}
						})
					})
				})
			})
		})
	})
}

func meaningful(path string) bool { return !strings.HasPrefix(path, "usage/") }

func (m *mainUI) activityList(relTick *ui.Signal[int]) {
	s := m.syncPg.ensure()
	describe := func(a SyncActivity) string {
		switch a.Kind {
		case "join":
			return locales.SyncActJoin()
		case "rename":
			if a.Detail != "" {
				return locales.SyncActRename(a.Target, a.Detail)
			}
			return locales.SyncActRenameReset(a.Target)
		case "remove":
			return locales.SyncActRemove(cmp.Or(a.Target, a.Detail))
		case "rotate":
			return locales.SyncActRotate()
		}
		var sent, gone []string
		for _, ch := range a.Changes {
			if !meaningful(ch.Path) {
				continue
			}
			if ch.Deleted {
				gone = append(gone, m.pathLabel(ch.Path, ch.Label))
			} else {
				sent = append(sent, m.pathLabel(ch.Path, ch.Label))
			}
		}
		var parts []string
		if len(sent) > 0 {
			parts = append(parts, locales.SyncActSent(m.listOf(sent)))
		}
		if len(gone) > 0 {
			parts = append(parts, locales.SyncActDeleted(m.listOf(gone)))
		}
		return strings.Join(parts, locales.SyncListSep())
	}
	name := func(path string) string {
		pth, label, _ := strings.Cut(path, "\x00")
		return m.pathLabel(pth, label)
	}
	summary := func(e cloudsync.Event) string {
		keep := func(l []string) []string {
			var out []string
			for _, x := range l {
				if meaningful(x) {
					out = append(out, name(x))
				}
			}
			return out
		}
		var parts []string
		if l := keep(e.Pushed); len(l) > 0 {
			parts = append(parts, locales.SyncHistPushed(m.listOf(l)))
		}
		if l := keep(e.Pulled); len(l) > 0 {
			parts = append(parts, locales.SyncHistPulled(m.listOf(l)))
		}
		if l := keep(e.Merged); len(l) > 0 {
			parts = append(parts, locales.SyncHistMerged(m.listOf(l)))
		}
		if e.Conflicts > 0 {
			parts = append(parts, locales.SyncConflicts(fmt.Sprint(e.Conflicts)))
		}
		return strings.Join(parts, locales.SyncListSep())
	}
	type actRow struct {
		at       time.Time
		who, txt string
		err      bool
	}
	type actData struct {
		rows   []actRow
		total  int
		order  []string
		people map[string]string
	}
	rowsMemo := ui.NewMemoFunc(func() actData {
		_ = s.dataVer.Get()
		scope := s.scopeSig.Get()
		who := s.whoSig.Get()
		more := s.moreSig.Get()
		var rows []actRow
		var order []string
		people := map[string]string{}
		if scope == 0 {
			for _, a := range s.acts {
				if _, ok := people[a.DeviceID]; !ok {
					order = append(order, a.DeviceID)
					people[a.DeviceID] = a.Device
					if a.This {
						people[a.DeviceID] = locales.SyncThisDevice()
					}
				}
				if who != "" && a.DeviceID != who {
					continue
				}
				if a.Kind == "sync" && !slices.ContainsFunc(a.Changes, func(ch cloudsync.Change) bool { return meaningful(ch.Path) }) {
					continue
				}
				w := a.Device
				if a.This {
					w = locales.SyncThisDevice()
				}
				rows = append(rows, actRow{a.At, w, describe(a), false})
			}
		} else {
			for _, e := range s.hist {
				txt := summary(e)
				if e.Error == "" && txt == "" {
					continue
				}
				rows = append(rows, actRow{e.At, "", cmpOr(e.Error, txt), e.Error != ""})
			}
		}
		total := len(rows)
		if !more && len(rows) > 8 {
			rows = rows[:8]
		}
		return actData{rows: rows, total: total, order: order, people: people}
	}, nil)

	ui.Column().Key("activity").Style(style.Gap(8)).Children(func() {
		ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
			ui.Text(locales.SyncActivity).Style(style.FontSize(12), style.FontWeight(600), style.TextColor(style.Palette.TextMuted), style.Grow(1))
			ui.Show(func() bool {
				d := rowsMemo.Get()
				return s.scopeSig.Get() == 0 && len(d.order) > 1
			}, func() {
				idsFn := func() []string {
					return append([]string{""}, rowsMemo.Get().order...)
				}
				lblsFn := func() []string {
					d := rowsMemo.Get()
					labels := []string{locales.SyncEveryDevice()}
					for _, id := range d.order {
						labels = append(labels, d.people[id])
					}
					return labels
				}
				m.selectOf(s.whoSig, idsFn, lblsFn, 150, func(v string) {
					s.who, s.more = v, false
					s.whoSig.Set(v)
					s.moreSig.Set(false)
				})
			})
			m.segmented("scope", s.scopeSig, func(i int) {
				s.scope, s.more = i, false
				s.scopeSig.Set(i)
				s.moreSig.Set(false)
			}, locales.SyncActivityAll, locales.SyncActivityHere)
		})
		ui.Column().Style(style.Padding(10, 14), style.Gap(6), style.Radius(tileRadius), style.Background(m.cCard)).Children(func() {
			// The rows of the other scope slide in from its side.
			m.switchPane("rows", s.scopeSig, 6, func() {
				listKeyFn := func() string {
					d := rowsMemo.Get()
					return fmt.Sprintf("%d:%d:%d:%v:%s", s.scopeSig.Get(), len(d.rows), d.total, s.moreSig.Get(), s.whoSig.Get())
				}
				ui.DynamicOn(listKeyFn, func(_ string) {
					d := rowsMemo.Peek()
					rows, total := d.rows, d.total
					if len(rows) == 0 {
						ui.Text(locales.SyncNoActivity).Style(style.FontSize(12.5), style.TextColor(m.cFaint))
					}
					for i, r := range rows {
						r := r
						ui.Row().Key(i).Style(style.Gap(10), style.Align(style.Start), listRow).Children(func() {
							ui.Text(func() string {
								_ = relTick.Get()
								return m.relTime(r.at)
							}).Style(style.FontSize(12), style.TextColor(m.cFaint), style.Width(90), style.NoShrink(true)).Tooltip(fmtDateTime(r.at))
							if r.who != "" {
								ui.Text(r.who).Style(style.FontSize(12.5), style.FontWeight(550), style.NoShrink(true))
							}
							t := ui.Text(r.txt).Style(style.FontSize(12.5), style.Grow(1), style.Basis(0),
								style.When(r.err, style.TextColor(style.Palette.Danger)),
							)
							_ = t
						})
					}
					if !s.moreSig.Peek() && total > 8 {
						m.button("more", locales.SyncShowMore(fmt.Sprint(total-8)), nil, "ghost").OnClick(func() {
							s.more = true
							s.moreSig.Set(true)
						})
					}
				})
			})
		})
	})
}

func (m *mainUI) backupsSection() {
	s, a := m.syncPg.ensure(), m.a
	act := func(key, ok string, fn func() error) {
		s.setBusy(key)
		m.run(locales.CommonFailed(), fn, func(err error) {
			s.setBusy("")
			s.loadedFor = ""
			m.loadSync()
			if err == nil && ok != "" {
				m.notice(Notice{Level: "success", Message: ok})
			}
		})
	}
	exportOne := func(b *cloudsync.BackupInfo) {
		m.ask(locales.BackupExportTitle(), locales.BackupPassword(), "", true, func(pw string) {
			if len(pw) < 8 {
				m.notice(Notice{Level: "warning", Message: locales.SyncTooShort()})
				return
			}
			name, remote := "", false
			if b != nil {
				name, remote = b.Name, b.Remote
			}
			act("export", locales.BackupExported(), func() error {
				_, err := (Sync{a}).ExportBackup(context.Background(), name, remote, pw)
				return err
			})
		})
	}
	ownersFn := func() []string {
		_ = s.dataVer.Get()
		var owners []string
		for _, b := range s.backups {
			if b.Device != "" && !slices.Contains(owners, b.Device) {
				owners = append(owners, b.Device)
			}
		}
		slices.Sort(owners)
		return owners
	}
	ui.Column().Key("backups").Style(style.Gap(8)).Children(func() {
		ui.Row().Style(style.Gap(8), style.Align(style.Center), style.Wrap(true)).Children(func() {
			ui.Text(locales.BackupTitle).Style(style.FontSize(12), style.FontWeight(600), style.TextColor(style.Palette.TextMuted), style.Grow(1))
			ui.Show(func() bool { return len(ownersFn()) > 1 }, func() {
				m.selectOf(s.fromSig, func() []string { return append([]string{""}, ownersFn()...) }, func() []string { return append([]string{locales.SyncEveryDevice()}, ownersFn()...) }, 150, func(v string) {
					s.from = v
					s.fromSig.Set(v)
				})
			})
			ui.Show(func() bool { return s.busySig.Get() == "local" }, func() {
				ui.Spinner()
			}, func() {
				m.button("local", locales.BackupLocal, icHardDrive, "").OnClick(func() {
					act("local", locales.BackupCreated(), func() error { _, err := (Sync{a}).CreateBackup(context.Background(), false); return err })
				})
			})
			ui.Show(func() bool { return m.syRead().Configured }, func() {
				ui.Show(func() bool { return s.busySig.Get() == "remote" }, func() {
					ui.Spinner()
				}, func() {
					m.button("remote", locales.BackupRemote, icUpload, "").OnClick(func() {
						act("remote", locales.BackupUploaded(), func() error { _, err := (Sync{a}).CreateBackup(context.Background(), true); return err })
					})
				})
			})
			m.button("export", locales.BackupExportNow, icDownload, "").OnClick(func() {
				exportOne(nil)
			})
			m.button("import", locales.BackupImport, icFileUp, "").OnClick(func() {
				m.ask(locales.BackupImportTitle(), locales.BackupPassword(), "", true, func(pw string) {
					act("import", locales.BackupRestored(), func() error { return Sync{a}.ImportBackup(context.Background(), pw) })
				})
			})
		})
		m.rows("list", func() {
			listKey := func() string {
				return fmt.Sprintf("%d:%s", s.dataVer.Get(), s.fromSig.Get())
			}
			ui.DynamicOn(listKey, func(_ string) {
				shown := 0
				from := s.fromSig.Peek()
				for i := range s.backups {
					b := s.backups[i]
					if from != "" && b.Device != from {
						continue
					}
					shown++
					ui.Row().Key(fmt.Sprint(b.Remote, b.Name)).Style(style.Padding(10, 14), style.Gap(10), style.Align(style.Center)).Children(func() {
						icon := icHardDrive
						if b.Remote {
							icon = icCloud
						}
						ui.Icon(icon).Style(style.FontSize(16), style.TextColor(style.Palette.TextMuted))
						ui.Column().Style(style.Grow(1), style.Basis(0), style.Gap(2)).Children(func() {
							ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
								ui.Text(fmtDateTime(b.Created)).Style(style.FontWeight(550))
								if b.Remote {
									m.badge("WebDAV", "info")
								} else {
									m.badge(locales.BackupDevice, "")
								}
							})
							ui.Text(b.Device+" · "+fmtBytes(b.Size)).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
						})
						m.button("restore", locales.BackupRestore, icRotateCcw, "").OnClick(func() {
							m.confirm(locales.BackupRestoreTitle(), locales.BackupRestoreMsg(), locales.BackupRestore(), func() {
								act("restore", locales.BackupRestored(), func() error { return Sync{a}.RestoreBackup(context.Background(), b.Name, b.Remote) })
							})
						})
						m.iconButton("export", icDownload, locales.BackupExport).OnClick(func() {
							exportOne(&b)
						})
						m.iconButton("delete", icTrash2, locales.CommonDelete).OnClick(func() {
							m.confirm(locales.BackupDeleteTitle(), fmtDateTime(b.Created), locales.CommonDelete(), func() {
								act("delete", "", func() error { return Sync{a}.DeleteBackup(context.Background(), b.Name, b.Remote) })
							})
						})
					})
				}
				if shown == 0 {
					ui.Row().Key("none").Style(style.Padding(16), style.Justify(style.Center)).Children(func() {
						ui.Text(locales.BackupEmpty).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted))
					})
				}
				if s.backupsErr != "" {
					ui.Row().Key("err").Style(style.Padding(10, 14)).Children(func() {
						ui.Text(s.backupsErr).Style(style.FontSize(12), style.TextColor(style.Palette.Danger))
					})
				}
			})
		})
	})
	m.section("auto", locales.BackupAuto, func() {
		hours := []int{0, 6, 12, 24, 72, 168}
		hourLabelsFn := func() []string {
			var labels []string
			for _, h := range hours {
				switch {
				case h == 0:
					labels = append(labels, locales.CommonOff())
				case h < 24:
					labels = append(labels, locales.BackupEveryHours(fmt.Sprint(h)))
				default:
					labels = append(labels, locales.BackupEveryDays(fmt.Sprint(h/24)))
				}
			}
			return labels
		}
		selRow(m, "interval", locales.BackupInterval, locales.BackupIntervalDesc, func() int { return m.settingsRead().Backup.AutoIntervalHours }, hours, hourLabelsFn, "backup.autoIntervalHours", 150)
		m.setting("keep", locales.BackupKeep, "", func() {
			m.numberIn("keep", func() int { return m.settingsRead().Backup.Keep }, 1, 100, 80, func(n int) { m.set("backup.keep", n) })
		})
	})
}

var syncPresets = []struct{ name, url string }{
	{"Nextcloud", "https://cloud.example.com/remote.php/dav/files/USER/"},
	{"坚果云 Jianguoyun", "https://dav.jianguoyun.com/dav/"},
	{"InfiniCLOUD", "https://ogi.teracloud.jp/dav/"},
}

func (m *mainUI) openSyncSetup() {
	s := m.syncPg.ensure()
	st := m.st.Sync
	if m.stSig != nil {
		st = m.stSig.Peek().Sync
	}
	s.setup, s.step, s.probe, s.pass2, s.suBusy = true, 1, nil, "", false
	s.su = SyncSetup{URL: st.URL, Username: st.Username, Dir: st.Dir, AllowInsecure: st.AllowInsecure, PinnedKey: st.PinnedKey}
	s.stepSig.Set(1)
	s.probeSig.Set(nil)
	s.pass2Sig.Set("")
	s.suBusySig.Set(false)
	s.suURLSig.Set(s.su.URL)
	s.suUserSig.Set(s.su.Username)
	s.suPassSig.Set("")
	s.suDirSig.Set(s.su.Dir)
	s.suSecretSig.Set("")
	s.suInsecure.Set(s.su.AllowInsecure)
	s.suPlainSig.Set(false)
	s.suPinSig.Set(false)
	s.setupSig.Set(true)
}

func (m *mainUI) syncSetupDialog() {
	c := ui.Current()
	s, a := m.syncPg.ensure(), m.a
	m.modal("sync-setup", s.setupSig, func() {
		ui.Watch(s.setupSig.Get, func(open, _ bool) { s.setup = open })
		untrustedFn := func() bool {
			pr := s.probeSig.Get()
			return pr != nil && pr.Fingerprint != "" && !pr.Trusted
		}
		canNextFn := func() bool {
			pr := s.probeSig.Get()
			return pr != nil && pr.Reachable && (!untrustedFn() || s.suPinSig.Get())
		}
		newVaultFn := func() bool {
			pr := s.probeSig.Get()
			return pr == nil || !pr.HasVault
		}
		unencryptedFn := func() bool {
			pr := s.probeSig.Get()
			if pr != nil && pr.HasVault {
				return pr.Plain
			}
			return s.suPlainSig.Get()
		}
		canFinishFn := func() bool {
			if unencryptedFn() {
				return true
			}
			pass := s.suSecretSig.Get()
			if newVaultFn() {
				return strength(pass) >= 1 && pass == s.pass2Sig.Get()
			}
			return len(pass) >= 8
		}
		changed := func() {
			s.probe = nil
			s.probeSig.Set(nil)
			s.suPinSig.Set(false)
		}
		curSetup := func() SyncSetup {
			su := SyncSetup{
				URL:           s.suURLSig.Peek(),
				Username:      s.suUserSig.Peek(),
				Password:      s.suPassSig.Peek(),
				Dir:           s.suDirSig.Peek(),
				AllowInsecure: s.suInsecure.Peek(),
				Passphrase:    s.suSecretSig.Peek(),
				Plain:         ui.Untrack(unencryptedFn),
			}
			if pr := s.probeSig.Peek(); pr != nil && s.suPinSig.Peek() {
				su.PinnedKey = pr.Fingerprint
			}
			return su
		}

		ui.Column().Style(style.Width(600), style.MaxHeight(660), style.Gap(14)).Children(func() {
			ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
				ui.Icon(icCloud).Style(style.FontSize(18), style.TextColor(m.cAccentFg))
				ui.Text(locales.SyncSetupTitle).Style(style.FontSize(15), style.FontWeight(650))
			})
			ui.Row().Style(style.Gap(10)).Children(func() {
				step1Lbl := "1 · " + locales.SyncStepServer()
				step2LblFn := func() string {
					if newVaultFn() || unencryptedFn() {
						return "2 · " + locales.SyncStepEncrypt()
					}
					return "2 · " + locales.SyncStepPassphrase()
				}
				for i, lblFn := range []func() string{func() string { return step1Lbl }, step2LblFn} {
					idx := i
					onFn := func() bool { return s.stepSig.Get() == idx+1 }
					colAnim := ui.AnimateColorTo(func() style.Color {
						p := m.palette()
						if onFn() {
							return p.AccentFg
						}
						return p.TextMuted
					}, ui.Animation{Duration: 200 * time.Millisecond})
					ui.Text(lblFn).Key(i).Style(
						style.FontSize(12.5),
						style.FontWeight(func() style.Weight {
							if onFn() {
								return 650
							}
							return 400
						}),
						style.TextColor(colAnim.Get),
					)
				}
			})
			// The steps slide the way the wizard goes.
			gutter(ui.ScrollView().Style(style.Grow(1)), 14).Children(func() {
				ui.DynamicOn(s.stepSig.Get, func(step int) {
					dir := float32(1)
					if step == 1 {
						dir = -1
					}
					if c.Direction() == ui.RightToLeft {
						dir = -dir
					}
					ui.Column().Key(step).Style(
						style.Gap(12),
						style.Enter(style.X(16*dir), style.Opacity(0)),
						style.Exit(style.X(-16*dir), style.Opacity(0)),
						ui.Animate(&ui.Transition{Position: true, Size: true, Colors: true, Shadow: true, Pose: true, Opacity: true, Animation: ui.Animation{Duration: 240 * time.Millisecond, Ease: easeStd}}),
					).Children(func() {
						if step == 1 {
							m.field(locales.SyncUrl, locales.SyncUrlHint, "", func() {
								ui.TextInput(s.suURLSig).Placeholder("https://dav.example.com/dav/").Key("url").Style(style.Font("ui-monospace")).OnChange(changed)
							})
							ui.Row().Style(style.Gap(6), style.Wrap(true)).Children(func() {
								for _, ps := range syncPresets {
									ps := ps
									m.chip(ps.name, ps.name, false).OnClick(func() {
										s.suURLSig.Set(ps.url)
										changed()
									})
								}
							})
							ui.Row().Style(style.Gap(12)).Children(func() {
								m.rowField(locales.SyncUsername, "", "", func() {
									ui.TextInput(s.suUserSig).Key("user").OnChange(changed)
								})
								passHintFn := func() string {
									if m.settingsRead().Sync.URL != "" {
										return locales.SyncPasswordKeep()
									}
									return locales.SyncPasswordHint()
								}
								m.rowField(locales.SyncPassword, passHintFn, "", func() {
									ui.TextInput(s.suPassSig).Password(true).Key("pass").OnChange(changed)
								})
							})
							m.field(locales.SyncFolder, locales.SyncFolderHint, "", func() {
								ui.TextInput(s.suDirSig).Key("dir").OnChange(changed)
							})
							ui.Show(func() bool { return strings.HasPrefix(strings.TrimSpace(s.suURLSig.Get()), "http://") }, func() {
								m.banner("warning", locales.SyncHttpWarn, func() {
									ui.Switch(s.suInsecure, "").Key("insecure").Label(locales.SyncHttpWarn).OnChange(changed)
								})
							})
							ui.Show(func() bool { return s.probeSig.Get() != nil }, func() {
								bannerFn := func() (tone, text string) {
									pr := s.probeSig.Get()
									if pr == nil {
										return "info", ""
									}
									tone, text = "danger", pr.Error
									if pr.Reachable {
										tone, text = "info", locales.SyncNoVault()
										if pr.HasVault {
											text = locales.SyncFoundVault()
											if pr.Plain {
												text = locales.SyncFoundPlain()
											}
										}
									}
									if pr.Fingerprint != "" {
										text += "\nSHA-256 " + pr.Fingerprint
									}
									return
								}
								ui.DynamicOn(func() string { _, t := bannerFn(); return t }, func(_ string) {
									tn, tx := bannerFn()
									m.banner(tn, tx, nil)
								})
							})
							ui.Show(untrustedFn, func() {
								m.banner("warning", locales.SyncUntrusted, func() {
									ui.Switch(s.suPinSig, "").Key("pin").Label(locales.SyncUntrusted)
								})
							})
							return
						}

						ui.Show(newVaultFn, func() {
							m.segmentedFill("mode", func() int {
								if s.suPlainSig.Get() {
									return 1
								}
								return 0
							}, func(i int) {
								s.suPlainSig.Set(i == 1)
							}, locales.SyncEncrypt, locales.SyncPlain)
							ui.Show(s.suPlainSig, func() {
								m.banner("warning", locales.SyncPlainWarn, nil)
							})
						}, func() {
							ui.Show(unencryptedFn, func() {
								m.banner("info", locales.SyncJoinPlainHint, nil)
							})
						})
						// The passphrase folds away as the vault goes plain, and back.
						m.collapse("sync-secret", func() bool { return !unencryptedFn() }, func() {
							hintFn := func() string {
								if newVaultFn() {
									return locales.SyncNewPassHint()
								}
								return locales.SyncExistingPassHint()
							}
							m.banner("info", hintFn, nil)
							m.field(locales.SyncPassphrase, "", "", func() {
								ui.TextInput(s.suSecretSig).Password(true).Key("pp").AutoFocus()
							})
							ui.Show(newVaultFn, func() {
								stFn := func() int { return strength(s.suSecretSig.Get()) }
								ui.Row().Style(style.Gap(4), style.Align(style.Center)).Children(func() {
									for i := range 4 {
										idx := i
										barBg := ui.AnimateColorTo(func() style.Color {
											p := m.palette()
											cols := []style.Color{p.Danger, p.Danger, p.Warning, p.Success, p.Success}
											if sc := stFn(); idx < sc {
												return cols[sc]
											}
											return p.Surface3
										}, ui.Animation{Duration: 240 * time.Millisecond, Ease: ui.EaseOut})
										ui.Box().Key(i).Style(style.Height(4), style.Grow(1), style.Radius(2), style.Background(barBg.Get))
									}
									ui.Text(func() string {
										return m.T(fmt.Sprintf("sync.strength.%d", stFn()))
									}).Style(style.FontSize(11.5), style.TextColor(style.Palette.TextMuted), style.PaddingStart(6)).ContentTransition(ui.ContentTransition{})
								})
								errTextFn := func() string {
									p1, p2 := s.suSecretSig.Get(), s.pass2Sig.Get()
									if p2 != "" && p1 != p2 {
										return locales.SyncMismatch()
									}
									return ""
								}
								m.field(locales.SyncPassphrase2, "", errTextFn, func() {
									ui.TextInput(s.pass2Sig).Password(true).Key("pp2")
								})
								ui.Text(locales.SyncNoRecovery).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
							})
						})
					})
				})
			})
			ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
				ui.Show(func() bool { return s.stepSig.Get() == 1 }, func() {
					ui.Show(s.suBusySig, func() {
						ui.Spinner()
					}, func() {
						m.button("test", locales.SyncTest, nil, "").Disabled(func() bool {
							return strings.TrimSpace(s.suURLSig.Get()) == ""
						}).OnClick(func() {
							s.suBusy = true
							s.suBusySig.Set(true)
							setup, win := curSetup(), m.window()
							go func() {
								probe := (Sync{a}).Probe(context.Background(), setup)
								win.Update(func() {
									s.suBusy, s.probe = false, &probe
									s.suBusySig.Set(false)
									s.probeSig.Set(&probe)
								})
							}()
						})
					})
					ui.Spacer()
					m.button("cancel", locales.CommonCancel, nil, "").OnClick(func() {
						s.setup = false
						s.setupSig.Set(false)
					})
					m.button("next", locales.CommonNext, nil, "primary").Disabled(func() bool { return !canNextFn() }).OnClick(func() {
						s.step = 2
						s.stepSig.Set(2)
					})
				}, func() {
					m.button("back", locales.CommonBack, nil, "").OnClick(func() {
						s.step = 1
						s.stepSig.Set(1)
					})
					ui.Spacer()
					m.button("cancel", locales.CommonCancel, nil, "").OnClick(func() {
						s.setup = false
						s.setupSig.Set(false)
					})
					finishLabelFn := func() string {
						unenc := unencryptedFn()
						nv := newVaultFn()
						switch {
						case unenc && nv:
							return locales.SyncCreatePlain()
						case unenc:
							return locales.SyncJoinPlain()
						case nv:
							return locales.SyncCreateVault()
						}
						return locales.SyncOpenVault()
					}
					ui.Show(s.suBusySig, func() {
						ui.Spinner()
					}, func() {
						m.button("finish", finishLabelFn, nil, "primary").Disabled(func() bool { return !canFinishFn() }).OnClick(func() {
							s.suBusy = true
							s.suBusySig.Set(true)
							setup, win := curSetup(), m.window()
							unenc, nv := setup.Plain, ui.Untrack(newVaultFn)
							_ = nv
							go func() {
								created, err := (Sync{a}).Setup(context.Background(), setup)
								win.Update(func() {
									s.suBusy = false
									s.suBusySig.Set(false)
									if err != nil {
										m.notice(Notice{Level: "error", Message: locales.SyncSetupFailed(), Detail: err.Error()})
										return
									}
									key := "sync.vaultOpened"
									switch {
									case unenc && created:
										key = "sync.plainCreated"
									case unenc:
										key = "sync.plainOpened"
									case created:
										key = "sync.vaultCreated"
									}
									m.notice(Notice{Level: "success", Message: m.T(key)})
									s.setup, s.loadedFor = false, ""
									s.setupSig.Set(false)
									m.loadSync()
								})
							}()
						})
					})
				})
			})
		})
	})
}

// ---- Advanced ----

func (m *mainUI) advancedTab() {
	a, info := m.a, m.info
	m.section("core", locales.AdvCore, func() {
		selRow(m, "mode", locales.AdvCoreMode, locales.AdvCoreModeDesc, func() string { return m.settingsRead().CoreMode }, []string{"auto", "sidecar", "service"},
			func() []string { return []string{locales.AdvCoreAuto(), locales.AdvCoreSidecar(), locales.AdvCoreService()} }, "coreMode", 190)
		descFn := func() string {
			state := m.stateRead()
			pid := "—"
			if state.Core.PID != 0 {
				pid = fmt.Sprint(state.Core.PID)
			}
			return fmt.Sprintf("%s · %s · PID %s · mihomo %s", m.T("core."+state.Core.Status), state.Core.Mode, pid, cmp.Or(state.Core.CoreVersion, info.CoreVersion))
		}
		m.setting("status", locales.CoreStatus, descFn, func() {
			m.button("restart", locales.CoreRestart, icRefreshCw, "").OnClick(func() {
				m.run(locales.CommonFailed(), func() error { return Core{a}.Restart(context.Background()) }, func(err error) {
					if err == nil {
						m.notice(Notice{Level: "info", Message: locales.AdvRestarting()})
					}
				})
			})
		})
	})
	m.section("light", locales.AdvLightweight, func() {
		m.setting("auto", locales.AdvLightAuto, locales.AdvLightAutoDesc, func() {
			m.collapseInline("light", func() bool { return m.settingsRead().Lightweight.AutoEnter }, func() {
				m.numberIn("light", func() int { return m.settingsRead().Lightweight.DelayMinutes }, 1, 1440, 80, func(n int) { m.set("lightweight.delayMinutes", n) })
				ui.Text(locales.CommonMinutes).Style(style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
			})
			sw := ui.NewSignal(ui.Untrack(func() bool { return m.settingsRead().Lightweight.AutoEnter }))
			ui.Watch(func() bool { return m.settingsRead().Lightweight.AutoEnter }, setVal(sw))
			ui.Switch(sw, "").Key("sw").Label(locales.AdvLightAuto).OnChange(func() {
				m.set("lightweight.autoEnter", sw.Peek())
			})
		})
		m.setting("now", locales.AdvLightNow, locales.AdvLightNowDesc, func() {
			m.button("enter", locales.AdvEnter, nil, "").OnClick(func() {
				(AppService{a}).EnterLightweight()
			})
		})
	})
	m.section("agent", locales.AdvAgent, func() {
		m.swRow("control", locales.AdvAgentControl, locales.AdvAgentControlDesc, func() bool { return m.settingsRead().Agent.Enabled }, "agent.enabled")
	})
	m.section("logs", locales.AdvLogs, func() {
		selRow(m, "level", locales.AdvAppLogLevel, locales.AdvAppLogLevelDesc, func() string { return m.settingsRead().Logs.Level }, []string{"debug", "info", "warn", "error"},
			func() []string {
				return []string{locales.LogsDebug(), locales.LogsInfo(), locales.LogsWarning(), locales.LogsError()}
			}, "logs.level", 130)
		m.setting("size", locales.AdvLogSize, locales.AdvLogSizeDesc, func() {
			m.numberIn("logsize", func() int { return m.settingsRead().Logs.MaxSizeMB }, 1, 512, 70, func(n int) { m.set("logs.maxSizeMb", n) })
			ui.Text("MB ×").Style(style.TextColor(style.Palette.TextMuted))
			m.numberIn("logfiles", func() int { return m.settingsRead().Logs.MaxFiles }, 1, 50, 60, func(n int) { m.set("logs.maxFiles", n) })
		})
		days := []int{0, 1, 7, 30, 90}
		dayLabelsFn := func() []string {
			var labels []string
			for _, d := range days {
				if d == 0 {
					labels = append(labels, locales.AdvNever())
				} else {
					labels = append(labels, locales.AdvKeepDays(fmt.Sprint(d)))
				}
			}
			return labels
		}
		selRow(m, "clean", locales.AdvLogClean, locales.AdvLogCleanDesc, func() int { return m.settingsRead().Logs.AutoCleanDays }, days, dayLabelsFn, "logs.autoCleanDays", 150)
	})
	m.section("folders", locales.AdvFolders, func() {
		for _, f := range []struct {
			key   string
			label func() string
			path  string
		}{{"data", locales.AdvDataDir, info.DataDir}, {"core", locales.AdvCoreDir, info.CoreDir}, {"logs", locales.AdvLogsDir, info.LogsDir}} {
			kind := f.key
			m.setting(f.key, f.label, f.path, func() {
				m.button("open", locales.CommonOpen, icFolderOpen, "").OnClick(func() {
					m.run(locales.CommonFailed(), func() error { return AppService{a}.OpenDir(kind) }, nil)
				})
			})
		}
	})
	m.section("security", locales.AdvSecurity, func() {
		desc := locales.AdvAtRestFile()
		tone := "warning"
		if info.KeyringSecure {
			desc, tone = locales.AdvAtRestSecure(info.Keyring), "success"
		}
		m.setting("rest", locales.AdvAtRest, desc, func() { m.badge(info.Keyring, tone) })
		m.setting("diag", locales.AdvDiagnostics, locales.AdvDiagnosticsDesc, func() {
			m.button("copy", locales.CommonCopy, icBug, "").OnClick(func() {
				m.run(locales.CommonFailed(), func() error {
					text, err := (AppService{a}).Diagnostics(context.Background())
					if err == nil {
						mygo.RunOnMain(func() { mygo.Clipboard.WriteText(text) })
						m.notice(Notice{Level: "success", Message: locales.AdvDiagnosticsCopied()})
					}
					return err
				}, nil)
			})
		})
	})
	m.about()
	m.updatesSection()
	m.section("more", locales.AdvMore, func() {
		m.setting("license", locales.AdvLicense, locales.AdvLicenseDesc, func() {
			m.button("mihomo", "mihomo", icExternalLink, "ghost").OnClick(func() {
				go mygo.Shell.OpenExternal("https://github.com/MetaCubeX/mihomo")
			})
			m.button("mygo", "MyGo", icExternalLink, "ghost").OnClick(func() {
				go mygo.Shell.OpenExternal("https://github.com/egoist/mygo")
			})
		})
		m.setting("restart", locales.AdvRestartApp, locales.AdvRestartAppDesc, func() {
			m.button("relaunch", locales.AdvRestart, nil, "").OnClick(func() {
				go mygo.App.Relaunch()
			})
			m.button("quit", locales.AdvQuit, icLogOut, "danger").OnClick(func() {
				m.confirm(locales.AdvQuitTitle(), locales.AdvQuitMsg(), locales.AdvQuit(), func() { go a.quit() })
			})
		})
	})
}

// members are the image colors of the five: Tomori, Anon, Rāna, Soyo, Taki.
var members = []string{"#77BBDD", "#FF8899", "#77DD77", "#FFDD88", "#7777AA"}

// about is the app, its versions, and its motto, with the band name's five
// exclamation marks, one per member.
func (m *mainUI) about() {
	c := ui.Current()
	info := m.info
	line := fmt.Sprintf("v%s · mihomo %s · MyGo %s · %s/%s", info.Version, info.CoreVersion, info.MyGoVersion, info.OS, info.Arch)
	ui.Column().Key("about").Style(style.Gap(8)).Children(func() {
		ui.Text(locales.AdvAbout).Style(style.FontSize(12), style.FontWeight(600), style.TextColor(style.Palette.TextMuted))
		ui.Row().Style(style.Padding(18), style.Gap(16), style.Radius(tileRadius), style.Background(m.cCard), style.Align(style.Center)).Children(func() {
			// It drifts round slowly, and a press spins it.
			logo := ui.ButtonBase().Key("logo").Style(style.Width(64), style.Height(64), style.NoShrink(true)).Label("MyGO-Clash")
			pressable(logo)
			spin := ui.Loop(40*time.Second, ui.Linear)
			turn, spinClick := newCompassSpin()
			logo.OnClick(spinClick)
			ui.Effect(func() {
				_ = spin.Get()
				_ = turn.Get()
				logo.Repaint()
			})
			logo.Draw(func(pt *ui.Painter, r ui.Rect) {
				drawCompass(pt, r.X+r.W/2, r.Y+r.H/2, 72, compassLook{Ring: true, Turn: spin.Peek()*360 + turn.Peek(), Glints: 1, Glint: m.palette().Spark})
			})
			ui.Column().Style(style.Grow(1), style.Basis(0), style.Gap(5)).Children(func() {
				ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
					ui.RichText(func() {
						ui.Text("MyGO").Style(style.FontWeight(700), style.TextColor(m.cAccentFg))
						ui.Text("-Clash").Style(style.FontWeight(700))
					}).Style(style.FontSize(18))
					ui.Box().Style(style.Width(5*4.2+4*3.8), style.Height(16)).Draw(func(pt *ui.Painter, r ui.Rect) {
						w, gap := float32(4.2), float32(3.8)
						for i, hex := range members {
							col := style.Hex(hex)
							x := r.X + float32(i)*(w+gap)
							pt.Fill(ui.Rect{X: x, Y: r.Y, W: w, H: r.H * 0.66}, col, w/2)
							pt.FillPath((&ui.Path{}).Circle(x+w/2, r.Y+r.H-w/2, w/2), col)
						}
					})
				})
				ui.Text(line).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted)).Selectable()
				ui.Row().Style(style.Gap(8), style.Wrap(true)).Children(func() {
					ui.Text("迷子でもいい、前へ進め。").Style(style.FontSize(12.5)).Lang("ja")
					ui.Text(locales.AboutMotto).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted))
				})
			})
			ui.Column().Style(style.Gap(6), style.Align(style.End), style.NoShrink(true)).Children(func() {
				m.button("copy", locales.CommonCopy, icCopy, "").OnClick(func() {
					mygo.Clipboard.WriteText(fmt.Sprintf("MyGO-Clash v%s (mihomo %s, MyGo %s, %s/%s)", info.Version, info.CoreVersion, info.MyGoVersion, info.OS, info.Arch))
					c.Toast(locales.CommonCopied())
				})
				m.button("onboarding", locales.SettingsOnboarding, icPlay, "ghost").Tooltip(locales.SettingsOnboardingReplay).OnClick(func() {
					m.replayOnboarding()
				})
			})
		})
		ui.Text(locales.AboutHomage).Style(style.FontSize(11.5), style.TextColor(m.cFaint))
	})
}

// updatesSection checks for new versions of the app, and keeps the choices
// that Sparkle offers on the Mac.
func (m *mainUI) updatesSection() {
	s, a := m.settings.ensure(), m.a
	if a == nil || a.updates == nil {
		return
	}
	curUpd := func() UpdateState {
		_ = s.updVer.Get()
		if u := m.updRead(); u != nil {
			return *u
		}
		return a.updates.state()
	}
	statusFn := func() string {
		u := curUpd()
		switch {
		case !u.Supported && u.Reason == "dev":
			return locales.UpdatesDev()
		case !u.Supported:
			return locales.UpdatesPackage()
		case u.Checking:
			return locales.UpdatesChecking()
		case u.LastCheck > 0:
			return locales.UpdatesLastCheck(m.relTime(time.UnixMilli(u.LastCheck)))
		}
		return locales.UpdatesNever()
	}
	m.section("updates", locales.UpdatesTitle, func() {
		m.setting("check", locales.UpdatesCheck, statusFn, func() {
			nb := m.button("notes", func() string { return m.T("updates.notes") }, icHistory, "ghost")
			nb.OnClick(func() {
				// Where the button is now, which the dialog comes out of and
				// goes back into.
				if b := nb.LayoutBounds(); b.W > 0 {
					m.releaseNotes.from = b
				}
				m.openReleaseNotes()
			})
			ui.Show(func() bool {
				u := curUpd()
				return !u.Supported && u.Reason != "dev"
			}, func() {
				m.button("releases", locales.UpdatesReleases, icExternalLink, "ghost").OnClick(func() {
					go mygo.Shell.OpenExternal((UpdateService{a}).ReleasesURL())
				})
			})
			m.button("now", locales.UpdatesCheckNow, nil, "").OnClick(func() {
				(UpdateService{a}).Check()
			})
		})
		m.collapseRows("update-ready", func() bool { return curUpd().Ready != "" }, func() {
			m.setting("ready", func() string { return locales.UpdatesReady(curUpd().Ready) }, locales.UpdatesReadyDesc, func() {
				m.button("relaunch", locales.UpdatesRelaunch, icRefreshCw, "primary").OnClick(func() {
					go mygo.App.Relaunch()
				})
			})
		})
		ui.Show(func() bool { return curUpd().Supported }, func() {
			m.swRow("auto", locales.UpdatesAuto, locales.UpdatesAutoDesc, func() bool { return m.settingsRead().Updates.AutoCheck }, "updates.autoCheck")
			m.setting("interval", locales.UpdatesInterval, "", func() {
				vals := []string{"hourly", "daily", "weekly", "monthly"}
				labelsFn := func() []string {
					var labels []string
					for _, v := range vals {
						labels = append(labels, m.T("updates."+v))
					}
					return labels
				}
				ui.Box().Style(style.Opacity(func() float32 {
					if m.settingsRead().Updates.AutoCheck {
						return 1
					}
					return 0.5
				})).Children(func() {
					m.selectOf(func() string { return m.settingsRead().Updates.Interval }, vals, labelsFn, 150, func(v string) { m.set("updates.interval", v) })
				})
			})
			m.setting("install", locales.UpdatesAutoInstall, locales.UpdatesAutoInstallDesc, func() {
				sw := ui.NewSignal(ui.Untrack(func() bool { return curUpd().AutomaticDownloads }))
				ui.Watch(func() bool { return curUpd().AutomaticDownloads }, setVal(sw))
				ui.Switch(sw, "").Key("sw").Label(locales.UpdatesAutoInstall).Disabled(func() bool { return !m.settingsRead().Updates.AutoCheck }).OnChange(func() {
					v := sw.Peek()
					m.run(locales.CommonFailed(), func() error { return UpdateService{a}.SetAutomaticDownloads(v) }, func(error) {
						m.setUpd(nil)
					})
				})
			})
		})
	})
	m.releaseNotesDialog()
}

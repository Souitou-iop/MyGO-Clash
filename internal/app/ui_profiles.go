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
	"github.com/egoist/mygo/ui/editor"

	"github.com/mygo-clash/mygo-clash/internal/app/locales"
	"github.com/mygo-clash/mygo-clash/internal/enhance"
	"github.com/mygo-clash/mygo-clash/internal/profiles"
)

// profilesPage is what the profiles page keeps between frames.
type profilesPage struct {
	url        *ui.Signal[string]
	importing  *ui.Signal[bool]
	qrBusy     *ui.Signal[bool]
	updating   *ui.Signal[bool]
	busy       map[string]string // what a profile does, by UID
	busyVer    *ui.Signal[uint64]
	errOpen    map[string]bool
	errOpenVer *ui.Signal[uint64]

	// The profile dialog: a new profile, or one's properties.
	dialog     *ui.Signal[bool]
	dlgUID     *ui.Signal[string]
	dlgType    *ui.Signal[int] // remote, local
	dlgName    *ui.Signal[string]
	dlgDesc    *ui.Signal[string]
	dlgURL     *ui.Signal[string]
	dlgUA      *ui.Signal[string]
	dlgWithPxy *ui.Signal[bool]
	dlgAuto    *ui.Signal[bool]
	dlgInsec   *ui.Signal[bool]
	dlgIntvl   *ui.Signal[string]
	dlgTO      *ui.Signal[string]
	dlgBusy    *ui.Signal[bool]
	dlgSuggst  int

	// The text editor: a profile's YAML, an extension's YAML or JavaScript.
	edit     *ui.Signal[bool]
	editSeq  *ui.Signal[uint64]
	editUID  string
	editName string
	editRO   bool
	code     *ui.Signal[*editor.State]
	codeLogs *ui.Signal[[]enhance.LogEntry]
	codeBusy *ui.Signal[bool]

	// The editor of a rules, proxies or groups extension.
	seq         *ui.Signal[bool]
	seqOpenSeq  *ui.Signal[uint64]
	seqUID      string
	seqProf     string
	seqKind     string
	seqName     string
	seqPatch    *enhance.SeqPatch
	seqVer      *ui.Signal[uint64]
	seqOrig     string
	seqNames    NameLists
	seqOwn      []string
	seqTab      *ui.Signal[int]
	seqQ        *ui.Signal[string]
	seqBusy     *ui.Signal[bool]
	ruleType    *ui.Signal[string]
	rulePayload *ui.Signal[string]
	ruleTarget  *ui.Signal[string]
	ruleNoRes   *ui.Signal[bool]
	links       *ui.Signal[string]
	groupName   *ui.Signal[string]
	groupKind   *ui.Signal[string]
	groupURL    *ui.Signal[string]
	groupFilter *ui.Signal[string]
	members     []string
	membersVer  *ui.Signal[uint64]

	runtime  *ui.Signal[bool]
	logs     *ui.Signal[bool]
	logsData *ui.Signal[map[string][]enhance.LogEntry]

	sub      *ui.Signal[bool]
	subBase  *ui.Signal[string]
	subItems *ui.Signal[[]profiles.SubStoreItem]
	subBusy  *ui.Signal[bool]
	subAdd   *ui.Signal[string]
}

func (s *profilesPage) ensure() {
	if s.url == nil {
		s.url = ui.NewSignal("")
	}
	if s.importing == nil {
		s.importing = ui.NewSignal(false)
	}
	if s.qrBusy == nil {
		s.qrBusy = ui.NewSignal(false)
	}
	if s.updating == nil {
		s.updating = ui.NewSignal(false)
	}
	if s.busy == nil {
		s.busy = map[string]string{}
	}
	if s.busyVer == nil {
		s.busyVer = ui.NewSignal[uint64](0)
	}
	if s.errOpen == nil {
		s.errOpen = map[string]bool{}
	}
	if s.errOpenVer == nil {
		s.errOpenVer = ui.NewSignal[uint64](0)
	}
	if s.dialog == nil {
		s.dialog = ui.NewSignal(false)
	}
	if s.dlgUID == nil {
		s.dlgUID = ui.NewSignal("")
	}
	if s.dlgType == nil {
		s.dlgType = ui.NewSignal(0)
	}
	if s.dlgName == nil {
		s.dlgName = ui.NewSignal("")
	}
	if s.dlgDesc == nil {
		s.dlgDesc = ui.NewSignal("")
	}
	if s.dlgURL == nil {
		s.dlgURL = ui.NewSignal("")
	}
	if s.dlgUA == nil {
		s.dlgUA = ui.NewSignal("")
	}
	if s.dlgWithPxy == nil {
		s.dlgWithPxy = ui.NewSignal(false)
	}
	if s.dlgAuto == nil {
		s.dlgAuto = ui.NewSignal(true)
	}
	if s.dlgInsec == nil {
		s.dlgInsec = ui.NewSignal(false)
	}
	if s.dlgIntvl == nil {
		s.dlgIntvl = ui.NewSignal("0")
	}
	if s.dlgTO == nil {
		s.dlgTO = ui.NewSignal("60")
	}
	if s.dlgBusy == nil {
		s.dlgBusy = ui.NewSignal(false)
	}
	if s.edit == nil {
		s.edit = ui.NewSignal(false)
	}
	if s.editSeq == nil {
		s.editSeq = ui.NewSignal[uint64](0)
	}
	if s.code == nil {
		s.code = ui.NewSignalFunc[*editor.State](nil, nil)
	}
	if s.codeLogs == nil {
		s.codeLogs = ui.NewSignalFunc[[]enhance.LogEntry](nil, nil)
	}
	if s.codeBusy == nil {
		s.codeBusy = ui.NewSignal(false)
	}
	if s.seq == nil {
		s.seq = ui.NewSignal(false)
	}
	if s.seqOpenSeq == nil {
		s.seqOpenSeq = ui.NewSignal[uint64](0)
	}
	if s.seqVer == nil {
		s.seqVer = ui.NewSignal[uint64](0)
	}
	if s.seqTab == nil {
		s.seqTab = ui.NewSignal(0)
	}
	if s.seqQ == nil {
		s.seqQ = ui.NewSignal("")
	}
	if s.seqBusy == nil {
		s.seqBusy = ui.NewSignal(false)
	}
	if s.ruleType == nil {
		s.ruleType = ui.NewSignal("DOMAIN-SUFFIX")
	}
	if s.rulePayload == nil {
		s.rulePayload = ui.NewSignal("")
	}
	if s.ruleTarget == nil {
		s.ruleTarget = ui.NewSignal("DIRECT")
	}
	if s.ruleNoRes == nil {
		s.ruleNoRes = ui.NewSignal(false)
	}
	if s.links == nil {
		s.links = ui.NewSignal("")
	}
	if s.groupName == nil {
		s.groupName = ui.NewSignal("")
	}
	if s.groupKind == nil {
		s.groupKind = ui.NewSignal("select")
	}
	if s.groupURL == nil {
		s.groupURL = ui.NewSignal("https://www.gstatic.com/generate_204")
	}
	if s.groupFilter == nil {
		s.groupFilter = ui.NewSignal("")
	}
	if s.membersVer == nil {
		s.membersVer = ui.NewSignal[uint64](0)
	}
	if s.runtime == nil {
		s.runtime = ui.NewSignal(false)
	}
	if s.logs == nil {
		s.logs = ui.NewSignal(false)
	}
	if s.logsData == nil {
		s.logsData = ui.NewSignalFunc[map[string][]enhance.LogEntry](nil, nil)
	}
	if s.sub == nil {
		s.sub = ui.NewSignal(false)
	}
	if s.subBase == nil {
		s.subBase = ui.NewSignal("")
	}
	if s.subItems == nil {
		s.subItems = ui.NewSignalFunc[[]profiles.SubStoreItem](nil, nil)
	}
	if s.subBusy == nil {
		s.subBusy = ui.NewSignal(false)
	}
	if s.subAdd == nil {
		s.subAdd = ui.NewSignal("")
	}
}

var ruleTypes = []string{"DOMAIN", "DOMAIN-SUFFIX", "DOMAIN-KEYWORD", "DOMAIN-REGEX", "DOMAIN-WILDCARD", "GEOSITE", "IP-CIDR", "IP-CIDR6",
	"IP-SUFFIX", "IP-ASN", "GEOIP", "SRC-GEOIP", "SRC-IP-CIDR", "SRC-PORT", "DST-PORT", "IN-PORT", "IN-TYPE", "NETWORK", "PROCESS-NAME",
	"PROCESS-PATH", "PROCESS-NAME-REGEX", "UID", "DSCP", "RULE-SET", "MATCH"}

var noResolveTypes = []string{"IP-CIDR", "IP-CIDR6", "IP-SUFFIX", "IP-ASN", "GEOIP", "RULE-SET"}

var groupKinds = []string{"select", "url-test", "fallback", "load-balance", "relay"}

func (m *mainUI) profilesView() {
	s, a := &m.profs, m.a
	s.ensure()

	m.header(locales.NavProfiles, func() {
		m.button("logs", locales.ProfilesEnhanceLogs, icScrollText, "ghost").OnClick(func() {
			s.logsData.Set(nil)
			s.logs.Set(true)
			win := m.window()
			go func() {
				l, _ := (Profiles{a}).Logs(context.Background())
				if win == nil {
					return
				}
				win.Update(func() {
					if l == nil {
						l = map[string][]enhance.LogEntry{}
					}
					s.logsData.Set(l)
				})
			}()
		})
		m.button("runtime", locales.ProfilesRuntime, icFileStack, "ghost").OnClick(func() {
			m.openRuntime()
		})
		m.busySwap("update-all-busy", s.updating, func() {
			m.button("update-all", locales.ProfilesUpdateAll, icRefreshCw, "").OnClick(func() {
				s.updating.Set(true)
				win := m.window()
				go func() {
					failed, err := (Profiles{a}).UpdateAll(context.Background())
					if win == nil {
						return
					}
					win.Update(func() {
						s.updating.Set(false)
						switch {
						case err != nil:
							m.notices = append(m.notices, Notice{Level: "error", Message: locales.ProfilesUpdateFailed(), Detail: err.Error()})
						case len(failed) > 0:
							m.notices = append(m.notices, Notice{Level: "warning", Message: locales.ProfilesSomeFailed(fmt.Sprint(len(failed)))})
						default:
							m.notices = append(m.notices, Notice{Level: "success", Message: locales.ProfilesAllUpdated()})
						}
						m.noticeVer.Update(func(v uint64) uint64 { return v + 1 })
					})
				}()
			})
		})
	})

	ui.ScrollView().Key("profiles").TrackScroll(m.keepScroll("profiles")).Style(style.Grow(1), style.Gap(14), style.Padding(4, 22, 22)).Children(func() {
		ui.Show(func() bool { return m.stateRead().ConfigError != "" }, func() {
			m.banner("danger", func() string { return m.stateRead().ConfigError }, nil)
		})
		// Importing: a URL, a file, a new profile, or Sub-Store.
		ui.Row().Style(style.Padding(10), style.Gap(8), style.Radius(tileRadius), style.Background(m.cCard), style.Align(style.Center)).Children(func() {
			ui.TextInput(s.url).Placeholder(locales.ProfilesUrlPlaceholder).OnSubmit(func() {
				m.importURL()
			}).Key("url").Style(style.Grow(1), style.Basis(0), style.Height(34))
			m.button("paste", func() string { return m.T("profiles.pasteImport") }, icCopy, "").Style(style.Height(34)).OnClick(func() {
				m.importClipboard()
			})
			m.busySwap("import-busy", s.importing, func() {
				m.button("import", locales.ProfilesImport, nil, "primary").Style(style.Height(34)).Disabled(func() bool {
					return strings.TrimSpace(s.url.Get()) == ""
				}).OnClick(func() {
					m.importURL()
				})
			})
			m.spinButton("qr", icWebcam, func() string { return m.T("profiles.importQRCode") }, s.qrBusy).Style(style.Width(34), style.Height(34)).OnClick(func() {
				s.qrBusy.Set(true)
				m.run(locales.ProfilesImportFailed(), func() error {
					pr, err := (Profiles{a}).ImportQRCode(context.Background())
					if err == nil && pr != nil {
						m.noticeImported(pr)
					}
					return err
				}, func(error) { s.qrBusy.Set(false) })
			})
			m.iconButton("file", icFileUp, locales.ProfilesFromFile).Style(style.Width(34), style.Height(34)).OnClick(func() {
				m.run(locales.ProfilesImportFailed(), func() error { _, err := (Profiles{a}).ImportFile(context.Background()); return err }, nil)
			})
			m.iconButton("new", icFilePlus2, locales.ProfilesNew).Style(style.Width(34), style.Height(34)).OnClick(func() {
				m.openProfileDialog(nil)
			})
			m.iconButton("substore", icBoxes, locales.SubstoreImport).Style(style.Width(34), style.Height(34)).OnClick(func() {
				s.subBase.Set(m.settingsRead().Subscriptions.SubStore)
				s.subItems.Set(nil)
				s.sub.Set(true)
				if s.subBase.Peek() != "" {
					m.loadSubStore()
				}
			})
		})

		itemsFn := func() []profiles.Profile { return m.pvRead().Items }
		// The first profile in, or the last out, crossfades with the empty page.
		m.swapPane("list-full", func() string {
			if len(itemsFn()) == 0 {
				return "empty"
			}
			return "full"
		}, 0, func() {
			if len(ui.Untrack(itemsFn)) == 0 {
				m.empty(locales.ProfilesEmpty, func() {
					ui.Text(locales.ProfilesEmptyHint).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted))
				})
				return
			}
			byUID := ui.NewMemoFunc(func() map[string]profiles.Profile {
				items := itemsFn()
				out := make(map[string]profiles.Profile, len(items))
				for _, it := range items {
					out[it.UID] = it
				}
				return out
			}, nil)
			cardGridItems(m, "list", 290, itemsFn, func(it profiles.Profile) string { return it.UID }, func(initPr profiles.Profile) {
				uid := initPr.UID
				prFn := func() profiles.Profile {
					if pr, ok := byUID.Get()[uid]; ok {
						return pr
					}
					return initPr
				}
				m.profileTile(uid, prFn)
			})
		})

		ui.Text(locales.ProfilesGlobalExt).Style(style.FontSize(12), style.FontWeight(600), style.TextColor(style.Palette.TextMuted), style.Padding(8, 0, 8, 0))
		globals := []struct {
			uid   string
			title func() string
			desc  func() string
			icon  *ui.SVG
		}{
			{"Merge", locales.ProfilesGlobalMerge, locales.ProfilesGlobalMergeDesc, icMerge},
			{"Script", locales.ProfilesGlobalScript, locales.ProfilesGlobalScriptDesc, icCode2},
		}
		m.cardGrid("globals", 290, len(globals), func(i int) {
			g := globals[i]
			ui.Row().Style(style.Padding(14), style.Gap(12), style.Radius(tileRadius), style.Background(m.cCard), style.Align(style.Start), style.Grow(1)).Children(func() {
				ui.Box().Style(style.Width(34), style.Height(34), style.Radius(10), style.Background(m.cAccentSoft), style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true)).Children(func() {
					ui.Icon(g.icon).Style(style.FontSize(16), style.TextColor(style.Palette.Accent))
				})
				ui.Column().Style(style.Grow(1), style.Basis(0), style.Gap(2)).Children(func() {
					ui.Text(g.title).Style(style.FontWeight(620))
					ui.Text(g.desc).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
				})
				m.button("edit", locales.CommonEdit, icPencil, "").OnClick(func() {
					m.openEditor(g.uid, g.title(), false)
				})
			})
		})
	})

	m.profileDialog()
	m.editorDialog()
	m.seqDialog()
	m.runtimeDialog()
	m.enhanceLogsDialog()
	m.subStoreDialog()
}

// cardGrid lays n cards out in as many columns of at least min DIPs as fit.
func (m *mainUI) cardGrid(key any, least float32, n int, card func(i int)) {
	idxs := make([]int, n)
	for i := range n {
		idxs[i] = i
	}
	flipGrid(m, key, 12, func(w float32) int { return int((w + 12) / (least + 12)) }, gridReflowOut, idxs,
		func(i int) int { return i }, func(i int, box ui.Element) { box.Children(func() { card(i) }) })
}

// cardGridItems is a cardGrid whose cards are driven by a reactive slice of items:
// they glide to their new places as they are sorted, added or removed, and as the grid gains or loses columns.
func cardGridItems[T any, K comparable, V ui.ListValue[T]](m *mainUI, key any, least float32, items V, id func(T) K, card func(it T)) {
	flipGrid(m, key, 12, func(w float32) int { return int((w + 12) / (least + 12)) }, gridReflowOut, items, id,
		func(it T, box ui.Element) { box.Children(func() { card(it) }) })
}

func (m *mainUI) importURL() {
	s := &m.profs
	s.ensure()
	m.importText(strings.TrimSpace(s.url.Peek()))
}

func (m *mainUI) importClipboard() {
	m.importText(strings.TrimSpace(mygo.Clipboard.ReadText()))
}

func (m *mainUI) importText(text string) {
	s, a := &m.profs, m.a
	s.ensure()
	if strings.TrimSpace(text) == "" {
		m.notice(Notice{Level: "warning", Message: m.T("profiles.clipboardEmpty")})
		return
	}
	s.importing.Set(true)
	m.run(locales.ProfilesImportFailed(), func() error {
		pr, err := (Profiles{a}).ImportText(context.Background(), text)
		if err == nil {
			m.noticeImported(pr)
		}
		return err
	}, func(err error) {
		s.importing.Set(false)
		if err == nil {
			s.url.Set("")
		}
	})
}

// noticeImported tells that a profile was imported, and how many of its
// share links were left out when some could not be read.
func (m *mainUI) noticeImported(pr *profiles.Profile) {
	if pr.Skipped > 0 {
		m.notice(Notice{Level: "warning", Message: locales.ProfilesImported(), Detail: pr.Name + " · " + m.T("profiles.skippedLinks", "n", pr.Skipped)})
		return
	}
	m.notice(Notice{Level: "success", Message: locales.ProfilesImported(), Detail: pr.Name})
}

// profileTile is a profile: what it is, how much of it is used, and what
// can be done with it.
func (m *mainUI) profileTile(uid string, prFn func() profiles.Profile) {
	c := ui.Current()
	s, a := &m.profs, m.a
	currentFn := func() bool { return uid == m.pvRead().Current }

	act := func(key, failure, success string, fn func() error) {
		s.busy[uid] = key
		m.bumpMap(s.busyVer)
		m.run(failure, fn, func(err error) {
			delete(s.busy, uid)
			m.bumpMap(s.busyVer)
			if err == nil && success != "" {
				m.notice(Notice{Level: "success", Message: success})
			}
		})
	}
	update := func(viaProxy *bool) {
		act("update", locales.ProfilesUpdateFailed(), locales.ProfilesUpdated(), func() error {
			_, err := (Profiles{a}).Update(context.Background(), uid, viaProxy)
			return err
		})
	}
	activate := func() {
		if !ui.Untrack(currentFn) {
			act("activate", locales.ProfilesActivateFailed(), "", func() error { return Profiles{a}.Activate(context.Background(), uid) })
		}
	}

	hotCard := ui.NewSignal(false)
	bgFn := func() style.Color {
		p := m.palette()
		if currentFn() {
			return p.AccentSoft.Over(p.Card)
		}
		if hotCard.Get() {
			return p.Surface2
		}
		return p.Card
	}
	card := ui.Column().Key(uid).Style(
		style.Grow(1), style.Padding(14), style.Gap(10), style.Radius(tileRadius),
		style.Background(bgFn),
		style.Shadow(style.BoxShadow{Color: style.RGBA(0, 0, 0, 0)}),
		style.Hover(
			style.Shadow(style.BoxShadow{X: 0, Y: 4, Blur: 14, Color: style.RGBA(0, 0, 0, 0.08)}),
		),
		hoverFade,
	)
	card.OnHover(hotCard.Set)
	card.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerPress && ev.Button == 0 && ev.Clicks >= 2 {
			activate()
		}
	})

	card.Children(func() {
		ui.Row().Style(style.Gap(8), style.Align(style.Start)).Children(func() {
			ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(4)).Children(func() {
				ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
					ui.Text(func() string { return prFn().Name }).Style(style.FontSize(14), style.FontWeight(650), style.SingleLine(true), style.Shrink(1))
					ui.Show(currentFn, func() {
						ui.Icon(icCheckCircle2).Style(style.FontSize(15), style.TextColor(m.cAccentFg))
					})
				})
				ui.Row().Style(style.Gap(5), style.Align(style.Center), style.Wrap(true)).Children(func() {
					ui.DynamicOn(func() string {
						if prFn().Type == "remote" {
							return "remote"
						}
						return "local"
					}, func(typ string) {
						if typ == "remote" {
							m.badge(locales.ProfilesRemote, "info")
						} else {
							m.badge(locales.ProfilesLocal, "")
						}
					})
					ui.Show(func() bool { return prFn().Converted }, func() {
						m.badge(locales.ProfilesConverted, "")
					})
					ui.Show(func() bool { return m.pvRead().DNS[uid] }, func() {
						m.badge("DNS", "info")
					})
					ui.Show(func() bool { return prFn().Proxies > 0 }, func() {
						ui.Text(func() string { return locales.ProfilesNodes(fmt.Sprint(prFn().Proxies)) }).Style(style.FontSize(11.5), style.TextColor(m.cFaint))
					})
				})
			})
			more := m.iconButton("more", icMoreHorizontal, "")
			more.PopoverMenuButton(func(menu *ui.Menu) {
				pr := ui.Untrack(prFn)
				pv := m.pv
				current := pr.UID == pv.Current
				menu.Item(locales.ProfilesEditInfo()).OnClick(func() { m.openProfileDialog(&pr) })
				menu.Item(locales.ProfilesEditFile()).OnClick(func() { m.openEditor(uid, pr.Name, false) })
				menu.Separator()
				for _, k := range []string{"rules", "proxies", "groups", "merge", "script"} {
					extKind := k
					menu.Item(m.T("profiles.ext." + extKind)).OnClick(func() { m.openExtension(&pr, extKind) })
				}
				menu.Separator()
				if pr.Type == "remote" {
					menu.Item(locales.ProfilesUpdate()).OnClick(func() { update(nil) })
					menu.Item(locales.ProfilesUpdateViaProxy()).OnClick(func() {
						t := true
						update(&t)
					})
					menu.Item(locales.ProfilesCopyUrl()).OnClick(func() {
						mygo.Clipboard.WriteText(pr.URL)
						c.Toast(locales.CommonCopied())
					})
					if pr.Prev != nil {
						prevProxies := pr.Prev.Proxies
						menu.Item(locales.ProfilesRollback(fmtDate(pr.Prev.Updated))).OnClick(func() {
							m.confirm(locales.ProfilesRollbackTitle(), locales.ProfilesRollbackMsg(fmt.Sprint(prevProxies)), locales.ProfilesRollbackOk(), func() {
								act("update", locales.CommonFailed(), locales.ProfilesRolledBack(), func() error { _, err := (Profiles{a}).Rollback(context.Background(), uid); return err })
							})
						})
					}
				}
				if pr.Home != "" {
					home := pr.Home
					menu.Item(locales.ProfilesHome()).OnClick(func() { go mygo.Shell.OpenExternal(home) })
				}
				dns := pv.DNS[uid]
				label := locales.ProfilesDnsOn()
				if dns {
					label = locales.ProfilesDnsOff()
				}
				menu.Item(label).OnClick(func() {
					set := func() {
						m.run(locales.CommonFailed(), func() error { return Profiles{a}.SetDNSOverride(context.Background(), uid, !dns) }, nil)
					}
					if !dns && (Profiles{a}).HasDNS(context.Background(), uid) {
						m.confirm(locales.ProfilesDnsWarnTitle(), locales.ProfilesDnsWarn(), locales.ProfilesDnsOn(), set)
					} else {
						set()
					}
				})
				menu.Item(locales.ProfilesExport()).OnClick(func() {
					m.run(locales.CommonFailed(), func() error { _, err := (Profiles{a}).Export(context.Background(), uid); return err }, nil)
				})
				menu.Separator()
				menu.Item(locales.CommonDelete()).Danger().OnClick(func() {
					msg := locales.ProfilesDeleteMsg(pr.Name)
					if current {
						msg += " " + locales.ProfilesDeleteCurrent()
					}
					m.confirm(locales.ProfilesDeleteTitle(), msg, locales.CommonDelete(), func() {
						m.run(locales.CommonFailed(), func() error { return Profiles{a}.Delete(context.Background(), uid) }, nil)
					})
				})
				if i := slices.IndexFunc(pv.Items, func(x profiles.Profile) bool { return x.UID == uid }); len(pv.Items) > 1 {
					menu.Separator()
					move := func(d int) {
						order := make([]string, len(pv.Items))
						for k, it := range pv.Items {
							order[k] = it.UID
						}
						order[i], order[i+d] = order[i+d], order[i]
						m.run(locales.CommonFailed(), func() error { return Profiles{a}.Reorder(context.Background(), order) }, nil)
					}
					if i > 0 {
						menu.Item(locales.ProfilesMoveUp()).OnClick(func() { move(-1) })
					}
					if i < len(pv.Items)-1 {
						menu.Item(locales.ProfilesMoveDown()).OnClick(func() { move(1) })
					}
				}
			}, menuOptions())
		})

		ui.Show(func() bool { return prFn().Desc != "" }, func() {
			ui.Text(func() string { return prFn().Desc }).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
		})

		usageFn := func() (int64, int64, int64, bool) {
			pr := prFn()
			if pr.Usage == nil {
				return 0, 0, 0, false
			}
			used, total, exp := pr.Usage.Upload+pr.Usage.Download, pr.Usage.Total, pr.Usage.Expire
			expired := exp != 0 && time.Unix(exp, 0).Before(time.Now())
			return used, total, exp, expired
		}
		ui.Show(func() bool { _, total, _, _ := usageFn(); return total > 0 }, func() {
			m.progress(func() float64 {
				used, total, _, expired := usageFn()
				if expired {
					return 100
				}
				return fmtPercent(used, total)
			})
			ui.Row().Children(func() {
				ui.Text(func() string {
					used, total, _, _ := usageFn()
					return fmtBytes(used) + " / " + fmtBytes(total)
				}).Style(style.FontSize(11.5), style.TextColor(style.Palette.TextMuted), style.FontFeatures("tnum")).ContentTransition(numRoll)
				ui.Spacer()
				ui.Show(func() bool { _, _, exp, _ := usageFn(); return exp != 0 }, func() {
					ui.DynamicOn(func() bool { _, _, _, exp := usageFn(); return exp }, func(expired bool) {
						if expired {
							ui.Text(locales.ProfilesExpired).Style(style.FontSize(11.5), style.TextColor(style.Palette.Danger))
						} else {
							ui.Text(func() string {
								_, _, exp, _ := usageFn()
								return locales.ProfilesExpires(fmtDate(exp))
							}).Style(style.FontSize(11.5), style.TextColor(style.Palette.TextMuted))
						}
					})
				})
			})
		})

		ui.Show(func() bool { return prFn().LastError != "" }, func() {
			ui.Row().Style(style.Padding(6, 8), style.Gap(8), style.Radius(6), style.Background(m.cDangerSoft), style.Align(style.Center)).Children(func() {
				openFn := func() bool {
					_ = s.errOpenVer.Get()
					return s.errOpen[uid]
				}
				txt := ui.ButtonBase().Key("err").Style(style.Grow(1), style.Basis(0), style.MinWidth(0))
				pressable(txt)
				txt.Children(func() {
					ui.DynamicOn(openFn, func(open bool) {
						t := ui.Text(func() string { return locales.ProfilesLastError() + ": " + prFn().LastError }).
							Style(style.FontSize(12), style.TextColor(style.Palette.Danger),
								style.When(open, style.Wrap(true)),
								style.When(!open, style.SingleLine(true)),
							)
						if open {
							t.Selectable()
						} else {
							t.Tooltip(func() string { return prFn().LastError })
						}
					})
				})
				txt.OnClick(func() {
					s.errOpen[uid] = !s.errOpen[uid]
					m.bumpMap(s.errOpenVer)
				})
				ui.Show(func() bool {
					_ = s.busyVer.Get()
					return s.busy[uid] == "update"
				}, func() {
					ui.Spinner()
				}, func() {
					m.button("retry", locales.ProfilesRetry, nil, "ghost").Style(style.Height(24)).OnClick(func() { update(nil) })
				})
			})
		})

		ui.Spacer()
		ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
			whenFn := func() string {
				pr := prFn()
				pv := m.pvRead()
				when := m.relTime(time.Unix(pr.Updated, 0))
				if pr.Type != "remote" {
					when = locales.ProfilesEditedAgo(when)
				}
				if next, ok := pv.NextUpdates[uid]; ok && !next.IsZero() {
					when += " · " + locales.ProfilesNextShort(m.relTime(next))
				}
				return when
			}
			ui.Text(whenFn).Style(style.FontSize(11.5), style.TextColor(m.cFaint), style.SingleLine(true), style.Grow(1), style.Basis(0))
			ui.Show(func() bool { return prFn().Type == "remote" }, func() {
				m.spinButton("update", icRefreshCw, locales.ProfilesUpdate, func() bool {
					_ = s.busyVer.Get()
					return s.busy[uid] == "update"
				}).OnClick(func() { update(nil) })
			})
			ui.DynamicOn(func() string {
				if currentFn() {
					return "current"
				}
				_ = s.busyVer.Get()
				if s.busy[uid] == "activate" {
					return "activating"
				}
				return "idle"
			}, func(st string) {
				switch st {
				case "current":
					m.badge(locales.ProfilesInUse, "info")
				case "activating":
					ui.Spinner()
				default:
					m.button("use", locales.ProfilesUse, nil, "").Style(style.Height(26)).OnClick(func() {
						activate()
					})
				}
			})
		})
	})
}

// ---- The profile dialog ----

func (m *mainUI) openProfileDialog(pr *profiles.Profile) {
	s := &m.profs
	s.ensure()
	s.dlgBusy.Set(false)
	if pr == nil {
		s.dlgUID.Set("")
		s.dlgType.Set(0)
		s.dlgName.Set("")
		s.dlgDesc.Set("")
		s.dlgURL.Set("")
		s.dlgUA.Set("")
		s.dlgWithPxy.Set(false)
		s.dlgAuto.Set(true)
		s.dlgInsec.Set(false)
		s.dlgSuggst = 0
		s.dlgIntvl.Set("0")
		s.dlgTO.Set("60")
	} else {
		s.dlgUID.Set(pr.UID)
		s.dlgName.Set(pr.Name)
		s.dlgDesc.Set(pr.Desc)
		s.dlgURL.Set(pr.URL)
		s.dlgUA.Set(pr.Option.UserAgent)
		s.dlgWithPxy.Set(pr.Option.WithProxy)
		s.dlgAuto.Set(!pr.Option.NoAutoUpdate)
		s.dlgInsec.Set(pr.Option.Insecure)
		s.dlgSuggst = pr.Suggested
		if pr.Type != "remote" {
			s.dlgType.Set(1)
		} else {
			s.dlgType.Set(0)
		}
		s.dlgIntvl.Set(strconv.Itoa(pr.Option.UpdateInterval))
		s.dlgTO.Set(strconv.Itoa(cmp.Or(pr.Option.TimeoutSeconds, 60)))
	}
	s.dialog.Set(true)
}

// field is a labelled control, with a hint or an error under it.
func (m *mainUI) field(label, hint, errText any, control func()) {
	m.fieldBox(false, label, hint, errText, control)
}

// rowField is a field beside others in a row, which share its width
// between them. (A field in a column is as tall as it is: a basis of
// nothing along the column would leave it no height.)
func (m *mainUI) rowField(label, hint, errText any, control func()) {
	m.fieldBox(true, label, hint, errText, control)
}

func (m *mainUI) fieldBox(inRow bool, label, hint, errText any, control func()) {
	box := ui.Column().Style(style.Gap(5), style.Grow(1), style.MinWidth(0), style.When(inRow, style.Basis(0)))
	box.Children(func() {
		ui.Show(func() bool { return readStr(label) != "" }, func() {
			ui.Text(readStrFn(label)).Style(style.FontSize(12.5), style.FontWeight(550), style.TextColor(m.cText2))
		})
		control()
		// A mistake shows in place of the hint, fading across.
		ui.DynamicOn(func() string {
			if readStr(errText) != "" {
				return "err"
			}
			if readStr(hint) != "" {
				return "hint"
			}
			return ""
		}, func(which string) {
			switch which {
			case "err":
				ui.Text(readStrFn(errText)).Key("err").Style(style.FontSize(11.5), style.TextColor(style.Palette.Danger), noticeIn)
			case "hint":
				ui.Text(readStrFn(hint)).Key("hint").Style(style.FontSize(11.5), style.TextColor(style.Palette.TextMuted), noticeIn)
			}
		})
	})
}

// setting is a line of a list of settings: what it is, what it does, and
// its control at the end.
func (m *mainUI) setting(key any, label, desc any, control func()) {
	ui.Row().Key(key).Style(style.Padding(10, 14), style.Gap(14), style.MinHeight(48), style.Align(style.Center)).Children(func() {
		ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(2)).Children(func() {
			ui.Text(readStrFn(label)).Style(style.FontSize(13), style.FontWeight(550))
			ui.Show(func() bool { return readStr(desc) != "" }, func() {
				ui.Text(readStrFn(desc)).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
			})
		})
		control()
	})
}

// rows is a list of settings in a box, a hairline between them.
func (m *mainUI) rows(key any, fn func()) {
	ui.Column().Key(key).Style(style.Radius(tileRadius), style.Background(m.cCard)).
		Dividers(style.Rule{Width: 1, Color: style.Palette.Border}).Children(fn)
}

func (m *mainUI) profileDialog() {
	s, a := &m.profs, m.a
	s.ensure()

	editingFn := func() bool { return s.dlgUID.Get() != "" }
	remoteFn := func() bool { return s.dlgType.Get() == 0 }
	validURLFn := func() bool {
		if !remoteFn() {
			return true
		}
		u := strings.TrimSpace(s.dlgURL.Get())
		return (strings.HasPrefix(strings.ToLower(u), "http://") || strings.HasPrefix(strings.ToLower(u), "https://")) && !strings.ContainsAny(u, " \t\n")
	}

	m.modal("profile-dialog", s.dialog, func() {
		ui.Column().Style(style.Width(560), style.Gap(14)).Children(func() {
			ui.Text(func() string {
				if editingFn() {
					return locales.ProfilesEditInfo()
				}
				return locales.ProfilesNew()
			}).Style(style.FontSize(15), style.FontWeight(650))
			ui.Show(func() bool { return !editingFn() }, func() {
				m.segmentedFill("type", s.dlgType, nil, locales.ProfilesRemote, locales.ProfilesLocal)
			})
			ui.Row().Style(style.Gap(12)).Children(func() {
				nameHint := func() string {
					if remoteFn() && !editingFn() {
						return locales.ProfilesNameHint()
					}
					return ""
				}
				namePH := func() string {
					if remoteFn() && !editingFn() {
						return locales.ProfilesNameAuto()
					}
					return ""
				}
				m.rowField(locales.ProfilesName, nameHint, "", func() {
					ui.TextInput(s.dlgName).Placeholder(namePH).Key("name")
				})
				m.rowField(locales.ProfilesDesc, "", "", func() {
					ui.TextInput(s.dlgDesc).Key("desc")
				})
			})
			// The ways to fetch a remote profile fold in and away as the type changes.
			m.collapse("profile-remote", remoteFn, func() {
				errFn := func() string {
					if u := strings.TrimSpace(s.dlgURL.Get()); u != "" && !validURLFn() {
						return locales.ProfilesBadUrl()
					}
					return ""
				}
				m.field(locales.ProfilesUrl, "", errFn, func() {
					ui.TextArea(s.dlgURL).Placeholder("https://").Key("url").Style(style.Font("ui-monospace"), style.Height(64))
				})
				ui.Row().Style(style.Gap(12)).Children(func() {
					m.rowField(locales.ProfilesUserAgent, locales.ProfilesUserAgentHint, "", func() {
						ui.TextInput(s.dlgUA).Placeholder("mihomo/1.19 clash-verge/v2.4 MyGO-Clash").Key("ua")
					})
					intvlHint := func() string {
						if s.dlgIntvl.Get() == "0" && s.dlgSuggst > 0 {
							return locales.ProfilesIntervalFollow(fmt.Sprint(s.dlgSuggst))
						}
						return locales.ProfilesIntervalHint()
					}
					m.rowField(locales.ProfilesInterval, intvlHint, "", func() {
						ui.TextInput(s.dlgIntvl).Key("interval").Disabled(func() bool { return !s.dlgAuto.Get() }).Style(style.Width(140))
					})
				})
				ui.Row().Style(style.Gap(12)).Children(func() {
					m.rowField(locales.ProfilesTimeout, "", "", func() {
						ui.TextInput(s.dlgTO).Key("timeout").Style(style.Width(140))
					})
					ui.Box().Style(style.Grow(1), style.Basis(0))
				})
				m.rows("opts", func() {
					m.setting("proxy", locales.ProfilesWithProxy, locales.ProfilesWithProxyHint, func() {
						ui.Switch(s.dlgWithPxy, "")
					})
					m.setting("auto", locales.ProfilesAutoUpdate, locales.ProfilesAutoUpdateHint, func() {
						ui.Switch(s.dlgAuto, "")
					})
					ui.Row().Key("insecure").Style(style.Padding(10, 14), style.Gap(14), style.Align(style.Center)).Children(func() {
						ui.Column().Style(style.Grow(1), style.Basis(0), style.Gap(2)).Children(func() {
							ui.Text(locales.ProfilesInsecure).Style(style.FontSize(13), style.FontWeight(550))
							ui.Text(locales.ProfilesInsecureHint).Style(style.FontSize(12), style.TextColor(style.Palette.Warning))
						})
						ui.Switch(s.dlgInsec, "")
					})
				})
			})
		})
		ui.Row().Style(style.Gap(8), style.Justify(style.End), style.Padding(4, 0, 4, 0)).Children(func() {
			m.button("cancel", locales.CommonCancel, nil, "").OnClick(func() {
				s.dialog.Set(false)
			})
			saveLabelFn := func() string {
				switch {
				case editingFn():
					return locales.CommonSave()
				case remoteFn():
					return locales.ProfilesImport()
				}
				return locales.CommonCreate()
			}
			ui.Show(s.dlgBusy, func() {
				ui.Spinner()
			}, func() {
				m.button("save", saveLabelFn, nil, "primary").Disabled(func() bool { return !validURLFn() }).OnClick(func() {
					opt := profiles.Option{
						UserAgent:    s.dlgUA.Peek(),
						WithProxy:    s.dlgWithPxy.Peek(),
						NoAutoUpdate: !s.dlgAuto.Peek(),
						Insecure:     s.dlgInsec.Peek(),
					}
					opt.UpdateInterval, _ = strconv.Atoi(strings.TrimSpace(s.dlgIntvl.Peek()))
					opt.TimeoutSeconds, _ = strconv.Atoi(strings.TrimSpace(s.dlgTO.Peek()))
					name, desc, url, uid := s.dlgName.Peek(), s.dlgDesc.Peek(), s.dlgURL.Peek(), s.dlgUID.Peek()
					remote := s.dlgType.Peek() == 0
					typ := "remote"
					if !remote {
						typ = "local"
					}
					failure := locales.ProfilesImportFailed()
					if uid != "" {
						failure = locales.ProfilesSaveFailed()
					}
					s.dlgBusy.Set(true)
					m.run(failure, func() error {
						if uid != "" {
							patch := profiles.Patch{Name: &name, Desc: &desc, Option: &opt}
							if typ == "remote" {
								patch.URL = &url
							}
							_, err := (Profiles{a}).Patch(context.Background(), uid, patch)
							return err
						}
						_, err := (Profiles{a}).Create(context.Background(), profiles.NewProfile{Type: typ, Name: name, Desc: desc, URL: url, Option: opt})
						return err
					}, func(err error) {
						s.dlgBusy.Set(false)
						if err == nil {
							s.dialog.Set(false)
						}
					})
				})
			})
		})
	})
}

// ---- The text editor ----

func (m *mainUI) openEditor(uid, name string, readOnly bool) {
	s, a := &m.profs, m.a
	s.ensure()
	s.editUID, s.editName, s.editRO = uid, name, readOnly
	s.code.Set(nil)
	s.codeLogs.Set(nil)
	s.codeBusy.Set(false)
	s.editSeq.Update(func(v uint64) uint64 { return v + 1 })
	s.edit.Set(true)
	win := m.window()
	go func() {
		text, err := (Profiles{a}).Content(context.Background(), uid)
		logs, _ := (Profiles{a}).Logs(context.Background())
		if win == nil {
			return
		}
		win.Update(func() {
			if err != nil {
				s.edit.Set(false)
				m.notices = append(m.notices, Notice{Level: "error", Message: locales.ProfilesReadFailed(), Detail: err.Error()})
				m.noticeVer.Update(func(v uint64) uint64 { return v + 1 })
				return
			}
			s.code.Set(newCode(text, langOf(uid, text), readOnly))
			s.codeLogs.Set(logs[uid])
		})
	}()
}

// langOf guesses whether an item is a script, by its UID or what it holds.
func langOf(uid, text string) string {
	if uid == "Script" || strings.Contains(text, "function main") {
		return "script.js"
	}
	return "config.yaml"
}

func newCode(text, file string, readOnly bool) *editor.State {
	buf := editor.NewBuffer(text)
	buf.SetLanguage(editor.LanguageFor(file))
	return &editor.State{Buffer: buf, ReadOnly: readOnly, TabSize: 2, SoftWrap: true}
}

func (m *mainUI) editorDialog() {
	s, a := &m.profs, m.a
	s.ensure()

	dirtyFn := func() bool {
		st := s.code.Get()
		if st == nil || st.Buffer == nil {
			return false
		}
		_ = st.Version()
		return st.Buffer.Modified()
	}
	save := func() {
		st := s.code.Peek()
		if st == nil || !st.Buffer.Modified() || s.codeBusy.Peek() {
			return
		}
		s.codeBusy.Set(true)
		uid, text, buf := s.editUID, st.Buffer.String(), st.Buffer
		win := m.window()
		go func() {
			err := Profiles{a}.SaveContent(context.Background(), uid, text)
			logs, _ := (Profiles{a}).Logs(context.Background())
			if win == nil {
				return
			}
			win.Update(func() {
				s.codeBusy.Set(false)
				if err != nil {
					m.notices = append(m.notices, Notice{Level: "error", Message: locales.ProfilesSaveFailed(), Detail: err.Error()})
					m.noticeVer.Update(func(v uint64) uint64 { return v + 1 })
					return
				}
				buf.MarkSaved()
				st.Refresh()
				s.codeLogs.Set(logs[uid])
				m.notices = append(m.notices, Notice{Level: "success", Message: locales.ProfilesSaved()})
				m.noticeVer.Update(func(v uint64) uint64 { return v + 1 })
			})
		}()
	}

	dlgOpen := ui.NewSignal(false)
	var closing bool
	ui.Watch(s.edit.Get, func(on, _ bool) {
		closing = !on
		dlgOpen.Set(on)
	})
	closeIt := func() {
		if ui.Untrack(dirtyFn) {
			m.confirm(locales.ProfilesDiscardTitle(), locales.ProfilesDiscard(), locales.ProfilesDiscardOk(), func() {
				closing = true
				s.edit.Set(false)
			})
			return
		}
		closing = true
		s.edit.Set(false)
	}
	ui.Watch(dlgOpen.Get, func(open, prev bool) {
		if prev && !open && !closing && s.edit.Peek() {
			if ui.Untrack(dirtyFn) {
				dlgOpen.Set(true)
				closeIt()
			} else {
				s.edit.Set(false)
			}
		}
	})

	m.modalPanel("editor", dlgOpen, nil, func(panel ui.Element) {
		panel.OverlayShortcut(ui.Cmd, ui.KeyS, save)
		panel.OverlayShortcut(0, ui.KeyEscape, closeIt)
		ui.Column().Style(style.Width(900), style.Height(600), style.Gap(10)).Children(func() {
			ui.Text(func() string { _ = s.editSeq.Get(); return s.editName }).Style(style.FontSize(15), style.FontWeight(650), style.SingleLine(true))
			box := ui.Column().Style(style.Grow(1), style.Basis(0), style.Radius(8), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Overflow(style.Clip))
			box.Children(func() {
				ui.DynamicOn(s.code.Get, func(st *editor.State) {
					if st == nil {
						ui.Column().Style(style.Grow(1), style.Align(style.Center), style.Justify(style.Center)).Children(func() { ui.Spinner() })
						return
					}
					editor.View(st).Key(s.editUID).Style(style.Grow(1), style.Width(style.Fill)).AutoFocus()
				})
			})
			ui.Show(func() bool { return len(s.codeLogs.Get()) > 0 }, func() {
				gutter(ui.ScrollView().Style(style.MaxHeight(130), style.Gap(4)), 14).Children(func() { m.enhanceLog(s.codeLogs.Get) })
			})
			ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
				hintFn := func() string {
					_ = s.editSeq.Get()
					switch {
					case s.editRO:
						return locales.ProfilesReadOnly()
					case dirtyFn():
						return locales.ProfilesUnsaved()
					}
					return "⌘S " + locales.CommonSave()
				}
				ui.Text(hintFn).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.Grow(1))
				m.button("close", locales.CommonClose, nil, "").OnClick(closeIt)
				ui.Show(func() bool { _ = s.editSeq.Get(); return !s.editRO }, func() {
					ui.Show(s.codeBusy, func() {
						ui.Spinner()
					}, func() {
						m.button("save", locales.CommonSave, nil, "primary").Disabled(func() bool { return !dirtyFn() }).OnClick(save)
					})
				})
			})
		})
	})
}

// enhanceLog lists what an extension left in its log.
func (m *mainUI) enhanceLog(logsFn func() []enhance.LogEntry) {
	ui.Dynamic(func() {
		for i, l := range logsFn() {
			tone := "info"
			switch l.Level {
			case "exception", "error":
				tone = "danger"
			case "warn":
				tone = "warning"
			}
			ui.Row().Key(i).Style(style.Gap(8), style.Align(style.Start)).Children(func() {
				m.badge(l.Level, tone)
				ui.Text(l.Message).Style(style.FontSize(12), style.Font("ui-monospace"), style.Grow(1), style.Basis(0)).Selectable()
			})
		}
	})
}

// ---- Extensions ----

func (m *mainUI) openExtension(pr *profiles.Profile, kind string) {
	m.openExt(pr.UID, pr.UID, m.T("profiles.ext."+kind)+" · "+pr.Name, kind, nil)
}

// openExt opens the kind extension of owner (a profile's UID, or "Rules"
// for the quick rules), whose names are prof's; draft, if any, fills the
// form of a new rule.
func (m *mainUI) openExt(owner, prof, title, kind string, draft *[2]string) {
	s, a := &m.profs, m.a
	s.ensure()
	win := m.window()
	go func() {
		uid, err := (Profiles{a}).Extension(context.Background(), owner, kind)
		if err != nil {
			m.notice(Notice{Level: "error", Message: locales.CommonFailed(), Detail: err.Error()})
			return
		}
		if kind == "merge" || kind == "script" {
			if win != nil {
				win.Update(func() { m.openEditor(uid, title, false) })
			}
			return
		}
		seq, err1 := (Profiles{a}).Seq(context.Background(), uid)
		names, err2 := (Profiles{a}).Names(context.Background(), prof)
		var own []string
		var err3 error
		switch kind {
		case "rules":
			own, err3 = (Profiles{a}).RulesOf(context.Background(), prof)
		case "proxies":
			own = names.Proxies
		default:
			own = names.Groups
		}
		if err := cmp.Or(err1, err2, err3); err != nil {
			m.notice(Notice{Level: "error", Message: locales.ProfilesReadFailed(), Detail: err.Error()})
			return
		}
		orig, _ := json.Marshal(seq)
		if win == nil {
			return
		}
		win.Update(func() {
			s.seqUID, s.seqProf, s.seqKind, s.seqName = uid, prof, kind, title
			s.seqPatch, s.seqOrig, s.seqNames, s.seqOwn = &seq, string(orig), names, own
			s.seqTab.Set(0)
			s.seqQ.Set("")
			s.seqBusy.Set(false)
			if draft != nil {
				s.ruleType.Set(draft[0])
				s.rulePayload.Set(draft[1])
			} else {
				s.ruleType.Set("DOMAIN-SUFFIX")
				s.rulePayload.Set("")
			}
			s.ruleTarget.Set("DIRECT")
			s.ruleNoRes.Set(false)
			s.groupName.Set("")
			s.groupKind.Set("select")
			s.groupURL.Set("https://www.gstatic.com/generate_204")
			s.groupFilter.Set("")
			s.links.Set("")
			s.members = nil
			s.membersVer.Update(func(v uint64) uint64 { return v + 1 })
			s.seqVer.Update(func(v uint64) uint64 { return v + 1 })
			s.seqOpenSeq.Update(func(v uint64) uint64 { return v + 1 })
			s.seq.Set(true)
		})
	}()
}

func seqLabel(it any) string {
	switch v := it.(type) {
	case string:
		return v
	case map[string]any:
		if n, ok := v["name"]; ok {
			return fmt.Sprint(n)
		}
		b, _ := json.Marshal(v)
		return string(b)
	}
	return fmt.Sprint(it)
}

func seqSub(it any) string {
	o, ok := it.(map[string]any)
	if !ok {
		return ""
	}
	var parts []string
	if t, ok := o["type"]; ok {
		parts = append(parts, fmt.Sprint(t))
	}
	if sv, ok := o["server"]; ok {
		parts = append(parts, fmt.Sprintf("%v:%v", sv, cmp.Or(fmt.Sprint(o["port"]), "")))
	}
	if ps, ok := o["proxies"].([]any); ok {
		parts = append(parts, fmt.Sprintf("%d members", len(ps)))
	}
	return strings.Join(parts, " · ")
}

func (m *mainUI) seqDialog() {
	s, a := &m.profs, m.a
	s.ensure()

	dirtyFn := func() bool {
		_ = s.seqVer.Get()
		if s.seqPatch == nil {
			return false
		}
		cur, _ := json.Marshal(s.seqPatch)
		return string(cur) != s.seqOrig
	}
	listPtr := func() *[]any {
		if s.seqPatch == nil {
			return nil
		}
		if s.seqTab.Peek() == 1 {
			return &s.seqPatch.Append
		}
		return &s.seqPatch.Prepend
	}
	add := func(items ...any) {
		if l := listPtr(); l != nil {
			*l = append(*l, items...)
			s.seqVer.Update(func(v uint64) uint64 { return v + 1 })
		}
	}

	dlgOpen := ui.NewSignal(false)
	var closing bool
	ui.Watch(s.seq.Get, func(on, _ bool) {
		closing = !on
		dlgOpen.Set(on && s.seqPatch != nil)
	})
	leave := func(then func()) {
		if ui.Untrack(dirtyFn) {
			m.confirm(locales.ProfilesDiscardTitle(), locales.ProfilesDiscard(), locales.ProfilesDiscardOk(), then)
			return
		}
		then()
	}
	closeIt := func() {
		leave(func() {
			closing = true
			s.seq.Set(false)
		})
	}
	ui.Watch(dlgOpen.Get, func(open, prev bool) {
		if prev && !open && !closing && s.seq.Peek() {
			if ui.Untrack(dirtyFn) {
				dlgOpen.Set(true)
				closeIt()
			} else {
				s.seq.Set(false)
			}
		}
	})

	m.modalPanel("seq", dlgOpen, nil, func(panel ui.Element) {
		panel.OverlayShortcut(0, ui.KeyEscape, closeIt)
		ui.Column().Style(style.Width(640), style.MaxHeight(640), style.Gap(12)).Children(func() {
			ui.Text(func() string { _ = s.seqOpenSeq.Get(); return s.seqName }).Style(style.FontSize(15), style.FontWeight(650), style.SingleLine(true))
			m.tabs("tabs", s.seqTab, nil,
				func() string {
					_ = s.seqVer.Get()
					if s.seqPatch == nil {
						return ""
					}
					return fmt.Sprintf("%s (%d)", locales.EditorPrepend(), len(s.seqPatch.Prepend))
				},
				func() string {
					_ = s.seqVer.Get()
					if s.seqPatch == nil {
						return ""
					}
					return fmt.Sprintf("%s (%d)", locales.EditorAppend(), len(s.seqPatch.Append))
				},
				func() string {
					_ = s.seqVer.Get()
					if s.seqPatch == nil {
						return ""
					}
					return fmt.Sprintf("%s (%d)", locales.EditorDelete(), len(s.seqPatch.Delete))
				},
			)
			ui.Text(func() string {
				return m.T("editor." + []string{"prepend", "append", "delete"}[s.seqTab.Get()] + "Hint")
			}).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted)).ContentTransition(ui.ContentTransition{})

			// What deletes is another form than what adds: it slides in.
			formKey := func() int {
				_ = s.seqOpenSeq.Get()
				if s.seqTab.Get() == 2 {
					return 1
				}
				return 0
			}
			m.switchPane("seq-form", formKey, 0, func() {
				form := ui.Column().Style(style.Padding(12), style.Gap(8), style.Radius(14), style.Background(m.cSurface2))
				isDelete := ui.Untrack(func() bool { return s.seqTab.Peek() == 2 })
				switch {
				case isDelete:
					form.Children(func() {
						ui.SearchField(s.seqQ).Placeholder(locales.CommonSearch).Key("q")
						ui.ScrollView().Style(style.MaxHeight(200), style.PaddingEnd(12)).Children(func() {
							ui.Dynamic(func() {
								_ = s.seqOpenSeq.Get()
								_ = s.seqVer.Get()
								q := strings.ToLower(s.seqQ.Get())
								n := 0
								pt := s.seqPatch
								if pt == nil {
									return
								}
								for _, name := range s.seqOwn {
									if q != "" && !strings.Contains(strings.ToLower(name), q) {
										continue
									}
									n++
									rowName := name
									onSig := ui.NewSignal(slices.Contains(pt.Delete, rowName))
									ui.Checkbox(onSig, rowName).Key(rowName).OnChange(func() {
										if onSig.Peek() {
											pt.Delete = append(pt.Delete, rowName)
										} else {
											pt.Delete = slices.DeleteFunc(pt.Delete, func(x string) bool { return x == rowName })
										}
										s.seqVer.Update(func(v uint64) uint64 { return v + 1 })
									})
								}
								if n == 0 {
									ui.Text(locales.EditorNothing).Style(style.TextColor(style.Palette.TextMuted), style.Padding(8))
								}
							})
						})
					})
				case s.seqKind == "rules":
					form.Children(func() { m.ruleForm(add) })
				case s.seqKind == "proxies":
					form.Children(func() {
						ui.TextArea(s.links).Placeholder(locales.EditorLinksHint).Key("links").Style(style.Font("ui-monospace"), style.Height(80))
						ui.Row().Style(style.Justify(style.End)).Children(func() {
							m.button("add", locales.EditorAddLinks, icPlus, "primary").Disabled(func() bool {
								return strings.TrimSpace(s.links.Get()) == ""
							}).OnClick(func() {
								items, err := (Profiles{a}).ParseLinks(s.links.Peek())
								if err != nil {
									m.notice(Notice{Level: "error", Message: locales.EditorParseFailed(), Detail: err.Error()})
									return
								}
								for _, it := range items {
									add(it)
								}
								s.links.Set("")
								m.notice(Notice{Level: "success", Message: locales.EditorParsed(fmt.Sprint(len(items)))})
							})
						})
					})
				default:
					form.Children(func() { m.groupForm(add) })
				}
			})

			ui.ScrollView().Key("items").Style(
				style.Grow(1), style.Basis(0), style.MinHeight(120), style.Radius(10),
				style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.PaddingEnd(10),
			).Children(func() {
				// Each tab's items slide in from its side.
				m.switchPane("seq-items", s.seqTab, 0, func() {
					ui.Dynamic(func() {
						_ = s.seqOpenSeq.Get()
						_ = s.seqVer.Get()
						pt := s.seqPatch
						if pt == nil {
							return
						}
						tab := ui.Untrack(s.seqTab.Peek)
						var items []any
						if tab == 2 {
							for _, d := range pt.Delete {
								items = append(items, d)
							}
						} else if tab == 1 {
							items = pt.Append
						} else {
							items = pt.Prepend
						}
						if len(items) == 0 {
							m.empty(locales.EditorEmpty, nil)
							return
						}
						for idx, item := range items {
							i, it := idx, item
							ui.Row().Key(i).Style(
								style.Padding(6, 10), style.Gap(8), style.Align(style.Center),
								style.BorderColor(func() style.Color { return style.Palette.Border.Alpha(0.6) }),
								style.BorderWidth(0, 0, 1, 0),
							).Children(func() {
								m.badge(strconv.Itoa(i+1), "")
								ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0)).Children(func() {
									ui.Text(seqLabel(it)).Style(style.FontSize(12), style.Font("ui-monospace"), style.SingleLine(true))
									if sub := seqSub(it); sub != "" {
										ui.Text(sub).Style(style.FontSize(11), style.TextColor(m.cFaint), style.SingleLine(true))
									}
								})
								if tab != 2 {
									l := listPtr()
									m.iconButton("up", icArrowUp, "").Disabled(i == 0).OnClick(func() {
										(*l)[i], (*l)[i-1] = (*l)[i-1], (*l)[i]
										s.seqVer.Update(func(v uint64) uint64 { return v + 1 })
									})
									m.iconButton("down", icArrowDown, "").Disabled(i == len(items)-1).OnClick(func() {
										(*l)[i], (*l)[i+1] = (*l)[i+1], (*l)[i]
										s.seqVer.Update(func(v uint64) uint64 { return v + 1 })
									})
								}
								m.iconButton("del", icTrash2, "").OnClick(func() {
									if tab == 2 {
										pt.Delete = slices.Delete(pt.Delete, i, i+1)
									} else {
										l := listPtr()
										*l = slices.Delete(*l, i, i+1)
									}
									s.seqVer.Update(func(v uint64) uint64 { return v + 1 })
								})
							})
						}
					})
				})
			})

			ui.Show(func() bool {
				_ = s.seqOpenSeq.Get()
				return s.seqKind == "rules" && s.seqTab.Get() != 2
			}, func() {
				ui.Text(locales.EditorRuleOrder).Style(style.FontSize(11.5), style.TextColor(style.Palette.TextMuted))
			})
			ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
				m.button("yaml", locales.EditorEditYaml, icCode2, "ghost").OnClick(func() {
					uid, name := s.seqUID, s.seqName
					leave(func() {
						closing = true
						s.seq.Set(false)
						m.openEditor(uid, name, false)
					})
				})
				ui.Spacer()
				m.button("cancel", locales.CommonCancel, nil, "").OnClick(closeIt)
				ui.Show(s.seqBusy, func() {
					ui.Spinner()
				}, func() {
					m.button("save", locales.CommonSave, nil, "primary").OnClick(func() {
						if s.seqPatch == nil {
							return
						}
						s.seqBusy.Set(true)
						uid, patch := s.seqUID, *s.seqPatch
						m.run(locales.ProfilesSaveFailed(), func() error { return Profiles{a}.SaveSeq(context.Background(), uid, patch) }, func(err error) {
							s.seqBusy.Set(false)
							if err == nil {
								closing = true
								s.seq.Set(false)
								m.notice(Notice{Level: "success", Message: locales.ProfilesSaved()})
							}
						})
					})
				})
			})
		})
	})
}

// ruleForm adds a rule: its type, what it matches, and where it sends it.
func (m *mainUI) ruleForm(add func(...any)) {
	s := &m.profs
	targets := slices.Concat(s.seqNames.Groups, s.seqNames.Builtin, s.seqNames.Proxies)
	matchFn := func() bool { return s.ruleType.Get() == "MATCH" }
	submit := func() {
		rt := s.ruleType.Peek()
		target := s.ruleTarget.Peek()
		payload := strings.TrimSpace(s.rulePayload.Peek())
		parts := []string{rt, payload, target}
		if rt == "MATCH" {
			parts = []string{rt, target}
		}
		if s.ruleNoRes.Peek() && slices.Contains(noResolveTypes, rt) {
			parts = append(parts, "no-resolve")
		}
		add(strings.Join(parts, ","))
		s.rulePayload.Set("")
	}
	ui.Row().Style(style.Gap(8), style.Align(style.Center), style.Wrap(true)).Children(func() {
		dropdown(s.ruleType, ruleTypes).Style(style.Width(170))
		ui.Show(func() bool { return !matchFn() }, func() {
			ui.TextInput(s.rulePayload).Placeholder(locales.EditorPayload).OnSubmit(func() {
				if strings.TrimSpace(s.rulePayload.Peek()) != "" {
					submit()
				}
			}).Key("payload").Style(style.Grow(1), style.MinWidth(160))
		})
		dropdown(s.ruleTarget, targets).Style(style.Width(170))
		ui.Show(func() bool { return slices.Contains(noResolveTypes, s.ruleType.Get()) }, func() {
			ui.Checkbox(s.ruleNoRes, "no-resolve").Key("nr")
		})
		m.button("add", locales.CommonAdd, icPlus, "primary").Disabled(func() bool {
			return !matchFn() && strings.TrimSpace(s.rulePayload.Get()) == ""
		}).OnClick(submit)
	})
}

// groupForm adds a proxy group of the members chosen.
func (m *mainUI) groupForm(add func(...any)) {
	s := &m.profs
	testsFn := func() bool {
		k := s.groupKind.Get()
		return k == "url-test" || k == "fallback" || k == "load-balance"
	}
	ui.Row().Style(style.Gap(8)).Children(func() {
		ui.TextInput(s.groupName).Placeholder(locales.EditorGroupName).Key("name").Style(style.Grow(1))
		dropdown(s.groupKind, groupKinds).Style(style.Width(150))
	})
	ui.Show(testsFn, func() {
		ui.TextInput(s.groupURL).Placeholder("https://www.gstatic.com/generate_204").Key("url")
	})
	ui.SearchField(s.groupFilter).Placeholder(locales.EditorMembers).Key("filter").Style(style.Width(260))
	all := slices.Concat(s.seqNames.Builtin[:min(2, len(s.seqNames.Builtin))], s.seqNames.Groups, s.seqNames.Proxies)
	filteredFn := func() []string {
		f := strings.ToLower(s.groupFilter.Get())
		if f == "" {
			return all
		}
		var out []string
		for _, n := range all {
			if strings.Contains(strings.ToLower(n), f) {
				out = append(out, n)
			}
		}
		return out
	}
	ui.ScrollView().Style(style.MaxHeight(140), style.PaddingEnd(12)).Children(func() {
		ui.Row().Style(style.Wrap(true), style.Gap(6)).Children(func() {
			ui.For(filteredFn, func(n string) string { return n }, func(n string) {
				onFn := func() bool {
					_ = s.membersVer.Get()
					return slices.Contains(s.members, n)
				}
				m.chip(n, n, onFn).OnClick(func() {
					if slices.Contains(s.members, n) {
						s.members = slices.DeleteFunc(s.members, func(x string) bool { return x == n })
					} else {
						s.members = append(s.members, n)
					}
					s.membersVer.Update(func(v uint64) uint64 { return v + 1 })
				})
			})
		})
	})
	ui.Row().Style(style.Justify(style.End)).Children(func() {
		m.button("add", func() string {
			_ = s.membersVer.Get()
			return locales.EditorAddGroup(fmt.Sprint(len(s.members)))
		}, icPlus, "primary").Disabled(func() bool {
			_ = s.membersVer.Get()
			return strings.TrimSpace(s.groupName.Get()) == "" || len(s.members) == 0
		}).OnClick(func() {
			kind := s.groupKind.Peek()
			g := map[string]any{"name": strings.TrimSpace(s.groupName.Peek()), "type": kind, "proxies": slices.Clone(s.members)}
			if kind == "url-test" || kind == "fallback" || kind == "load-balance" {
				g["url"], g["interval"] = s.groupURL.Peek(), 300
			}
			add(g)
			s.groupName.Set("")
			s.members = nil
			s.membersVer.Update(func(v uint64) uint64 { return v + 1 })
		})
	})
}

// ---- The configuration that runs, the logs of extensions, Sub-Store ----

func (m *mainUI) openRuntime() {
	s, a := &m.profs, m.a
	s.ensure()
	s.code.Set(nil)
	s.runtime.Set(true)
	win := m.window()
	go func() {
		text, err := (Profiles{a}).RuntimeYAML(context.Background())
		if win == nil {
			return
		}
		win.Update(func() {
			if err != nil {
				s.runtime.Set(false)
				m.notices = append(m.notices, Notice{Level: "error", Message: locales.ProfilesReadFailed(), Detail: err.Error()})
				m.noticeVer.Update(func(v uint64) uint64 { return v + 1 })
				return
			}
			s.code.Set(newCode(text, "runtime.yaml", true))
		})
	}()
}

func (m *mainUI) runtimeDialog() {
	c := ui.Current()
	s := &m.profs
	s.ensure()
	m.modal("runtime", s.runtime, func() {
		ui.Column().Style(style.Width(900), style.Height(600), style.Gap(10)).Children(func() {
			ui.Text(locales.ProfilesRuntime).Style(style.FontSize(15), style.FontWeight(650))
			ui.Column().Style(style.Grow(1), style.Basis(0), style.Radius(8), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Overflow(style.Clip)).Children(func() {
				ui.DynamicOn(s.code.Get, func(st *editor.State) {
					if st == nil {
						ui.Column().Style(style.Grow(1), style.Align(style.Center), style.Justify(style.Center)).Children(func() { ui.Spinner() })
						return
					}
					editor.View(st).Key("rt").Style(style.Grow(1), style.Width(style.Fill))
				})
			})
			ui.Row().Style(style.Justify(style.End)).Children(func() {
				m.button("copy", locales.CommonCopy, icCopy, "").Disabled(func() bool { return s.code.Get() == nil }).OnClick(func() {
					if st := s.code.Peek(); st != nil {
						mygo.Clipboard.WriteText(st.Buffer.String())
						c.Toast(locales.CommonCopied())
					}
				})
			})
		})
	})
}

func (m *mainUI) enhanceLogsDialog() {
	s := &m.profs
	s.ensure()
	m.modal("elogs", s.logs, func() {
		names := map[string]string{"Merge": locales.ProfilesGlobalMerge(), "Script": locales.ProfilesGlobalScript()}
		for _, it := range m.pv.Items {
			names[it.UID] = it.Name
		}
		ui.Column().Style(style.Width(640), style.MaxHeight(560), style.Gap(12)).Children(func() {
			ui.Text(locales.ProfilesEnhanceLogs).Style(style.FontSize(15), style.FontWeight(650))
			ui.DynamicOn(func() int {
				d := s.logsData.Get()
				if d == nil {
					return -1
				}
				n := 0
				for _, l := range d {
					n += len(l)
				}
				return n
			}, func(n int) {
				data := ui.Untrack(s.logsData.Get)
				if n < 0 || data == nil {
					ui.Spinner()
					return
				}
				var uids []string
				for uid, l := range data {
					if len(l) > 0 {
						uids = append(uids, uid)
					}
				}
				slices.Sort(uids)
				if len(uids) == 0 {
					m.empty(locales.ProfilesNoLogs, nil)
					return
				}
				gutter(ui.ScrollView().Style(style.Grow(1), style.Gap(14)), 14).Children(func() {
					for _, uid := range uids {
						u := uid
						ui.Column().Key(u).Style(style.Gap(6)).Children(func() {
							ui.Text(cmp.Or(names[u], u)).Style(style.FontSize(12), style.FontWeight(600), style.TextColor(style.Palette.TextMuted))
							m.enhanceLog(func() []enhance.LogEntry { return data[u] })
						})
					}
				})
			})
		})
	})
}

func (m *mainUI) loadSubStore() {
	s, a := &m.profs, m.a
	s.ensure()
	base := strings.TrimSpace(s.subBase.Peek())
	if base == "" {
		return
	}
	s.subBusy.Set(true)
	win := m.window()
	go func() {
		items, err := (Profiles{a}).SubStore(context.Background(), base)
		if win == nil {
			return
		}
		win.Update(func() {
			s.subBusy.Set(false)
			if err != nil {
				m.notices = append(m.notices, Notice{Level: "error", Message: locales.SubstoreFailed(), Detail: err.Error()})
				m.noticeVer.Update(func(v uint64) uint64 { return v + 1 })
				return
			}
			if items == nil {
				items = []profiles.SubStoreItem{}
			}
			s.subItems.Set(items)
		})
	}()
}

func (m *mainUI) subStoreDialog() {
	s, a := &m.profs, m.a
	s.ensure()
	knownFn := ui.NewMemoFunc(func() map[string]bool {
		out := map[string]bool{}
		for _, it := range m.pvRead().Items {
			out[it.URL] = true
		}
		return out
	}, nil)

	m.modal("substore", s.sub, func() {
		ui.Column().Style(style.Width(520), style.MaxHeight(560), style.Gap(12)).Children(func() {
			ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
				ui.Icon(icBoxes).Style(style.FontSize(16), style.TextColor(style.Palette.TextMuted))
				ui.Text("Sub-Store").Style(style.FontSize(15), style.FontWeight(650))
			})
			ui.Row().Style(style.Gap(8)).Children(func() {
				ui.TextInput(s.subBase).Placeholder("http://127.0.0.1:3000").OnSubmit(func() {
					m.loadSubStore()
				}).Key("base").Style(style.Font("ui-monospace"), style.Grow(1))

				ui.Show(s.subBusy, func() {
					ui.Spinner()
				}, func() {
					m.button("connect", locales.SubstoreConnect, nil, "primary").Disabled(func() bool {
						return strings.TrimSpace(s.subBase.Get()) == ""
					}).OnClick(func() { m.loadSubStore() })
				})
			})

			stateFn := func() string {
				items := s.subItems.Get()
				if items == nil {
					return "hint"
				}
				if len(items) == 0 {
					return "empty"
				}
				return "list"
			}
			ui.DynamicOn(stateFn, func(st string) {
				switch st {
				case "hint":
					ui.Text(locales.SubstoreHint).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted))
				case "empty":
					m.empty(locales.SubstoreEmpty, nil)
				default:
					gutter(ui.ScrollView().Style(style.Grow(1)), 14).Children(func() {
						m.rows("items", func() {
							ui.For(s.subItems, func(it profiles.SubStoreItem) string { return it.URL }, func(it profiles.SubStoreItem) {
								item := it
								kindFn := func() string {
									_ = m.stSig.Get()
									kind := locales.SubstoreSub()
									if item.Kind == "collection" {
										kind = locales.SubstoreCollection()
									}
									if item.Remark != "" {
										kind += " · " + item.Remark
									}
									return kind
								}
								m.setting(item.URL, cmp.Or(item.DisplayName, item.Name), kindFn, func() {
									ui.DynamicOn(func() string {
										if knownFn.Get()[item.URL] {
											return "added"
										}
										if s.subAdd.Get() == item.URL {
											return "busy"
										}
										return "idle"
									}, func(state string) {
										switch state {
										case "added":
											m.button("added", locales.SubstoreAdded, icCheck, "").Disabled(true)
										case "busy":
											ui.Spinner()
										default:
											m.button("add", locales.CommonAdd, icPlus, "").OnClick(func() {
												s.subAdd.Set(item.URL)
												m.run(locales.ProfilesImportFailed(), func() error {
													pr, err := (Profiles{a}).Create(context.Background(), profiles.NewProfile{
														Type: "remote", URL: item.URL, Name: cmp.Or(item.DisplayName, item.Name), Desc: "Sub-Store",
													})
													if err == nil {
														m.notice(Notice{Level: "success", Message: locales.ProfilesImported(), Detail: pr.Name})
													}
													return err
												}, func(error) { s.subAdd.Set("") })
											})
										}
									})
								})
							})
						})
					})
				}
			})

			ui.Row().Style(style.Justify(style.End)).Children(func() {
				m.button("close", locales.CommonClose, nil, "").OnClick(func() {
					s.sub.Set(false)
				})
			})
		})
	})
}

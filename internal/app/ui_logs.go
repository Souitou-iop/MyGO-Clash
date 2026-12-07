package app

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mygo-clash/mygo-clash/internal/app/locales"
	"github.com/mygo-clash/mygo-clash/internal/coreapi"
)

const logsMax = 5000

var logLevels = []string{"debug", "info", "warning", "error"}

type logEntry struct {
	seq uint64
	ev  coreapi.LogEvent
}

// logsPage is what the logs page keeps between frames.
type logsPage struct {
	logs    []logEntry
	nextSeq uint64
	logsSig *ui.Signal[[]logEntry]
	started bool
	stop    context.CancelFunc
	level   *ui.Signal[int] // 0 all, then logLevels+1
	search  *ui.Signal[string]
	paused  *ui.Signal[bool]
	listEl  *ui.ListElement[logEntry, uint64]
}

func (s *logsPage) ensure() {
	if s.logsSig == nil {
		s.logsSig = ui.NewSignalFunc[[]logEntry](s.logs, nil)
	}
	if s.level == nil {
		s.level = ui.NewSignal(0)
	}
	if s.search == nil {
		s.search = ui.NewSignal("")
	}
	if s.paused == nil {
		s.paused = ui.NewSignal(false)
	}
}

func (s *logsPage) appendEvents(evs ...coreapi.LogEvent) {
	s.ensure()
	for _, ev := range evs {
		s.nextSeq++
		s.logs = append(s.logs, logEntry{seq: s.nextSeq, ev: ev})
	}
	if n := len(s.logs); n > logsMax {
		s.logs = slices.Clone(s.logs[n-logsMax:])
	}
	s.logsSig.Set(s.logs)
}

func (s *logsPage) prependEvents(evs []coreapi.LogEvent) {
	s.ensure()
	add := make([]logEntry, len(evs))
	for i, ev := range evs {
		s.nextSeq++
		add[i] = logEntry{seq: s.nextSeq, ev: ev}
	}
	s.logs = append(add, s.logs...)
	if n := len(s.logs); n > logsMax {
		s.logs = slices.Clone(s.logs[n-logsMax:])
	}
	s.logsSig.Set(s.logs)
}

// follow streams the core's logs into the page while it lives.
func (m *mainUI) followLogs() {
	s := &m.logs
	s.ensure()
	if s.started {
		return
	}
	s.started = true
	c, a := ui.Current(), m.a
	ctx, cancel := context.WithCancel(a.ctx)
	s.stop = cancel
	go func() {
		recent := a.logs.recent()
		if len(recent) > 0 {
			m.postUI(c, func() { s.prependEvents(recent) })
		}
		if a.logs.hub == nil {
			return
		}
		// Logs come in bursts: add them a few times a second.
		var buf []coreapi.LogEvent
		ch, unsub := a.logs.hub.Subscribe()
		defer unsub()
		tick := time.NewTicker(250 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case e, ok := <-ch:
				if !ok {
					return
				}
				buf = append(buf, e)
			case <-tick.C:
				if len(buf) == 0 {
					continue
				}
				add := buf
				buf = nil
				m.postUI(c, func() {
					if s.paused.Peek() {
						return
					}
					s.appendEvents(add...)
				})
			}
		}
	}()
}

func (m *mainUI) logsView() {
	c := ui.Current()
	s, a := &m.logs, m.a
	s.ensure()
	m.followLogs()

	shownMemo := ui.NewMemoFunc(func() []logEntry {
		all := s.logsSig.Get()
		lvl := s.level.Get()
		q := strings.ToLower(strings.TrimSpace(s.search.Get()))
		var out []logEntry
		for _, it := range all {
			l := it.ev
			if lvl > 0 && slices.Index(logLevels, l.Type) < lvl-1 && slices.Contains(logLevels, l.Type) {
				continue
			}
			if q != "" && !strings.Contains(strings.ToLower(l.Payload), q) {
				continue
			}
			out = append(out, it)
		}
		return out
	}, nil)

	text := func() string {
		var b strings.Builder
		for _, it := range ui.Untrack(shownMemo.Get) {
			l := it.ev
			b.WriteString(l.Time.UTC().Format(time.RFC3339Nano) + " [" + l.Type + "] " + l.Payload + "\n")
		}
		return b.String()
	}
	label := func(t string) string {
		if slices.Contains(logLevels, t) {
			return m.T("logs." + t)
		}
		return t
	}

	m.header(locales.NavLogs, func() {
		ui.DynamicOn(s.paused.Get, func(paused bool) {
			icon, txt := icPause, locales.CommonPause
			if paused {
				icon, txt = icPlay, locales.CommonResume
			}
			m.button("pause", txt, icon, "ghost").OnClick(func() {
				s.paused.Set(!s.paused.Peek())
			})
		})
		emptyFn := func() bool { return len(shownMemo.Get()) == 0 }
		m.button("copy", locales.CommonCopy, icCopy, "ghost").Disabled(emptyFn).OnClick(func() {
			mygo.Clipboard.WriteText(text())
			c.Toast(locales.CommonCopied())
		})
		m.button("export", locales.LogsExport, icDownload, "ghost").Disabled(emptyFn).OnClick(func() {
			body := text()
			m.run(locales.CommonFailed(), func() error {
				path, err := (Logs{a}).Export(context.Background(), body)
				if err == nil && path != "" {
					m.notice(Notice{Level: "success", Message: locales.LogsExported(), Detail: path})
				}
				return err
			}, nil)
		})
		m.button("clear", locales.CommonClear, icTrash2, "ghost").OnClick(func() {
			s.logs = nil
			s.logsSig.Set(nil)
			(Logs{a}).Clear()
		})
	})

	ui.Row().Style(style.Padding(0, 22, 10), style.Gap(8), style.Align(style.Center), style.NoShrink(true)).Children(func() {
		labels := []any{locales.CommonAll}
		for _, l := range logLevels {
			lvl := l
			labels = append(labels, func() string { return m.T("logs." + lvl) })
		}
		m.segmented("level", s.level, nil, labels...)
		ui.SearchField(s.search).Placeholder(locales.LogsSearch).Key("search").Style(style.Width(280))
		ui.Spacer()
		m.button("follow", "", icArrowDownToLine, "ghost").Tooltip(locales.LogsFollow).Style(style.Width(32), style.Padding(0)).OnClick(func() {
			if s.listEl != nil {
				s.listEl.ScrollToEnd()
			}
		})
	})

	// Empty and the lines crossfade as the filter or the logs change.
	m.swapFill("logs-full", func() string {
		if len(shownMemo.Get()) == 0 {
			return "empty"
		}
		return "full"
	}, func() {
		m.logLines(shownMemo, label)
	})
}

// logLines is the logs shown, or what stands in for them.
func (m *mainUI) logLines(shownMemo *ui.Memo[[]logEntry], label func(string) string) {
	s := &m.logs
	if len(ui.Untrack(shownMemo.Get)) == 0 {
		m.empty(locales.LogsEmpty, func() {
			ui.Show(func() bool { return len(s.logsSig.Get()) == 0 }, func() {
				hintFn := func() string {
					level := m.settingsRead().Clash.LogLevel
					if level == "silent" {
						return locales.LogsSilentHint()
					}
					return locales.LogsLevelHint(m.T("logs." + level))
				}
				ui.Text(hintFn).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted), style.TextAlign(style.Center), style.MaxWidth(420))
				m.button("level-setting", locales.LogsLevelSetting, icSettings2, "").OnClick(func() {
					m.goTo("settings", "clash")
				})
			})
		})
		return
	}
	// The lines sit on a tile of their own.
	ui.Column().Key("log-tile").Style(
		style.Grow(1), style.MinHeight(0), style.Padding(8, 0, 8, 0),
		style.Background(m.cCard), style.Radius(tileRadius), style.Overflow(style.Clip),
		style.Margin(0, 22, 22),
	).Children(func() {
		list := ui.List(shownMemo, func(it logEntry) uint64 { return it.seq }, func(it logEntry, _ ui.ListRow) {
			l := it.ev
			ui.Row().Style(style.Padding(5, 22), style.Gap(10), style.Align(style.Start)).Children(func() {
				ui.Text(l.Time.Local().Format("15:04:05")).Style(
					style.FontSize(11.5), style.TextColor(m.cFaint), style.Font("ui-monospace"),
					style.NoShrink(true), style.Padding(1, 0, 1, 0),
				)
				tone := ""
				switch l.Type {
				case "info":
					tone = "info"
				case "warning":
					tone = "warning"
				case "error":
					tone = "danger"
				}
				m.badge(func() string { return label(l.Type) }, tone)
				ui.Text(l.Payload).Style(style.FontSize(12), style.Font("ui-monospace"), style.Grow(1), style.Basis(0)).Selectable()
			})
		}).FollowEnd().FollowAnimation(ui.Smooth)
		list.Key("logs").Style(style.Grow(1))
		s.listEl = list
	})
}

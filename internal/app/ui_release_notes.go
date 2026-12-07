package app

import (
	"context"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"

	"github.com/mygo-clash/mygo-clash/internal/app/locales"
)

// releaseNotesPage is what the release notes dialog keeps between frames.
type releaseNotesPage struct {
	open     bool
	openSig  *ui.Signal[bool]
	loaded   bool
	loading  *ui.Signal[bool]
	items    *ui.Signal[[]ReleaseNote]
	err      *ui.Signal[string]
	expanded map[string]bool
	expVer   *ui.Signal[uint64]
	from     ui.Rect // the button that opens it, which it comes out of and closes into
	md       markdown.Options
}

func (s *releaseNotesPage) ensure() {
	if s.openSig == nil {
		s.openSig = ui.NewSignal(s.open)
	}
	if s.loading == nil {
		s.loading = ui.NewSignal(false)
	}
	if s.items == nil {
		s.items = ui.NewSignalFunc[[]ReleaseNote](nil, nil)
	}
	if s.err == nil {
		s.err = ui.NewSignal("")
	}
	if s.expanded == nil {
		s.expanded = map[string]bool{}
	}
	if s.expVer == nil {
		s.expVer = ui.NewSignal[uint64](0)
	}
}

func (s *releaseNotesPage) isExpanded(version string) bool {
	s.ensure()
	_ = s.expVer.Get()
	return s.expanded[version]
}

func (s *releaseNotesPage) toggle(version string) {
	s.ensure()
	s.expanded[version] = !s.expanded[version]
	s.expVer.Update(func(v uint64) uint64 { return v + 1 })
}

// openReleaseNotes opens the dialog, out of its button, and fetches the
// notes the first time.
func (m *mainUI) openReleaseNotes() {
	s := &m.releaseNotes
	s.ensure()
	s.open = true
	s.openSig.Set(true)
	if s.loaded || s.loading.Peek() {
		return
	}
	s.loading.Set(true)
	s.err.Set("")
	win := m.window()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		notes, err := (UpdateService{m.a}).ReleaseNotes(ctx)
		if win == nil {
			return
		}
		win.Update(func() {
			s.loading.Set(false)
			if err != nil {
				s.err.Set(err.Error())
				return
			}
			s.loaded = true
			s.err.Set("")
			s.expanded = map[string]bool{}
			if len(notes) > 0 {
				s.expanded[notes[0].Version] = true
			}
			s.items.Set(notes)
			s.expVer.Update(func(v uint64) uint64 { return v + 1 })
		})
	}()
}

// releaseNotesTheme is the look of the notes: text set for reading, a
// little larger and more open than the settings around it, and the
// headings of their sections as quiet labels.
func (m *mainUI) releaseNotesTheme() *markdown.Theme {
	p := m.palette()
	th := markdown.DefaultTheme(p.Theme)
	th.FontSize = 13.5
	th.LineHeight = 1.7
	th.Text = p.Text
	th.Strong = p.Text
	th.Muted = p.TextMuted
	th.Link = p.Accent
	th.BlockSpacing = 0.8
	th.ItemSpacing = 0.5
	th.ListIndent = 1.2
	for i := range th.Headings {
		th.Headings[i] = markdown.HeadingStyle{Size: 0.93, Weight: 600, Color: p.TextMuted, Top: 1.3, Bottom: 0.45}
	}
	return th
}

func (m *mainUI) releaseNotesDialog() {
	c := ui.Current()
	s := &m.releaseNotes
	s.ensure()
	m.modalFrom("release-notes", s.openSig, func() ui.Rect { return s.from }, func() {
		ui.Column().Style(
			style.Width(640),
			style.Height(func() float32 { return min(620, c.Size().Get().Height-80) }),
			style.Gap(14),
		).Children(func() {
			ui.Text(func() string { return m.T("updates.notesTitle") }).Style(style.FontSize(17), style.FontWeight(650), style.Padding(2, 4, 0, 4))
			stateKey := func() string {
				if s.loading.Get() {
					return "loading"
				}
				if s.err.Get() != "" {
					return "error"
				}
				if len(s.items.Get()) == 0 {
					return "empty"
				}
				return "list"
			}
			ui.DynamicOn(stateKey, func(st string) {
				switch st {
				case "loading":
					ui.Column().Style(style.Grow(1), style.Gap(10), style.Padding(0, 4)).Children(func() {
						for range 5 {
							m.skeleton(40)
						}
					})
				case "error":
					ui.Column().Key("failed").Style(style.Grow(1), style.Align(style.Center), style.Justify(style.Center), style.Gap(10), revealIn).Children(func() {
						ui.Text(func() string { return m.T("updates.notesFailed") }).Style(style.TextColor(style.Palette.TextMuted))
						ui.Text(s.err).Style(style.FontSize(12), style.TextColor(m.cFaint), style.MaxWidth(480), style.TextAlign(style.Center)).Selectable()
						m.button("retry", func() string { return m.T("updates.notesRetry") }, icRefreshCw, "").OnClick(func() {
							s.loaded = false
							s.expanded = map[string]bool{}
							s.expVer.Update(func(v uint64) uint64 { return v + 1 })
							m.openReleaseNotes()
						})
					})
				case "empty":
					ui.Column().Key("empty").Style(style.Grow(1), style.Align(style.Center), style.Justify(style.Center), revealIn).Children(func() {
						ui.Text(func() string { return m.T("updates.notesEmpty") }).Style(style.TextColor(style.Palette.TextMuted))
					})
				case "list":
					ui.DynamicOn(func() *palette { return m.palette() }, func(_ *palette) {
						s.md.Theme = m.releaseNotesTheme()
						ui.ScrollView().Key("list").Style(style.Grow(1), style.Gap(2), revealIn).Children(func() {
							ui.For(s.items, func(n ReleaseNote) string { return n.Version }, func(note ReleaseNote) {
								m.releaseNote(note)
							})
						})
					})
				}
			})
			ui.Row().Style(style.Justify(style.End)).Children(func() {
				m.button("done", locales.CommonDone, nil, "primary").OnClick(func() {
					s.open = false
					s.openSig.Set(false)
				})
			})
		})
	})
}

// releaseNote is one version: a row that opens and closes it, and its
// notes folding out below it and back into it.
func (m *mainUI) releaseNote(note ReleaseNote) {
	c := ui.Current()
	s := &m.releaseNotes
	openFn := func() bool { return s.isExpanded(note.Version) }
	row := ui.ButtonBase().Key("toggle-"+note.Version).Style(
		style.Direction(style.Horizontal), style.Gap(10), style.Padding(9, 10), style.Radius(9),
		style.Align(style.Center), style.Justify(style.Start),
		style.Hover(style.Background(style.Palette.SurfaceHover)),
	)
	pressable(row)
	k := ui.AnimateTo(func() float32 { return b2f(openFn()) }, ui.Animation{Duration: collapseDur, Ease: easeStd})
	row.Children(func() {
		// The chevron turns as the notes fold out and back.
		rot := func() float32 {
			dir := float32(1)
			if c.Direction() == ui.RightToLeft {
				dir = -1
			}
			return -90 * dir * (1 - k.Get())
		}
		ui.Icon(icChevronDown).Key("chev-"+note.Version).Style(
			style.FontSize(13), style.TextColor(m.cFaint), style.Rotate(rot),
		)
		ui.Text("v"+note.Version).Style(style.FontSize(15), style.FontWeight(650), style.FontFeatures("tnum"))
		if note.Version == Version {
			ui.Text(func() string { return m.T("updates.current") }).Style(
				style.FontSize(11.5), style.FontWeight(550),
				style.TextColor(style.Palette.Accent), style.Background(m.cAccentSoft),
				style.Padding(2, 7), style.Radius(6),
			)
		}
		ui.Spacer()
		if !note.PublishedAt.IsZero() {
			ui.Text(note.PublishedAt.Local().Format("2006-01-02")).Style(style.FontSize(12), style.TextColor(m.cFaint), style.FontFeatures("tnum"))
		}
	})
	row.OnClick(func() {
		s.toggle(note.Version)
	})
	m.collapse(note.Version, openFn, func() {
		bodyFn := func() string {
			_ = m.stSig.Get()
			chinese := strings.HasPrefix(lang(m.a), "zh")
			if body := releaseNotesIn(note.Body, chinese); body != "" {
				return body
			}
			return "—"
		}
		// The notes line up with the version above them, past the chevron.
		ui.Box().Style(style.Padding(2, 12, 14, 33)).Children(func() {
			markdown.View(bodyFn, &s.md).Key("md-" + note.Version)
		})
	})
}

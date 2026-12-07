package app

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// palette is the main window's colors: mygo/ui's theme for its widgets,
// and the steps of gray and the soft fills the app's own elements take.
// Neutral grays and one solid color, MyGO!!!!!'s blue (#0B88BB as the
// band prints it), lighter on the dark theme to stay readable; the band's
// flash yellow, deepened on the light theme, draws what goes up. No
// gradients and no glows: surfaces part by a step of gray and a hairline,
// and color is kept for what is active.
type palette struct {
	*ui.Theme
	Sidebar      style.Color // behind the navigation
	Card         style.Color // cards and panels, a step above the window
	Surface2     style.Color // tiles and fields on a card
	Surface3     style.Color
	BorderStrong style.Color
	Text2        style.Color
	Faint        style.Color
	Accent2      style.Color // what goes up
	AccentFg     style.Color // the accent as text
	AccentSoft   style.Color
	AccentSofter style.Color
	SuccessSoft  style.Color
	WarningSoft  style.Color
	DangerSoft   style.Color
	Spark        style.Color // the glints of the icon
	Dark         bool        // the dark theme
}

type paletteKey struct {
	dark, oled   bool
	accent, font string
}

var palettes = map[paletteKey]*palette{}

// mainPalette is the palette of the theme, with the user's accent if set.
// On the main thread.
func mainPalette(dark, oled bool, accent, font string) *palette {
	k := paletteKey{dark, oled && dark, accent, font}
	if p, ok := palettes[k]; ok {
		return p
	}
	p := &palette{Dark: dark}
	var t *ui.Theme
	if dark {
		t = ui.DarkTheme()
		t.Background, p.Sidebar, p.Card = style.Hex("#1a1a1d"), style.Hex("#161618"), style.Hex("#222226")
		p.Surface2, p.Surface3 = style.Hex("#28282d"), style.Hex("#323238")
		t.Surface, t.SurfaceHover, t.SurfacePressed = style.Hex("#2b2b30"), style.Hex("#34343a"), style.Hex("#3c3c43")
		t.Border, p.BorderStrong = style.Hex("#313137"), style.Hex("#45454d")
		t.Text, p.Text2, t.TextMuted, p.Faint = style.Hex("#ececef"), style.Hex("#c6c6cc"), style.Hex("#8e8e97"), style.Hex("#5f5f68")
		t.Accent, t.AccentText = style.Hex("#46acdb"), style.Hex("#04131b")
		p.Accent2, p.Spark = style.Hex("#f2e46e"), style.Hex("#fbfa70")
		t.Success, t.Warning, t.Danger = style.Hex("#5cc985"), style.Hex("#f0c766"), style.Hex("#ff6b61")
		if oled {
			t.Background, p.Sidebar, p.Card = style.Hex("#000000"), style.Hex("#000000"), style.Hex("#0a0a0b")
			p.Surface2, p.Surface3 = style.Hex("#101012"), style.Hex("#19191c")
			t.Surface, t.SurfaceHover, t.SurfacePressed = style.Hex("#131315"), style.Hex("#1b1b1e"), style.Hex("#232327")
			t.Border, p.BorderStrong = style.Hex("#1c1c1f"), style.Hex("#2c2c31")
		}
	} else {
		t = ui.LightTheme()
		t.Background, p.Sidebar, p.Card = style.Hex("#f4f4f5"), style.Hex("#ededef"), style.Hex("#ffffff")
		p.Surface2, p.Surface3 = style.Hex("#f6f6f7"), style.Hex("#e9e9ec")
		t.Surface, t.SurfaceHover, t.SurfacePressed = style.Hex("#f1f1f3"), style.Hex("#e8e8eb"), style.Hex("#dddde1")
		t.Border, p.BorderStrong = style.Hex("#e2e2e6"), style.Hex("#cfcfd5")
		t.Text, p.Text2, t.TextMuted, p.Faint = style.Hex("#18181b"), style.Hex("#3c3c43"), style.Hex("#6c6c75"), style.Hex("#a0a0a8")
		t.Accent, t.AccentText = style.Hex("#0b88bb"), style.Hex("#ffffff")
		p.Accent2, p.Spark = style.Hex("#b8860b"), style.Hex("#e3c21a")
		t.Success, t.Warning, t.Danger = style.Hex("#1f9254"), style.Hex("#b26b00"), style.Hex("#d1333f")
	}
	if c, ok := parseHex(accent); ok {
		t.Accent, t.AccentText = c, textOn(c)
	}
	shade := style.Hex("#000000")
	if dark {
		shade = style.Hex("#ffffff")
	}
	t.AccentHover, t.AccentPressed = t.Accent.Mix(shade, 0.1), t.Accent.Mix(shade, 0.2)
	t.InactiveAccent = t.Accent
	t.Selection, t.Focus = t.Accent.Alpha(0.16), t.Accent.Alpha(0.5)
	t.Radius, t.FontSize = 7, 13
	if font != "" {
		t.Font = font
	}
	if dark {
		p.AccentFg = t.Accent.Mix(style.Hex("#ffffff"), 0.12)
		p.AccentSoft, p.AccentSofter = t.Accent.Alpha(0.18), t.Accent.Alpha(0.10)
	} else {
		p.AccentFg = t.Accent.Mix(style.Hex("#000000"), 0.16)
		p.AccentSoft, p.AccentSofter = t.Accent.Alpha(0.12), t.Accent.Alpha(0.07)
	}
	p.SuccessSoft, p.WarningSoft, p.DangerSoft = t.Success.Alpha(0.13), t.Warning.Alpha(0.15), t.Danger.Alpha(0.12)
	// Tips wait for the pointer to rest, as the pages had them.
	t.TooltipDelay = 350 * time.Millisecond
	p.Theme = t
	palettes[k] = p
	return p
}

// parseHex reads #rgb or #rrggbb.
func parseHex(s string) (style.Color, bool) {
	h := strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(h) == 3 {
		h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
	}
	if len(h) != 6 {
		return style.Color{}, false
	}
	if _, err := strconv.ParseUint(h, 16, 32); err != nil {
		return style.Color{}, false
	}
	return style.Hex("#" + h), true
}

// tileRadius rounds the tiles the window is built of.
const tileRadius = 18

// textOn picks the text color that reads best on a background: white, or
// the night's navy.
func textOn(c style.Color) style.Color {
	lin := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.04045 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	l := 0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B)
	if 1.05/(l+0.05) >= (l+0.05)/0.0567 {
		return style.Hex("#ffffff")
	}
	return style.Hex("#08131f")
}

// palette returns the active palette, subscribing the calling binding/effect.
func (m *mainUI) palette() *palette {
	if m.palSig != nil {
		return m.palSig.Get()
	}
	if m.pal != nil {
		return m.pal
	}
	return mainPalette(false, false, "", "")
}

// palPeek returns the active palette without subscribing.
func (m *mainUI) palPeek() *palette {
	if m.palSig != nil {
		return m.palSig.Peek()
	}
	if m.pal != nil {
		return m.pal
	}
	return mainPalette(false, false, "", "")
}

func (m *mainUI) cBg() style.Color           { return m.palette().Theme.Background }
func (m *mainUI) cText() style.Color         { return m.palette().Theme.Text }
func (m *mainUI) cTextMuted() style.Color    { return m.palette().Theme.TextMuted }
func (m *mainUI) cBorder() style.Color       { return m.palette().Theme.Border }
func (m *mainUI) cDanger() style.Color       { return m.palette().Theme.Danger }
func (m *mainUI) cSidebar() style.Color      { return m.palette().Sidebar }
func (m *mainUI) cCard() style.Color         { return m.palette().Card }
func (m *mainUI) cSurface2() style.Color     { return m.palette().Surface2 }
func (m *mainUI) cSurface3() style.Color     { return m.palette().Surface3 }
func (m *mainUI) cBorderStrong() style.Color { return m.palette().BorderStrong }
func (m *mainUI) cText2() style.Color        { return m.palette().Text2 }
func (m *mainUI) cFaint() style.Color        { return m.palette().Faint }
func (m *mainUI) cAccent2() style.Color      { return m.palette().Accent2 }
func (m *mainUI) cAccentFg() style.Color     { return m.palette().AccentFg }
func (m *mainUI) cAccentSoft() style.Color   { return m.palette().AccentSoft }
func (m *mainUI) cAccentSofter() style.Color { return m.palette().AccentSofter }
func (m *mainUI) cSuccessSoft() style.Color  { return m.palette().SuccessSoft }
func (m *mainUI) cWarningSoft() style.Color  { return m.palette().WarningSoft }
func (m *mainUI) cDangerSoft() style.Color   { return m.palette().DangerSoft }

package app

import (
	"embed"
	"strings"
	"sync"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Every country's flag (flag-icons, MIT) and the logos of the sites the
// app tests, by name. The system's emoji flags are not used: Windows has
// no flag glyphs, and Linux only has them when its emoji font does.
//
//go:embed assets/flags/*.svg assets/logos/*.svg assets/logos/*.png
var imageFS embed.FS

var (
	imageMu sync.Mutex
	images  = map[string]*ui.SVG{}
	bitmaps = map[string]*ui.Bitmap{}
)

// bitmapImage decodes an embedded bitmap once; nil when there is none.
func bitmapImage(path string) *ui.Bitmap {
	imageMu.Lock()
	defer imageMu.Unlock()
	if b, ok := bitmaps[path]; ok {
		return b
	}
	var b *ui.Bitmap
	if data, err := imageFS.ReadFile(path); err == nil {
		b, _ = ui.DecodeBitmap(data)
	}
	bitmaps[path] = b
	return b
}

// logoPlates are the logos drawn in one dark or light ink that the
// theme of that shade would hide: they sit on a plate of the other
// shade, as an app icon does.
var logoPlates = map[string]bool{ // true: dark ink, plated in the dark theme
	"adidas": true, "alibabacloud": true, "artmotion": true, "bbc-zh": true, "bestbuy": false,
	"bt": true, "craigslist": true, "cursor": true, "dailymotion": true, "delta": true, "devto": true,
	"digitalocean": true, "dmm-tv": true, "docomo": true, "etherscan": true, "foxnews": true,
	"govuk": true, "gradle": true, "grok": true, "guardian": true, "heroku": true, "hk01": true,
	"hoyoverse": false, "ibmcloud": true, "initium": false, "irs": true, "itvx": true, "jal": true,
	"kakao": false, "kbs": false, "kleinanzeigen": true, "lihkg": true, "linode": true,
	"lloyds": true, "lufthansa": true, "manus": true, "mdn": true, "medium": true, "midjourney": true,
	"musixmatch": true, "nexon": true, "nicovideo": true, "nike": true, "note": true,
	"notebooklm": true, "nuget": true, "nyt-cn": true, "ollama": true, "openrouter": true,
	"peacock": true, "phonepe": true, "physicswallah": true, "pluto": true, "proton": false,
	"quay": true, "railway": true, "render": true, "replicate": true, "rightmove": false,
	"robinhood": false, "ryanair": true, "sentry": true, "singtel": false, "skillshare": false,
	"sky": true, "skynews": true, "supercell": true, "tabelog": false, "tesco": true, "tidal": true,
	"tubi": true, "tumblr": true, "uber": true, "upbit": true, "usps": true, "washingtonpost": true,
	"western-union": false, "wsj": true, "wwe": true, "yahoo": true, "yahoo-finance": true,
	"yahoo-jp": true, "yahoo-tw": true,
}

// svgImage parses an embedded SVG once; nil when there is none, or MyGo
// cannot read it.
func svgImage(path string) *ui.SVG {
	imageMu.Lock()
	defer imageMu.Unlock()
	if s, ok := images[path]; ok {
		return s
	}
	var s *ui.SVG
	if data, err := imageFS.ReadFile(path); err == nil {
		s, _ = ui.ParseSVG(data)
	}
	images[path] = s
	return s
}

// flag shows a country's flag from the bundled set. While masked it is a
// neutral block: a blurred flag would still tell its colors.
func (m *mainUI) flag(code any, masked any) {
	box := ui.Box().Style(
		style.Width(26), style.Height(19.5),
		style.Radius(3), style.Overflow(style.Clip), style.NoShrink(true),
		style.Background(m.cSurface3),
		style.Align(style.Center), style.Justify(style.Center),
	)
	box.Children(func() {
		ui.DynamicOn(func() string {
			if readBool(masked) {
				return "masked"
			}
			return "flag:" + readStr(code)
		}, func(k string) {
			if k == "masked" {
				ui.Icon(icGlobe).Style(style.FontSize(12), style.TextColor(m.cFaint), flagFadeAttr)
				return
			}
			cc := strings.TrimPrefix(k, "flag:")
			if len(cc) != 2 {
				return
			}
			s := svgImage("assets/flags/" + strings.ToLower(cc) + ".svg")
			if s == nil {
				return
			}
			ui.Image(s).Style(style.Width(style.Fill), style.Height(style.Fill), flagFadeAttr)
		})
	})
}

// readStr reads a static string, func() string, *ui.Signal[string], or *ui.Memo[string].
func readStr(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case func() string:
		return x()
	case *ui.Signal[string]:
		return x.Get()
	case *ui.Memo[string]:
		return x.Get()
	}
	return ""
}

// logo shows a site's logo, or its initial when the app has none. Most
// are vectors; the few brands with none are their sites' own icons.
func (m *mainUI) logo(id, name string, size float32) {
	var src ui.ImageSource
	if s := svgImage("assets/logos/" + id + ".svg"); s != nil {
		src = s
	} else if b := bitmapImage("assets/logos/" + id + ".png"); b != nil {
		src = b
	}
	if src != nil {
		ink, hasPlate := logoPlates[id]
		if hasPlate {
			plate := style.Hex("#f4f4f5")
			if !ink {
				plate = style.Hex("#2b2b30")
			}
			c := ui.Current()
			ui.Show(func() bool { return ink == c.Theme().Dark }, func() {
				ui.Box().Style(style.Width(size), style.Height(size), style.Radius(size/4.5), style.Background(plate), style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true)).Children(func() {
					ui.Image(func() ui.ImageSource { return src }).Style(style.Width(size*0.72), style.Height(size*0.72))
				})
			}, func() {
				ui.Image(func() ui.ImageSource { return src }).Style(style.Width(size), style.Height(size), style.NoShrink(true))
			})
			return
		}
		ui.Image(func() ui.ImageSource { return src }).Style(style.Width(size), style.Height(size), style.NoShrink(true))
		return
	}
	initial := "?"
	if r := []rune(name); len(r) > 0 {
		initial = strings.ToUpper(string(r[0]))
	}
	ui.Box().Style(style.Width(size), style.Height(size), style.Radius(size/4), style.Background(m.cSurface3), style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true)).Children(func() {
		ui.Text(initial).Style(style.FontSize(size*0.6), style.FontWeight(700), style.TextColor(style.Palette.TextMuted))
	})
}

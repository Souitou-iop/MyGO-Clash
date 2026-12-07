package app

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// A drop-down's list taller than its window keeps its first options inside
// the window, and scrolling it reaches the last ones: an attached popup
// can't grow past the window's height, it scrolls inside instead.
func TestLongDropdownStaysInItsWindow(t *testing.T) {
	m := &mainUI{}
	val := ui.NewSignal("Pick")
	opts := make([]string, 30)
	for i := range opts {
		opts[i] = fmt.Sprintf("Choice%02d", i)
	}
	view := func() {
		c := ui.Current()
		m.frame++
		m.pal = mainPalette(false, false, "", "")
		m.ensure()
		m.palSig.Set(m.pal)
		c.SetTheme(m.pal.Theme)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.End), s.Padding(20)).Children(func() {
			dropdown(val, opts).Style(s.Width(200))
		})
	}
	tt := ui.NewTester(view, 400, 300)
	tt.Frame()
	tt.Advance(time.Second)
	if err := tt.Click("Pick"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	first, ok := tt.Find("Choice00")
	if !ok {
		t.Fatal("the list does not show once opened")
	}
	if first.Y < 0 || first.Y+first.H > 300 {
		t.Fatalf("the list starts off the window, at %v", first)
	}
	// The last options are off the window's edge until the list scrolls.
	if err := tt.Click("Choice29"); err == nil {
		t.Fatal("the last option is in reach without scrolling")
	}
	x, y := first.X+first.W/2, first.Y+first.H/2
	for range 20 {
		tt.Scroll(ui.Point{X: x, Y: y}, 0, 120)
	}
	if err := tt.Click("Choice29"); err != nil {
		t.Fatalf("the list does not scroll to its end: %v", err)
	}
	if val.Peek() != "Choice29" {
		t.Errorf("chose %q, want Choice29", val.Peek())
	}
}

// A drop-down's list grows in as it opens and stays a moment as it closes,
// and choosing in it still changes the value.
func TestDropdownOpensAndClosesWithMotion(t *testing.T) {
	m := &mainUI{}
	val := ui.NewSignal("Inline")
	opts := []string{"Submenu", "Inline", "Hidden"}
	view := func() {
		c := ui.Current()
		m.frame++
		m.pal = mainPalette(false, false, "", "")
		m.ensure()
		m.palSig.Set(m.pal)
		c.SetTheme(m.pal.Theme)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(40)).Children(func() {
			dropdown(val, opts).Style(s.Width(200))
		})
	}
	tt := ui.NewTester(view, 400, 300)
	tt.Frame()
	tt.Advance(time.Second)
	if tt.HasText("Hidden") {
		t.Fatal("the list shows before it opens")
	}
	shot := func(name string) {
		dir := os.Getenv("MYGO_SHOT_DIR")
		if dir == "" {
			return
		}
		f, err := os.Create(filepath.Join(dir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		_ = png.Encode(f, tt.Image())
	}
	if err := tt.Click("Inline"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(40 * time.Millisecond)
	shot("opening")
	tt.Advance(time.Second)
	shot("open")
	if !tt.HasText("Hidden") {
		t.Fatal("the list does not show once opened")
	}
	if err := tt.Click("Hidden"); err != nil {
		t.Fatal(err)
	}
	if val.Peek() != "Hidden" {
		t.Errorf("chose %q, want Hidden", val.Peek())
	}
	tt.Advance(40 * time.Millisecond)
	shot("closing")
	// Where the list was, under the trigger, the page shows again only
	// once it has shrunk back.
	page := tt.Image().At(350, 250)
	if tt.Image().At(100, 110) == page {
		t.Error("the list is gone at once instead of shrinking back")
	}
	tt.Advance(time.Second)
	if tt.Image().At(100, 110) != page {
		t.Error("the list stays after it closed")
	}
}

// The menu of a "more" button grows out of its button, as a drop-down's
// list does, and stays a moment as it closes.
func TestButtonMenuOpensAndClosesWithMotion(t *testing.T) {
	m := &mainUI{}
	chosen := ""
	view := func() {
		c := ui.Current()
		m.frame++
		m.pal = mainPalette(false, false, "", "")
		c.SetTheme(m.pal.Theme)
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(40), s.Justify(s.End)).Children(func() {
			ui.Button("More").Key("more").PopoverMenuButton(func(menu *ui.Menu) {
				menu.Item("Export").OnClick(func() {
					chosen = "Export"
				})
				menu.Item("Clear").OnClick(func() {
					chosen = "Clear"
				})
			}, menuOptions())
		})
	}
	tt := ui.NewTester(view, 400, 300)
	tt.Frame()
	tt.Advance(time.Second)
	if tt.HasText("Export") {
		t.Fatal("the menu shows before it opens")
	}
	if err := tt.Click("More"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !tt.HasText("Export") {
		t.Fatal("the menu does not show once opened")
	}
	r, _ := tt.Find("Clear")
	page := tt.Image().At(20, 280)
	if err := tt.Click("Clear"); err != nil {
		t.Fatal(err)
	}
	if chosen != "Clear" {
		t.Errorf("chose %q, want Clear", chosen)
	}
	tt.Advance(40 * time.Millisecond)
	if tt.Image().At(int(r.X+r.W/2), int(r.Y+r.H/2)) == page {
		t.Error("the menu is gone at once instead of shrinking back")
	}
	tt.Advance(time.Second)
	if tt.Image().At(int(r.X+r.W/2), int(r.Y+r.H/2)) != page {
		t.Error("the menu stays after it closed")
	}
}

package app

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mygo-clash/mygo-clash/internal/tools"
)

// The page's numbers are worked out once for the sites and rounds as they
// are, and again when either changes.
func TestDerivedFollowsTheRounds(t *testing.T) {
	m, _ := ctyBench(t, "web", "", false)
	s := &m.cty
	d := m.derived()
	if d.done != len(s.sites) || d.ok != len(s.sites)-(len(s.sites)+96)/97 {
		t.Errorf("done %d ok %d of %d sites", d.done, d.ok, len(s.sites))
	}
	if m.derived() != d {
		t.Errorf("worked out again for the same sites and rounds")
	}
	// A site's round landing, as the batch of them does.
	s.rounds["apple"] = []int{0, 0, 0, 0, 0}
	s.roundsVer++
	d2 := m.derived()
	if d2 == d || d2.ok != d.ok-1 {
		t.Errorf("rounds changed: ok %d, was %d", d2.ok, d.ok)
	}
	if d2.byCat["web"].failed != d.byCat["web"].failed+1 {
		t.Errorf("web failed %d, was %d", d2.byCat["web"].failed, d.byCat["web"].failed)
	}
	// The favorites and the sites themselves.
	s.favoriteOrder = []string{"google", "apple"}
	if d3 := m.derived(); d3 == d2 || d3.favorite.n != 2 {
		t.Errorf("favorites: %d", d3.favorite.n)
	}
	s.sites = slices.Clone(s.sites)[:100]
	if d4 := m.derived(); d4.done != 100 {
		t.Errorf("fewer sites: %d done", d4.done)
	}
	// The cats are the categories in the order the page shows them.
	if want := tools.SiteCategories(s.sites); !slices.Equal(m.derived().cats, want) {
		t.Errorf("cats = %v, want %v", m.derived().cats, want)
	}
}

func TestVerdictOfTheSites(t *testing.T) {
	m, _ := ctyBench(t, "web", "", false)
	s := &m.cty
	// A site of each group, of kinds the verdict counts.
	s.sites = []tools.Site{{ID: "google", Group: "global"}, {ID: "apple", Group: "domestic"}}
	open, shut := []int{50, 60, 70, 80, 90}, []int{0, 0, 0, 0, 0}
	for _, c := range []struct {
		home, abroad []int
		key, tone    string
	}{
		{open, open, "ok", "success"},
		{open, shut, "noGlobal", "danger"},
		{shut, open, "noDomestic", "warning"},
		{shut, shut, "none", "danger"},
		{nil, open, "", ""},
	} {
		s.rounds = map[string][]int{"apple": c.home, "google": c.abroad}
		if k, tone := m.siteVerdictOf(); k != c.key || tone != c.tone {
			t.Errorf("home %v abroad %v: %q %q, want %q %q", c.home, c.abroad, k, tone, c.key, c.tone)
		}
	}
}

// A category too large to build whole builds the cards in view and a
// margin, and the rest as plates; scrolled to, they are built whole.
func TestLargeCategoryBuildsWhatShows(t *testing.T) {
	m, tt := ctyBench(t, tools.CategoryRegion, "", false)
	var of []tools.Site
	for _, st := range m.cty.sites {
		if tools.SiteCategory(st) == tools.CategoryRegion {
			of = append(of, st)
		}
	}
	if len(of) <= lazyCards {
		t.Fatalf("region has only %d sites", len(of))
	}
	tt.Frame()
	tt.Advance(time.Second)
	if !tt.HasText(of[0].Name) {
		t.Errorf("first card %s is not built", of[0].Name)
	}
	last := of[len(of)-1].Name
	if tt.HasText(last) {
		t.Errorf("last card %s, far from view, is built", last)
	}
}

func TestFlipGridGlidesDuringContinuousResize(t *testing.T) {
	m := &mainUI{}
	items := []int{0, 1, 2, 3}
	tt := ui.NewTester(func() {
		m.frame++
		m.pal = mainPalette(false, false, "", "")
		m.ensure()
		ui.Current().SetTheme(m.pal.Theme)
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			flipGrid(m, "g", 12, func(w float32) int {
				if w < 700 {
					return 2
				}
				return 3
			}, gridReflowOut, items, func(i int) int { return i }, func(i int, box ui.Element) {
				box.Style(style.Height(60), style.Background(m.cCard)).Children(func() {
					ui.Text(fmt.Sprintf("item-%d", i))
				})
			})
		})
	}, 900, 500)
	tt.Frame()
	tt.Advance(500 * time.Millisecond)

	start, ok := tt.Find("item-2")
	if !ok {
		t.Fatal("missing item-2")
	}
	tt.Resize(580, 500)
	tt.Resize(570, 500)
	tt.Advance(100 * time.Millisecond)
	mid, _ := tt.Find("item-2")
	tt.Advance(500 * time.Millisecond)
	end, _ := tt.Find("item-2")

	if !(end.Y > start.Y+20 && end.X < start.X-50) {
		t.Fatalf("item-2 did not move to row 2 col 0: start=%v end=%v", start, end)
	}
	if !(mid.Y > start.Y+1 && mid.Y < end.Y-1) || !(mid.X < start.X-1 && mid.X > end.X+1) {
		t.Fatalf("item-2 did not glide smoothly during continuous resize: start=%v mid=%v end=%v", start, mid, end)
	}
}

func TestSiteBarsGrowAndPulse(t *testing.T) {
	m := &mainUI{}
	s := m.cty.ensure()
	s.sitesBusy = true
	s.sitesRun = 1
	s.rounds = map[string][]int{}
	s.roundsVer = 1
	s.bumpRounds()

	var bars []ui.Element
	tt := ui.NewTester(func() {
		m.frame++
		m.pal = mainPalette(false, false, "", "")
		m.ensure()
		ui.Current().SetTheme(m.pal.Theme)
		ui.Column().Style(style.Width(160), style.Padding(8)).Children(func() {
			bars = m.siteBars(func() []int {
				_ = m.ctyRoundsVer()
				return s.rounds["google"]
			}, 200, 26)
		})
	}, 200, 80)
	tt.Frame()
	tt.Advance(150 * time.Millisecond)
	if !tt.Animating() {
		t.Fatal("expected waiting pulse animation while sitesBusy is true")
	}

	// Land round 0: bar 0 should pop/grow from 0 up to 1 rather than starting at 1.
	s.rounds["google"] = []int{120}
	s.roundsVer++
	s.bumpRounds()
	tt.Frame()
	tt.Advance(40 * time.Millisecond)
	earlyH := bars[0].Bounds().H
	tt.Advance(500 * time.Millisecond)
	settledH := bars[0].Bounds().H
	if !(earlyH < settledH*0.7) {
		t.Fatalf("expected bar 0 to grow from 0 when round lands: earlyH=%v settledH=%v", earlyH, settledH)
	}

	// Complete the run: pulse loop must stop cleanly when sitesBusy becomes false.
	s.sitesBusy = false
	s.roundsVer++
	s.bumpRounds()
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	if tt.Animating() {
		t.Fatal("expected siteBars animations to stop after sitesBusy becomes false")
	}
}

func TestFavoriteGridShowsCards(t *testing.T) {
	m, tt := ctyBench(t, tools.CategoryGeneral, "", false)
	m.cty.favoriteOrder = []string{"google", "apple", "github", "cloudflare", "wikipedia"}
	m.cty.bumpSites()
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	if !tt.HasText("Google") || !tt.HasText("Apple") {
		t.Fatalf("expected favorite site cards to show, texts=%q", tt.Texts())
	}
}

func TestFlipGridNoHorizontalOverlapAndInterpolatesWidth(t *testing.T) {
	m := &mainUI{}
	items := []int{0, 1, 2, 3, 4, 5}
	tt := ui.NewTester(func() {
		m.frame++
		m.pal = mainPalette(false, false, "", "")
		m.ensure()
		ui.Current().SetTheme(m.pal.Theme)
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			flipGrid(m, "profiles-sim", 12, func(w float32) int {
				if w < 760 {
					return 2
				}
				return 3
			}, gridReflowOut, items, func(i int) int { return i }, func(i int, box ui.Element) {
				box.Style(style.Height(80), style.Background(m.cCard)).Label(fmt.Sprintf("card-%d", i))
			})
		})
	}, 900, 600)
	tt.Frame()
	tt.Advance(500 * time.Millisecond)

	start0, ok0 := tt.Find("card-0")
	start1, ok1 := tt.Find("card-1")
	if !ok0 || !ok1 {
		t.Fatalf("missing initial cards: ok0=%v ok1=%v", ok0, ok1)
	}
	if start1.X < start0.X+start0.W+10 {
		t.Fatalf("unexpected initial gap: c0=%v c1=%v", start0, start1)
	}

	// Shrink across 3 -> 2 columns: cards 0 and 1 stay on row 0 and must widen
	// together without overlapping horizontally on any intermediate frame.
	tt.Resize(740, 600)
	tt.Resize(732, 600)
	var sawMidShrink bool
	for _, dt := range []time.Duration{40 * time.Millisecond, 60 * time.Millisecond, 60 * time.Millisecond, 80 * time.Millisecond} {
		tt.Advance(dt)
		c0, _ := tt.Find("card-0")
		c1, _ := tt.Find("card-1")
		if c1.X < c0.X+c0.W+8 {
			t.Fatalf("cards 0 and 1 overlapped during 3->2 resize: c0=%v c1=%v", c0, c1)
		}
		if c0.W > start0.W+4 && c0.W < 355 {
			sawMidShrink = true
		}
	}
	tt.Advance(400 * time.Millisecond)
	end0, _ := tt.Find("card-0")
	end1, _ := tt.Find("card-1")
	if !sawMidShrink {
		t.Fatalf("expected card-0 width to interpolate smoothly from %v to %v", start0.W, end0.W)
	}
	if abs32(end0.W-360) > 2 || end1.X < end0.X+end0.W+10 {
		t.Fatalf("unexpected settled 2-col layout: end0=%v end1=%v", end0, end1)
	}

	// Widen back across 2 -> 3 columns: width must smoothly narrow rather than snap.
	tt.Resize(880, 600)
	tt.Resize(900, 600)
	tt.Advance(100 * time.Millisecond)
	midWiden0, _ := tt.Find("card-0")
	midWiden1, _ := tt.Find("card-1")
	if !(midWiden0.W < end0.W-4 && midWiden0.W > 296) {
		t.Fatalf("expected card-0 width to narrow gradually on 2->3 resize: start=%v mid=%v", end0.W, midWiden0.W)
	}
	if midWiden1.X < midWiden0.X+midWiden0.W+8 {
		t.Fatalf("cards 0 and 1 overlapped during 2->3 resize: c0=%v c1=%v", midWiden0, midWiden1)
	}
	tt.Advance(500 * time.Millisecond)
	if tt.Animating() {
		t.Fatalf("expected flipGrid animations to settle after resize")
	}
}

func TestConnectivityIdleStopsLoopAnimations(t *testing.T) {
	m, tt := ctyBench(t, tools.CategoryGeneral, "", false)
	s := m.cty.ensure()
	s.ips = map[string]*exitIP{
		"global":   {info: &tools.IPInfo{Country: "US", CountryCode: "US", IP: "1.1.1.1"}},
		"domestic": {info: &tools.IPInfo{Country: "CN", CountryCode: "CN", IP: "2.2.2.2"}},
	}
	s.bumpIps()
	s.view = ctyUnlock
	s.viewSig.Set(ctyUnlock)
	s.sitesBusy = false
	s.bumpSites()
	s.unlocks = tools.UnlockList(nil, nil)
	s.checking = map[string]bool{"openai": true}
	s.bumpUnlocks()
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if !tt.Animating() {
		t.Fatalf("expected checking spinner loop to animate while checking")
	}

	s.checking = map[string]bool{}
	s.bumpUnlocks()
	tt.Frame()
	tt.Advance(600 * time.Millisecond)
	if tt.Animating() {
		t.Fatalf("expected no background loop animations when connectivity unlock page is idle")
	}
}

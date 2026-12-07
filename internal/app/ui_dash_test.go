package app

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mygo-clash/mygo-clash/internal/app/locales"
	"github.com/mygo-clash/mygo-clash/internal/cloudsync"
	"github.com/mygo-clash/mygo-clash/internal/config"
	"github.com/mygo-clash/mygo-clash/internal/coreapi"
	"github.com/mygo-clash/mygo-clash/internal/coremgr"
	"github.com/mygo-clash/mygo-clash/internal/paths"
	"github.com/mygo-clash/mygo-clash/internal/tools"
	"github.com/mygo-clash/mygo-clash/internal/usage"
)

func TestFlagOf(t *testing.T) {
	tests := []struct{ name, want string }{
		{"🇯🇵 Tokyo", "JP"},
		{"JP 01", "JP"},
		{"tokyo-hysteria2", "JP"},
		{"us-hysteria2", "US"},
		{"Tokyo", "JP"},
		{"Osaka", "JP"},
		{"Hong Kong 01", "HK"},
		{"hongkong-vless", "HK"},
		{"Los Angeles", "US"},
		{"San Jose 01", "US"},
		{"New York", "US"},
		{"NRT 01", "JP"},
		{"JPN-02", "JP"},
		{"HKG-01", "HK"},
		{"SJC", "US"},
		{"GR 01", "GR"},
		{"东京 01", "JP"},
		{"圣何塞", "US"},
		{"UK London", "GB"},
		{"Frankfurt", "DE"},
		{"Singapore", "SG"},
		{"Seoul", "KR"},
		{"Taipei", "TW"},
		{"Sydney", "AU"},
		{"Toronto", "CA"},
		{"Dubai", "AE"},
		{"Node 01", ""},
		{"Auto", ""},
		{"DIRECT", ""},
	}
	for _, c := range tests {
		if got := flagOf(c.name); got != c.want {
			t.Errorf("flagOf(%q) = %q, want %q", c.name, got, c.want)
		}
	}
}

func newDashTestApp(t *testing.T) *App {
	t.Helper()
	store, err := config.Load(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	a := &App{
		ctx:      ctx,
		dirs:     paths.Dirs{Data: t.TempDir()},
		settings: store,
		logs:     newLogRing(100),
		usage:    usage.Open(filepath.Join(t.TempDir(), "usage.json")),
		syncer:   &syncer{state: &cloudsync.State{DeviceID: "test"}},
	}
	a.syncer.a = a
	return a
}

func TestHomeCardsLayoutAndGlideOnResize(t *testing.T) {
	a := newDashTestApp(t)

	m := &mainUI{a: a, page: "home"}
	m.st = config.Defaults()
	m.st.Theme = "light"
	m.state.Core.Status = coremgr.StatusStopped
	m.home.ipFor = m.runtime + 1
	m.home.sitesTested = true
	m.home.sites = tools.ConnectivitySites[:6]
	m.ts = coreapi.TailscaleStatus{Source: "off", Peers: []coreapi.TailscalePeer{}}
	m.tsPage.edited, m.tsPage.sysMode, m.tsPage.groupsAt = true, "off", m.runtime+1

	tt := ui.NewTester(func() {
		c := ui.Current()
		m.frame++
		m.pal = mainPalette(false, false, "", "")
		m.ensure()
		c.SetTheme(m.pal.Theme)
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(0, 22)).Children(func() {
			m.homeCards()
		})
	}, 1000, 800)
	tt.Frame()
	tt.Advance(500 * time.Millisecond)

	rProf, ok1 := tt.Find(locales.HomeProfile())
	rIP, ok2 := tt.Find(locales.HomeCardIp())
	rTS, ok3 := tt.Find("Tailscale")
	if !ok1 || !ok2 || !ok3 {
		t.Fatalf("missing home card labels: %v %v %v", ok1, ok2, ok3)
	}
	if !(rProf.X < rIP.X && rIP.X < rTS.X) || abs32(rProf.Y-rTS.Y) > 10 {
		t.Fatalf("expected 3 cards on first row at 1000px, got profile=%v ip=%v tailscale=%v", rProf, rIP, rTS)
	}

	// Simulate continuous resize across the 820px breakpoint (3 cols -> 2 cols).
	tt.Resize(680, 800)
	tt.Resize(670, 800)
	tt.Advance(100 * time.Millisecond)
	midTS, _ := tt.Find("Tailscale")
	tt.Advance(500 * time.Millisecond)
	endTS, _ := tt.Find("Tailscale")

	if !(endTS.Y > rTS.Y+30 && endTS.X < rTS.X-30) {
		t.Fatalf("Tailscale did not wrap to row 2 at 670px: start=%v end=%v", rTS, endTS)
	}
	if !(midTS.Y > rTS.Y+1 && midTS.Y < endTS.Y-1) || !(midTS.X < rTS.X-1 && midTS.X > endTS.X+1) {
		t.Fatalf("Tailscale jumped instead of gliding on resize: start=%v mid=%v end=%v", rTS, midTS, endTS)
	}
}

func TestHomeSheetNodeKeysGlidesOnResize(t *testing.T) {
	a := newDashTestApp(t)

	m := &mainUI{a: a, page: "home"}
	m.st = config.Defaults()
	m.st.Theme = "light"
	m.home.view = ProxiesView{
		Groups: []ProxyGroup{{
			Name: "Proxy",
			Type: "Selector",
			Now:  "Node-A",
			All: []ProxyItem{
				{Name: "Node-A", Delay: 40},
				{Name: "Node-B", Delay: 50},
				{Name: "Node-C", Delay: 60},
				{Name: "Node-D", Delay: 70},
			},
		}},
	}

	tt := ui.NewTester(func() {
		c := ui.Current()
		m.frame++
		m.pal = mainPalette(false, false, "", "")
		m.ensure()
		c.SetTheme(m.pal.Theme)
		winSize := c.Size()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			m.nodeKeys("exit", true, func() string { return "Node-A" }, func() float32 { return winSize.Get().Width })
		})
	}, 620, 400)
	tt.Frame()
	tt.Advance(500 * time.Millisecond)

	startC, ok := tt.Find("Node-C")
	if !ok {
		t.Fatalf("missing Node-C")
	}

	// Cross from 3 cols (>= 548px) down to 2 cols (~420px).
	tt.Resize(440, 400)
	tt.Resize(430, 400)
	tt.Advance(90 * time.Millisecond)
	midA, _ := tt.Find("Node-A")
	midB, _ := tt.Find("Node-B")
	midC, _ := tt.Find("Node-C")
	tt.Advance(500 * time.Millisecond)
	endC, _ := tt.Find("Node-C")

	if !(endC.Y > startC.Y+20 && endC.X < startC.X-50) {
		t.Fatalf("Node-C did not wrap to row 2 at 430px: start=%v end=%v", startC, endC)
	}
	if !(midC.Y > startC.Y+1 && midC.Y < endC.Y-1) || !(midC.X < startC.X-1 && midC.X > endC.X+1) {
		t.Fatalf("Node-C jumped instead of gliding on sheet resize: start=%v mid=%v end=%v", startC, midC, endC)
	}
	if midB.X < midA.X+midA.W-2 {
		t.Fatalf("Node-A and Node-B overlapped horizontally during resize: a=%v b=%v", midA, midB)
	}
}

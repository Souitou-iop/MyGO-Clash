package app

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mygo-clash/mygo-clash/internal/cloudsync"
	"github.com/mygo-clash/mygo-clash/internal/config"
	"github.com/mygo-clash/mygo-clash/internal/coreapi"
	"github.com/mygo-clash/mygo-clash/internal/coremgr"
	"github.com/mygo-clash/mygo-clash/internal/paths"
	"github.com/mygo-clash/mygo-clash/internal/tools"
	"github.com/mygo-clash/mygo-clash/internal/usage"
)

func TestViewsHaveCleanReactivity(t *testing.T) {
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
		logs:     newLogRing(2000),
		usage:    usage.Open(filepath.Join(t.TempDir(), "usage.json")),
		syncer:   &syncer{state: &cloudsync.State{DeviceID: "test"}},
	}
	a.syncer.a = a

	cases := []struct {
		name  string
		setup func(m *mainUI)
		build func(m *mainUI)
	}{
		{"sidebar", nil, func(m *mainUI) { m.sidebar() }},
		{"home", nil, func(m *mainUI) { m.homeView() }},
		{"connectivity-exit", func(m *mainUI) { m.cty.view = ctyExit }, func(m *mainUI) { m.connectivityView() }},
		{"connectivity-sites", func(m *mainUI) { m.cty.view = ctySites }, func(m *mainUI) { m.connectivityView() }},
		{"connectivity-unlock", func(m *mainUI) { m.cty.view = ctyUnlock }, func(m *mainUI) { m.connectivityView() }},
		{"connectivity-speed", func(m *mainUI) { m.cty.view = ctySpeed }, func(m *mainUI) { m.connectivityView() }},
		{"tailscale", nil, func(m *mainUI) { m.tailscaleView() }},
		{"tailscale-embedded", func(m *mainUI) {
			m.st.Tailscale.Mode = "embedded"
			m.tsPage.sysMode = "embedded"
			m.ts = coreapi.TailscaleStatus{Source: "embedded", BackendState: "Running", Peers: []coreapi.TailscalePeer{}}
		}, func(m *mainUI) { m.tailscaleView() }},
		{"onboarding", nil, func(m *mainUI) { m.onboardingView() }},
		{"settings", nil, func(m *mainUI) { m.settingsView() }},
		{"proxies", nil, func(m *mainUI) { m.proxiesView() }},
		{"providers", nil, func(m *mainUI) { m.providersView() }},
		{"chains", nil, func(m *mainUI) { m.chainsView() }},
		{"profiles", nil, func(m *mainUI) { m.profilesView() }},
		{"rules", nil, func(m *mainUI) { m.rulesView() }},
		{"connections", nil, func(m *mainUI) { m.connectionsView() }},
		{"stats", nil, func(m *mainUI) { m.statsView() }},
		{"logs", nil, func(m *mainUI) { m.logsView() }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := &mainUI{a: a, page: tc.name}
			m.st = config.Defaults()
			m.st.Theme = "light"
			m.st.UI.OnboardingSeen = tc.name != "onboarding"
			m.state.Core.Status = coremgr.StatusStopped
			m.home.ipFor = m.runtime + 1
			m.dash.totalsAt = time.Now()
			m.ts = coreapi.TailscaleStatus{Source: "off", Peers: []coreapi.TailscalePeer{}}
			m.up = make([]int64, trafficLen)
			m.down = make([]int64, trafficLen)
			m.cty.started = true
			m.cty.sites = tools.ConnectivitySites
			m.cty.rounds = map[string][]int{}
			m.cty.checking = map[string]bool{}
			m.cty.results = map[string]unlockResult{}
			m.cty.ips = map[string]*exitIP{}
			m.cty.unlocks = tools.UnlockList(nil, nil)
			m.tsPage.edited, m.tsPage.sysMode, m.tsPage.groupsAt = true, "off", m.runtime+1
			m.onb.open = tc.name == "onboarding"
			if tc.setup != nil {
				tc.setup(m)
			}

			tt := ui.NewTester(func() {
				c := ui.Current()
				m.frame++
				m.pal = mainPalette(false, false, "", "")
				m.ensure()
				c.SetTheme(m.pal.Theme)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					tc.build(m)
				})
			}, 960, 680)
			tt.Frame()
			tt.Advance(250 * time.Millisecond)

			if got := tt.Untracked(); len(got) > 0 {
				t.Errorf("%s Untracked reads: %v", tc.name, got)
			}
			if got := tt.OwnedWrites(); len(got) > 0 {
				t.Errorf("%s OwnedWrites: %v", tc.name, got)
			}
			if got := tt.StaticEffects(); len(got) > 0 {
				t.Errorf("%s StaticEffects: %v", tc.name, got)
			}
		})
	}

	t.Run("quickpanel", func(t *testing.T) {
		p := &quickPanel{a: a, st: config.Defaults()}
		p.state.Core.Status = coremgr.StatusRunning
		p.groups = []ProxyGroup{{Name: "Proxy", Type: "Selector", Now: "Auto", All: []ProxyItem{{Name: "Auto", Delay: 42}}}}
		p.group = "Proxy"
		tt := ui.NewTester(p.view, panelW, 520)
		tt.Frame()
		tt.Advance(250 * time.Millisecond)
		if got := tt.Untracked(); len(got) > 0 {
			t.Errorf("quickpanel Untracked reads: %v", got)
		}
		if got := tt.OwnedWrites(); len(got) > 0 {
			t.Errorf("quickpanel OwnedWrites: %v", got)
		}
		if got := tt.StaticEffects(); len(got) > 0 {
			t.Errorf("quickpanel StaticEffects: %v", got)
		}
	})
}

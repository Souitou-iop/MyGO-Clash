package config

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestPatchMergesAndValidates(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	s, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	old, cur, err := s.Patch([]byte(`{"clash":{"mixedPort":7890,"mode":"global"},"tun":{"enabled":true},"hotkeys":{"bindings":{"toggle-tun":"CmdOrCtrl+Shift+T","bogus":"X"}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if old.Clash.MixedPort != 7897 || cur.Clash.MixedPort != 7890 || cur.Clash.Mode != "global" || !cur.Tun.Enabled {
		t.Fatalf("patch: %+v", cur.Clash)
	}
	if cur.Clash.SocksPort != 7898 || cur.Tun.Stack != "mixed" {
		t.Fatal("a patch lost fields it did not name")
	}
	if _, ok := cur.Hotkeys.Bindings["bogus"]; ok || cur.Hotkeys.Bindings["toggle-tun"] == "" {
		t.Fatalf("bindings %v", cur.Hotkeys.Bindings)
	}

	// null removes a key: the field returns to its default.
	_, cur, err = s.Patch([]byte(`{"clash":{"mode":null}}`))
	if err != nil || cur.Clash.Mode != "rule" {
		t.Fatalf("null: %v %v", cur.Clash.Mode, err)
	}

	// Invalid settings are refused and nothing changes.
	for _, bad := range []string{
		`{"clash":{"socksEnabled":true,"socksPort":7890}}`,
		`{"accent":"blue"}`,
		`{"sync":{"enabled":true,"url":"http://dav.example.com"}}`,
		`{"tun":{"routeExcludeAddress":["not-a-cidr"]}}`,
		`{"clash":{"controller":{"enabled":true,"address":"0.0.0.0:9090","secret":""}}}`,
		`{"clash":{"lanAuth":{"enabled":true,"username":"","password":"x"}}}`,
		`{"clash":{"lanAuth":{"enabled":true,"username":"a:b","password":"x"}}}`,
	} {
		before := s.Get()
		if _, _, err := s.Patch([]byte(bad)); err == nil {
			t.Errorf("accepted %s", bad)
		}
		if after := s.Get(); after.Clash.MixedPort != before.Clash.MixedPort || after.Accent != before.Accent {
			t.Errorf("%s changed the settings", bad)
		}
	}

	_, cur, err = s.Patch([]byte(`{"clash":{"lanAuth":{"enabled":true,"username":" me ","password":"p:w"}}}`))
	if err != nil || cur.Clash.LANAuth.Username != "me" || cur.Clash.LANAuth.Password != "p:w" {
		t.Fatalf("lanAuth: %+v %v", cur.Clash.LANAuth, err)
	}

	reloaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Get().Clash.MixedPort != 7890 {
		t.Fatal("not saved")
	}
	if fi, _ := os.Stat(path); fi.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v", fi.Mode().Perm())
	}
	data, _ := os.ReadFile(path)
	if !strings.Contains(string(data), `"mixedPort": 7890`) {
		t.Fatalf("file:\n%s", data)
	}
}

func TestHomeCardsMigrate(t *testing.T) {
	d := Defaults().UI.HomeCards
	old := []HomeCard{
		{"profile", true}, {"proxy", true}, {"network", false}, {"mode", true},
		{"traffic", true}, {"tailscale", false}, {"bogus", true}, {"system", true},
	}
	got := normalizeHomeCards(old, d)
	if len(got) != len(d) {
		t.Fatalf("got %d cards, want %d", len(got), len(d))
	}
	want := map[string]bool{"control": true, "tailscale": false, "system": true, "test": true}
	for i, c := range got {
		if c.ID != d[i].ID {
			t.Fatalf("card %d is %q, want the default order (%q)", i, c.ID, d[i].ID)
		}
		if v, ok := want[c.ID]; ok && c.Visible != v {
			t.Errorf("%s visible = %v, want %v", c.ID, c.Visible, v)
		}
	}

	// A current layout keeps its order; unknown and repeated cards go,
	// missing ones come back hidden.
	cur := []HomeCard{{"traffic", true}, {"control", false}, {"traffic", false}, {"gone", true}}
	got = normalizeHomeCards(cur, d)
	if got[0] != (HomeCard{"traffic", true}) || got[1] != (HomeCard{"control", false}) || len(got) != len(d) {
		t.Fatalf("got %v", got)
	}
	for _, c := range got[2:] {
		if c.Visible {
			t.Errorf("added card %s is visible", c.ID)
		}
	}
}

func TestNavUnlockBecomesConnectivity(t *testing.T) {
	s := Defaults()
	s.UI.Nav = []string{"home", "unlock", "proxies"}
	s.UI.NavKnown = Defaults().UI.Nav // nothing new to add
	if err := s.Normalize(); err != nil {
		t.Fatal(err)
	}
	want := []string{"home", "connectivity", "proxies", "settings"}
	if !slices.Equal(s.UI.Nav, want) {
		t.Fatalf("nav = %v, want %v", s.UI.Nav, want)
	}
}

func TestAddNewPages(t *testing.T) {
	defaults := []string{"home", "proxies", "profiles", "connections", "stats", "rules", "logs", "tailscale", "connectivity", "settings"}
	// Saved before stats existed: it shows up after connections.
	got := addNewPages([]string{"home", "connections", "rules", "settings"}, nil, defaults)
	if want := []string{"home", "connections", "stats", "rules", "settings"}; !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	// Hidden by the user after it was offered: stays hidden.
	got = addNewPages([]string{"home", "connections", "rules", "settings"}, defaults, defaults)
	if want := []string{"home", "connections", "rules", "settings"}; !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestTailscaleProfilesMigrate(t *testing.T) {
	s := Defaults()
	s.Tailscale.Mode = "embedded"
	s.Tailscale.Hostname = "old-name"
	s.Tailscale.ControlURL = "https://hs.example.com"
	s.Tailscale.ProxyName = "Headscale"
	s.Tailscale.ShareProxyPort = 7891
	if err := s.Normalize(); err != nil {
		t.Fatal(err)
	}
	if len(s.Tailscale.Profiles) != 1 || s.Tailscale.Active != "default" {
		t.Fatalf("profiles = %+v, active %q", s.Tailscale.Profiles, s.Tailscale.Active)
	}
	p := s.Tailscale.ActiveProfile()
	if p.Name != "Headscale" || p.Control != "https://hs.example.com" || p.Hostname != "old-name" || p.ProxyName != "Headscale" || p.ShareProxyPort != 7891 {
		t.Fatalf("profile = %+v", p)
	}
	if s.Tailscale.ControlURL != p.Control || s.Tailscale.Hostname != p.Hostname {
		t.Fatal("the compatibility fields do not mirror the active profile")
	}
}

func TestTailscaleProfilesNormalize(t *testing.T) {
	s := Defaults()
	s.Tailscale.Profiles = []TailscaleProfile{
		{ID: "a", Name: "Same", Control: "https://one.example.com"},
		{ID: "a", Name: "Same", Control: "http://two.example.com"},
	}
	s.Tailscale.Active = "missing"
	if err := s.Normalize(); err != nil {
		t.Fatal(err)
	}
	if s.Tailscale.Active != "a" || s.Tailscale.Profiles[0].ID != "a" || s.Tailscale.Profiles[1].ID != "a-2" {
		t.Fatalf("profiles = %+v, active %q", s.Tailscale.Profiles, s.Tailscale.Active)
	}
	if s.Tailscale.Profiles[0].Name == s.Tailscale.Profiles[1].Name {
		t.Fatalf("names are not unique: %q", s.Tailscale.Profiles[0].Name)
	}
}

func TestPatchTailscaleLegacyFieldUpdatesActiveProfile(t *testing.T) {
	s, err := Load(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Update(func(st *Settings) {
		st.Tailscale.Profiles = []TailscaleProfile{
			{ID: "default", Name: "Tailscale"},
			{ID: "hs", Name: "Headscale", Control: "https://hs.example.com"},
		}
		st.Tailscale.Active = "hs"
	}); err != nil {
		t.Fatal(err)
	}
	if _, cur, err := s.Patch([]byte(`{"tailscale":{"hostname":"laptop"}}`)); err != nil {
		t.Fatal(err)
	} else {
		if got := cur.Tailscale.ActiveProfile().Hostname; got != "laptop" {
			t.Fatalf("hostname = %q", got)
		}
		if cur.Tailscale.Hostname != "laptop" {
			t.Fatalf("compatibility hostname = %q", cur.Tailscale.Hostname)
		}
		if cur.Tailscale.Profiles[0].Hostname != "" {
			t.Fatalf("the other profile changed: %+v", cur.Tailscale.Profiles[0])
		}
	}
}

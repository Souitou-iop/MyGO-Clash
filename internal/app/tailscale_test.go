package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/mygo-clash/mygo-clash/internal/config"
	"github.com/mygo-clash/mygo-clash/internal/coreapi"
	"github.com/mygo-clash/mygo-clash/internal/paths"
	"github.com/mygo-clash/mygo-clash/internal/secure"
)

func TestTailscaleProfileStatesStayApart(t *testing.T) {
	dir := t.TempDir()
	sealer, err := secure.NewSealer(make([]byte, 32), nil)
	if err != nil {
		t.Fatal(err)
	}
	a := &App{dirs: paths.Dirs{Data: dir}, sealer: sealer}
	m := newTailscaleManager(a)
	if got := m.statePath("default"); got != filepath.Join(dir, "tailscale.bin") {
		t.Fatalf("default state path = %s", got)
	}
	if got := m.statePath("home"); got != filepath.Join(dir, "tailscale-home.bin") {
		t.Fatalf("profile state path = %s", got)
	}
	for id, value := range map[string]string{"default": "cloud", "home": "headscale"} {
		data, _ := json.Marshal(coreapi.TailscaleState{Version: 1, State: map[string][]byte{"id": []byte(value)}, NodeID: id})
		if err := sealer.WriteFile(m.statePath(id), data, tsStateLabel); err != nil {
			t.Fatal(err)
		}
	}
	if got := string(m.stateFor("default").State["id"]); got != "cloud" {
		t.Fatalf("default state = %q", got)
	}
	if got := string(m.stateFor("home").State["id"]); got != "headscale" {
		t.Fatalf("home state = %q", got)
	}
	m.forgetState("home")
	if _, err := os.Stat(m.statePath("home")); !os.IsNotExist(err) {
		t.Fatalf("the forgotten state is still there: %v", err)
	}
	if _, err := os.Stat(m.statePath("default")); err != nil {
		t.Fatalf("forgetting one state removed another: %v", err)
	}
}

func TestTailscaleProfilesHaveOneActive(t *testing.T) {
	s := config.Defaults()
	s.Tailscale.Profiles = []config.TailscaleProfile{{ID: "a", Name: "Tailscale"}}
	if err := s.Normalize(); err != nil {
		t.Fatal(err)
	}
	if s.Tailscale.Active != "a" || s.Tailscale.ActiveProfile().Name != "Tailscale" {
		t.Fatalf("active = %q, profile = %+v", s.Tailscale.Active, s.Tailscale.ActiveProfile())
	}
}

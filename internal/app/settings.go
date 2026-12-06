package app

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"path/filepath"
	"reflect"
	"slices"
	"time"

	"github.com/egoist/mygo"

	"github.com/mygo-clash/mygo-clash/internal/config"
	"github.com/mygo-clash/mygo-clash/internal/coreapi"
	"github.com/mygo-clash/mygo-clash/internal/service"
	"github.com/mygo-clash/mygo-clash/internal/sysproxy"
	"github.com/mygo-clash/mygo-clash/internal/webrtc"
)

// changeSettings saves new settings and does what they change.
func (a *App) changeSettings(ctx context.Context, patch []byte) (config.Settings, error) {
	old, cur, err := a.settings.Patch(patch)
	if err != nil {
		return old, err
	}
	if err := a.settingsChanged(ctx, old, cur); err != nil {
		return cur, err
	}
	return cur, nil
}

// updateSettings changes settings from Go.
func (a *App) updateSettings(ctx context.Context, fn func(*config.Settings)) (config.Settings, error) {
	old, cur, err := a.settings.Update(fn)
	if err != nil {
		return old, err
	}
	return cur, a.settingsChanged(ctx, old, cur)
}

// settingsChanged applies the differences between two settings: as little
// as needed, a mode switch never reloads the configuration.
func (a *App) settingsChanged(ctx context.Context, old, cur config.Settings) error {
	_ = SettingsEvent.Broadcast(cur)
	a.main.refresh()
	logSwitches(ctx, old, cur)
	changed := func(f func(config.Settings) any) bool { return !reflect.DeepEqual(f(old), f(cur)) }
	var errs []error

	if old.Theme != cur.Theme {
		a.applyTheme(cur)
	}
	if old.Language != cur.Language {
		a.applyLocale(cur)
	}

	// The core: how it runs, then what it runs. Check TUN service
	// prerequisites before updating tray expectations or spawning work so an
	// impossible switch never flickers.
	needRestart := old.CoreMode != cur.CoreMode
	if cur.Tun.Enabled && !old.Tun.Enabled && (a.core == nil || !a.core.State().Privileged) {
		svc := a.snapshot().Service
		if !svc.Usable() {
			// TUN needs the service: undo the switch and say why. The
			// pages, the tray and the hotkey install it first instead.
			_, _, _ = a.settings.Update(func(s *config.Settings) { s.Tun.Enabled = false })
			reverted := a.settings.Get()
			_ = SettingsEvent.Broadcast(reverted)
			a.main.refresh()
			if a.panel != nil {
				a.panel.invalidate()
			}
			if a.tray != nil {
				a.tray.expect(reverted)
				go a.tray.rebuild()
			}
			log.Printf("switch: TUN off again: the service is not usable")
			if svc.Installed && svc.Outdated {
				a.notify(Notice{Level: "warning", Message: tr(a, "serviceOutdated"), Action: "repair-service", Page: "settings/network"})
				return errors.New(tr(a, "serviceOutdated"))
			}
			a.notify(Notice{Level: "warning", Message: tr(a, "tunNeedsService"), Action: "install-tun", Page: "settings/network"})
			return errors.New(tr(a, "tunNeedsService"))
		}
		needRestart = true // move the core to the service
	}

	sysChange := changed(func(s config.Settings) any { return []any{s.SystemProxy, s.Clash.MixedPort} })
	if sysChange {
		a.sysApplying.Add(1)
		defer func() {
			if a.sysApplying.Add(-1) == 0 && a.tray != nil {
				a.tray.refresh()
			}
		}()
	}
	tunChange := old.Tun.Enabled != cur.Tun.Enabled || needRestart
	if tunChange {
		a.tunApplying.Add(1)
		defer func() {
			if a.tunApplying.Add(-1) == 0 && a.tray != nil {
				a.tray.refresh()
			}
		}()
	}

	// The icon turns as the switch does; the pending counters keep tray
	// refreshes from reverting to stale AppState while applies are in flight.
	if old.SystemProxy.Enabled != cur.SystemProxy.Enabled || old.Tun.Enabled != cur.Tun.Enabled {
		a.tray.expect(cur)
	}
	if a.panel != nil && (old.OLED != cur.OLED || old.SystemProxy.Enabled != cur.SystemProxy.Enabled || old.Tun.Enabled != cur.Tun.Enabled || old.Clash.Mode != cur.Clash.Mode) {
		a.panel.invalidate()
	}
	if changed(func(s config.Settings) any { return s.Hotkeys }) {
		a.registerHotkeys(cur)
	}
	// The menu shows the mode and the switches with their checkmarks.
	if changed(func(s config.Settings) any {
		return []any{s.Language, s.Tray, s.TrayClick, s.Tailscale.Mode, s.Clash.Mode, s.SystemProxy.Enabled, s.Tun.Enabled}
	}) && a.tray != nil {
		go a.tray.rebuild()
	}
	if a.tray != nil {
		a.tray.speed(cur.Tray.ShowSpeed)
	}

	if needRestart {
		if tunChange {
			a.tunApplying.Add(1)
		}
		go func() {
			if tunChange {
				defer func() {
					if a.tunApplying.Add(-1) == 0 && a.tray != nil {
						a.tray.refresh()
					}
				}()
			}
			a.startCore(context.Background())
		}()
	} else {
		onlyMode := old.Clash.Mode != cur.Clash.Mode
		structural := changed(func(s config.Settings) any {
			c := s.Clash
			c.Mode = ""
			return []any{c, s.Tun, s.DNS, s.BuiltinEnhanced, s.Tailscale, s.RuleSets, s.ProxyChains}
		})
		switch {
		case structural:
			if err := a.applyConfig(ctx); err != nil {
				errs = append(errs, err)
			}
		case onlyMode:
			if err := a.patchMode(ctx, cur.Clash.Mode); err != nil {
				errs = append(errs, err)
			}
		}
		if old.Clash.LogLevel != cur.Clash.LogLevel && a.logs.hub != nil {
			a.logs.hub.restart()
		}
	}
	if changed(func(s config.Settings) any { return []any{s.SystemProxy, s.Clash.MixedPort} }) {
		if err := a.applySystemProxy(cur); err != nil {
			errs = append(errs, err)
		}
	}
	if changed(func(s config.Settings) any { return []any{s.WebRTCGuard, s.SystemProxy.Enabled, s.Tun.Enabled} }) {
		a.applyWebRTC(cur)
	}
	if changed(func(s config.Settings) any { return s.Sync }) {
		a.syncer.restart()
		// The core's node forwards the port of word between devices.
		if cur.Tailscale.Mode == "embedded" && changed(func(s config.Settings) any { return []any{s.Sync.Enabled, s.Sync.Tailnet} }) && !needRestart {
			go func() {
				if err := a.applyConfig(context.Background()); err != nil {
					log.Printf("apply the configuration for sync: %v", err)
				}
			}()
		}
	}
	if changed(func(s config.Settings) any { return s.Stats }) {
		a.applyStatsOptions(cur)
	}
	if changed(func(s config.Settings) any { return s.Updates }) && a.updates != nil {
		a.updates.schedule()
	}
	if changed(func(s config.Settings) any { return s.Tailscale }) {
		a.ts.settingsChanged(old.Tailscale, cur.Tailscale)
	}
	if old.Agent != cur.Agent {
		a.applyControl(cur)
	}
	if !reflect.DeepEqual(syncable(old), syncable(cur)) {
		a.syncer.changed()
	}
	return errors.Join(errs...)
}

// patchMode switches the mode of the running core without a reload.
func (a *App) patchMode(ctx context.Context, mode string) error {
	c := a.core.Client()
	if c == nil {
		return nil
	}
	if err := c.PatchGeneral(ctx, coreapi.GeneralPatch{Mode: mode}); err != nil {
		return err
	}
	if a.settings.Get().AutoCloseConnections {
		_ = c.CloseAllConnections(ctx)
	}
	a.updateState(func(s *AppState) { s.Mode = mode })
	return nil
}

// setMode switches the mode, from the tray, a shortcut or the panel, the
// source.
func (a *App) setMode(source, mode string) {
	if _, err := a.updateSettings(from(context.Background(), source), func(s *config.Settings) { s.Clash.Mode = mode }); err != nil {
		a.notifyErr("", tr(a, "modeFailed"), err)
	}
}

// setSystemProxy sets the system proxy on or off, from source.
func (a *App) setSystemProxy(source string, on bool) {
	wasOn := a.settings.Get().SystemProxy.Enabled
	cur, err := a.updateSettings(from(context.Background(), source), func(s *config.Settings) { s.SystemProxy.Enabled = on })
	if err == nil && wasOn == on && a.snapshot().SystemProxyError != "" {
		err = a.applySystemProxy(cur)
	}
	if err != nil {
		a.notifyErr("settings/network", tr(a, "sysproxyFailed"), err)
	}
}

// toggleSystemProxy turns the system proxy on or off, from source.
func (a *App) toggleSystemProxy(source string) {
	if _, err := a.updateSettings(from(context.Background(), source), func(s *config.Settings) { s.SystemProxy.Enabled = !s.SystemProxy.Enabled }); err != nil {
		a.notifyErr("settings/network", tr(a, "sysproxyFailed"), err)
	}
}

// setTun sets TUN on or off, from source.
func (a *App) setTun(source string, on bool) {
	if on && !a.snapshot().TunAvailable {
		a.installServiceForTun()
		return
	}
	_, _ = a.updateSettings(from(context.Background(), source), func(s *config.Settings) { s.Tun.Enabled = on })
}

// toggleTun turns TUN on or off, from source.
func (a *App) toggleTun(source string) {
	on := !a.settings.Get().Tun.Enabled
	if on && !a.snapshot().TunAvailable {
		a.installServiceForTun()
		return
	}
	_, _ = a.updateSettings(from(context.Background(), source), func(s *config.Settings) { s.Tun.Enabled = !s.Tun.Enabled })
}

// installService installs, repairs or updates the service, asking for an
// administrator's authorization, and moves the core to it. With enableTun
// it then turns TUN mode on: turning TUN on without the service installs
// it first, as Clash Verge does.
func (a *App) installService(ctx context.Context, enableTun bool) error {
	err := service.Elevate(ctx, tr(a, "servicePrompt"), "service", "install", "--name", a.slug, "--owner", service.CurrentOwner())
	if err != nil {
		return err
	}
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) && !a.checkService(ctx).Usable() {
		time.Sleep(300 * time.Millisecond)
	}
	if !a.checkService(ctx).Usable() {
		return errors.New("the service was installed but did not start")
	}
	a.startCore(ctx)
	if !enableTun {
		return nil
	}
	if !a.snapshot().TunAvailable {
		return errors.New(tr(a, "tunNeedsService"))
	}
	_, err = a.updateSettings(from(ctx, "service install"), func(s *config.Settings) { s.Tun.Enabled = true })
	return err
}

// installServiceForTun turns TUN on from the tray, the quick panel or a
// hotkey when the service is missing or outdated: the system's
// authorization dialog asks first, and declining it changes nothing.
func (a *App) installServiceForTun() {
	err := a.installService(context.Background(), true)
	if err != nil && !errors.Is(err, service.ErrCanceled) {
		a.notifyErr("settings/network", tr(a, "serviceFailed"), err)
	}
}

type sysProxySpec struct {
	want          sysproxy.Proxy
	pacScript     string
	guard         bool
	guardInterval int
}

func sysProxySpecEqual(a, b sysProxySpec) bool {
	return a.want.Enabled == b.want.Enabled &&
		a.want.Host == b.want.Host &&
		a.want.Port == b.want.Port &&
		a.want.PAC == b.want.PAC &&
		slices.Equal(a.want.Bypass, b.want.Bypass) &&
		a.pacScript == b.pacScript &&
		a.guard == b.guard &&
		a.guardInterval == b.guardInterval
}

func (a *App) sysproxySet(want sysproxy.Proxy) error {
	if a.setSysProxy != nil {
		return a.setSysProxy(want)
	}
	return sysproxy.Set(want)
}

func (a *App) isReleased() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.released
}

// applySystemProxy sets the system's proxy as the settings say, and
// guards it. Calls are serialized and converge to the latest settings.
func (a *App) applySystemProxy(st config.Settings) error {
	a.sysApplying.Add(1)
	defer func() {
		if a.sysApplying.Add(-1) == 0 && a.tray != nil {
			a.tray.refresh()
		}
	}()
	a.sysproxyMu.Lock()
	defer a.sysproxyMu.Unlock()
	if a.isReleased() {
		return nil
	}
	if a.settings != nil {
		st = a.settings.Get()
	}
	sp := st.SystemProxy
	if !sp.Enabled {
		a.guard.Stop()
		a.pac.Close()
		if !a.snapshot().SystemProxy && (!a.lastSysApplied || !a.lastSysSpec.want.Enabled) {
			return nil
		}
		err := a.sysproxySet(sysproxy.Proxy{Enabled: false})
		if err == nil {
			a.lastSysSpec = sysProxySpec{want: sysproxy.Proxy{Enabled: false}}
			a.lastSysApplied = true
		} else {
			a.lastSysApplied = false
		}
		a.updateState(func(s *AppState) {
			s.SystemProxy = false
			s.SystemProxyError = errString(err)
		})
		return err
	}
	if a.core != nil && a.core.Client() == nil {
		// The proxy goes on once the core runs: until then it would break
		// every connection.
		return nil
	}
	want := sysproxy.Proxy{Enabled: true, Host: sp.Host, Port: st.Clash.MixedPort}
	if sp.UseDefaultBypass {
		want.Bypass = append(want.Bypass, sysproxy.DefaultBypass...)
	}
	for _, b := range sysproxy.ParseBypass(sp.Bypass) {
		if !slices.Contains(want.Bypass, b) {
			want.Bypass = append(want.Bypass, b)
		}
	}
	if st.Tailscale.Mode == "system" && st.Tailscale.Coexist {
		want.Bypass = append(want.Bypass, "*.ts.net", "100.64.0.0/10")
	}
	if sp.PAC {
		url, err := a.pac.Serve(sysproxy.RenderPAC(sp.PACScript, sp.Host, st.Clash.MixedPort))
		if err != nil {
			return err
		}
		want.PAC = url
	} else {
		a.pac.Close()
	}
	spec := sysProxySpec{
		want:          want,
		pacScript:     sp.PACScript,
		guard:         sp.Guard,
		guardInterval: sp.GuardInterval,
	}
	if a.lastSysApplied && a.snapshot().SystemProxy && sysProxySpecEqual(a.lastSysSpec, spec) {
		return nil
	}
	err := a.sysproxySet(want)
	if err == nil {
		a.lastSysSpec = spec
		a.lastSysApplied = true
	} else {
		a.lastSysApplied = false
	}
	a.updateState(func(s *AppState) {
		s.SystemProxy = err == nil
		s.SystemProxyError = errString(err)
	})
	if err != nil {
		return err
	}
	if sp.Guard {
		a.guard.OnFix = func() { log.Printf("the system proxy was changed; set it again") }
		a.guard.OnFail = func(err error) {
			a.notify(Notice{Level: "warning", Message: tr(a, "guardStopped"), Detail: err.Error(), Page: "settings/network"})
		}
		a.guard.Watch(want, time.Duration(sp.GuardInterval)*time.Second)
	} else {
		a.guard.Stop()
	}
	return nil
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

type sourceKey struct{}

// from marks ctx with what changes the settings, such as "tray", for the
// log of the switches.
func from(ctx context.Context, source string) context.Context {
	return context.WithValue(ctx, sourceKey{}, source)
}

func sourceOf(ctx context.Context) string {
	if s, _ := ctx.Value(sourceKey{}).(string); s != "" {
		return s
	}
	return "app"
}

func onOff(b bool) string {
	if b {
		return "on"
	}
	return "off"
}

// logSwitches notes in the app's log when the system proxy, TUN or the mode
// changes and what changed it: the core does not log a TUN that a new
// configuration turns off, nor does the system.
func logSwitches(ctx context.Context, old, cur config.Settings) {
	src := sourceOf(ctx)
	if old.SystemProxy.Enabled != cur.SystemProxy.Enabled {
		log.Printf("switch: system proxy %s (%s)", onOff(cur.SystemProxy.Enabled), src)
	}
	if old.Tun.Enabled != cur.Tun.Enabled {
		log.Printf("switch: TUN %s (%s)", onOff(cur.Tun.Enabled), src)
	}
	if old.Clash.Mode != cur.Clash.Mode {
		log.Printf("switch: mode %s → %s (%s)", old.Clash.Mode, cur.Clash.Mode, src)
	}
}

// webrtcHandling is what the browsers' WebRTC may use while the proxy
// runs as the settings say: in TUN mode, the tunnel only, which carries
// UDP; with the system proxy, UDP only through the proxy, so TCP; and as
// it likes when nothing is proxied.
func webrtcHandling(st config.Settings, tunAvailable bool) webrtc.Handling {
	switch {
	case !st.WebRTCGuard:
		return webrtc.Unset
	case st.Tun.Enabled && tunAvailable:
		return webrtc.PublicOnly
	case st.SystemProxy.Enabled:
		return webrtc.ProxiedOnly
	}
	return webrtc.Unset
}

// applyWebRTC sets the browsers' WebRTC policy for the settings.
func (a *App) applyWebRTC(st config.Settings) {
	h := webrtcHandling(st, a.snapshot().TunAvailable)
	if err := webrtc.Apply(h, filepath.Join(a.dirs.Data, "webrtc-policy.json")); err != nil {
		log.Printf("webrtc policy: %v", err)
		return
	}
	if h != webrtc.Unset {
		log.Printf("webrtc policy: %s", h)
	}
}

// windowBackground is what the main window shows before its page paints.
func windowBackground(st config.Settings) string {
	if st.OLED {
		return "light-dark(#f4f4f5, #000000)"
	}
	return "light-dark(#f4f4f5, #1a1a1d)"
}

func (a *App) applyTheme(st config.Settings) {
	switch st.Theme {
	case "light":
		mygo.Theme.SetSource(mygo.ThemeLight)
	case "dark":
		mygo.Theme.SetSource(mygo.ThemeDark)
	default:
		mygo.Theme.SetSource(mygo.ThemeSystem)
	}
}

// registerHotkeys registers the global shortcuts of the settings.
func (a *App) registerHotkeys(st config.Settings) {
	a.mu.Lock()
	old := a.hotkeys
	a.hotkeys = nil
	a.mu.Unlock()
	for _, acc := range old {
		mygo.GlobalShortcut.Unregister(acc)
	}
	if !st.Hotkeys.Enabled {
		return
	}
	actions := map[string]func(){
		config.HotkeyToggleWindow:      a.toggleMain,
		config.HotkeyQuickPanel:        func() { a.panel.toggle() },
		config.HotkeyToggleSystemProxy: func() { go a.toggleSystemProxy("hotkey") },
		config.HotkeyToggleTun:         func() { go a.toggleTun("hotkey") },
		config.HotkeyModeRule:          func() { go a.setMode("hotkey", "rule") },
		config.HotkeyModeGlobal:        func() { go a.setMode("hotkey", "global") },
		config.HotkeyModeDirect:        func() { go a.setMode("hotkey", "direct") },
		config.HotkeyLightweight:       a.enterLightweight,
		config.HotkeyReactivate: func() {
			go func() {
				if err := a.applyConfig(context.Background()); err != nil {
					a.notifyErr("profiles", tr(a, "applyFailed"), err)
				}
			}()
		},
	}
	var registered []string
	for action, acc := range st.Hotkeys.Bindings {
		fn, ok := actions[action]
		if !ok || acc == "" {
			continue
		}
		if err := mygo.GlobalShortcut.Register(acc, fn); err != nil {
			a.notify(Notice{Level: "warning", Message: tr(a, "hotkeyFailed") + " " + acc, Detail: err.Error(), Page: "settings/general"})
			continue
		}
		registered = append(registered, acc)
	}
	a.mu.Lock()
	a.hotkeys = registered
	a.mu.Unlock()
}

// syncable is the part of the settings that syncs between devices:
// everything but what belongs to one device.
func syncable(s config.Settings) map[string]any {
	data, _ := json.Marshal(s)
	var m map[string]any
	_ = json.Unmarshal(data, &m)
	for _, k := range deviceKeys {
		delete(m, k)
	}
	if t, ok := m["tailscale"].(map[string]any); ok {
		// The device's name and node belong to the device; the profiles'
		// device names are the device's too.
		delete(t, "hostname")
		delete(t, "mode")
		if profiles, ok := t["profiles"].([]any); ok {
			for _, raw := range profiles {
				if p, ok := raw.(map[string]any); ok {
					delete(p, "hostname")
				}
			}
		}
	}
	if c, ok := m["clash"].(map[string]any); ok {
		delete(c, "interface")
	}
	if t, ok := m["tun"].(map[string]any); ok {
		delete(t, "enabled")
		delete(t, "device")
	}
	if sp, ok := m["systemProxy"].(map[string]any); ok {
		delete(sp, "enabled")
	}
	return m
}

// deviceKeys are settings of one device, which never sync.
var deviceKeys = []string{"sync", "coreMode", "silentStart", "hotkeys", "lightweight", "logs", "backup", "dns", "updates", "agent"}

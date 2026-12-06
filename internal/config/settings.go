// Package config holds the app's settings: what the user chooses in the
// app, saved as settings.json in the data directory. Secrets (passwords,
// keys) are not settings; they live sealed in the secret store.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"os"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/mygo-clash/mygo-clash/internal/secure"
	"github.com/mygo-clash/mygo-clash/internal/tools"
)

// Settings is everything the user sets in the app.
type Settings struct {
	// Language is the language of the interface: zh-CN, en, or "" to
	// follow the system.
	Language string `json:"language"`
	// Theme is system, light or dark.
	Theme string `json:"theme"`
	// OLED makes the dark theme pure black.
	OLED bool `json:"oled"`
	// Accent is the accent color, #RRGGBB, or "" for the app's.
	Accent     string `json:"accent"`
	FontFamily string `json:"fontFamily"`
	// CustomCSS is added to the pages of the app.
	CustomCSS string `json:"customCss"`
	// StartPage is the page the window opens on.
	StartPage string `json:"startPage"`
	// SilentStart starts the app in the tray, without its window.
	SilentStart bool `json:"silentStart"`
	// TrayClick is what clicking the tray icon does: menu, window or panel.
	TrayClick string `json:"trayClick"`
	// CopyEnvType is the shell of "Copy environment": posix, cmd,
	// powershell, fish or nushell.
	CopyEnvType   string `json:"copyEnvType"`
	Notifications bool   `json:"notifications"`
	// AutoCloseConnections closes connections when the selected proxy or
	// the mode changes, so that they reconnect through the new route.
	AutoCloseConnections bool `json:"autoCloseConnections"`
	// BuiltinEnhanced makes old profiles work with mihomo.
	BuiltinEnhanced bool `json:"builtinEnhanced"`
	// CoreMode chooses how the core runs: auto (the service when installed,
	// else a child process), sidecar or service.
	CoreMode string `json:"coreMode"`
	// WebUIs are dashboards to open, with %host, %port and %secret.
	WebUIs []string `json:"webUis"`
	// RuleSets are the rule sets the user added from the rules page.
	RuleSets []RuleSet `json:"ruleSets,omitempty"`
	// ProxyChains front some proxies with others: the matched ones dial
	// through their front first.
	ProxyChains []ProxyChain `json:"proxyChains,omitempty"`
	// WiFiRules act once each time the computer joins the network they
	// name: the profile to switch to, the proxy and TUN to turn on or off,
	// the mode to set. A nil switch keeps what there is.
	WiFiRules []WiFiRule `json:"wifiRules,omitempty"`

	UI          UI          `json:"ui"`
	SystemProxy SystemProxy `json:"systemProxy"`
	Tun         Tun         `json:"tun"`
	// WebRTCGuard keeps WebRTC in browsers from showing the address behind
	// the proxy, through their policies (Windows).
	WebRTCGuard bool        `json:"webrtcGuard"`
	Clash       Clash       `json:"clash"`
	DNS         DNS         `json:"dns"`
	Latency     Latency     `json:"latency"`
	Hotkeys     Hotkeys     `json:"hotkeys"`
	Tray        Tray        `json:"tray"`
	Lightweight Lightweight `json:"lightweight"`
	Logs        Logs        `json:"logs"`
	Tailscale   Tailscale   `json:"tailscale"`
	Sync        Sync        `json:"sync"`
	Backup      Backup      `json:"backup"`
	Updates     Updates     `json:"updates"`
	Stats       Stats       `json:"stats"`
	// Subscriptions is how the app watches remote profiles.
	Subscriptions Subscriptions `json:"subscriptions"`
	// The connectivity page tests every preset site but those the user
	// hid, then the user's own: what is kept is what differs from the
	// presets, so that presets a later version adds show up by themselves.
	ConnectivityCustom []tools.Site `json:"connectivityCustom,omitempty"`
	ConnectivityHidden []string     `json:"connectivityHidden,omitempty"`
	// ConnectivityFavorites are the sites of 常用, in order: shortcuts to
	// sites of any category. nil is the defaults; empty, none.
	ConnectivityFavorites []string `json:"connectivityFavorites"`
	// ConnectivityModel is the version of the fields above the settings
	// were last brought to.
	ConnectivityModel int `json:"connectivityModel,omitempty"`
	// ConnectivitySites and ConnectivitySitesAll are the whole list an
	// older version kept, which normalization turns into the fields above.
	ConnectivitySites    []tools.Site `json:"connectivitySites,omitempty"`
	ConnectivitySitesAll bool         `json:"connectivitySitesAll,omitempty"`
	// UnlockHidden are the default unlock checks the user turned off, and
	// UnlockEnabled the optional ones turned on.
	UnlockHidden  []string `json:"unlockHidden,omitempty"`
	UnlockEnabled []string `json:"unlockEnabled,omitempty"`
	// Agent is the control socket that the command line and the MCP
	// server drive the app through.
	Agent Agent `json:"agent"`
}

// Agent is the local control of the app by scripts and AI agents
// (mygo-clash ctl, mygo-clash mcp): a socket only the user can reach.
type Agent struct {
	Enabled bool `json:"enabled"`
}

// Updates is how the app looks for new versions of itself. Whether it
// installs them without asking is the updater's, which its window changes
// too.
type Updates struct {
	// AutoCheck looks for a new version in the background, every
	// Interval: hourly, daily, weekly or monthly.
	AutoCheck bool   `json:"autoCheck"`
	Interval  string `json:"interval"`
}

// UpdateIntervals are the intervals Updates.Interval takes.
var UpdateIntervals = []string{"hourly", "daily", "weekly", "monthly"}

// UI is how the interface looks.
type UI struct {
	CollapseNav bool `json:"collapseNav"`
	// RevealPrivate shows the addresses, places and providers the app
	// otherwise hides behind dots (the eye in the navigation).
	RevealPrivate bool   `json:"revealPrivate,omitempty"`
	TrafficGraph  bool   `json:"trafficGraph"`
	MemoryUsage   bool   `json:"memoryUsage"`
	GroupIcons    bool   `json:"groupIcons"`
	ToastPosition string `json:"toastPosition"` // top-right, top-left, bottom-right, bottom-left
	ProxyColumns  int    `json:"proxyColumns"`  // 0: as many as fit
	ProxyLayout   string `json:"proxyLayout"`   // card, list
	// ProxyHide hides the nodes whose name matches this regular
	// expression, on the proxies page: a way to keep high-multiplier or
	// long-dead nodes out of the way. Empty shows everything.
	ProxyHide   string     `json:"proxyHide,omitempty"`
	PauseOnBlur bool       `json:"pauseOnBlur"`
	HomeCards   []HomeCard `json:"homeCards"`
	// Nav lists the pages of the sidebar in order; pages missing from it
	// are hidden.
	Nav []string `json:"nav"`
	// NavKnown lists the pages the sidebar has offered, so a page added
	// in an update shows up once, while one the user hid stays hidden.
	NavKnown []string `json:"navKnown,omitempty"`
	// OnboardingSeen is set once the first-run guide of the main window
	// was finished or skipped. Settings saved before the guide existed
	// read as seen (Load): those who upgrade know the app already.
	OnboardingSeen bool `json:"onboardingSeen"`
	// TourInvites counts the launches on which the sidebar's mark invited
	// one who knew the app before the guide to play it; it invites on
	// TourInviteLaunches of them, or until the guide plays.
	TourInvites int `json:"tourInvites,omitempty"`
	// ConnectivityRegionOrder is the user's order for the country groups
	// in the connectivity page. Missing entries use the built-in order.
	ConnectivityRegionOrder []string `json:"connectivityRegionOrder,omitempty"`
}

// navBefore02 are the pages of the sidebar before 0.2.0, which settings
// saved before then knew without saying.
var navBefore02 = []string{"home", "proxies", "profiles", "connections", "rules", "logs", "tailscale", "connectivity", "settings"}

// addNewPages inserts into nav the pages of defaults it has never offered,
// each after the page that precedes it by default.
func addNewPages(nav, known, defaults []string) []string {
	if known == nil {
		known = navBefore02
	}
	for i, p := range defaults {
		if slices.Contains(known, p) || slices.Contains(nav, p) {
			continue
		}
		at := 0
		for j := i - 1; j >= 0; j-- {
			if k := slices.Index(nav, defaults[j]); k >= 0 {
				at = k + 1
				break
			}
		}
		nav = slices.Insert(nav, at, p)
	}
	return nav
}

// HomeCard is a card of the home page.
type HomeCard struct {
	ID      string `json:"id"`
	Visible bool   `json:"visible"`
}

// normalizeHomeCards drops unknown cards and adds missing ones, hidden.
// Layouts from before the control card, which had separate network and
// mode cards, start over from the default order and keep what was shown.
func normalizeHomeCards(cards, defaults []HomeCard) []HomeCard {
	legacy := false
	shown := map[string]bool{}
	for _, c := range cards {
		if c.ID == "network" || c.ID == "mode" {
			legacy = true
			shown["control"] = shown["control"] || c.Visible
			continue
		}
		shown[c.ID] = c.Visible
	}
	if legacy {
		cards = nil
		for _, c := range defaults {
			if v, ok := shown[c.ID]; ok {
				c.Visible = v
			}
			cards = append(cards, c)
		}
		return cards
	}
	out := make([]HomeCard, 0, len(defaults))
	for _, c := range cards {
		known := slices.ContainsFunc(defaults, func(h HomeCard) bool { return h.ID == c.ID })
		dup := slices.ContainsFunc(out, func(h HomeCard) bool { return h.ID == c.ID })
		if known && !dup {
			out = append(out, c)
		}
	}
	for _, c := range defaults {
		if !slices.ContainsFunc(out, func(h HomeCard) bool { return h.ID == c.ID }) {
			out = append(out, HomeCard{ID: c.ID, Visible: false})
		}
	}
	return out
}

// SystemProxy is the proxy the app sets for the operating system.
type SystemProxy struct {
	Enabled bool `json:"enabled"`
	// Host is the address applications reach the proxy at.
	Host string `json:"host"`
	// Bypass lists hosts that skip the proxy, separated by commas,
	// semicolons or new lines.
	Bypass           string `json:"bypass"`
	UseDefaultBypass bool   `json:"useDefaultBypass"`
	// PAC sets a proxy auto-configuration script instead of a proxy.
	PAC       bool   `json:"pac"`
	PACScript string `json:"pacScript"`
	// Guard sets the proxy again when another app changes it.
	Guard         bool `json:"guard"`
	GuardInterval int  `json:"guardInterval"` // seconds
}

// Tun is the virtual network interface, which captures all traffic.
type Tun struct {
	Enabled             bool     `json:"enabled"`
	Stack               string   `json:"stack"` // system, gvisor, mixed
	Device              string   `json:"device"`
	AutoRoute           bool     `json:"autoRoute"`
	StrictRoute         bool     `json:"strictRoute"`
	AutoDetectInterface bool     `json:"autoDetectInterface"`
	AutoRedirect        bool     `json:"autoRedirect"` // Linux
	DNSHijack           []string `json:"dnsHijack"`
	MTU                 int      `json:"mtu"`
	RouteExcludeAddress []string `json:"routeExcludeAddress"`
}

// Clash is the part of the core's configuration the app owns.
type Clash struct {
	Mode            string  `json:"mode"` // rule, global, direct
	MixedPort       int     `json:"mixedPort"`
	SocksPort       int     `json:"socksPort"`
	SocksEnabled    bool    `json:"socksEnabled"`
	HTTPPort        int     `json:"httpPort"`
	HTTPEnabled     bool    `json:"httpEnabled"`
	RedirPort       int     `json:"redirPort"`
	RedirEnabled    bool    `json:"redirEnabled"`
	TProxyPort      int     `json:"tproxyPort"`
	TProxyEnabled   bool    `json:"tproxyEnabled"`
	AllowLAN        bool    `json:"allowLan"`
	LANAuth         LANAuth `json:"lanAuth"`
	IPv6            bool    `json:"ipv6"`
	LogLevel        string  `json:"logLevel"` // debug, info, warning, error, silent
	UnifiedDelay    bool    `json:"unifiedDelay"`
	TCPConcurrent   bool    `json:"tcpConcurrent"`
	FindProcessMode string  `json:"findProcessMode"` // "", always, strict, off
	Interface       string  `json:"interface"`
	// GeoAutoUpdate has the core refresh the geo databases itself, every
	// GeoUpdateInterval hours; GeoMirror takes them from a mirror rather
	// than GitHub, which is out of reach for many.
	GeoAutoUpdate     bool       `json:"geoAutoUpdate"`
	GeoUpdateInterval int        `json:"geoUpdateInterval"` // hours, 0: 24
	GeoMirror         bool       `json:"geoMirror"`
	Controller        Controller `json:"controller"`
}

// RuleSet is a rule set the user added from the rules page: an open
// source list, or a file of their own, that the core downloads and
// refreshes, with a policy the matched traffic goes to.
type RuleSet struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	URL      string `json:"url"`
	Behavior string `json:"behavior"` // domain, ipcidr, classical
	Format   string `json:"format"`   // mrs, yaml, text; "" is yaml
	Policy   string `json:"policy"`   // DIRECT, REJECT, PROXY
	Enabled  bool   `json:"enabled"`
}

// ProxyChain fronts the proxies whose name matches with a node or group of
// the profile: a chain, as dialer-proxy sets it.
type ProxyChain struct {
	Match   string `json:"match"`   // a name, or a regular expression of names
	Through string `json:"through"` // the node or group that fronts them
	Enabled bool   `json:"enabled"`
}

// WiFiRule is what to do when the computer joins a Wi-Fi network.
type WiFiRule struct {
	SSID string `json:"ssid"`
	// ProfileUID switches to the profile when set; ProfileName labels it in
	// the interface.
	ProfileUID  string `json:"profileUid,omitempty"`
	ProfileName string `json:"profileName,omitempty"`
	// SysProxy and Tun turn their switches on or off when set; nil keeps
	// what there is.
	SysProxy *bool  `json:"sysProxy,omitempty"`
	Tun      *bool  `json:"tun,omitempty"`
	Mode     string `json:"mode,omitempty"` // rule, global, direct; "" keeps
}

// LANAuth is the login the proxy ports ask of other devices when allow-lan
// is on. This device is let in without it.
type LANAuth struct {
	Enabled  bool   `json:"enabled"`
	Username string `json:"username"`
	Password string `json:"password"`
}

// Controller is the core's REST API on a TCP port, for dashboards.
type Controller struct {
	Enabled             bool     `json:"enabled"`
	Address             string   `json:"address"`
	Secret              string   `json:"secret"`
	AllowOrigins        []string `json:"allowOrigins"`
	AllowPrivateNetwork bool     `json:"allowPrivateNetwork"`
}

// DNS overrides the DNS of profiles.
type DNS struct {
	// DefaultOverride applies the override to profiles the user has not
	// decided for.
	DefaultOverride bool `json:"defaultOverride"`
	// Profiles records the decision for each profile, by uid.
	Profiles map[string]bool `json:"profiles"`
	// Config is the override, YAML with dns and hosts.
	Config string `json:"config"`
}

// Latency is how delays are tested.
type Latency struct {
	URL              string `json:"url"`
	TimeoutMs        int    `json:"timeoutMs"`
	AutoCheck        bool   `json:"autoCheck"`
	AutoCheckMinutes int    `json:"autoCheckMinutes"`
}

// Hotkeys are global keyboard shortcuts, by action.
type Hotkeys struct {
	Enabled  bool              `json:"enabled"`
	Bindings map[string]string `json:"bindings"`
}

// Hotkey actions.
const (
	HotkeyToggleWindow      = "toggle-window"
	HotkeyQuickPanel        = "quick-panel"
	HotkeyToggleSystemProxy = "toggle-system-proxy"
	HotkeyToggleTun         = "toggle-tun"
	HotkeyModeRule          = "mode-rule"
	HotkeyModeGlobal        = "mode-global"
	HotkeyModeDirect        = "mode-direct"
	HotkeyLightweight       = "lightweight"
	HotkeyReactivate        = "reactivate-profile"
)

// HotkeyActions lists the actions in the order the app shows them.
var HotkeyActions = []string{
	HotkeyToggleWindow, HotkeyQuickPanel, HotkeyToggleSystemProxy, HotkeyToggleTun,
	HotkeyModeRule, HotkeyModeGlobal, HotkeyModeDirect, HotkeyLightweight, HotkeyReactivate,
}

// Tray is what the tray icon shows.
type Tray struct {
	// ShowSpeed shows the traffic next to the icon (macOS).
	ShowSpeed bool `json:"showSpeed"`
	// Groups shows proxy groups as submenus, inline, or off.
	Groups      string `json:"groups"`
	InlineModes bool   `json:"inlineModes"`
}

// Lightweight mode closes the window to save memory, keeping the core,
// the tray and the quick panel.
type Lightweight struct {
	AutoEnter    bool `json:"autoEnter"`
	DelayMinutes int  `json:"delayMinutes"`
}

// Logs is the app's own logging.
type Logs struct {
	Level         string `json:"level"` // debug, info, warn, error
	MaxSizeMB     int    `json:"maxSizeMb"`
	MaxFiles      int    `json:"maxFiles"`
	AutoCleanDays int    `json:"autoCleanDays"` // 0: never
}

// Tailscale connects the app to a tailnet.
type Tailscale struct {
	// Mode is off; embedded, a node the core runs, which needs no
	// Tailscale app; or system, the Tailscale app installed on the
	// computer.
	Mode string `json:"mode"`

	// Profiles are the embedded nodes the user can switch between:
	// Tailscale Cloud and one or more Headscale servers, each with its
	// own identity and saved state. Active names the one in use.
	Profiles []TailscaleProfile `json:"profiles,omitempty"`
	Active   string             `json:"active,omitempty"`

	// The fields below mirror the active profile. They keep settings from
	// before profiles readable, and let older versions of the app show the
	// current node. Profiles and Active are what the app writes.
	Hostname         string `json:"hostname,omitempty"`
	ControlURL       string `json:"controlUrl,omitempty"`
	Ephemeral        bool   `json:"ephemeral,omitempty"`
	AcceptRoutes     bool   `json:"acceptRoutes,omitempty"`
	ExitNode         string `json:"exitNode,omitempty"`
	ExitNodeAllowLAN bool   `json:"exitNodeAllowLan,omitempty"`
	// ControlVia is the proxy the node reaches its coordination server
	// and relays through, "" for direct.
	ControlVia string `json:"controlVia,omitempty"`
	// ProxyName names the node's outbound in configurations.
	ProxyName string `json:"proxyName,omitempty"`
	// JoinSelector adds the outbound to the first selector group.
	JoinSelector bool `json:"joinSelector,omitempty"`
	// RouteSubnets sends the subnets peers advertise through the tailnet.
	RouteSubnets bool `json:"routeSubnets,omitempty"`
	// ShareProxy offers the mixed proxy to the user's other devices on the
	// tailnet, at ShareProxyPort of the node.
	ShareProxy     bool `json:"shareProxy,omitempty"`
	ShareProxyPort int  `json:"shareProxyPort,omitempty"`

	// Both modes.
	// MagicDNS resolves tailnet names through Tailscale.
	MagicDNS bool `json:"magicDns"`
	// Coexist keeps the core's TUN and DNS away from the installed
	// Tailscale (system mode).
	Coexist bool `json:"coexist"`
}

// TailscaleProfile is one embedded tailnet node: Tailscale Cloud when
// ControlURL is empty, or a Headscale server. Each keeps its own node
// state, so switching back does not register the device again.
type TailscaleProfile struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Control string `json:"controlUrl,omitempty"` // "" is Tailscale Cloud

	Hostname         string `json:"hostname,omitempty"`
	Ephemeral        bool   `json:"ephemeral,omitempty"`
	AcceptRoutes     bool   `json:"acceptRoutes"`
	ExitNode         string `json:"exitNode,omitempty"`
	ExitNodeAllowLAN bool   `json:"exitNodeAllowLan,omitempty"`
	ControlVia       string `json:"controlVia,omitempty"`
	ProxyName        string `json:"proxyName,omitempty"`
	JoinSelector     bool   `json:"joinSelector,omitempty"`
	RouteSubnets     bool   `json:"routeSubnets"`
	ShareProxy       bool   `json:"shareProxy,omitempty"`
	ShareProxyPort   int    `json:"shareProxyPort,omitempty"`
}

// activeIndex returns the index of the active profile, or -1.
func (t Tailscale) activeIndex() int {
	return slices.IndexFunc(t.Profiles, func(p TailscaleProfile) bool { return p.ID == t.Active })
}

// ActiveProfile returns the active embedded profile. Normalize makes sure
// there is one before settings are used.
func (t Tailscale) ActiveProfile() TailscaleProfile {
	if i := t.activeIndex(); i >= 0 {
		return t.Profiles[i]
	}
	return TailscaleProfile{}
}

// ActiveProfileRef returns the active profile for a change, or nil.
func (t *Tailscale) ActiveProfileRef() *TailscaleProfile {
	if i := t.activeIndex(); i >= 0 {
		return &t.Profiles[i]
	}
	return nil
}

// SyncActive copies the active profile into the compatibility fields.
func (t *Tailscale) SyncActive() {
	p := t.ActiveProfile()
	t.Hostname, t.ControlURL, t.Ephemeral = p.Hostname, p.Control, p.Ephemeral
	t.AcceptRoutes, t.ExitNode, t.ExitNodeAllowLAN = p.AcceptRoutes, p.ExitNode, p.ExitNodeAllowLAN
	t.ControlVia, t.ProxyName, t.JoinSelector = p.ControlVia, p.ProxyName, p.JoinSelector
	t.RouteSubnets, t.ShareProxy, t.ShareProxyPort = p.RouteSubnets, p.ShareProxy, p.ShareProxyPort
}

// Sync synchronizes settings and profiles between devices through WebDAV,
// encrypted on the device.
type Sync struct {
	Enabled  bool   `json:"enabled"`
	URL      string `json:"url"`
	Username string `json:"username"`
	// Dir is the folder of the app on the server.
	Dir string `json:"dir"`
	// IntervalMinutes syncs periodically; 0 syncs only on demand and on
	// change.
	IntervalMinutes int  `json:"intervalMinutes"`
	OnChange        bool `json:"onChange"`
	// ConflictPolicy resolves a file both sides changed: ask, newest,
	// local or remote.
	ConflictPolicy string `json:"conflictPolicy"`
	// Categories are what syncs: profiles, settings, dns, tailscale.
	Categories []string `json:"categories"`
	// AllowInsecure allows http:// for servers on the local network.
	AllowInsecure bool `json:"allowInsecure"`
	// PinnedKey is the SHA-256 of the server certificate's public key,
	// base64, to trust a self-signed certificate.
	PinnedKey string `json:"pinnedKey"`
	// Tailnet lets the devices on the same tailnet tell each other of
	// their changes, so that they sync at once.
	Tailnet bool `json:"tailnet"`
}

// Stats is how the traffic statistics count.
type Stats struct {
	// KeepDays is how many days are kept; 0 keeps everything.
	KeepDays int `json:"keepDays"`
	// ExcludeLocal leaves out the traffic to the local network and the
	// tailnet.
	ExcludeLocal bool `json:"excludeLocal"`
	// Exclude leaves out the connections that match any of these: a
	// domain (and its subdomains), an address or CIDR range, or a process
	// as "process:name".
	Exclude []string `json:"exclude"`
}

// Subscriptions is how the app watches remote profiles.
type Subscriptions struct {
	// QuotaAlert warns when a subscription's traffic or time runs low.
	QuotaAlert bool `json:"quotaAlert"`
	// QuotaPercent is how much traffic left, in percent, warns.
	QuotaPercent int `json:"quotaPercent"`
	// ExpireDays is how many days before expiry warn.
	ExpireDays int `json:"expireDays"`
	// Rollback keeps the previous content of a remote profile, and goes
	// back to it when an update leaves a configuration the core refuses.
	Rollback bool `json:"rollback"`
	// SubStore is the address of a Sub-Store backend to import from.
	SubStore string `json:"subStore"`
}

// Backup makes local backups.
type Backup struct {
	AutoIntervalHours int  `json:"autoIntervalHours"` // 0: off
	OnChange          bool `json:"onChange"`
	Keep              int  `json:"keep"`
}

// defaultTrayClick is what a click on the tray icon does on a new
// installation: on macOS the quick panel, which the menu bar's popovers
// have made the way to do it; elsewhere the menu.
func defaultTrayClick() string {
	if runtime.GOOS == "darwin" {
		return "panel"
	}
	return "menu"
}

// Defaults returns the settings of a new installation.
func Defaults() Settings {
	s := Settings{
		Theme:           "system",
		StartPage:       "home",
		TrayClick:       defaultTrayClick(),
		CopyEnvType:     "posix",
		Notifications:   true,
		BuiltinEnhanced: true,
		CoreMode:        "auto",
		WebUIs: []string{
			"https://metacubex.github.io/metacubexd/#/setup?http=true&hostname=%host&port=%port&secret=%secret",
			"https://yacd.metacubex.one/?hostname=%host&port=%port&secret=%secret",
			"https://board.zash.run.place/#/setup?http=true&hostname=%host&port=%port&secret=%secret",
		},
		UI: UI{
			CollapseNav:   true, // the navigation is a rail of icons
			TrafficGraph:  true,
			MemoryUsage:   true,
			GroupIcons:    true,
			ToastPosition: "top-right",
			ProxyLayout:   "card",
			PauseOnBlur:   true,
			HomeCards: []HomeCard{
				{"control", true}, {"traffic", true}, {"proxy", true},
				{"profile", true}, {"ip", true}, {"tailscale", true},
				{"test", true}, {"core", true}, {"system", false},
			},
			Nav: []string{"home", "proxies", "profiles", "connections", "stats", "rules", "logs", "tailscale", "connectivity", "settings"},
		},
		SystemProxy: SystemProxy{
			Host:             "127.0.0.1",
			UseDefaultBypass: true,
			PACScript:        DefaultPAC,
			GuardInterval:    30,
		},
		Tun: Tun{
			Stack:     "mixed",
			AutoRoute: true,
			// On Windows it also stops the DNS leak of multi-homed name
			// resolution: queries to the other adapters are blocked.
			StrictRoute:         runtime.GOOS == "windows",
			AutoDetectInterface: true,
			DNSHijack:           []string{"any:53"},
			MTU:                 1500,
		},
		Clash: Clash{
			Mode:          "rule",
			MixedPort:     7897,
			SocksPort:     7898,
			HTTPPort:      7899,
			RedirPort:     7895,
			TProxyPort:    7896,
			IPv6:          true,
			LogLevel:      "info",
			UnifiedDelay:  true,
			TCPConcurrent: true,
			GeoMirror:     true,
			Controller: Controller{
				Address:             "127.0.0.1:9097",
				AllowOrigins:        []string{"https://metacubex.github.io", "https://yacd.metacubex.one", "https://board.zash.run.place"},
				AllowPrivateNetwork: true,
			},
		},
		DNS: DNS{Profiles: map[string]bool{}, Config: DefaultDNSConfig},
		Latency: Latency{
			URL:              "https://www.gstatic.com/generate_204",
			TimeoutMs:        5000,
			AutoCheckMinutes: 10,
		},
		Hotkeys:               Hotkeys{Bindings: map[string]string{}},
		Tray:                  Tray{Groups: "submenu", ShowSpeed: false},
		Agent:                 Agent{Enabled: true},
		ConnectivityFavorites: slices.Clone(tools.DefaultFavoriteSiteIDs),
		ConnectivityModel:     connectivityModel,
		Lightweight: Lightweight{
			DelayMinutes: 10,
		},
		Updates: Updates{AutoCheck: true, Interval: "daily"},
		Logs:    Logs{Level: "info", MaxSizeMB: 8, MaxFiles: 5, AutoCleanDays: 7},
		Tailscale: Tailscale{
			Mode:           "off",
			ProxyName:      "Tailscale",
			AcceptRoutes:   true,
			RouteSubnets:   true,
			MagicDNS:       true,
			Coexist:        true,
			ShareProxyPort: 7890,
		},
		Sync: Sync{
			Dir:             "MyGO-Clash",
			IntervalMinutes: 30,
			OnChange:        true,
			ConflictPolicy:  "ask",
			Categories:      []string{"profiles", "settings", "dns", "stats"},
			Tailnet:         true,
		},
		Backup:        Backup{Keep: 10},
		Stats:         Stats{KeepDays: 90, Exclude: []string{}},
		Subscriptions: Subscriptions{QuotaAlert: true, QuotaPercent: 10, ExpireDays: 3, Rollback: true},
	}
	if runtime.GOOS == "windows" {
		s.CopyEnvType = "powershell"
	}
	if runtime.GOOS == "darwin" {
		s.Tray.ShowSpeed = false
	}
	return s
}

// DefaultDNSConfig is the DNS override offered to new installations. All
// upstreams are domestic: a foreign one would race them and often answer
// first with a far CDN node, slowing direct connections down.
//
// Nothing here goes to a server in the clear: the encrypted servers are
// named by address, so no name has to be resolved before the first query,
// and the plain addresses only bootstrap them. A system server would send
// every name the core looks up to the ISP.
const DefaultDNSConfig = `dns:
  enable: true
  listen: :53
  ipv6: true
  enhanced-mode: fake-ip
  fake-ip-range: 198.18.0.1/16
  fake-ip-filter-mode: blacklist
  fake-ip-filter:
    - '*.lan'
    - '*.local'
    - '*.arpa'
    - time.*.com
    - ntp.*.com
    - '+.market.xiaomi.com'
    - localhost.ptlogin2.qq.com
    - '*.msftncsi.com'
    - www.msftconnecttest.com
  default-nameserver:
    - 223.5.5.5
    - 119.29.29.29
  nameserver:
    - https://223.5.5.5/dns-query
    - https://120.53.53.53/dns-query
  fallback: []
  nameserver-policy:
    'geosite:cn':
      - https://223.5.5.5/dns-query
      - https://120.53.53.53/dns-query
  proxy-server-nameserver:
    - https://223.5.5.5/dns-query
    - https://120.53.53.53/dns-query
  direct-nameserver: []
  direct-nameserver-follow-policy: false
  respect-rules: false
  use-hosts: false
  use-system-hosts: false
hosts: {}
`

// DefaultPAC is the proxy auto-configuration script offered to new
// installations; %mixed-port% and %proxy-host% are filled in.
const DefaultPAC = `function FindProxyForURL(url, host) {
  return "PROXY %proxy-host%:%mixed-port%; SOCKS5 %proxy-host%:%mixed-port%; DIRECT;";
}
`

var (
	hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	oneOf    = func(v string, opts ...string) bool { return slices.Contains(opts, v) }
)

// Normalize fixes what can be fixed and returns an error for the rest.
func (s *Settings) Normalize() error {
	d := Defaults()
	var errs []error
	bad := func(format string, a ...any) { errs = append(errs, fmt.Errorf(format, a...)) }

	if !oneOf(s.Theme, "system", "light", "dark") {
		s.Theme = d.Theme
	}
	if s.Accent != "" && !hexColor.MatchString(s.Accent) {
		bad("the accent color %q is not #RRGGBB", s.Accent)
	}
	if !oneOf(s.TrayClick, "menu", "window", "panel", "none") {
		s.TrayClick = d.TrayClick
	}
	if !oneOf(s.CopyEnvType, "posix", "cmd", "powershell", "fish", "nushell") {
		s.CopyEnvType = d.CopyEnvType
	}
	if !oneOf(s.CoreMode, "auto", "sidecar", "service") {
		s.CoreMode = d.CoreMode
	}
	if !oneOf(s.UI.ToastPosition, "top-right", "top-left", "bottom-right", "bottom-left") {
		s.UI.ToastPosition = d.UI.ToastPosition
	}
	if !oneOf(s.UI.ProxyLayout, "card", "list") {
		s.UI.ProxyLayout = d.UI.ProxyLayout
	}
	if s.UI.ProxyColumns < 0 || s.UI.ProxyColumns > 6 {
		s.UI.ProxyColumns = 0
	}
	// The unlock page became the connectivity page.
	if i := slices.Index(s.UI.Nav, "unlock"); i >= 0 {
		s.UI.Nav[i] = "connectivity"
	}
	if len(s.UI.Nav) == 0 {
		s.UI.Nav = d.UI.Nav
	} else {
		s.UI.Nav = addNewPages(s.UI.Nav, s.UI.NavKnown, d.UI.Nav)
	}
	s.UI.NavKnown = slices.Clone(d.UI.Nav)
	if !slices.Contains(s.UI.Nav, "settings") {
		s.UI.Nav = append(s.UI.Nav, "settings") // settings cannot be hidden
	}
	s.UI.HomeCards = normalizeHomeCards(s.UI.HomeCards, d.UI.HomeCards)
	normalizeConnectivity(s)

	sp := &s.SystemProxy
	sp.Host = strings.TrimSpace(sp.Host)
	if sp.Host == "" {
		sp.Host = d.SystemProxy.Host
	} else if net.ParseIP(sp.Host) == nil && !validHostname(sp.Host) {
		bad("the proxy host %q is not an address", sp.Host)
	}
	if sp.GuardInterval < 1 {
		sp.GuardInterval = d.SystemProxy.GuardInterval
	}
	if strings.TrimSpace(sp.PACScript) == "" {
		sp.PACScript = DefaultPAC
	}

	t := &s.Tun
	if !oneOf(t.Stack, "system", "gvisor", "mixed") {
		t.Stack = d.Tun.Stack
	}
	if t.MTU != 0 && (t.MTU < 576 || t.MTU > 65535) {
		bad("the MTU %d is not between 576 and 65535", t.MTU)
	}
	t.DNSHijack = cleanList(t.DNSHijack)
	t.RouteExcludeAddress = cleanList(t.RouteExcludeAddress)
	for _, a := range t.RouteExcludeAddress {
		if _, err := netip.ParsePrefix(a); err != nil {
			bad("%q is not a CIDR range, such as 192.168.0.0/16", a)
		}
	}

	c := &s.Clash
	if !oneOf(c.Mode, "rule", "global", "direct") {
		c.Mode = d.Clash.Mode
	}
	if !oneOf(c.LogLevel, "debug", "info", "warning", "error", "silent") {
		c.LogLevel = d.Clash.LogLevel
	}
	if !oneOf(c.FindProcessMode, "", "always", "strict", "off") {
		c.FindProcessMode = ""
	}
	ports := map[int]string{}
	checkPort := func(name string, port int, on bool) {
		if !on {
			return
		}
		if port < 1 || port > 65535 {
			bad("the %s port %d is not between 1 and 65535", name, port)
			return
		}
		if other, ok := ports[port]; ok {
			bad("the %s port %d is also the %s port", name, port, other)
		}
		ports[port] = name
	}
	checkPort("mixed", c.MixedPort, true)
	checkPort("SOCKS", c.SocksPort, c.SocksEnabled)
	checkPort("HTTP", c.HTTPPort, c.HTTPEnabled)
	checkPort("redir", c.RedirPort, c.RedirEnabled && runtime.GOOS != "windows")
	checkPort("TProxy", c.TProxyPort, c.TProxyEnabled && runtime.GOOS == "linux")
	c.LANAuth.Username = strings.TrimSpace(c.LANAuth.Username)
	if c.LANAuth.Enabled {
		switch {
		case c.LANAuth.Username == "" || c.LANAuth.Password == "":
			bad("the LAN proxy login needs a username and a password")
		case strings.Contains(c.LANAuth.Username, ":"):
			bad("the LAN proxy username cannot contain a colon")
		}
	}
	if c.Controller.Enabled {
		host, port, err := net.SplitHostPort(c.Controller.Address)
		if err != nil || port == "" {
			bad("the controller address %q is not host:port", c.Controller.Address)
		} else if host != "" && host != "127.0.0.1" && host != "localhost" && host != "::1" && c.Controller.Secret == "" {
			bad("a controller reachable from the network needs a secret")
		}
	}
	c.Controller.AllowOrigins = cleanList(c.Controller.AllowOrigins)

	if s.DNS.Profiles == nil {
		s.DNS.Profiles = map[string]bool{}
	}
	if s.Latency.URL == "" {
		s.Latency.URL = d.Latency.URL
	} else if u, err := url.Parse(s.Latency.URL); err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		bad("the test URL %q is not an http(s) URL", s.Latency.URL)
	}
	if s.Latency.TimeoutMs < 100 || s.Latency.TimeoutMs > 60000 {
		s.Latency.TimeoutMs = d.Latency.TimeoutMs
	}
	if s.Latency.AutoCheckMinutes < 1 {
		s.Latency.AutoCheckMinutes = d.Latency.AutoCheckMinutes
	}
	if s.Hotkeys.Bindings == nil {
		s.Hotkeys.Bindings = map[string]string{}
	}
	for action := range s.Hotkeys.Bindings {
		if !slices.Contains(HotkeyActions, action) {
			delete(s.Hotkeys.Bindings, action)
		}
	}
	if !oneOf(s.Tray.Groups, "submenu", "inline", "off") {
		s.Tray.Groups = d.Tray.Groups
	}
	if s.Lightweight.DelayMinutes < 1 {
		s.Lightweight.DelayMinutes = d.Lightweight.DelayMinutes
	}
	if !slices.Contains(UpdateIntervals, s.Updates.Interval) {
		s.Updates = d.Updates
	}
	if !oneOf(s.Logs.Level, "debug", "info", "warn", "error") {
		s.Logs.Level = d.Logs.Level
	}
	if s.Logs.MaxSizeMB < 1 {
		s.Logs.MaxSizeMB = d.Logs.MaxSizeMB
	}
	if s.Logs.MaxFiles < 1 {
		s.Logs.MaxFiles = d.Logs.MaxFiles
	}

	ts := &s.Tailscale
	if !oneOf(ts.Mode, "off", "embedded", "system") {
		ts.Mode = "off"
	}
	if len(ts.Profiles) == 0 {
		// Settings from before profiles: the embedded config becomes the
		// first one, under the state file it already has.
		p := TailscaleProfile{
			ID: "default", Control: strings.TrimSpace(ts.ControlURL),
			Hostname: strings.TrimSpace(ts.Hostname), Ephemeral: ts.Ephemeral,
			AcceptRoutes: ts.AcceptRoutes, ExitNode: ts.ExitNode, ExitNodeAllowLAN: ts.ExitNodeAllowLAN,
			ControlVia: ts.ControlVia, ProxyName: ts.ProxyName, JoinSelector: ts.JoinSelector,
			RouteSubnets: ts.RouteSubnets, ShareProxy: ts.ShareProxy, ShareProxyPort: ts.ShareProxyPort,
		}
		ts.Profiles, ts.Active = []TailscaleProfile{p}, "default"
	}
	seenIDs, seenNames := map[string]bool{}, map[string]bool{}
	for i := range ts.Profiles {
		p := &ts.Profiles[i]
		p.ID = strings.TrimSpace(p.ID)
		p.Control = strings.TrimSpace(p.Control)
		if p.ID == "" {
			p.ID = fmt.Sprintf("profile-%d", i+1)
		}
		for seenIDs[p.ID] {
			p.ID += "-2"
		}
		seenIDs[p.ID] = true
		p.Name = strings.TrimSpace(p.Name)
		if p.Name == "" {
			if p.Control == "" {
				p.Name = "Tailscale"
			} else {
				p.Name = "Headscale"
			}
		}
		base := p.Name
		for n := 2; seenNames[p.Name]; n++ {
			p.Name = fmt.Sprintf("%s %d", base, n)
		}
		seenNames[p.Name] = true
		if p.Control != "" {
			if u, err := url.Parse(p.Control); err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
				bad("the control server %q is not a URL", p.Control)
			}
		}
		p.Hostname = strings.TrimSpace(p.Hostname)
		if p.Hostname != "" && !validHostname(p.Hostname) {
			bad("the device name %q may only have letters, digits and hyphens", p.Hostname)
		}
		p.ProxyName = strings.TrimSpace(p.ProxyName)
		if p.ProxyName == "" {
			p.ProxyName = d.Tailscale.ProxyName
		}
		if p.ShareProxyPort < 1 || p.ShareProxyPort > 65535 {
			p.ShareProxyPort = d.Tailscale.ShareProxyPort
		}
	}
	if ts.activeIndex() < 0 {
		ts.Active = ts.Profiles[0].ID
	}
	ts.SyncActive()

	sy := &s.Sync
	if !oneOf(sy.ConflictPolicy, "ask", "newest", "local", "remote") {
		sy.ConflictPolicy = d.Sync.ConflictPolicy
	}
	sy.Dir = strings.Trim(strings.TrimSpace(sy.Dir), "/")
	if sy.Dir == "" {
		sy.Dir = d.Sync.Dir
	}
	if sy.IntervalMinutes < 0 {
		sy.IntervalMinutes = 0
	}
	if sy.URL != "" {
		u, err := url.Parse(sy.URL)
		switch {
		case err != nil || u.Host == "":
			bad("the WebDAV address %q is not a URL", sy.URL)
		case u.Scheme == "http" && !sy.AllowInsecure:
			bad("the WebDAV address uses http://, which sends the password in the clear; use https:// or allow insecure connections")
		case u.Scheme != "http" && u.Scheme != "https":
			bad("the WebDAV address %q is not http(s)", sy.URL)
		}
	}
	if sy.Enabled && sy.URL == "" {
		bad("sync needs a WebDAV address")
	}
	sy.Categories = cleanList(sy.Categories)
	if s.Stats.KeepDays < 0 || s.Stats.KeepDays > 3650 {
		s.Stats.KeepDays = d.Stats.KeepDays
	}
	s.Stats.Exclude = cleanList(s.Stats.Exclude)
	sub := &s.Subscriptions
	if sub.QuotaPercent < 1 || sub.QuotaPercent > 90 {
		sub.QuotaPercent = d.Subscriptions.QuotaPercent
	}
	if sub.ExpireDays < 0 || sub.ExpireDays > 60 {
		sub.ExpireDays = d.Subscriptions.ExpireDays
	}
	sub.SubStore = strings.TrimRight(strings.TrimSpace(sub.SubStore), "/")
	if sub.SubStore != "" {
		if u, err := url.Parse(sub.SubStore); err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
			bad("the Sub-Store address %q is not a URL", sub.SubStore)
		}
	}
	if s.Backup.Keep < 1 {
		s.Backup.Keep = d.Backup.Keep
	}
	if s.Backup.AutoIntervalHours < 0 {
		s.Backup.AutoIntervalHours = 0
	}
	return errors.Join(errs...)
}

func uniqueStrings(in []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for _, v := range in {
		v = strings.TrimSpace(v)
		if v == "" || seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	return out
}

var hostnameRe = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9.-]{0,251}[A-Za-z0-9])?$`)

func validHostname(s string) bool { return hostnameRe.MatchString(s) }

func cleanList(in []string) []string {
	out := make([]string, 0, len(in))
	for _, v := range in {
		v = strings.TrimSpace(v)
		if v != "" && !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}

// Clone returns a deep copy.
func (s Settings) Clone() Settings {
	data, _ := json.Marshal(s)
	var c Settings
	_ = json.Unmarshal(data, &c)
	return c
}

// Store keeps the settings and saves them.
type Store struct {
	mu   sync.Mutex
	path string
	cur  Settings
}

// TourInviteLaunches is how many launches the sidebar's mark invites on.
const TourInviteLaunches = 3

// InvitesToTour reports whether the sidebar's mark invites to the guide:
// for one who never saw it play by itself, on the first launches.
func (u UI) InvitesToTour() bool {
	return u.OnboardingSeen && u.TourInvites < TourInviteLaunches
}

// Load reads the settings in path; a missing file gives the defaults.
// Fields the file does not have keep their defaults.
func Load(path string) (*Store, error) {
	s := &Store{path: path, cur: Defaults()}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		_ = s.cur.Normalize()
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	cur := Defaults()
	// A file from before the first-run guide has no word of it: its user
	// is no newcomer, so the guide waits for Settings to replay it.
	cur.UI.OnboardingSeen = true
	if err := json.Unmarshal(data, &cur); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	_ = cur.Normalize() // keep what a newer or hand-edited file has; fix the rest
	s.cur = cur
	return s, nil
}

// Get returns a copy of the settings.
func (s *Store) Get() Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cur.Clone()
}

// Update changes the settings with fn, validates and saves them, and
// returns the settings before and after.
func (s *Store) Update(fn func(*Settings)) (old, cur Settings, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	old = s.cur.Clone()
	next := s.cur.Clone()
	fn(&next)
	if err := next.Normalize(); err != nil {
		return old, old, err
	}
	if err := s.save(next); err != nil {
		return old, old, err
	}
	s.cur = next
	return old, next.Clone(), nil
}

// Patch applies a JSON merge patch (RFC 7396) of the settings.
func (s *Store) Patch(patch []byte) (old, cur Settings, err error) {
	var p any
	if err := json.Unmarshal(patch, &p); err != nil {
		return Settings{}, Settings{}, fmt.Errorf("the patch is not JSON: %w", err)
	}
	var applyErr error
	old, cur, err = s.Update(func(st *Settings) {
		var doc any
		data, _ := json.Marshal(st)
		_ = json.Unmarshal(data, &doc)
		doc = MergePatch(doc, upgradeTailscalePatch(p, st.Tailscale))
		merged, _ := json.Marshal(doc)
		next := Defaults()
		next.DNS.Profiles = nil
		next.Hotkeys.Bindings = nil
		if err := json.Unmarshal(merged, &next); err != nil {
			applyErr = err
			return
		}
		*st = next
	})
	if applyErr != nil {
		return old, old, applyErr
	}
	return old, cur, err
}

// Replace sets all the settings, as restoring a backup does.
func (s *Store) Replace(next Settings) (old, cur Settings, err error) {
	return s.Update(func(st *Settings) { *st = next })
}

func (s *Store) save(st Settings) error {
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	return secure.WriteFileAtomic(s.path, data, 0o600)
}

// legacyTailscaleFields are the embedded fields a patch from before
// profiles names directly. Such a patch changes the active profile, so that
// an older app, and an older device's sync, keep working.
var legacyTailscaleFields = []string{
	"hostname", "controlUrl", "ephemeral", "acceptRoutes", "exitNode",
	"exitNodeAllowLan", "controlVia", "proxyName", "joinSelector",
	"routeSubnets", "shareProxy", "shareProxyPort",
}

func upgradeTailscalePatch(p any, t Tailscale) any {
	pm, ok := p.(map[string]any)
	if !ok {
		return p
	}
	tm, ok := pm["tailscale"].(map[string]any)
	if !ok {
		return p
	}
	if _, ok := tm["profiles"]; ok {
		return p
	}
	legacy := map[string]any{}
	for _, k := range legacyTailscaleFields {
		if v, ok := tm[k]; ok {
			legacy[k] = v
		}
	}
	if len(legacy) == 0 {
		return p
	}
	raw, _ := json.Marshal(t.Profiles)
	var profiles []any
	_ = json.Unmarshal(raw, &profiles)
	if i := slices.IndexFunc(t.Profiles, func(profile TailscaleProfile) bool { return profile.ID == t.Active }); i >= 0 && i < len(profiles) {
		profiles[i] = MergePatch(profiles[i], legacy)
	}
	for _, k := range legacyTailscaleFields {
		delete(tm, k)
	}
	tm["profiles"] = profiles
	return pm
}

// MergePatch applies a JSON merge patch to a document decoded into any.
func MergePatch(doc, patch any) any {
	pm, ok := patch.(map[string]any)
	if !ok {
		return patch
	}
	dm, ok := doc.(map[string]any)
	if !ok {
		dm = map[string]any{}
	}
	for k, v := range pm {
		if v == nil {
			delete(dm, k)
			continue
		}
		dm[k] = MergePatch(dm[k], v)
	}
	return dm
}

// connectivityModel is the version of the connectivity fields: 2 keeps
// what differs from the presets (custom sites, hidden presets) rather than
// the whole list.
const connectivityModel = 2

// normalizeConnectivity brings the connectivity page's fields to the
// current model, and keeps them to what they may hold.
func normalizeConnectivity(s *Settings) {
	if s.ConnectivityModel < connectivityModel {
		// A whole list from an older version: the user's own sites are
		// those of no preset, and the presets missing from it the ones they
		// removed, which are hidden now. A list from before the defaults
		// were every preset held only the few presets imported, so none is
		// taken as removed then.
		if len(s.ConnectivitySites) > 0 {
			kept := map[string]bool{}
			for _, st := range s.ConnectivitySites {
				if id := tools.KnownSiteID(st.ID); id != "" {
					kept[id] = true
				} else {
					s.ConnectivityCustom = append(s.ConnectivityCustom, st)
				}
			}
			if s.ConnectivitySitesAll {
				for _, st := range tools.ConnectivitySites {
					if !kept[st.ID] {
						s.ConnectivityHidden = append(s.ConnectivityHidden, st.ID)
					}
				}
			}
		}
		s.ConnectivitySites, s.ConnectivitySitesAll = nil, false
		s.ConnectivityModel = connectivityModel
	}
	var custom []tools.Site
	for _, st := range tools.NormalizeSites(s.ConnectivityCustom) {
		if !tools.IsKnownSite(st.ID) {
			custom = append(custom, st)
		}
	}
	s.ConnectivityCustom = custom
	s.ConnectivityHidden = slices.DeleteFunc(uniqueStrings(s.ConnectivityHidden), func(id string) bool { return !tools.IsKnownSite(id) })
	if s.ConnectivityFavorites == nil {
		s.ConnectivityFavorites = slices.Clone(tools.DefaultFavoriteSiteIDs)
	}
	s.ConnectivityFavorites = slices.DeleteFunc(uniqueStrings(s.ConnectivityFavorites), func(id string) bool {
		return slices.Contains(s.ConnectivityHidden, id)
	})
	known := func(id string) bool { return !tools.IsUnlockID(id) }
	s.UnlockHidden = slices.DeleteFunc(uniqueStrings(s.UnlockHidden), known)
	s.UnlockEnabled = slices.DeleteFunc(uniqueStrings(s.UnlockEnabled), known)
}

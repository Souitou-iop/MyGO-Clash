<p align="center">
  <img src="resources/icon.png" width="168" alt="MyGO-Clash">
</p>

<h1 align="center">MyGO-Clash</h1>

<p align="center">
  A cross-platform proxy client built on the <a href="https://github.com/MetaCubeX/mihomo">mihomo</a> core and the <a href="https://github.com/egoist/mygo">MyGo</a> framework<br>
  <i>迷子でもいい、前へ進め。</i>
</p>

<p align="center">
  <a href="README.md">简体中文</a> · <b>English</b> · <a href="README.ja.md">日本語</a>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/platform-macOS%20%7C%20Windows%20%7C%20Linux-4f8fc0" alt="Platforms">
  <img src="https://img.shields.io/badge/core-mihomo%201.19.33-e2617f" alt="Core">
  <img src="https://img.shields.io/badge/license-GPL--3.0-2a7ab0" alt="License">
  <img src="https://img.shields.io/badge/status-stable-3fa66b" alt="Status">
</p>

<p align="center">
  <a href="docs/showcase/promo.mp4"><img src="docs/showcase/promo.webp" width="900" alt="MyGO-Clash 30-second promo: turning on the system proxy and switching nodes in the quick panel, the main window's features one by one, and the compass with 「迷子でもいい、前へ進め。」"></a>
</p>

<p align="center"><sub><a href="docs/showcase/promo.mp4">Watch the 30-second promo (MP4, with sound)</a> · <a href="docs/showcase/hero-dark-en.gif">Quick panel preview (GIF)</a> · <a href="docs/showcase/hero-light-en.gif">Light theme (GIF)</a></sub></p>

> [!NOTE]
> Since 1.0, MyGO-Clash draws its main window natively with MyGo. Its interface and main features have been used on macOS (Apple silicon) and Windows. On Linux, Fedora has been tested; the many other distributions have not been tried one by one. Please report problems in [Issues](https://github.com/Souitou-iop/MyGO-Clash/issues).

## Features

### Proxy

- The mihomo core built in, running as its own process; turning on TUN mode installs the system service first, with one administrator authorization, and the app offers to update it after the app updates
- Rule, global and direct modes, switched from the home page, the tray, the quick panel or global shortcuts
- System proxy with a bypass list and PAC scripts, set again when another app changes it
- TUN with the Mixed, gVisor and System stacks, auto route, strict route, DNS hijacking and excluded ranges
- Delay tests and automatic checks of proxies; connections can close when the proxy or mode changes, to reconnect through the new route
- LAN sharing, IPv6, process matching, and an external controller for web dashboards

### Profiles

- Remote subscriptions, with the traffic used and the expiry date, updated on a schedule, and through the proxy when the provider can't be reached directly
- Local profiles, with a built-in YAML editor
- Extensions: YAML merges and JavaScript scripts, for every profile or one, and items to prepend, append or remove from rules, proxies and groups
- Proxies imported from share links (vmess://, ss://, trojan://, vless://, hysteria2://, wireguard://, snell://, ssh://…), the clipboard or a QR code image
- One-click import from `clash://install-config?url=…` links

### Tailscale

- A built-in Tailscale node in user space: nothing else to install, no admin rights; or drive the Tailscale app already on the computer
- Subnet routes and exit nodes through your rules, MagicDNS, and a saved configuration for Tailscale Cloud and each self-hosted control server such as Headscale, switchable at any time without replacing one node's identity with another's
- Your other devices can use this computer's proxy at its Tailscale address
- TUN mode and Tailscale kept out of each other's way

### Sync and backup

- Profiles and settings kept in step across computers through any WebDAV server: Nextcloud, Jianguoyun, Synology, InfiniCLOUD…
- End-to-end encryption: a key derived from your passphrase with Argon2id, XChaCha20-Poly1305 for each file, and file names hidden too
- Conflicts reported when a profile changed on two devices, while settings merge field by field; device-specific settings such as TUN and shortcuts never sync
- Backups on this computer or on WebDAV, and export to an encrypted file

### Tools

- Unlock tests: Netflix, Disney+, YouTube Premium, ChatGPT, Claude, Gemini, Spotify, TikTok and the Steam currency
- Exit IP lookup and reachability of common sites
- Connections, rules and logs

### Desktop

- A tray menu (modes, proxies, profiles, Tailscale), the speed next to the tray icon, a native quick panel and global shortcuts
- Home cards to turn on and off and put in order, laid out to fit the window's width
- Light and dark themes, several accent colors, your own font and CSS
- The interface in 15 languages: 简体中文, 繁體中文, English, 日本語, 한국어, Русский, Español, Português (Brasil), Deutsch, Français, Türkçe, Bahasa Indonesia, Tiếng Việt, فارسی and العربية, with a mirrored layout for Persian and Arabic
- Errors and warnings as native system notifications while the window isn't in front; clicking one opens the related page
- Lightweight mode: closes the main window to save memory while the core, the tray and the quick panel keep running
- Launch at login, silent start, and the terminal's proxy variables copied in one click
- Subscription URLs, passwords and other secrets encrypted, with the key in the system's secure storage (the macOS Keychain, Windows DPAPI, the Linux Secret Service)
- On Windows, one click lets Microsoft Store apps reach the proxy
- On macOS 26 and later, the app icon follows the system's light, dark, clear and tinted appearances
- Updates of the app itself: choose whether and how often to check (hourly to monthly) and whether to install without asking; updates are signed, and delta updates download only what changed

## Command line and MCP (for scripts and AI agents)

While it runs, the app serves a local control socket in its data directory. The same executable is a command line (`ctl`) and an MCP server (`mcp`), so scripts and agents such as Claude Code can read the state, pick nodes and flip the switches without the window.

The executable:

| System | Path |
|---|---|
| macOS | `/Applications/MyGO-Clash.app/Contents/MacOS/MyGO-Clash` |
| Windows | `%LOCALAPPDATA%\Programs\MyGO-Clash\MyGO-Clash.exe` |
| Linux (deb / rpm / Arch) | `mygo-clash` |

Below it is `mygo-clash` (on macOS: `alias mygo-clash=/Applications/MyGO-Clash.app/Contents/MacOS/MyGO-Clash`).

```bash
mygo-clash ctl status                      # core, system proxy, TUN, mode, profile, the exit node
mygo-clash ctl groups                      # proxy groups; ctl groups Proxy lists its nodes and delays
mygo-clash ctl select Proxy "🇭🇰 HK 01"     # select a node
mygo-clash ctl delay --group Auto          # test a whole group; ctl delay <node> tests one
mygo-clash ctl proxy on                    # system proxy; ctl tun on|off, ctl mode rule|global|direct
mygo-clash ctl conns github --limit 10     # connections; ctl close <id>… or ctl close --all
mygo-clash ctl traffic                     # current speed and totals; ctl stats 7d for statistics
mygo-clash ctl profiles                    # profiles (URLs masked); import <url>, update --all, use <name>
mygo-clash ctl settings clash.mixedPort    # read a setting; ctl set clash.allowLan=true changes one
mygo-clash ctl logs -n 50 --level warning  # the latest logs
mygo-clash ctl tailscale                   # Tailscale's state and peers
mygo-clash ctl --json status               # --json on any command prints JSON
```

Exit codes: 0 ok, 1 error, 2 usage, 3 the app is not running (`ctl launch` starts it in the background). `ctl methods` lists every method; `ctl call <method> '<JSON>'` calls one directly.

**MCP**: `mygo-clash mcp` serves 23 tools over stdio (state, nodes, delay tests, connections, profiles, settings, logs, Tailscale…), each with a description and an input schema. The dangerous ones (deleting a profile, changing settings) say DANGEROUS and carry `destructiveHint`. When the app is not running, `app_launch` starts it. Claude Code:

```bash
claude mcp add mygo-clash -- /Applications/MyGO-Clash.app/Contents/MacOS/MyGO-Clash mcp
```

Claude Desktop, Cursor and other clients take JSON:

```json
{
  "mcpServers": {
    "mygo-clash": {
      "command": "/Applications/MyGO-Clash.app/Contents/MacOS/MyGO-Clash",
      "args": ["mcp"]
    }
  }
}
```

Security:

- Nothing listens on the network. The socket sits in the data directory, which only the user can enter (mode 0600), and every call carries a random token the app writes beside it at each start (`control.token`, 0600)
- The controller secret, the LAN password, the WebDAV address and user name and the Tailscale control server read `[redacted]`; subscription URLs keep only their scheme and host, and URLs in errors and logs are masked too. A patch holding `[redacted]` is refused, so a mask is never written back
- On by default, off at any time: `mygo-clash ctl set agent.enabled=false`, or `agent.enabled` in `settings.json`. The switch belongs to the device and does not sync
- `--dev` (`ctl --dev …`, `mcp --dev`) talks to the development build

## Download

Download the latest release from the [Releases](https://github.com/Souitou-iop/MyGO-Clash/releases) page, or build from source (below):

| System | Package | Updates |
|---|---|---|
| macOS 12+ (Apple Silicon / Intel) | `.dmg` | Built in |
| Windows 10/11 (x64 / ARM64) | `Setup.exe` installer | Built in |
| Linux (x64 / ARM64) | `.tar.gz` with `install.sh`, which installs in `~/.local` | Built in |
| Debian / Ubuntu | `.deb` | By the package manager |
| Fedora / openSUSE | `.rpm` | By the package manager |
| Arch Linux | `.pkg.tar.zst` (`sudo pacman -U`) | By the package manager |
| Other distributions | `.AppImage` | Download the new version |

Linux needs GTK 3 and libayatana-appindicator, for the tray icon. The deb, rpm and Arch packages install them; the AppImage and the tar.gz expect them on the system.

The packages are not code-signed yet: on macOS, open the app the first time with right-click › Open; Windows may show a SmartScreen warning.

## Building from source

You need:

- [Go](https://go.dev/dl/) 1.27.3 or later
- [Bun](https://bun.sh)
- On Linux, GTK 3, e.g. `sudo apt install libgtk-3-0` on Debian and Ubuntu

```bash
git clone https://github.com/Souitou-iop/MyGO-Clash.git
cd MyGO-Clash
bun run dev     # development: rebuilds on changes
bun run build   # packages the app for this platform into build/
```

Build through the scripts of `package.json`: they add the `-tags=with_gvisor` mihomo needs. After changing the translations in `internal/app/locales`, `bun run generate` updates the message catalog in Go.

Go needs no cgo, so one Mac builds every platform:

```bash
bun run build -platform darwin/arm64,windows/amd64,windows/arm64,linux/amd64,linux/arm64
go run -C tools/linuxpkg . "$PWD/build/linux-amd64" "$PWD/build/linux-arm64"   # rpm, Arch package and AppImage
```

Only macOS makes the DMG. The Windows installers need NSIS (`brew install makensis`), the AppImages squashfs-tools (`brew install squashfs`).

Pushing a version tag such as `v0.2.0` runs GitHub Actions (`.github/workflows/release.yml`), which builds every platform, signs the updates and uploads them to a draft release; publishing the draft updates the installed apps. `go tool mygo keygen` makes the signing key, which goes in the repository's `MYGO_UPDATER_PRIVATE_KEY` secret; the release notes come from `CHANGELOG.md`.

The app icon comes from an Icon Composer document. After changing the design, run this on a Mac with Xcode 26 or later to make the macOS `Assets.car`, and the `icon.png` of the other platforms again:

```bash
go run ./cmd/genicon path/to/MyGo-Clash.icon
```

## Layout

```
main.go              entry: one executable runs the app, the core (core) or the privileged service (service)
internal/app         the native main window and quick panel, tray, notifications and settings
internal/corehost    runs the mihomo core
internal/coremgr     runs the core as its own process or through the system service
internal/service     the privileged service TUN needs
internal/profiles    subscriptions and profiles
internal/enhance     merges, scripts and other extensions of profiles
internal/tailnet     Tailscale
internal/cloudsync   end-to-end encrypted sync
internal/sysproxy    the system proxy
design/              the app icon's design files
cmd/genicon          makes every platform's icons from the Icon Composer document
tools/linuxpkg       makes the rpm, Arch package and AppImage (a Go module of its own)
```

## Thanks

- [mihomo](https://github.com/MetaCubeX/mihomo), the proxy core
- [MyGo](https://github.com/egoist/mygo), the cross-platform desktop framework
- [Tailscale](https://tailscale.com), for the networking
- [MyIP](https://github.com/jason5ng32/MyIP), for the connectivity page's layout and site presets
- [ipapi.is](https://ipapi.is) and [proxycheck.io](https://proxycheck.io), for IP quality data

## Notice

- MyGO-Clash is an unofficial fan project. Its name, colors and compass pay homage to MyGO!!!!!, the band of BanG Dream!; it is not affiliated with Bushiroad or the band.
- This software is for learning about and researching network technology. Please follow the laws where you live.

## License

[GPL-3.0](LICENSE)

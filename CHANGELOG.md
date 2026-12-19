# Changelog

The section of each version is what the app's update window shows.

## 1.2.4

小修复：修复窗口顶部标题栏无法拖动窗口，以及 Windows 上右上角通知遮挡最小化、最大化、关闭按钮的问题。/ A bugfix release: fixes the window not dragging from the top title bar and top-right notifications covering the minimize, maximize and close buttons on Windows.

### 🐛 修复 / Fixes

- 修复通知层视口原先占满整宽并拦截窗口顶部命中测试、导致标题栏无法拖动窗口的问题；通知视口改为脱离文档流的角落定位，顶部位置时位于标题栏下方 / Fixes the toast viewport spanning the full width and blocking hit-testing on the window's top band so the title bar could not drag the window; the viewport is now out of flow at a corner, below the title bar for top positions
- 修复 Windows 上右上角通知遮挡最小化、最大化、关闭按钮的问题；通知现在跟随「通知位置」设置定位，右上角位置避开系统标题栏按钮 / Fixes top-right toasts covering the Windows minimize, maximize and close buttons; toasts now follow the notification position setting, and the top-right position clears the system caption buttons
- 设置 → 布局 重新提供「通知位置」下拉（右上角 / 左上角 / 右下角 / 左下角），可选择通知显示的角落 / Restores the notification position dropdown in Settings → Layout (top right / top left / bottom right / bottom left) to choose which corner notifications appear in

## 1.2.3

**系统要求 / System requirements**

- macOS 最低版本从 12 调整为 13（Ventura），与当前 Go 运行时要求一致。/ The minimum macOS version changes from 12 to 13 (Ventura) to match the current Go runtime.

### 🐛 修复 / Fixes

- mihomo 升级至 1.19.35，修复导入带端口跳跃的 Hysteria2 IPv6 链接时丢失节点、XHTTP 复用过期连接，以及 Linux 进程规则偶尔匹配失败的问题。/ Updates mihomo to 1.19.35 to fix dropped IPv6 Hysteria2 links with port hopping, reuse of expired XHTTP connections and intermittent process rule mismatches on Linux.
- MyGo 升级至 1.0.0-beta.12，修复列表刷新时滚动位置丢失和 macOS 重新连接显示器后窗口冻结的问题。/ Updates MyGo to 1.0.0-beta.12 to preserve scroll position when lists refresh and fix frozen windows after reconnecting a display on macOS.
- 更新器签名现覆盖应用标识和文件信息，并保留旧版客户端需要的 Ed25519 摘要签名。/ Update signatures now cover the app identity and file metadata while retaining the Ed25519 digest signature required by older clients.

## 1.2.2

小修复：升级内置 MyGo 框架至 1.0.0-beta.10，跟进更严格的响应式读取检查，并带来 Windows 启动、触控板滚动与下拉筛选等原生界面修复。/ A bugfix release: updates the built-in MyGo framework to 1.0.0-beta.10, adapts to its stricter reactive-read checks, and brings native UI fixes for Windows launch, precision touchpad scrolling and dropdown filtering.

### 🐛 修复 / Fixes

- 修复 Toast 在切换为 RTL 语言后进出场方向不随界面方向更新的问题；主题、界面方向与减少动态效果偏好的一次性读取改为显式 `ui.Untrack`，避免被误判为响应式依赖 / Fixes toast enter and exit directions not following a switch to an RTL language; one-shot reads of theme, direction and reduce-motion preferences now use explicit `ui.Untrack` so they are not mistaken for reactive dependencies
- 随框架升级修复 Windows 启动时首帧前短暂白屏、Windows 10 隐藏标题栏窗口边缘白线，以及精确触控板双指滚动按鼠标滚轮刻度跳动的问题 / With the framework update, fixes the brief white flash before the first frame on Windows launch, the white edge line on Windows 10 windows with a hidden title bar, and precision touchpad two-finger scrolling moving by mouse-wheel notches
- 修复已移除元素中的绑定继续运行、列表/菜单/滚动与文本编辑器交互的若干回归，并加快下拉框、选择器与自动补全在大量选项下的筛选 / Fixes removed elements' bindings still running and several regressions in lists, menus, scrolling and the text editor, and makes dropdown, select and autocomplete filtering faster with large option sets

### 🔧 其他 / Other

- 底层 MyGo UI 框架由 `1.0.0-beta.4` 升级至 `1.0.0-beta.10`，连续跟进 6 个稳定性版本；连通性测试方块脉冲已按 `v1.1.1`、`1.0.0-beta.4`、`1.0.0-beta.10` 三版同机逐帧对比，亮度与节奏一致 / Upgrades the underlying MyGo UI framework from `1.0.0-beta.4` to `1.0.0-beta.10` across six stability releases; the connectivity test block pulse was compared frame by frame across v1.1.1, 1.0.0-beta.4 and 1.0.0-beta.10 on the same machine, with the same brightness and cadence

## 1.2.1

小修复：修复窗口跨列断点缩放时网格卡片的横向重叠与宽度突变，以及首页抽屉、连通性、引导与设置切页中的动画细节问题。/ A bugfix release: fixes horizontal overlap and width snapping in grid reflows during window resizes, along with animation issues across the home sheet, connectivity page, onboarding, proxies, and settings.

### 🐛 修复 / Fixes

- 修复订阅、代理、首页与连通性页的响应式网格在跨列断点缩放（如 3 列与 2 列互切）时卡片宽度瞬间跳变、第 2 张卡片横向压叠第 1 张卡片的问题，宽度与位置现在同步平滑插值 / Fixes responsive grids on Profiles, Proxies, Home, and Connectivity snapping card widths and overlapping horizontally across column-count breakpoints (such as 3 ↔ 2 columns); widths and positions now interpolate smoothly together
- 修复首页节点抽屉在缩放窗口时网格砖直接跳变、不随列数变化平滑滑动的问题 / Fixes proxy node tiles in the Home sheet snapping instead of gliding when resizing across column counts
- 修复连通性页在空闲状态下侧栏指示点与解锁徽章动画循环仍在后台按帧唤醒的问题 / Fixes idle category dots and unlock check spinners on the Connectivity page continuing to tick background animation frames when inactive
- 修复设置页签、引导页与 WebDAV 同步向导来回切换时退场方向反向或步骤纵向堆叠跳动，以及从其他页面跳转到代理分组时高亮闪烁漏触发的问题 / Fixes reversed exit slide directions in Settings tabs, Onboarding, and the WebDAV sync wizard, and ensures group flash highlights trigger reliably when jumping to Proxies from another page

## 1.2.0

小版本：升级内置 MyGo 框架至 1.0.0-beta.4，界面全面切换为信号驱动与细粒度更新，修复 Windows 托盘图标异常并恢复窗口缩放与连通性测试动画。/ A small release: updates the built-in MyGo framework to 1.0.0-beta.4 with signal-driven UI updates, fixes the Windows tray icon corruption, and restores window-resize and connectivity animations.

### 🐛 修复 / Fixes

- 修复 Windows（及 Linux）任务栏托盘误启用 macOS 网速宽图导致图标被压扁、显示黑色模糊字符的问题，托盘实时网速现在严格仅在 macOS 生效 / Fixes Windows (and Linux) tray icons mistakenly rendering the macOS wide speed bitmap into a square tray slot; live tray speed now stays strictly macOS-only
- 恢复窗口拖拽跨断点缩放时的卡片平滑滑动过渡，并修复连通性页面“常用”网格偶发不显示以及“服务解锁”图标行不随宽度收敛的问题 / Restores smooth card gliding across window-resize breakpoints, and fixes the Connectivity “Favorites” grid failing to appear and service-unlock icon rows failing to adapt to width
- 修复连通性测速等待脉冲、结果条从底线回弹出现的动画及完成后的计数刷新，避免测速过程中整块列表重造闪烁 / Fixes connectivity test waiting pulses, result bar grow-in animations and completion refreshes, avoiding full-list rebuilds during checks
- 修复下拉框与弹出菜单关闭时内部选项提前消失及勾选聚焦时的对比度问题；将托盘网速文字绘制调度回主线程并串行化，避免与窗口帧绘制竞争 / Fixes dropdown and popup menu options vanishing before close transitions finish and checked-focus text contrast; serializes tray speed rendering on the main thread so it no longer races with window frames

### 🔧 其他 / Other

- 底层 MyGo UI 框架由 `0.11.1` 升级至 `1.0.0-beta.4`，主窗口、快捷面板及多语言访问器全面迁移至信号绑定与链式样式，并补充全视图响应式不变量测试 / Upgrades the underlying MyGo UI framework from `0.11.1` to `1.0.0-beta.4`, migrating the main window, quick panel and locale accessors to signal-driven bindings and adding view-level reactivity checks

## 1.1.1

小修复：菜单栏快捷面板的系统代理与 TUN 开关即时响应，图标不再重复闪烁，菜单栏网速在启动和切换代理时不再瞬间归零。/ A bugfix release: the menu bar panel's system proxy and TUN switches respond immediately, the tray icon no longer flickers, and the menu bar rate no longer drops to zero on startup or proxy changes.

### 🐛 修复 / Fixes

- 点击快捷面板的系统代理或 TUN 开关后立即显示目标状态；快速连点按序合并，不再等待系统代理或内核应用完成后才更新 / The quick panel shows the target state as soon as the system proxy or TUN switch is clicked; rapid clicks coalesce in order instead of waiting for the system proxy or core to apply
- 应用进行期间菜单栏图标保持目标状态，重绘合并到单个协程并去重，避免旧状态回写与图标调用乱序造成闪烁 / The tray keeps the expected icon while a switch is applying, and coalesces redraws onto one painter to avoid stale state and out-of-order icon updates
- 启动和切换代理时先采集真实速率再显示，并在内核接管流量前短暂保留接口速率，不再闪现 `0 B/s` / The tray waits for a real rate sample on startup and changeover, briefly keeping the interface rate before the core takes over instead of flashing `0 B/s`
- 系统代理切换、退出清理与 TUN 服务回滚串行收敛，避免并发应用造成状态不一致 / System proxy changes, shutdown cleanup and TUN service rollbacks now serialize and converge to the latest state

## 1.1.0

小版本：Tailscale 现在可以保存官方 Tailscale 和多个 Headscale 配置，各自保留独立身份与认证密钥，随时切换而不会互相覆盖。/ A small feature release: keep Tailscale Cloud and multiple Headscale servers as separate configurations, each with its own identity and auth key, and switch between them at any time.

### ✨ 新增功能 / New Features

- Tailscale 页新增配置档选择：官方 Tailscale 与多个 Headscale 配置可以分别添加、编辑、删除并随时切换 / The Tailscale page now keeps a profile for Tailscale Cloud and for each Headscale server, with add, edit, delete and switch at any time
- 每个配置档独立保存节点状态和认证密钥：切换回来后不需要重新登录，删除配置档时会一并清理它的身份和密钥 / Every profile keeps its own node state and auth key, so switching back does not sign in again; deleting a profile removes its identity and key too
- 旧版只有一套 Tailscale 配置的设置会自动迁移为默认配置档；旧客户端发来的扁平 Tailscale 设置修改也会落到当前配置档 / Settings with a single Tailscale configuration migrate to a default profile by themselves, and flat Tailscale patches from older clients still change the active profile

### 🐛 修复 / Fixes

- 切换到还没有历史状态的新配置档时，内核不再因空状态崩溃 / Switching to a new profile with no saved state no longer crashes the core on an empty state

## 1.0.9

小版本：升级内置 MyGo 框架至 0.11.1，界面响应更稳，编辑器、表格展示与自动更新更可靠。/ A small release: updates the built-in MyGo framework to 0.11.1 for steadier UI updates, better editor and Markdown rendering, and more reliable self-updates.

### 🔧 其他 / Other

- MyGo Go 框架升级至 0.11.1：原生界面按节点身份复用与刷新，焦点框滚动联动，未聚焦列表采用柔和灰底高亮，禁用控件悬停也能显示提示 / Updates the MyGo Go framework to 0.11.1: steadier UI updates, focus rings scroll into view, unfocused lists use a neutral selection fill, and disabled controls keep showing tooltips on hover
- 内置编辑器与更新日志阅读改进：编辑器按文件原有缩进推断制表与空格且不受注释干扰，支持列表与引用回车续行及多光标粘贴；更新日志支持渲染 Markdown 表格 / Editor and release-notes improvements: indentation detection ignores comments, Markdown lists and quotes continue on Enter, multi-cursor paste works, and release notes now render Markdown tables
- 桌面端体验与自动更新加固：macOS 托盘弹窗跟随系统外观并避免二次启动竞态，支持可变字体字重；更新器数值化比较任意长版本号并避免覆盖无法读取的状态文件 / Desktop and updater hardening: macOS tray popovers follow appearance and avoid second-instance launch races, variable font weights apply correctly, and the updater compares multi-digit versions numerically without overwriting unreadable state files

## 1.0.8

小版本：订阅可以从二维码图片或剪贴板导入，分享链接支持更多协议，无法识别的链接会单独提示，由分享链接生成的配置按系统地区决定直连。/ A small release: import a profile from a QR code image or the clipboard, share links in more protocols, a note for the links that cannot be read, and configurations made from share links follow the system's region.

### ✨ 新增功能 / New Features

- 订阅页新增“粘贴导入”：剪贴板里是订阅地址、一条或一列分享链接，点一下就能导入，不必先粘到输入框 / A new “Paste & import” on the profiles page imports a subscription address or one or more share links straight from the clipboard, without pasting them into the field first
- 订阅页新增“选择图片扫码”：从截图或相册图片里的二维码导入订阅或节点，支持 PNG、JPEG、WebP 和 BMP / The new “Scan QR from image” imports a subscription or a node from a QR code in a screenshot or photo, in PNG, JPEG, WebP or BMP

### 🐛 修复 / Fixes

- 分享链接支持 wireguard://、wg://、snell:// 和 ssh://；没有名字的节点按“类型 服务器:端口”命名，重名的自动编号 / Share links now include wireguard://, wg://, snell:// and ssh://; unnamed nodes are named after their type and server, and duplicates get a number
- 一列分享链接里个别行读不出来时，其余节点照常导入，并提示跳过了几条，不再整次导入失败 / When some lines of a list of share links cannot be read, the rest import as usual with a note of how many were skipped, instead of the whole import failing
- 由分享链接生成的配置按系统地区决定直连规则：中国内地沿用 geosite:cn，其他地区只把本国 IP 直连，不再一律按中国处理 / Configurations made from share links follow the system's region for direct rules: mainland China keeps geosite:cn, other regions send only their own country's IPs direct instead of always following China's rules

## 1.0.7

小版本：升级 MyGo 框架，“查看更新日志”换上了自己的图标，界面更跟手。/ A small release: updates the MyGo framework, gives “View release notes” an icon of its own, and makes the interface a little smoother.

### 🐛 修复 / Fixes

- “设置 → 高级 → 软件更新”里的“查看更新日志”改用带回溯箭头的时钟图标，不再和“订阅”的文件图标重复 / “View release notes” in Settings → Advanced → Software update now shows a clock with a back arrow, no longer the file icon the subscriptions use

### 🔧 其他 / Other

- MyGo Go 框架升级至 0.10.0：界面布局更快，三击可选整段文字，下拉列表不再超出窗口高度 / Updates the MyGo Go framework to 0.10.0: faster layout, triple-click selects a whole paragraph, and drop-down lists no longer run past the window
- Linux（KDE）上托盘图标的名称随框架更新发生变化，升级后可能需要重新设置一次托盘图标的显示或隐藏 / On Linux (KDE) the framework gives the tray icon a new name, so its show or hide setting may need setting once more after the update

## 1.0.6

修复版：升级 MyGo 框架，关闭代理接管时菜单栏网速显示改为灰色，并显示原生重写以来的完整更新日志。/ A fix release: updates the MyGo framework, dims the menu bar speed when the app is not taking traffic over, and shows the complete release history since the native rewrite.

### 🐛 修复 / Fixes

- 关闭系统代理和 TUN 时，菜单栏网速文字随图标一起变灰；开启接管后恢复高亮 / When the system proxy and TUN are off, the menu bar speed text dims with the icon and returns to its bright color when traffic takeover is on
- 更新日志从原生重写的 v1.0.0 起显示所有正式版本；读取完整发布列表时不再因响应过大而加载失败 / Release notes now show every published version from the native rewrite's v1.0.0, and loading the full release list no longer fails when the response is large

### 🔧 其他 / Other

- MyGo Go 框架升级至 0.9.2 / Updates the MyGo Go framework to 0.9.2

## 1.0.5

修复版：macOS 上开启“静默启动”后，启动时程序坞图标不再先跳一下再消失。/ A fix release: with silent start on macOS, the Dock icon no longer bounces in for a moment as the app starts.

### 🐛 修复 / Fixes

- macOS 开启静默启动时，应用从启动的第一刻起就不出现在程序坞里；打开主窗口时图标照常出现 / With silent start on macOS, the app stays out of the Dock from the moment it launches; its icon comes in as the main window opens, as before

## 1.0.4

小版本：设置里可以查看最近五个版本的更新日志；macOS 开启 TUN 后系统 DNS 查询也会进入 TUN；节点名只写城市或机场代码时也能显示国旗。/ A small release: the settings show the release notes of the last five versions, DNS queries on macOS go through TUN while it is on, and nodes named only by a city or an airport code get their flags.

### ✨ 新增功能 / New Features

- “设置 → 高级 → 软件更新”新增“查看更新日志”：窗口从按钮展开、关闭时收回按钮，每个版本可单独展开收起，正文按界面语言只显示中文或英文 / “View release notes” in Settings → Advanced → Software update: the dialog grows out of its button and back into it, each version opens and closes on its own, and the notes show in the interface's language only

### 🐛 修复 / Fixes

- macOS 开启 TUN 时，系统的 DNS 查询不再绕过虚拟网卡直接发给路由器，而是交给内核处理；关闭 TUN 或内核退出后自动恢复原来的 DNS / With TUN on macOS, the system's DNS queries no longer go around the virtual adapter straight to the router but to the core; turning TUN off, or the core quitting, gives the system its DNS back
- 节点名只写城市、机场代码、三位国家代码或中文地名（如 tokyo、NRT、JPN、东京）时也能显示国旗；日本等白底国旗加了描边，在浅色卡片上不再看不见 / Nodes named only by a city, an airport code, a three-letter country code or a place name in Chinese (tokyo, NRT, JPN) show their flags, and white flags such as Japan's have a hairline so they no longer vanish on light cards

## 1.0.3

修复版：首页节点卡片里的分组按钮在某些窗口宽度下不再被截成半截；应用更新后静默更新 TUN 服务的那几秒，设置里不再误显示“未安装”。/ A fix release: the group buttons on the home page's node card are no longer cut in half at some window widths, and in the few seconds the app takes to update the TUN service after an update, the settings no longer show it as not installed.

### 🐛 修复 / Fixes

- 首页节点卡片下方的分组按钮换行时，卡片随之变高，最多显示三行，不再露出半截按钮 / The group buttons under the exit on the home page make its card taller as they wrap, up to three lines, instead of showing one cut in half
- 应用更新后会自动把 TUN 服务更新到同一版本，服务重启的几秒内设置页与首页显示“正在更新”，不再显示“未安装”和安装按钮，无需重新安装 / As the app brings the TUN service up to its version after an update, the settings and the home page say it is updating for the few seconds the service restarts, instead of “not installed” with an install button; there is nothing to reinstall

## 1.0.2

修复版：不再依赖网页视图，Linux 的安装包因此不再需要 WebKitGTK；首页节点名过长时不再被截断，代理页切换方块与列表的动画更连贯，下拉选择与更多菜单有了展开和收回的动画。/ A fix release: nothing depends on a web view any more, so the Linux packages no longer need WebKitGTK; long node names on the home page are no longer cut, switching between tiles and list on the Proxies page is smoother, and drop-downs and menus open and close with a motion.

### ✨ 新增功能 / New Features

- 下拉选择和各处“⋯”菜单打开、收回时有了动画：列表从按钮边缘轻轻展开，收回时更快缩回；系统开启“减少动态效果”时直接显示 / Drop-downs and the “more” menus open and close with a motion: the list grows out of its button and shrinks back faster; with reduced motion on they show at once
- IP 质量的风险单独成为一个徽章，颜色随风险高低（绿、黄、红）变化，底色更深更醒目；首页与出口详情的分档统一 / The risk of an IP quality is a badge of its own, in green, amber or red by how risky it is, in a deeper tint; the home page and the exit's details rate it alike

### 🐛 修复 / Fixes

- 首页的节点名过长时，字号会先缩小再省略，窗口拉伸到某些宽度时不再被截断 / A long node name on the home page steps down in size before it is cut, so it is no longer cut at some window widths
- 左上角罗盘小圆点的提示改到下方弹出，在 macOS 上不再与红绿灯重叠 / The tip of the dot by the compass opens below it, clear of the traffic lights on macOS
- 代理页在方块与列表之间切换时，节点从各自真正的位置平滑过渡，动画更连贯 / Switching between tiles and list on the Proxies page glides each node from where it really is, and the motion is smoother
- 轻量模式、README 的说明不再提到网页视图；README 注明 Linux 已在 Fedora 上实测 / Lightweight mode and the README no longer speak of a web view; the README notes that Linux has been tried on Fedora

### 🔧 其他 / Other

- 彻底移除网页视图与 React 前端：Linux 的 deb、rpm、Arch 包不再依赖 WebKitGTK，Windows 10 也无需 WebView2；原生界面本来就不使用它们 / The web view and the React front end are gone: the deb, rpm and Arch packages no longer depend on WebKitGTK, and Windows 10 needs no WebView2; the native interface never used them

## 1.0.1

修复版：在 Fedora 等启用了 SELinux 与 firewalld 的 Linux 上，TUN 模式终于可以正常使用；同时修复设置弹窗的显示问题。/ A fix release: TUN mode finally works on Linux distributions with SELinux and firewalld, such as Fedora, and the settings dialogs show properly again.

### ✨ 新增功能 / New Features

- 从旧版升级的用户，前三次打开主窗口时左上角的罗盘会轻轻摆动并带一个小圆点，点一下即可观看新版引导 / For those who upgrade, the compass in the corner swings once and keeps a small dot on the first three times the main window opens; a click plays the new guide

### 🐛 修复 / Fixes

- 修复 Linux 上开启 SELinux 时 TUN 服务被拦截、无法联网和打开虚拟网卡的问题：服务程序改放到 `/usr/local/sbin`，已安装的服务更新后会自动迁移 (#15) / Fixes the TUN service being blocked on Linux with SELinux, unable to reach the network or open the virtual adapter: the service now lives in `/usr/local/sbin`, and an installed one moves there by itself as it updates (#15)
- 修复 Linux 上 TUN 开启后所有连接都失败：firewalld 不再拒绝经过虚拟网卡的连接；使用 systemd-resolved 的系统上，内核的 DNS 查询不再绕回自身得到假 IP / Fixes every connection failing with TUN on Linux: firewalld no longer refuses connections through the virtual adapter, and on systems with systemd-resolved the core's DNS queries no longer loop back to it for fake IPs
- 修复系统代理、TUN、端口等设置弹窗只显示标题和按钮；编辑订阅时链接不再盖住下方的 User-Agent (#18) / Fixes the system proxy, TUN, ports and other settings dialogs showing only a title and buttons; the subscription link no longer covers User-Agent below it in the profile editor (#18)
- 侧边栏收起时，网速数字不再跳动一下 / The speed lines in the sidebar no longer jump as it folds
- 在 Tailscale 页切换模式时，状态卡片不再闪现又消失 / Choosing a mode on the Tailscale page no longer flashes a status card that then goes away

## 1.0.0

第一个正式版。主窗口用 MyGo 在 Go 里原生重写：不再由网页视图绘制，每一处交互都有连贯的过渡；首页、连通性与首次引导也都重新设计。/ The first stable release. The main window is rewritten natively in Go with MyGo: no longer drawn by a web view, every interaction moves through continuous transitions, and the home page, connectivity and the first-run guide are designed anew.

### ✨ 新增功能 / New Features

- **原生主窗口**：首页、代理、订阅、活动、连通性、Tailscale、规则、设置全部改由 MyGo 原生绘制，窗口缩放时布局随之流动重排，切换、展开、增删都有过渡；若遇到问题，可暂时设置环境变量 `MYGO_CLASH_UI=web` 回到旧界面 / A **native main window**: home, proxies, profiles, activity, connectivity, Tailscale, rules and settings are all drawn natively by MyGo; the layout flows as the window resizes, and switching, expanding, adding and removing all move through transitions. Should something go wrong, the environment variable `MYGO_CLASH_UI=web` brings the old interface back for now
- **全新首页**：罗盘就是接管开关，旁边是出口、实时速率与今日流量；每张卡片都能就地展开为详情——出口节点与它最近的延迟轨迹、当天接管时间环与三种模式示意、订阅用量与按近期速度预计的用完日期、内核与本机状态、按路由的速率、按应用的连接与刚刚关闭的连接、可按小时筛选的流量、Tailscale 网络涟漪图、国内/国外/Cloudflare 三方所见的出口 / A **new home page**: the compass is the switch that takes traffic over, beside the exit, the speed now and today's traffic; every card opens in place into its details — the exit node and its recent delay trail, today's takeover ring and the three modes drawn, the subscription's usage with the day it would run out at its recent pace, the core and this computer, speed by route, connections by app and those just closed, traffic narrowed to any hour, the tailnet as ripples, and the exit as sites at home, sites abroad and Cloudflare see it
- **连通性独立成页**：出口 IP（三方视角、IP 质量与风险）、588 个网站按 14 类测试（18 个国家与地区的网站并入“地区”，国家可拖动排序）、服务解锁 37 项（16 项默认、21 项按需开启，每项显示实际经由的节点，结果也标在对应网站上）、测速 / **Connectivity gets a page of its own**: the exit IP (three views, its quality and risk), 588 sites tested in 14 categories (those of 18 countries and regions under “Region”, the countries in an order you drag), 37 service-unlock checks (16 by default, 21 to turn on, each naming the proxy it went through and marked on its site too), and the speed test
- **常用与网站管理**：常用是一份可拖动排序的收藏；预设网站可以隐藏、随时恢复，自己添加的网站可以删除；以后版本新增的预设网站会自动出现 / **Favorites and site management**: Favorites is a list of shortcuts in an order you drag; preset sites hide and come back at any time, sites you added delete, and presets added by later versions show up by themselves
- **首次启动引导**：一段带配乐的动画介绍主要功能，可静音，可在“设置”里再看一遍 / A **first-run guide**: an animated tour with its own score shows the main features; it mutes, and replays from the settings
- **全局隐私开关**：侧边栏的眼睛一键隐藏所有页面上的 IP、地点和运营商，旗帜换成地球 / **One privacy switch for the whole app**: the eye in the sidebar hides every address, place and provider at once, flags turning into a globe
- 新增**命令行与 MCP**：同一个可执行文件可以用 `ctl` 查状态、切节点、测速、开关系统代理与 TUN、切模式、管理订阅和设置；`mcp` 是一个 stdio MCP 服务器，Claude Code 等 Agent 可以直接操作应用。只走本机 socket，并用令牌鉴权，密钥与订阅地址会掩码，可在设置里用 `agent.enabled` 关闭 / **A command line and MCP**: the same executable answers `ctl` (state, nodes, delay tests, the system proxy and TUN, the mode, profiles and settings) and `mcp`, a stdio MCP server through which agents such as Claude Code drive the app. It goes through a local socket with a token only, masks secrets and subscription URLs, and `agent.enabled` turns it off

### 🔧 改进 / Improvements

- 侧边栏展开与收起一气呵成：图标原地滑动，名称随边缘淡出，网速与按钮滑到位置 / The sidebar folds and unfolds in one motion: the icons glide, the names fade as the edge passes them, and the speed and buttons slide into place
- 菜单栏网速在未接管流量时显示网卡自身的实时速率，不再停住不动 / The menu bar's speed shows the network card's own rate while the app is not taking traffic over, rather than standing still
- 按下左上角或“关于”里的罗盘，它会转上一圈再稳稳回正 / Pressing the compass in the corner or in “About” spins it round, and it settles back to north
- 滚动条不再盖住内容；“更多”菜单按钮单击即可打开 / Scroll bars no longer lie over what scrolls, and the “more” menu buttons open on a click
- MyGo 框架与 `mygo-runtime` 升级至 0.9.1；引导的配乐改在应用内播放，与画面同步 / Upgrades the MyGo framework and `mygo-runtime` to 0.9.1; the guide's score plays inside the app, in time with the picture
- 旧版保存的连通性网站列表会自动迁移：自己添加的网站保留，删掉的预设网站改为“已隐藏” / The connectivity site list older versions saved migrates by itself: sites you added stay, and presets you removed become hidden

## 0.2.32-beta

规则与自动化的一个大版本：快捷规则、社区规则集、链式代理与 WiFi 场景自动化。/ A release about rules and automation: quick rules, community rule sets, proxy chains, and Wi-Fi scenes.

### ✨ 新增功能 / New Features

- 规则页新增**快捷规则**：一键添加“此域名直连/走代理”之类规则，换订阅、更新订阅都不会丢；规则测试里测完可一键转为规则 / The rules page gains **quick rules**: add “this domain goes direct / through the proxy” at once — they survive profile changes and updates, and what the rule test just tested turns into a rule
- 规则页新增**规则集**：内置 24 个社区知名规则组（广告拦截、AI、流媒体、国内外分流、平台与通讯等六类，来自 MetaCubeX、blackmatrix7 与 Loyalsoldier），由内核自行下载与定时更新；也可添加任意 mihomo rule-provider 地址 / The rules page gains **rule sets**: twenty-four well-known community lists in six categories (ads, AI, streaming, the China/global split, platforms and more, from MetaCubeX, blackmatrix7 and Loyalsoldier), downloaded and refreshed by the core itself; any mihomo rule-provider address joins them
- 代理页支持按**正则隐藏节点**：如填 `x2|x3` 把高倍率节点藏起来，选中的节点始终保留 / The proxies page hides nodes by a **regular expression** of their name — `x2|x3` keeps the high multipliers out, and the node in use stays visible
- 设置新增 **GeoData 管理区**：数据库的大小与更新时间一目了然，可立即更新，可打开内核自动更新并设间隔，更新源可选镜像或 GitHub / A **GeoData** section in the settings: the databases' size and age at a glance, an update button, the core's own auto-update with its interval, and the choice between a mirror and GitHub
- 设置新增 **WiFi 自动化**：连上指定 WiFi 时自动切换订阅、开关系统代理或虚拟网卡、设定代理模式——家里和公司各一套状态 / **Wi-Fi automation**: joining a network switches the profile, turns the system proxy or TUN on or off, and sets the mode — one state at home, another at work
- 设置新增**链式代理**：让匹配的节点先经过前置节点或组再连接目标（落地 IP、中转加速），支持正则匹配，成环自动丢弃 / **Proxy chains**: the nodes whose name matches dial through a front node or group first — a landing IP behind the exit, or a relay in the middle; names take regular expressions and a loop drops itself

### 🔧 改进 / Improvements

- 升级前自动备份设置与订阅（保留份数照旧），升级翻车可从同步与备份页回滚 / Settings and profiles are backed up before every upgrade (the usual retention applies), so a bad one rolls back from the sync page
- 内核崩溃的提醒更完整：反复重启时按周期警告（原为仅首次提示），恢复运行后亦会告知 / The core's crashes are reported more completely: a warning repeats as the restarts go on (only the first used to say anything), and its recovery is announced too
- 电脑唤醒后，TUN 开启时自动重启内核以重建路由：睡眠常把虚拟网卡的路由弄丢 / After the computer wakes with TUN on, the core restarts to lay its routes again: sleep often takes them away

## 0.2.31-beta

MyGo 框架升级到 0.8.3：圆角裁剪更准、动画不再堆积显存，韩文按词换行，更新时清理旧版残留文件。/ Updates the MyGo framework to 0.8.3: rounded clipping is more accurate and animations stop piling up GPU memory, Korean text breaks lines between words, and updating removes files that old versions shipped.

### 🔧 改进 / Improvements

- 将 MyGo Go 框架与 `mygo-runtime` 同步升级至 0.8.3：圆角卡片内的内容在各平台都贴合圆角裁剪，展开动画复用同一遮罩，不再逐帧新增而堆积数百 MB 显存 / Upgrades the MyGo Go framework and `mygo-runtime` together to 0.8.3: content inside rounded cards keeps to their corners on every platform, and expanding animations reuse one mask instead of allocating a new one each frame and piling up hundreds of MB of GPU memory
- 韩语界面按词换行；macOS 上韩文两集合键盘组字途中按回车，不再把没打完的字和回车一起送出 / Korean text breaks lines between words; on macOS, pressing Return while composing with the Korean 2-Set keyboard no longer sends the half-finished syllable along with it
- 在 Linux 与 Windows 上更新后，自动移除新版本不再附带的旧文件 / After updating on Linux and Windows, files that the new version no longer ships are removed automatically

## 0.2.30-beta

MyGo 框架升级到 0.8.1：原生界面画得更快、也更省显存，快捷面板与测速悬浮窗在别的窗口在前面时仍保持 MyGO 蓝。/ Updates the MyGo framework to 0.8.1: the native UI draws faster and saves memory, and the quick panel and the speed overlay keep MyGO's blue while another window is in front.

### 🔧 改进 / Improvements

- MyGo Go 框架与 `mygo-runtime` 同步升级至 0.8.1，原生界面在 Windows 上每帧耗时约减半，macOS 上动画不再堆积显存 / Upgrades the MyGo Go framework and `mygo-runtime` together to 0.8.1, which about halves the GPU time of a native frame on Windows and stops animations from piling up GPU memory on macOS
- 快捷面板与测速悬浮窗不是当前窗口时也显示 MyGO 的蓝，而不是框架新默认的非活动灰 / The quick panel and the speed overlay show MyGO's blue when they are not the key window, instead of the inactive gray the framework now fades to by default
- 关于页与诊断报告显示 MyGo 框架版本，复制版本信息时一并带上 / The About page and diagnostics report show the MyGo framework version, and copying the version includes it

## 0.2.29-beta

MyGo 框架升级至 0.7.4，改善托盘快捷面板在多显示器上的定位，并修复原生窗口首次显示的问题。/ Updates MyGo to 0.7.4, improving the tray quick panel's placement across displays and fixing first-frame rendering of native windows.

### 🔧 改进 / Improvements

- 将 MyGo Go 框架与 `mygo-runtime` 同步升级至 0.7.4，改进原生窗口首帧显示和托盘图标跨屏定位 / Upgrades the MyGo Go framework and `mygo-runtime` together to 0.7.4, improving native-window first-frame rendering and tray-icon placement across displays

## 0.2.28-beta

流量统计可以任意勾选要看的设备，其他设备的流量也能按应用、网站等下钻；排行可以展开全部，同步记录与备份可以按设备筛选。/ The statistics show any set of devices you pick, and other devices' traffic narrows by app, site and the rest too; rankings expand to everything, and the sync activity and the backups filter by device.

### ✨ 新增功能 / New Features

- 流量统计的设备选择改为多选：本机、任意几台或全部设备，每台设备旁显示其统计的更新时间 / The statistics' device choice is a multiple choice now: this device, any of the others, or all, each with when its statistics last came in
- 各设备同步最近 31 天的流量明细，跨设备查看时也能按应用、网站、节点、规则、策略组与目的地筛选 / Devices share the detail of their latest 31 days, so the view of several devices narrows by app, site, node, rule, policy group and destination as well
- 导出 CSV 跟随所选设备，并新增「设备」一列 / CSV exports follow the devices picked, with a device column
- 每张排行卡片可「显示全部」，不再只有前十 / Every ranking can show all, not just the top ten
- 同步记录与备份列表可按设备筛选 / The sync activity and the backup list filter by device

### 🐛 修复 / Fixes

- 已关闭连接的搜索改为在全部历史（最多 3000 条）中查找，不再只搜最新的 500 条 / Searching the closed connections looks through the whole history (up to 3000), not only the newest 500
- 修复断开同步或加入另一个保险库后，旧保险库中其他设备的统计仍留在本机、设备列表出现重复设备的问题 / Fixed the other devices' statistics of an old vault staying after disconnecting or joining another vault, which listed a device twice

## 0.2.27-beta

同步可以管理设备了：重命名、清理重装留下的旧记录、移除设备并同时更换同步密码；流量统计支持自定义时间段、导出导入、跨设备查看与按任意维度下钻。另有订阅额度提醒、更新失败自动回滚、Sub-Store 导入与测速。/ Sync now manages its devices: rename them, clean out the entries a reinstall left behind, and remove a device while changing the sync passphrase; the statistics gain custom ranges, export and import, every device's view and drilling down by any dimension. Also new: subscription quota warnings, automatic rollback of a failed update, Sub-Store import and a speed test.

### ✨ 新增功能 / New Features

- 同步设备列表显示每台设备的系统、架构、版本与最近同步时间，可以重命名（名字同步到所有设备）、移除；同一台电脑重装前留下的旧记录会被标出，一键清理，超过 30 天未同步的设备显示为灰色 / The sync device list shows each device's system, architecture, version and last sync, and devices can be renamed (the name syncs to every device) and removed; the old entry a reinstall left for the same computer is marked and cleaned in one click, and a device idle for over 30 days is greyed out
- 移除设备时可以同时更换同步密码：服务器上的数据与备份用新密钥重新加密，留下的设备自动沿用新密钥，被移除的设备即使留有旧密码也无法再读取；旧版本的设备需要输入新密码 / Removing a device can change the sync passphrase too: the server's data and backups are encrypted again under a new key, the devices that stay follow it by themselves, and the removed device can no longer read anything, even with the old passphrase; devices on older versions ask for the new passphrase
- 重装应用后，本机按硬件标识认领原来的设备身份，不再多出一台同名设备 / After the app is installed again, it takes back its old place by the computer's identifier instead of adding another device of the same name
- 新增同步记录：所有设备谁在何时发送了什么、加入、改名、移除与更换密钥，以及本机每次同步的结果与错误 / New sync activity: which device sent what and when, joins, renames, removals and key changes, and the results and errors of this device's syncs
- 同一 tailnet 中的设备在修改后互相通知、立即同步（通过 Tailscale 即时同步，默认开启） / Devices on the same tailnet tell each other of their changes and sync at once (instant sync over Tailscale, on by default)
- 流量统计可加入同步，统计页可切换查看本机、所有设备或某一台设备 / Traffic statistics can sync, and the statistics page shows this device, every device, or one of them
- 流量统计新增自定义起止日期、与上一周期对比、导出为 CSV 或可再导入的 JSON、导入（重复导入不会重复计数）、保留时长（30 天到永久）以及不计入统计的局域网、域名、网段与进程 / The statistics gain custom date ranges, a comparison with the period before, export as CSV or as JSON to import again, import (importing twice counts nothing twice), a retention from 30 days to forever, and leaving out the local network, domains, ranges and processes
- 流量统计新增连接数、规则、策略组与目的地国家四个维度；点击任意一项即按它筛选全部卡片，条件可叠加，并可跳到已关闭的连接查看 / The statistics gain connection counts and three more dimensions, rules, policy groups and destination countries; clicking any item narrows every card to it, filters stack, and the closed connections are one click away
- 连接页的「已关闭」改为持久的历史，页面关闭期间结束的连接也会记录（最多 3000 条），可清除 / The closed tab of the connections page is a lasting history now, including connections that ended while the page was closed (up to 3000), and can be cleared
- 订阅剩余流量低于设定比例、即将或已经到期时提醒，同一计费周期只提醒一次 / Warnings when a subscription's traffic runs below a set share or it is about to expire or has expired, once per billing period
- 订阅更新时保留上一版本：可在订阅菜单中回滚；更新后内核拒绝了配置时自动回滚并提示 / Updating a subscription keeps its previous version: roll back from the profile's menu, and when the core refuses the updated configuration the previous version comes back by itself
- 可从 Sub-Store 后端列出订阅与组合订阅，一键添加 / Subscriptions and collections of a Sub-Store backend can be listed and added in one click
- 连通性页新增测速：经当前节点测延迟、抖动与上下行速度 / The connectivity page gains a speed test: latency, jitter and download and upload speeds through the current node

### 🐛 修复 / Fixes

- 修复关闭某个同步类别后再开启时，会把其他设备在该类别中的数据当作本机删除而清掉的问题：同步基线此前也记录了本机不同步的路径 / Fixed turning a sync category back on deleting the other devices' data in it, as if this device had deleted it: the sync base used to record paths this device does not sync
- 同步冲突中显示对方设备的名称，不再是设备 ID / Sync conflicts name the other device instead of showing its ID

## 0.2.26-beta

升级到 0.2.25 后，手动处理过的那条旧冲突不会再在下一次两台设备同时刷新时重新出现。/ After upgrading to 0.2.25, an old conflict you resolved by hand no longer comes back the next time both devices refresh together.

### 🐛 修复 / Fixes

- 修复 0.2.25 的合并基线只在一侧有改动时才记录的问题：从旧版本升级后，已同步、没有改动的订阅不会留下合并基线，下一次两台设备同时刷新时仍会误报一次冲突。现在每次同步都为可合并的路径记录基线，冲突与删除则按情况保留或清除 / Fixed the merge base of 0.2.25 being recorded only when one side changed: after upgrading, a subscription already in sync had no base left, so the first simultaneous refresh on two devices still asked about a conflict once. Every sync now records the base of a mergeable path, while conflicts and deletions keep or clear it as appropriate

## 0.2.25-beta

两台设备同时刷新同一订阅后，内容相同的两份不再被当成冲突；只有订阅内容真的不同时才需要你选择。/ Refreshing the same subscription on two devices at once no longer turns into a conflict when both fetched the same content; only contents that really differ ask you to choose.

### 🐛 修复 / Fixes

- 修复两台设备按同一周期刷新同一订阅时，每次同步都提示「在多台设备上都有修改」的问题：抓取时间与流量计数每次下载都会变化，而订阅项此前不参与合并，于是一台各刷新一次就被判成双方都改了，冲突每天重新出现。现在内容相同的两份订阅合并这些元数据，只有内容不同时才请你选择 / Fixed every sync asking that an item changed on multiple devices after two devices refreshed the same subscription: the fetch time and traffic counters change with every download, and profile items did not merge, so one refresh on each device looked like both sides changing, and the conflict came back every day. Versions with the same content now merge that metadata, and only contents that differ ask you to choose
- 合并订阅时若两份内容不同，按冲突处理，不再以空数据执行合并：那会删掉本地订阅 / A subscription merge whose two contents differ is now a conflict, not a merge made with no data, which deleted the local subscription

## 0.2.24-beta

修复订阅的 DNS 使用 fake-ip 时，内置 Tailscale 节点的登录一直超时、连不上控制服务器的问题。/ Fixes the built-in Tailscale node's login timing out and never reaching the control server when the profile's DNS runs in fake-ip mode.

### 🐛 修复 / Fixes

- 修复内置 Tailscale 节点在订阅的 DNS 为 fake-ip 模式时登录一直超时（`fetch control key: context deadline exceeded`）的问题：节点此前的域名解析拿到的是只在内核隧道内有效的映射地址，拿这样的地址直接拨号自然到不了控制服务器；现在节点只取真实的公网地址，没有真实地址时交给系统解析，仍然没有就直接用域名经代理连接 / Fixed the built-in Tailscale node's login timing out (`fetch control key: context deadline exceeded`) when the profile's DNS runs in fake-ip mode: the node's lookups returned mapped addresses that mean something only inside the core's tunnel, and dialing one could never reach the control server; the node now takes only real addresses, falls back to the system's resolver, and otherwise dials the name through the proxy

### 🔧 改进 / Improvements

- 节点自己的域名解析不再可能拿到 fake-ip 映射地址，DERP 中继与登录一样受益；拨号时若仍遇到映射地址，会还原成域名交给代理 / The node's own lookups can no longer receive fake-ip mapped addresses, benefiting the DERP relays as much as the login; a mapped address met while dialing is turned back into its name for the proxy

## 0.2.23-beta

出口 IP 的隐私遮罩现在覆盖国旗、国家与地区、运营商、ASN、数据中心与流媒体检测的节点地区，国旗改为内置图集、在 Windows 与 Linux 上正常显示；同时修复设置里「布局」与「字体与自定义 CSS」的「编辑」按钮点击无效。/ The privacy mask of the exit IP now covers the flag, the country and region, the carrier, the ASN, the data center and the region of the streaming results, and the flags come from a bundled set that renders on Windows and Linux alike; it also fixes the Edit buttons of the layout and the appearance rows doing nothing.

### 🔧 改进 / Improvements

- 国旗不再依赖系统的表情字体：Windows 没有国旗字形，只会显示「JP」这样的字母；Linux 也要看装没装带国旗的表情字体。现在旗帜是应用内置的 SVG 图集（271 面），三端显示完全一致 / The flags no longer rely on the system's emoji font: on Windows it has no flag glyphs and only shows letters such as "JP", and Linux renders them only when its emoji font carries them. The flags now come from a bundled set of 271 SVGs that renders the same on every platform

### 🐛 修复 / Fixes

- 出口 IP 的隐私遮罩此前只模糊 IP 一行，国家与城市、运营商、ASN、数据中心以及流媒体检测的节点地区仍是明文，分享截图照样暴露行踪；现在眼睛关闭时全部打码，遮罩下的国旗显示为中性色块（模糊仍能认出国旗的颜色），悬停提示与复制也一并禁用。首页的出口 IP 卡与连通性页行为一致 / The privacy mask of the exit IP used to blur the address alone, leaving the country and city, the carrier, the ASN, the data center and the region of the streaming results in the clear, so a shared screenshot still told where you were; with the eye closed they are all masked now, a masked flag is a neutral block, for a blurred one would still tell its colors, and tooltips and copying are kept out while masked. The home card and the connectivity page behave alike
- 修复「布局」与「字体与自定义 CSS」两行的「编辑」按钮点击无效的问题：可点击行的控件区域会拦截点击向行的冒泡，而这两个按钮没有自己的处理，只有点按钮外的行区域才能打开对话框 / Fixed the Edit buttons of the layout and the appearance rows doing nothing: the control area of a clickable row keeps the click from reaching the row, and the two buttons had no handler of their own, so only the rest of the row opened the dialog

## 0.2.22-beta

流量统计的时间范围新增「全部」，应用、网站与节点可以按名称筛选；同时修复自定义字体反复叠加、清空后不恢复默认的问题，启动时会清掉开发运行留下的空目录。/ The statistics page's time range gains "All", and its apps, sites and nodes can be filtered by name; it also fixes the custom font piling up and never going back to the default, and removes the empty directories a development run leaves behind.

### ✨ 新增功能 / New Features

- 流量统计的时间范围在 今天 / 7 天 / 30 天 之后新增「全部」：统计保留期（90 天）内所有有记录的流量，图表按天展示 / The statistics page's time range gains "All" after Today / 7 days / 30 days: every recorded day of the kept history (90 days), charted by day
- 流量统计新增筛选：应用、网站与节点三个排行的上方有了搜索框，按名称（不分大小写）在范围内的全部记录里筛选后重新排行，不只是列表里已有的十项；总计与柱状图不受筛选影响，无名的「其他」项在筛选时不计入 / The statistics page gains a filter: a search field above the apps, sites and nodes rankings re-ranks every record of the range whose name matches, without regard to case, not just the ten already listed; the totals and the chart stay whole, and the unnamed Other is left out while filtering

### 🐛 修复 / Fixes

- 修复自定义字体的两个问题：此前每次应用外观都会把字体向字体列表再叠加一遍，设置变化越多列表越长；清空字体保存后旧的字体也要重启应用才消失。现在字体列表保持干净，清空后立即恢复默认字体 / Fixed two problems of the custom font: applying the appearance used to add the font to the list again and again, so the list grew with every setting change, and clearing it took a restart of the app to go away; the list now stays clean, and clearing restores the default font at once
- 应用启动时会删除上一次开发运行留下的空的「应用名-进程号」目录；有内容的目录不受影响 / At start the app removes the empty "app name-pid" directories a development run left beside its data; directories with contents are left as they are

## 0.2.21-beta

订阅按地址去重：同一订阅添加两次、或两台设备各自添加过一次，同步后都会收敛为一份，不会再出现两个一样的订阅。/ Subscriptions deduplicate by their URL: the same subscription added twice, or once on each of two devices, converges into one through sync, so two identical subscriptions no longer appear.

### 🐛 修复 / Fixes

- 添加订阅时，如果已有相同地址的订阅，现在直接复用那一份，不再创建重复条目；`clash://` 链接导入同样如此 / Adding a subscription whose URL the app already has now reuses the existing one instead of creating a duplicate; the same holds for `clash://` imports
- 同步会把同一地址的多份订阅收敛为一份：所有设备按同一规则选出保留项（保留最近更新的那份，更新时间相同则保留 UID 较小的），落选的副本及其自带的扩展随下一次同步在所有设备上删除 / Sync converges subscriptions sharing a URL into a single copy: every device picks the same survivor by one rule (the one updated most recently, the smaller UID on a tie), and the losing copies and their own extensions are deleted on all devices through the next sync

## 0.2.20-beta

macOS 菜单栏的应用菜单在「关于」之后新增「检查更新…」，随时手动检查应用的新版本。/ The app menu of macOS gains "Check for Updates…" after About, to check for a new version of the app at any time.

### ✨ 新增功能 / New Features

- macOS 菜单栏的应用菜单在「关于」之后新增「检查更新…」：可以随时手动检查应用的新版本，与托盘菜单和设置页共用同一个更新窗口，其余菜单项保持不变 / The app menu of macOS gains "Check for Updates…" after About, to check for a new version of the app at any time; it shares the update window with the tray menu and the settings page, and the rest of the menu stays as it was

## 0.2.19-beta

修复选择了「连接 Tailscale 经由」后内置节点无法启动的问题：本地 UDP 端口绑定现在始终直连，经由代理只作用于控制服务器连接与 DERP 中继。/ Fixes the built-in node failing to start when "Reach Tailscale through" was set: local UDP binds now always go direct, and the proxy only carries the control connection and the DERP relays.

### 🐛 修复 / Fixes

- 修复选择「连接 Tailscale 经由」后内置 Tailscale 节点启动失败、提示 `Rebind IPv4 failed` 的问题：节点的本地 UDP 绑定此前也被路由进代理，而代理无法完成本地绑定；现在本地绑定始终直连，「经由代理」只承载协调服务器连接与 DERP 中继，符合设置的说明 / Fixed the built-in Tailscale node failing to start with `Rebind IPv4 failed` when "Reach Tailscale through" was set: the node's local UDP binds were routed through the proxy too, which cannot perform a local bind; local binds now always go direct, and the proxy carries only the control connection and the DERP relays, as the setting says

## 0.2.18-beta

内置 Tailscale 节点的登录不再静默失败：登录卡片会检测控制服务器是否可达并说明原因与解决办法，密钥登录会明确报错，自动登录在控制服务器恢复可达后自动重试。/ The built-in Tailscale node no longer fails to sign in in silence: the sign-in card checks whether the control server is reachable and says why not and what to do, a key sign-in reports its outcome, and an automatic sign-in retries once the control server answers again.

### 🔧 改进 / Improvements

- 内置 Tailscale 节点需要登录时，会按节点自身的网络路径（直连或经由代理）检测控制服务器是否可达；不可达时登录卡片直接显示原因与处理办法，并附上真实的连接错误，日志中也会记录警告级别的说明。此前登录会无声无息地失败，看起来像凭空卡住 / When the built-in Tailscale node needs to sign in, it now checks whether the control server is reachable along the node's own network path (directly or through a proxy); when it is not, the sign-in card shows the reason and the way out with the real connection error, and the log keeps a warning. Sign-ins used to fail in silence, seemingly out of nowhere
- 通过同步分享的认证密钥自动登录：若此前的尝试因控制服务器不可达而失败，一旦它恢复可达会自动再试一次；在「本设备」中主动登出仍然永久阻止该密钥自动登录 / A shared auth key's automatic sign-in, once failed on an unreachable control server, is retried automatically when the server answers again; signing out from "This device" still keeps that key from signing this device in for good

### 🐛 修复 / Fixes

- 修复用认证密钥登录 Tailscale 失败时没有任何提示的问题：密钥登录现在会等待结果，密钥未注册成功时明确报错 / Fixed signing in to Tailscale with an auth key failing without any feedback: a key sign-in now waits for the outcome and reports clearly when the key does not register

## 0.2.17-beta

网站连通性新增「添加 / 导入测试」：按 MyIP 的预设分组一键导入网站、添加自定义网站，站点列表随设置在设备间同步；同时修复设置页在宽窗口下贴左留白、窗口缩放刷 ResizeObserver 警告等界面问题。/ The connectivity test gains "Add / import sites": import curated preset groups from MyIP in one click, add custom sites, and sync the list between devices with your settings; it also fixes the settings page hugging the left of wide windows and window resizing spamming ResizeObserver warnings, among other interface fixes.

### ✨ 新增功能 / New Features

- 网站连通性新增「添加 / 导入测试」：一键导入 MyIP 的 26 组预设网站（11 个国家的常用站点，以及 AI、流媒体、开发者等 15 类主题分组），支持添加自定义网站（可选国内 / 国外分组）、逐个删除与一键恢复默认；已导入的分组会标记对勾，站点列表随设置在设备间同步 / The connectivity page gains "Add / import sites": one-click import of MyIP's 26 curated preset groups (essential sites of 11 countries, plus 15 themed sets such as AI, streaming and developer), custom sites with a domestic / global group, per-site removal and a one-click restore to the defaults; imported groups show a check mark, and the site list syncs between devices with your settings
- 预设分组与文案覆盖全部 15 种界面语言，分组名采用 MyIP 的官方翻译 / The preset groups and strings ship in all 15 interface languages, with group names from MyIP's own translations

### 🔧 改进 / Improvements

- 连通性页出口 IP 卡片在宽窗口下撑满整行，不再留出空轨道 / The connectivity page's exit-IP cards fill the whole row on wide windows instead of leaving an empty track

### 🐛 修复 / Fixes

- 修复设置页内容在宽窗口下贴左、右侧大片留白的问题：内容列现在居中 / Fixed the settings page's content hugging the left of wide windows with a large empty area on the right: the content column is now centered
- 修复拖动窗口大小时 ResizeObserver 循环警告刷屏的问题 / Fixed dragging a window's size spamming ResizeObserver loop warnings
- 修复侧边栏「首页」聚焦时焦点框顶部被裁切的问题 / Fixed the sidebar's first item clipping its focus ring at the top

## 0.2.16-beta

界面框架 MyGo 升级到 0.7.3，Windows 上的原生窗口缩放更干净，应用内更新会跟随系统代理；Tailscale 节点改名不再重启节点。/ The interface framework MyGo is upgraded to 0.7.3, native windows resize cleanly on Windows again and in-app updates follow the system's proxy; renaming a Tailscale node no longer restarts it.

### 🔧 改进 / Improvements

- 界面框架 MyGo 由 0.7.1 升级到 0.7.3（含 mygo-runtime），跟随上游 0.7.2 与 0.7.3 的修复和改进 / The interface framework MyGo is upgraded from 0.7.1 to 0.7.3 (mygo-runtime included), following the fixes and improvements in upstream 0.7.2 and 0.7.3
- 修正 Windows 上原生窗口拖拽调整大小时内容被放大、右侧和底部被裁切的问题 / Fixed native UI windows on Windows showing magnified content cut off at the right and bottom while being resized
- 应用内更新与插件的网络请求会跟随系统的代理设置（含 PAC 脚本） / In-app updates and the plugins' network requests now follow the system's proxy settings, PAC files included
- 修正 macOS 上从原生界面打开的对话框和弹层不显示、菜单按钮从工具栏溢出菜单选择后菜单打不开，以及无焦点输入框时 Cmd+C/V/X/Z 失效等问题 / Fixed macOS dialogs and sheets opened from native UI not showing or waiting for an answer, a menu button chosen from a toolbar's overflow menu not opening its menu, and window-wide Cmd+C/V/X/Z shortcuts not running without a focused text input

### 🐛 修复 / Fixes

- 修复修改 Tailscale 主机名会重启节点的问题：改名现在直接作用于运行中的节点，已注册的节点也不会再带着新主机名重新启动 / Fixed changing a Tailscale node's hostname restarting the node: the rename now applies to the running node through its preferences, and a node that is already registered no longer restarts under its new name

## 0.2.15-beta

界面框架 MyGo 升级到 0.7.1，原生界面更省绘制开销，并修正 macOS、Windows 与 Linux 上的窗口和托盘问题；构建工具链同时更新到 Go 1.27.3。/ The interface's framework MyGo is upgraded to 0.7.1, with lighter native drawing and fixes to windows and the tray on macOS, Windows and Linux; the build toolchain also moves to Go 1.27.3.

### 🔧 改进 / Improvements

- 界面框架 MyGo 由 0.6.3 升级到 0.7.1（含 mygo-runtime），跟随上游 0.6.4、0.7.0 与 0.7.1 的修复和改进 / The interface framework MyGo is upgraded from 0.6.3 to 0.7.1 (mygo-runtime included), following the fixes and improvements in upstream 0.6.4, 0.7.0 and 0.7.1
- 原生界面只重画发生变化的区域，动画、滚动和静态内容缓存更省 GPU 与 CPU；缩放后的文字、图标和矢量图仍然清晰 / Native UI redraws only what changed, using less GPU and CPU for animation, scrolling and cached static content; zoomed text, icons and vectors stay sharp
- 中文和日文按单字处理文字编辑边界，逐词删除、移动与双击选择不再吞掉整句；macOS 不再启动占用 CPU 的 AutoFill 辅助进程 / Chinese and Japanese text now treats each character as its own editing boundary, so word-by-word deleting, moving and double-click selection no longer swallow a whole clause; macOS no longer starts the CPU-using AutoFill helper
- 修正 macOS 子窗口在多显示器、全屏和父窗口移动时的层级与位置，拖动区域中的窗口不再抖动 / Fixed macOS child windows on other displays and in full screen, where they keep their place and layer when the parent moves, and windows dragged by a drag region no longer shake
- 修正 Windows 隐藏标题栏时标题按钮和强调色残留、隐藏或屏幕外窗口卡顿，以及网页弹窗丢失 `window.opener` 等问题 / Fixed Windows caption buttons and accent strips left on hidden title bars, stalls from hidden or off-screen windows, and web popups losing `window.opener`
- 修正 Linux 托盘图标第一次点击被丢弃，以及窗口在自身绘制过程中关闭、Wayland 窗口缩放和 GL 上下文切换后的显示问题 / Fixed the first click on a Linux tray icon being dropped, a window closed during its own frame, Wayland resizing, and drawing after a GL context changed
- 安装包改用固定的 `mygo-clash` slug 命名，并更新发布流程以识别新的 DMG 与 Windows 安装器文件名；Windows 同时提供 `install.ps1` 一行安装 / Release files now use the fixed `mygo-clash` slug, and the release workflow recognizes the new DMG and Windows installer names; Windows also gets a one-line `install.ps1` installer
- Go 工具链由 1.27.1 升级到 1.27.3，包含 `crypto/x509` 的安全修复 GO-2026-6809 / The Go toolchain is upgraded from 1.27.1 to 1.27.3, including the `crypto/x509` security fix GO-2026-6809

## 0.2.14-beta

界面底层框架 MyGo 升级到 0.6.3，含一处网页内容规则的拦截修复。/ The interface's framework MyGo is upgraded to 0.6.3, with a fix to how pages load content rules.

### 🔧 改进 / Improvements

- 界面框架 MyGo 由 0.6.2 升级到 0.6.3（含 mygo-runtime），跟随上游的修复与改进 / The interface framework MyGo is upgraded from 0.6.2 to 0.6.3 (mygo-runtime included), following the fixes and improvements upstream
- 修复网页按 WebKit 格式加载内容规则时未完全拦截的问题 / Fixed content rules loaded by pages in WebKit's format not being fully blocked
- 修复隐藏标题栏并带材质时，Windows 上最大化窗口仍显示系统标题按钮的问题 / Fixed the system caption buttons still showing on a maximized window with a hidden title bar and a material on Windows
- 长段落的排版结果会缓存到活动布局旁边，文本不再重复查找内联变换，绘制更省力 / A large paragraph's layout is cached beside live layouts, and text no longer looks for inline transforms repeatedly, making drawing cheaper

## 0.2.13-beta

内核 mihomo 升级到 1.19.33，含一个 TLS 安全修复和若干稳定性改进。/ The mihomo core is upgraded to 1.19.33, with a TLS security fix and several stability fixes.

### 🔧 改进 / Improvements

- 内核 mihomo 由 1.19.32 升级到 1.19.33：跟随上游修复 / The mihomo core is upgraded from 1.19.32 to 1.19.33, following the fixes upstream
- 修复 crypto/tls 的 CVE-2026-97031 / Fixes CVE-2026-97031 in crypto/tls
- 修复重载配置时 fake-ip 分配状态没有一并克隆的问题，切换订阅后少数域名可能拿到重复的假 IP / Fixed the fake-ip allocation state not being cloned on reload, which could hand out duplicate fake IPs to a few domains after switching profiles
- 修复 DoH 查询已超时却仍在堆积连接、dialer-proxy 环路检查耗时随规模平方式增长、以及亚毫秒延迟被当作测速失败的问题 / Fixed timed-out DoH queries piling up connections, the dialer-proxy cycle check taking quadratic time, and a sub-millisecond URL test being reported as a failure

## 0.2.12-beta

界面底层框架 MyGo 升级到 0.6.2，原生绘制更快、内存占用更低。/ The interface's framework MyGo is upgraded to 0.6.2, whose native drawing is faster and lighter.

### 🔧 改进 / Improvements

- 界面框架 MyGo 由 0.5.5 升级到 0.6.2（含 mygo-runtime），跟随上游的修复与改进 / The interface framework MyGo is upgraded from 0.5.5 to 0.6.2 (mygo-runtime included), following the fixes and improvements upstream
- 原生绘制只重画变化的部分，托盘快捷面板、流量窗口这类小窗打开和刷新更快，离开屏幕的窗口不再占用 GPU 绘制 / Native drawing redraws only what changed, so small windows such as the tray quick panel and the speed window open and refresh faster, and windows out of sight stop drawing
- 布局只重算变化的部分，滚动和长列表更顺；Windows 11 上的菜单按系统样式绘制 / Layout redraws only what changed, keeping scrolling and long lists smoother; menus on Windows 11 are drawn in the system's own style
- 更新窗口在每次启动后不久检查更新，并跟随应用的界面语言显示 / The update window checks for updates soon after each launch, and follows the app's interface language

## 0.2.11-beta

界面底层框架 MyGo 升级到 0.5.5，跟随上游的修复与改进。/ The interface's framework MyGo is upgraded to 0.5.5, following the fixes and improvements upstream.

### 🔧 改进 / Improvements

- 界面框架 MyGo 由 0.5.1 升级到 0.5.5（含 mygo-runtime），跟随上游的修复与改进 / The interface framework MyGo is upgraded from 0.5.1 to 0.5.5 (mygo-runtime included), following the fixes and improvements upstream
- README 更新为 beta 阶段的说明，不再写着早期的预览版本号 / The READMEs now describe the beta stage instead of pinning an early preview version

## 0.2.10-beta

新装的与分享链接转换的订阅默认让国内流量直连、走国内 DNS，国内站点和下载不再绕道代理。/ New installations and share-link subscriptions now keep domestic traffic off the proxy and on domestic DNS, so domestic sites and downloads no longer detour through it.

### 🔧 改进 / Improvements

- 由分享链接转换而来的订阅和新建本地配置的模板带上国内直连规则（GEOSITE,cn 与 GEOIP,CN 在前，解析命中国内地址即直连），不再只有一条 MATCH 全部进代理；已有订阅不受影响，更新订阅也不会被改动 / Share-link subscriptions and the local profile template now carry domestic direct rules first (GEOSITE,cn and GEOIP,CN, resolving on purpose so a domestic address matches even when the domain is not on the list) instead of a single MATCH sending everything to the proxy; existing subscriptions are left alone, and updating them does not touch their rules
- DNS 覆盖模板去掉与国内解析器竞争、常先答回一个偏远 CDN 节点的 8.8.8.8，并为国内域名（geosite:cn）指定国内加密 DNS / The DNS override template drops 8.8.8.8, which raced the domestic resolvers and often answered first with a far CDN node, and points domestic domains (geosite:cn) at domestic encrypted DNS
- 新安装默认开启 TCP 并发 / New installations turn TCP concurrency on by default
- MyGo 框架自带的控件、菜单和对话框（如原生文件选择框）也随界面语言显示中文 / The controls, menus and dialogs MyGo itself draws, such as the native file picker, now follow the interface in Chinese too

## 0.2.9-beta

修复语言设为"跟随系统"时界面显示英文的问题。/ Fixed the interface showing English when its language follows the system.

### 🐛 修复 / Fixes

- 修复 0.2.8-beta 中语言设为"跟随系统"时，即使系统首选语言是中文，界面、托盘和通知仍显示英文；现在会按系统的首选语言顺序选择应用支持的语言，香港、台湾地区显示繁体中文，首选语言不受支持时改用下一个首选语言 / Fixed the interface, tray and notifications of 0.2.8-beta showing English while the language follows the system, even with Chinese as the system's first language; the app now picks the first of the system's preferred languages it has, showing Traditional Chinese in Hong Kong and Taiwan, and the next preferred language when the first is not one of its own

## 0.2.8-beta

TUN 服务今后随应用自动更新，不再每次都要输入管理员密码；界面框架升级到 MyGo 0.5.1。/ The TUN service now updates along with the app, without asking for an administrator's password each time; the interface framework is upgraded to MyGo 0.5.1.

### ✨ 新增功能 / New Features

- 应用更新后，TUN 服务会在后台自动更新到同一版本：应用下载本版本的发布包交给服务，服务用内置的更新公钥校验签名、确认是更新的版本后才替换自己并重启，TUN 只中断几秒；更新失败时服务保持原样，仍可在设置中手动更新 / After the app updates, the TUN service updates itself to the same version in the background: the app downloads this version's release archive for the service, which checks its signature against the update key built into it and takes it only when it is a newer version, then restarts on it, leaving TUN down for a few seconds; when that fails, the service stays as it was and can still be updated from the settings
- 注意：本版本之前安装的服务还不具备自动更新能力，需要在"设置 → 代理与 TUN"中点"更新"最后手动更新一次 / Note: services installed before this version cannot update themselves yet, and need one last update by hand, with Update in Settings → Proxy & TUN

### 🔧 改进 / Improvements

- 界面框架 MyGo 升级到 0.5.1 / The interface framework MyGo is upgraded to 0.5.1

## 0.2.7-beta

界面底层框架升级到 MyGo 0.4.0，原生界面更快更顺滑；开发版本改用虚拟演示数据。/ The interface's framework is upgraded to MyGo 0.4.0, drawing the native UI faster and smoother; development builds now answer the address lookups with made-up demo data.

### ✨ 新增功能 / New Features

- 开发版（源码运行）的出口 IP 与 IP 质量改用内置的虚拟演示数据，不再向公网服务查询真实地址，演示时不会暴露开发者的网络信息；位置一律显示为"测试节点" / A development build (run from source) answers the exit IP and IP quality lookups with built-in made-up data instead of asking public services, so a demo gives away no real network details; every place reads 测试节点 (test node)

### 🔧 改进 / Improvements

- 界面框架 MyGo 升级到 0.4.0：托盘快捷面板与测速窗换到新的原生界面层，绘制更快；修复 Windows 托盘菜单与 Linux Wayland 下的窗口缩放问题；磁盘镜像体积更小 / The interface framework MyGo is upgraded to 0.4.0: the tray quick panel and the speed window move to the new native UI layer, which draws faster; Windows tray menus and Linux Wayland resizing are fixed; the disk images are smaller

## 0.2.6-beta

Tailscale 的认证密钥可以通过同步分享，新设备同步后自动登录；同步类别现在对每台设备都真正生效。/ A Tailscale auth key can be shared through sync, and new devices sign in with it; the sync categories now hold on each device.

### ✨ 新增功能 / New Features

- 用认证密钥登录 Tailscale 时，可以选择通过同步分享此密钥（端到端加密）：你的其他设备同步到后，若 Tailscale 为内置节点模式且需要登录，会自动用它登录一次，各自是独立的设备，不会互相冲突；已登录的设备也可在“本设备”卡片里补充分享，或停止分享 / When signing in to Tailscale with an auth key, it can be shared through sync (end to end encrypted): your other devices that receive it sign in with it once, when their Tailscale is the embedded node and needs to sign in, each as a device of its own, without clashing; a signed-in device can share a key from its "This device" card, or stop sharing it
- 认证密钥的提示改为推荐可重复使用的密钥，并说明同步 Tailscale 类别时包含什么 / The hint of the auth key now recommends a reusable one, and says what the sync of the Tailscale category carries

### 🐛 修复 / Fixes

- 修复关闭了某个同步类别的设备，仍会从服务器拉取该类别的内容，下一次同步又把它当成本机删除、推回服务器，使其他设备也丢失这些内容 / Fixed a device that turned a sync category off still taking its data from the server, and on the next sync pushing it back as deleted, so that the other devices lost it too

## 0.2.5-beta

快捷面板重做，macOS 上点击菜单栏图标默认打开它；以后升级应用不再每次都要更新 TUN 服务。/ The quick panel is reworked and opens on a click of the menu bar icon by default on macOS; updating the app no longer asks to update the TUN service every time.

### ✨ 新增功能 / New Features

- 快捷面板重做：高度随内容自适应；上传下载合为一行并带最近 30 秒的下载曲线；系统代理和 TUN 改为磁贴；节点列表单行显示、当前节点带勾，节点多时可搜索；底部可直接切换订阅；顶部有设置和主窗口入口；按 Esc 关闭 / The quick panel is reworked: it is sized to what it shows; the speeds share a line with a graph of the last 30 seconds of download; the system proxy and TUN are tiles; proxies are single lines with a check mark on the current one and a search field when there are many; the footer switches the profile; the header opens the settings and the window; Escape closes it
- 全新安装的 macOS 默认点击菜单栏图标打开快捷面板，右键仍是菜单；已有设置不变，可在 设置 → 通用 → 托盘 中更改 / On a new installation, macOS opens the quick panel on a click of the menu bar icon and the menu on a right click; existing settings stay, and can be changed in Settings → General → Tray

### 🔧 改进 / Improvements

- TUN 服务只在应用与服务之间的接口变化时才要求更新；仅版本落后时 TUN 照常可用，设置里的按钮变为"更新"。这个版本之后，旧服务仍需最后更新一次 / The TUN service is asked to update only when what the app and the service say to each other changes; one that is merely behind keeps TUN working, and the button in the settings reads Update. A service installed before this version needs one last update
- 点击托盘图标关闭快捷面板时，不再被同一次点击重新打开 / A click on the tray icon that closes the quick panel no longer opens it again

## 0.2.4-beta

修复 macOS 上 TUN 服务装不上、所有平台检查更新报错的问题。/ Fixes the macOS service that would not install, and the update check that failed on every platform.

### 🐛 修复 / Fixes

- 修复 macOS 上点击"安装服务"一直转圈：系统会杀掉从 PrivilegedHelperTools 里启动的 ad-hoc 签名程序，服务现在装在自己的目录里；装完没有起来时会报错，不再一直等 / Fixed "Install service" spinning forever on macOS: the system killed the ad-hoc signed program started from PrivilegedHelperTools, so the service now lives in its own folder, and an install whose service does not start reports an error instead of waiting
- 修复所有平台检查更新都提示出错：之前的版本都是预发布，而更新清单取自 GitHub 的最新正式版（对预发布返回 404）；现在带后缀的版本也作为最新版发布。已安装的 0.2.3 及更早版本需要手动下载安装这一版，之后就能正常检查更新 / Fixed the update check failing on every platform: earlier versions were pre-releases, while the update manifests come from GitHub's latest release (a 404 for a pre-release); suffixed versions are now published as the latest release too. 0.2.3 and earlier need this version installed by hand, after which update checks work

## 0.2.3-beta

悬浮网速窗不再占任务栏，也能放到任务栏上了。/ The speed window stays off the taskbar, and can sit on it.

### 🔧 改进 / Improvements

- 悬浮网速窗不再在 Windows 任务栏上多出一个图标，Alt+Tab 里也不会出现 / The speed window no longer adds a button to the Windows taskbar, nor shows in Alt+Tab
- 悬浮网速窗可以放在屏幕上任何位置，包括任务栏上，并会一直显示在任务栏之上；只在靠近任务栏或屏幕边缘时吸附 / The speed window can be left anywhere on a screen, the taskbar included, and stays over the taskbar; it snaps only near the taskbar or the screen's edges
- 去掉悬停展开：标准样式直接显示状态行（模式 · 接管方式 · 节点），网速与曲线在下面一行，窗口相应宽了一点 / No more growing under the pointer: the standard style shows the status line (mode · what carries the traffic · node) at all times, with the speeds and the graph below it, so it is a little wider

## 0.2.2-beta

桌面上多了一个悬浮网速窗，托盘的悬停提示只剩一行状态。/ A speed window floats over your desktop, and the tray's tooltip is one line of status.

### ✨ 新增功能 / New Features

- 新增「悬浮网速窗」（设置 → 托盘）：置顶的小窗口显示上传、下载与下载曲线，可选标准（两行加曲线）或迷你（一行）样式；拖到哪里就停在哪里，靠近屏幕边缘时吸附，屏幕拔掉后回到主屏右下角；悬停显示当前状态，双击打开主窗口，右键弹出托盘菜单；可调不透明度、锁定位置（锁定后点击穿透）；Windows 上有程序全屏时自动隐藏 / A *Floating speed window* (Settings → Tray): a small window over the others with upload, download and a graph of downloads, standard (two lines and the graph) or mini (one line); it stays where you drag it, snaps to the screen's edges, and comes back to the primary screen when its screen is gone; point at it for the status, double-click for the main window, right-click for the tray menu; its opacity can be set and it can be locked in place, letting clicks through; on Windows it hides while an app runs full screen
- 托盘的悬停提示与菜单顶部改为一行状态：模式 · 接管方式（TUN / 系统代理 / 代理未开启）· 当前节点，例如「规则 · TUN · 香港 01」 / The tray's tooltip and the top of its menu are now one line of status: the mode, what carries the traffic (TUN, the system proxy, or neither) and the node in use, as in *Rule · TUN · HK 01*

## 0.2.1-beta

开着系统代理关机不再导致重启后断网；界面改为中性灰加一种实色；三个平台的安装程序都重做了。/ Shutting down with the system proxy on no longer leaves you offline after a restart; the look is now neutral grays and one solid color; the installers of all three platforms are redone.

### ✨ 新增功能 / New Features

- 界面换成中性灰配 MyGO 官方主蓝（#0B88BB）实色，去掉渐变、光晕与雨纹；选中的卡片改为细边加浅色填充，圆角更利落；快捷面板同步。深色主题改为石墨灰，纯黑留给 OLED / The look is now neutral grays with MyGO's own blue (#0B88BB) as one solid accent, without gradients, glows or rain; selected cards take a hairline and a soft fill, corners are tighter, and the quick panel follows. The dark theme is now graphite, leaving pure black to OLED
- Windows 安装程序重做：先选语言（16 种）；检测已安装版本，可修复、升级、降级或全新安装；安装前让正在运行的应用正常退出（系统代理随之恢复）；卸载时可勾选同时删除应用数据，并移除 TUN 服务 / The Windows installer is redone: a language first (16 of them); it finds the installed version to repair, upgrade, downgrade or install afresh; it asks a running app to quit properly, which puts the system proxy back; uninstalling can delete the app's data too, and removes the TUN service
- macOS 磁盘映像有了自己的窗口：背景、拖拽箭头、图标位置与卷宗图标 / The macOS disk image has its own window: background, arrow, icon positions and volume icon
- Linux 的 deb、rpm 与 Arch 包加入安装与卸载脚本：升级时更新并重启正在运行的 TUN 服务，卸载时移除服务，安装后刷新菜单与图标缓存 / The Linux deb, rpm and Arch packages have install and remove scripts: an upgrade refreshes and restarts a running TUN service, removal takes the service away, and the menus and icon caches are refreshed

### 🐛 修复 / Fixes

- Windows 关机时不再把系统代理留在指向本应用的端口上，以前重启后若应用没有自启就会断网；macOS 关机不再被本应用取消 / Shutting Windows down no longer leaves the system proxy pointing at the app's port, which left you offline after a restart unless the app started with it; on macOS the app no longer cancels a shutdown
- 应用被强制结束或断电后留下的系统代理，下次启动时（系统代理为关闭状态）会自动清除 / A system proxy left behind by a forced quit or a power cut is cleared at the next start, when the app's system proxy is off

## 0.2.0-beta

流量都去了哪、这个网站会走哪条规则、出口 IP 是不是机房，现在都能直接看到；另有托盘测速、局域网代理密码与 Windows 防泄露。/ See where your traffic went, which rule a site will hit, and whether your exit IP is a data center; plus latency tests in the tray, a password for the LAN proxy, and leak protection on Windows.

### ✨ 新增功能 / New Features

- 新增「流量统计」页：按今天（逐小时）、7 天、30 天查看上传下载总量，以及流量最多的应用、网站（按主域名合并）与节点；记录保存在本机 90 天，不参与同步，可一键清除。已有用户的侧边栏会自动出现这一页 / A new *Statistics* page shows upload and download for today (by hour), 7 or 30 days, with the apps, sites (by registrable domain) and nodes that carried the most; the history stays on this device for 90 days, is not synced, and can be cleared. It appears in existing sidebars by itself
- 总量取自内核自身的计数，一秒内开合的短连接也算在内；来不及归到具体项的部分记为「其他」。按应用统计需要把「进程匹配」设为「总是查找」，页面上可一键开启 / Totals come from the core's own counters, so connections that open and close within a second count too; what can't be attributed shows as *Other*. Splitting by app needs process matching set to *Always*, which the page can turn on
- 规则页新增「规则测试」：输入域名、IP 或网址，用内核正在使用的规则算出会命中哪一条、走哪个策略与完整代理链，以及解析到的地址，并可在列表中定位到该规则；测试不计入命中次数 / The Rules page has a *Rule test*: enter a domain, IP or URL to see, with the rules the core runs, which rule it hits, the policy and the full proxy chain, and the addresses it resolved to, then jump to the rule in the list; tests don't add to hit counts
- 首页与连通性页的出口 IP 多了「IP 质量」：家宽 / 机房 / 移动网络等类型与 0–100 的风险分，并标出 VPN、代理、Tor，数据来自 ipapi.is 与 proxycheck.io / The exit IP on the home and connectivity pages shows its *IP quality*: residential, data center, mobile and so on, a 0–100 risk score, and VPN, proxy or Tor flags, from ipapi.is and proxycheck.io
- 托盘的代理组菜单顶部新增「测试延迟」，延迟按快 / 中 / 慢标出颜色（macOS、Linux）；与快捷面板共用同一测试，不会重复运行 / Each proxy group in the tray menu starts with *Test latency*, and delays are marked fast, medium or slow by color (macOS, Linux); it shares one test with the quick panel, so they never run twice
- 开启「允许局域网连接」后可设置「需要密码」：局域网里的其他设备须用用户名和密码才能使用代理，本机应用、系统代理与 TUN 不受影响 / With *Allow LAN* on, *Require password* makes other devices on the network sign in to use the proxy, while apps on this computer, the system proxy and TUN work as before
- Windows：「代理与 TUN」新增「防泄露」分区。「DNS 防泄露」（严格路由）阻止 TUN 之外的网卡发出 DNS 查询，新安装默认开启，已有用户请手动打开；「防 WebRTC 泄露」为 Chrome、Edge、Brave 写入浏览器策略，网页拿不到真实 IP，关闭代理或退出应用时自动撤销，默认关闭（开启后浏览器会显示「由你的组织管理」） / Windows: *Proxy & TUN* has a *Leak protection* section. *DNS leak protection* (strict route) stops DNS queries from leaving through adapters other than TUN; it is on for new installs, and existing users should turn it on. *WebRTC leak protection* sets a browser policy for Chrome, Edge and Brave so pages can't learn your real IP, and is undone when the proxy is off or the app quits; it is off by default, as browsers then say they are *managed by your organization*

## 0.1.9-beta

开关怎么变的、是谁变的，都写进应用日志。/ The app's log now says how each switch changed and what changed it.

### ✨ 新增功能 / New Features

- 应用自身的日志文件（不是日志页的内核日志）记下系统代理、TUN 与模式的每一次开关，并写明是谁改的：托盘 `tray`、快捷键 `hotkey`、快捷面板 `quick panel`、主窗口 `window`、WebDAV 同步 `sync`、装完服务后自动开启 TUN 的 `service install`；应用自己撤掉 TUN 的两种情况也各自写明：服务不可用、服务被卸载 / The app's own log file, not the core's Logs page, records every change of the system proxy, TUN and mode with what made it: `tray`, `hotkey`, `quick panel`, `window`, WebDAV `sync`, or `service install` when installing the helper turns TUN on; the two times the app takes TUN back are written out as well, for want of the service and after it is uninstalled
- 每次启动先记一行当时的状态，例如 `switch: at start, system proxy on, TUN off, mode rule`；之后的变化形如 `switch: TUN off (tray)`、`switch: mode rule → global (quick panel)` / Each start logs the state it came up in, such as `switch: at start, system proxy on, TUN off, mode rule`, and later changes read like `switch: TUN off (tray)` or `switch: mode rule → global (quick panel)`
- 排查用得上：TUN 自己不见了，在应用数据目录的 `logs/app.log` 里搜 `switch:`，就能看出它是被哪里关掉的；关闭前若没有一行 `switch: TUN off`，那就不是应用关的，得当 bug 查 / This is what to search for when TUN disappears on its own: `switch:` in `logs/app.log` under the app's data directory shows where it was turned off, and with no `switch: TUN off` before it the app did not turn it off, which is a bug worth reporting

## 0.1.8-beta

新电脑首次启动不再卡在 GeoIP 下载，托盘如实显示开关状态，UWP 回环可以逐个选择应用，另有纯黑主题与几处动效、布局修正。/ A first start on a new computer no longer stalls on the GeoIP download, the tray shows the switches as they are, UWP loopback can be set app by app, and there is a pure black theme with a few motion and layout fixes.

### ✨ 新增功能 / New Features

- 安装包内置 GeoIP（geoip.metadb）与 GeoSite（geosite.dat）数据库：新电脑（例如刚通过 WebDAV 同步完）第一次启动就能应用含 GEOIP / GEOSITE 规则的订阅，不必先从 GitHub 下载 / The installers carry the GeoIP (geoip.metadb) and GeoSite (geosite.dat) databases: on a new computer, such as one just synced over WebDAV, a profile with GEOIP or GEOSITE rules applies on the first start without a download from GitHub
- 缺少的 Geo 数据库改为依次尝试：订阅自己的 geox-url → jsDelivr 镜像 → GitHub，下载到临时文件校验通过才替换；未指定 geox-url 时「更新 GeoData」也走镜像 / A missing geo database is now fetched from the profile's own geox-url, then jsDelivr mirrors, then GitHub, through a temporary file that has to check out; without a geox-url, *Update GeoData* uses the mirror too
- 检查与下载应用更新时，内核在运行就先经内核代理访问 GitHub，再直连，下载最后可经 gh-proxy.org 镜像；更新包有签名，镜像无法篡改。此前更新检查只会直连，代理开着也连不上 GitHub / Update checks and downloads now reach GitHub through the core when it runs, then directly, then for downloads through the gh-proxy.org mirror; updates are signed, so a mirror cannot alter one. Checks used to go direct only and failed where GitHub is blocked, even with the proxy on
- UWP 回环改为应用列表：显示应用名与包名、勾出已放行的应用，可搜索、全选 / 全不选（作用于当前搜索结果）或逐个勾选，保存时一次授权；列表在你自己的账户里读取，其他账户的放行设置保持不变 / UWP loopback is now a list of the Store apps, with names, package names and the current exemptions checked: search, select all or none of what the search shows, or pick apps, then authorize once to save; the list is read in your own account, and other accounts' exemptions are left as they are
- 新增「纯黑（OLED）」开关：深色主题下页面、快捷面板与窗口底色改为纯黑 / A *Pure black (OLED)* switch turns the dark theme's pages, quick panel and window background pure black
- Windows：双击托盘图标打开主窗口 / Windows: double-clicking the tray icon opens the main window
- 配置未能应用时，首页横幅多了「重试」按钮 / The home page's *configuration did not apply* banner has a *Retry* button

### 🐛 修复 / Fixes

- 托盘菜单的系统代理、TUN 勾选与代理模式不再停在旧状态（Windows 与 macOS 都有此问题）：开关、模式、内核状态、订阅或 Tailscale 状态变化时菜单都会刷新；Tailscale 子菜单在标签上显示连接状态 / The tray menu's system proxy and TUN checkmarks and the mode no longer stay as they were (on Windows and macOS alike): the menu follows the switches, the mode, the core, the profile and Tailscale; Tailscale's submenu shows its state in its label
- 订阅页随侧边栏展开 / 收起改变列数时，卡片平滑缩放到新列宽，不再闪一下跳变 / On the profiles page, cards now grow or shrink smoothly into their columns when the sidebar changes how many fit, instead of snapping
- macOS：侧边栏收起后红绿灯不再压在侧边栏边缘上 / macOS: the window buttons no longer hang over the edge of the collapsed sidebar

## 0.1.7-beta

同步可以选择不加密，由你决定。/ Sync can be set up without encryption, if you choose.

### ✨ 新增功能 / New Features

- 设置同步的第二步现在可以在「加密（推荐）」与「不加密」之间选：不加密的保险库只压缩不加密，之后每台设备加入都不需要密码；默认仍是加密 / Sync setup's second step now chooses between *Encrypt (recommended)* and *Don't encrypt*: an unencrypted vault only compresses its data, and every device joins it without a passphrase; encrypting remains the default
- 选「不加密」时会把代价说清楚：WebDAV 服务商或服务器管理员能读到你同步的订阅链接（含机场令牌）与节点密码，以后要改回加密，得在新的文件夹重新设置一次 / Choosing it spells out the cost: your WebDAV provider or the server's admin can read the subscription links you sync (provider tokens included) and your node passwords, and encrypting later means setting sync up again in a new folder
- 加密与否属于保险库本身，不属于这台设备：文件夹里已有同步数据时沿用它当初的选择，加入时不会被本机改成另一种，界面也只在该文件夹确实未加密时才免掉密码 / The choice belongs to the vault, not to this device: a folder that already holds data keeps what it was created with, joining cannot switch it from this computer, and the passphrase is skipped only when that folder really is unencrypted
- 同步页的安全区在未加密时显示「未加密」警告标记；没有密码可改，「修改密码」改为说明加密的保险库才可以在这里换密码 / The sync page's security section badges an unencrypted vault, and *Change passphrase* is replaced by a note that only an encrypted vault has a passphrase to change here

## 0.1.6-beta

修掉上一版动效里各闪一帧的两处。/ Fixes the two single-frame blinks the last version's motion had.

### 🐛 修复 / Fixes

- 代理组展开时不再空白一帧：组里的节点在收起状态下不算待在屏幕内，因此跳过绘制，展开开始的那一帧便什么也没有；现在整个动画期间都保持绘制 / A proxy group no longer opens blank for a frame: its nodes counted as off screen while it was closed, so they skipped drawing and the first frame showed nothing; they are now kept drawn while it moves
- 代理组收起结束时不再跳回满尺寸那一帧 / A group closing no longer springs back to full size for the frame before it goes
- 通知消失时不再闪一下：原先它先从画面里去掉、下一帧才放回来播放退场，其余通知会先跳一下才开始平滑补位；现在在同一次渲染里留下 / A toast that left no longer blinks: it was dropped from the screen and put back a frame later to play its way out, so the others jumped before sliding up; it is now kept in the same render
- 菜单关闭后不再留下一个多余的窗口失焦监听器 / The menu no longer leaves a window blur listener behind when it closes

## 0.1.5-beta

规则页重做，内核未运行时说明原因并给出下一步，修掉五个名不副实的行为，弹窗与列表改为一气呵成的动效。/ The rules page is rebuilt, pages say why the core is down and how to start it, five actions that did not match their names are fixed, and dialogs, toasts and lists now move in one motion.

### ✨ 新增功能 / New Features

- 规则页说明规则的生效方式（从上到下匹配，第一条命中的决定连接去向），页头「编辑规则」直接打开当前订阅的规则编辑器 / The rules page explains how rules take effect — matched top to bottom, the first that matches decides where a connection goes — and its header opens the current profile's rules editor
- 规则可临时停用，重载配置后自动恢复；停用了规则时显示提示条，数出条数并一键「全部恢复」/ A rule can be turned off until the configuration reloads, with a banner that counts them and turns them all back on at once
- 每条规则的 ⋯ 菜单：按配置文件写法复制规则、前往其策略组（在代理页展开并高亮该组）、或在此之前新建规则 / Every rule has a ⋯ menu to copy it as configurations write it, jump to its target group on the proxies page which opens and highlights it, or start a new rule before it
- 规则可按序号或命中次数排序，按「命中过」「从未命中」「已停用」筛选；内核未运行、配置没有规则、筛选无结果时都给出下一步 / Rules sort by hits and filter to those matched, never matched or turned off, and every empty state — core down, no rules, nothing matching — says what to do next
- 内核未运行时，代理、连接、规则、连通性、Tailscale 页与首页控制卡片都会说明原因，并提供「启动内核」按钮 / When the core is not running, the proxies, connections, rules, connectivity and Tailscale pages and the home control card say why and offer a *Start core* button
- 日志页新增「导出」，把当前显示的日志保存为文件 / The logs page exports the logs it currently shows to a file
- 代理页新增「隐藏不可用」，隐藏上次测速失败的节点，当前选中的节点始终保留 / The proxies page can hide nodes whose last test failed, always keeping the selected node

### ✨ 改进 / Improvements

- 名称改用配置文件与日常用语的写法：连接页的规则类型显示为 `DOMAIN-SUFFIX` 这类形式，代理组类型显示「手动选择」「自动测速」「故障转移」等，Tailscale 的状态、日志等级与查找进程的三种模式也不再是英文标识 / Names now read the way people use them: rule types on the connections page as configurations write them (DOMAIN-SUFFIX), group types as Manual, Fastest and Fallback, and the Tailscale state, log levels and find-process modes named rather than shown as identifiers
- 十余项没有说明的设置补上了说明 / Over a dozen settings that did not say what they do gained a description
- 订阅更新失败的原因点击即可展开全文，旁边有「重试」；删除正在使用的订阅时，提示将自动切换到列表中的下一个 / A failed subscription update expands to its full reason on a click, with a *Retry* button, and deleting the profile in use says another takes its place
- 连通性页的解锁结果注明是经由哪个节点测得，换了节点后旧结果标为「节点已更换」/ Unlock results say which node they went through, and a result taken through a node no longer in use is marked as stale
- 单个节点测速无法完成时显示真实原因，不再一律显示「超时」/ A node test that could not run says why instead of always showing a timeout
- 退出应用前会先确认，因为退出会停止代理并关闭系统代理与 TUN / Quitting asks first, as it stops the proxy and turns off the system proxy and TUN
- 弹窗与菜单关闭时播放反向的打开动画，期间保持关闭前的内容，不再直接消失；通知消失时先滑出并让出位置，其余通知平滑补位 / Dialogs and menus play their opening animation backwards as they close, still showing what they last showed, and a dismissed toast slides out and gives back its room so the others move up rather than jump
- 代理组展开收起改为一调动效：内容平滑长出与收回，箭头随之转动，中途可反向 / Proxy groups open and close in one motion: the nodes grow into view and shrink away, turning back midway, with the arrow turning along with them
- 设置行里随开关出现的分钟数、新建订阅的远程字段与同步向导的提示都改为平滑展开，弹窗高度随之平滑变化 / The minutes that appear beside a switch, the remote fields of a new profile and the notices of the sync setup expand smoothly, and the dialog's height changes with them
- 同步向导按前进或后退方向横向滑动，切换设置页标签时内容淡入上浮 / The sync wizard slides the way it is navigated, and a settings tab switched to fades in and up
- 订阅卡片拖拽排序后、编辑器里上移下移条目时，条目平滑滑到新位置，新增的卡片淡入；所有动画遵循系统「减少动态效果」设置 / Profiles dragged into a new order and items moved up or down in the editors glide to their place, new cards fade in, and every animation honors the system's reduce-motion setting
- 文案补齐全部 15 种语言 / The wording is complete in all 15 languages

### 🐛 修复 / Fixes

- 订阅更新间隔填 0 原本会停止自动更新，与「按机场建议」的说明相反；现在按机场最近一次给出的建议更新，没有建议时每天一次，编辑框也会显示当前实际生效的间隔 / An update interval of 0 stopped updating, unlike the hint that said it follows the provider; it now follows the suggestion from the last download, else once a day, and the dialog shows the interval actually in use
- 「后台时暂停图表」原本保存后没有任何作用；现在窗口在后台时图表保持最后一帧，回到窗口后补齐 / "Pause graphs in the background" was saved but read nowhere; graphs now hold their last picture while the window is in the background and catch up when you return
- 规则、节点与代理组编辑器在点取消、按 Esc 或切到「以 YAML 编辑」时会直接丢弃改动；现在会先询问是否放弃 / The rules, nodes and groups editor silently dropped unsaved changes on Cancel, Esc or "Edit as YAML"; it asks first now
- Esc 原本会穿透确认提示关掉底下的编辑器；现在只关闭最上层的弹窗 / Esc reached past a confirmation and closed the editor under it; it now closes only the dialog on top
- 端口设置把应用自己正在使用的 SOCKS、HTTP、redir 与 TProxy 端口误报为「已占用」/ The ports dialog wrongly called the app's own SOCKS, HTTP, redir and TProxy ports in use
- 连接详情的数据冻结在打开的那一刻，并对已关闭的连接仍显示「关闭连接」；现在随连接实时刷新，并标注已关闭 / Connection details froze when opened and offered to close a connection already closed; they now follow the connection and mark it closed
- 默认展开的代理组第一次点击没有反应 / The first click on a proxy group that was open by default did nothing

## 0.1.4-beta

修复编辑窗口闪烁，并让卡片随侧边栏平滑移动。/ Fixes flickering editors and lets cards glide as the sidebar folds.

### 🐛 修复 / Fixes

- 修复订阅菜单中的规则、节点、代理组、覆写与脚本编辑窗口不停闪烁、无法使用的问题：翻译函数每次渲染都会重建，编辑器读取内容的副作用因此陷入循环（1.5 秒内重复读取上百次）；现在按语言缓存，每个编辑器只读取一次 / Fixed the rule, proxy, group, override and script editors in the profile menu flickering and being unusable: the translation function was rebuilt on every render, so the effect that loads their content looped (hundreds of reloads in 1.5 seconds); it is now cached per language and each editor loads once
- 代理、订阅、连通性、规则与 Tailscale 页面的卡片在侧边栏伸缩导致列数变化时，从原位置平滑滑到新位置，下方内容同步移动，不再跳动 / Cards on the proxies, profiles, connectivity, rules and Tailscale pages now glide from their old position to the new one when the sidebar changes the column count, and the content below moves with them instead of jumping

## 0.1.3-beta

界面细节打磨。/ Interface polish.

### ✨ 改进 / Improvements

- 全局主按钮参照 Linear、Raycast 重排：实色底、顶部 1px 内高光与贴身投影，悬停加深、按下下沉；所有按钮按下时轻微缩小 / The primary button is redesigned after Linear and Raycast: a solid fill with a 1px inner highlight and a close shadow; hover darkens it, pressing sinks it, and every button shrinks slightly while pressed
- 侧边栏收起重做为一条动效：图标固定在同一竖线上只有宽度在动，文字淡出，流量数字原位交叉淡入为短格式，警告圆点平滑移到角落 / The sidebar collapse is now one motion: icons stay on a fixed vertical line so only the width animates, labels fade out, the traffic numbers cross-fade into their short form, and the warning dot glides to its corner
- 侧边栏悬停提示改为浮在页面一侧，不再被侧边栏裁剪 / Sidebar tooltips now float beside the page instead of being clipped by the sidebar
- 「同步与备份」未配置时的引导卡片改为朴素样式：去掉渐变光晕与卖点清单，换成图标、标题、一行说明与按钮 / The unconfigured sync card is plainer: the gradient glow and the checklist give way to an icon, a title, one line of text and the buttons

## 0.1.2-beta

界面动效与新连通性页。/ Motion across the app and a new connectivity page.

### ✨ 改进 / Improvements

- 解锁检测页升级为连通性页：出口 IP、国内外分流与流媒体、AI 服务逐项检测，配品牌图标、结果柱条与二维码 / The unlock page becomes a connectivity page: exit IP, domestic and proxy routing, streaming and AI services are checked item by item, with brand logos, result bars and a QR code
- 分段选择器与标签的选中滑块平滑移动，文字颜色同步淡入 / Segmented controls and tabs: the selection slides over smoothly while label colors cross-fade
- 页面切换淡入并轻微上移 / Switching pages fades the content in and up
- 首页主开关：开启时圆标弹跳并扩出波纹，关闭时波纹收回 / The home main switch bounces with an outward ripple when enabled and an inward one when disabled
- 每次测速结束后延迟数字亮一下（首页延迟卡、代理节点与连通性页）/ Delay numbers flash after every retest (the home latency card, proxy nodes and the connectivity page)
- 选中代理节点时卡片弹跳并扩出光环，仅对点选的节点播放 / Selecting a proxy node bounces the card with a halo, only for nodes you click
- 首页卡片仅在启动后首次进入时依次入场；骨架加载完成后内容淡入替换 / Home cards stagger in only on the first visit after launch; skeletons fade into their content
- 连通性结果柱条从底部长出 / Connectivity bars grow from the bottom
- 图标动效（如上传图标），遵循系统"减少动态效果"设置：开启时动效时长归零 / Animated icons (such as upload), honoring the system reduce-motion setting, which zeroes animation durations

## 0.1.1-beta

图标与侧边栏的打磨版本。/ A polish release for the compass icon and the sidebar.

### ✨ 改进 / Improvements

- 罗盘图标按几何结构整体重画：星芒、M、圆环与凸起全部为精确直线与平滑曲线，不再带有描摹原图时带入的噪点 / The compass icon is rebuilt from fitted geometry: every star ray, the M, the ring and the bumps are precise straight lines and smooth curves, with none of the noise that came from tracing the source image
- 收起侧边栏时流量以紧凑格式显示（最多 4 字符，如 512B、9.9K、1.0M），完整数值移到悬停提示 / With the sidebar collapsed, traffic shows in a compact format of at most four characters (512B, 9.9K, 1.0M), with the full value in the hover tooltip

### 🐛 修复 / Fixes

- 修复展开侧边栏时闪现横向滚动条的问题 / Fixed a horizontal scrollbar that flashed while the sidebar expanded

## 0.1.0-beta

MyGO-Clash 的首个公开测试版，基于 mihomo 内核与 MyGo 框架。测试版不会推送给已安装的应用自动更新，欢迎反馈问题。
The first public beta of MyGO-Clash, built on the mihomo core and the MyGo framework. Installed apps are not offered beta versions as updates.

### ✨ 新增功能 / New Features

- 内嵌 mihomo 1.19.32 内核，支持规则、全局、直连三种模式，配置仅在内存中传递 / Embedded mihomo 1.19.32 core with rule, global and direct modes; the configuration is passed in memory only
- 订阅与本地配置管理，支持 Merge / Script 扩展与可视化规则、代理组编辑器 / Subscription and local profile management with Merge / Script extensions and visual rule and proxy-group editors
- 代理节点延迟测试、连接管理、实时日志、流量监控与流媒体解锁检测 / Proxy delay tests, connection management, live logs, traffic monitoring and streaming-unlock checks
- 系统代理（含 PAC 与守护）、TUN 模式与特权服务 / System proxy (with PAC and a guard), TUN mode and a privileged helper service
- 内置 Tailscale 节点：浏览器、二维码或 Auth Key 登录，支持 Headscale，也可管理已安装的 Tailscale 应用 / A built-in Tailscale node: sign in by browser, QR code or auth key, Headscale supported; it can also drive an installed Tailscale app
- WebDAV 端到端加密同步配置与设置（Argon2id + XChaCha20-Poly1305，三路合并解决冲突）/ End-to-end encrypted WebDAV sync of profiles and settings (Argon2id + XChaCha20-Poly1305, three-way merge for conflicts)
- 配置静态加密存储（macOS 钥匙串 / Linux Secret Service / Windows DPAPI）/ Encryption at rest through the system keyring (macOS Keychain / Linux Secret Service / Windows DPAPI)
- 系统原生通知、托盘菜单、原生快捷面板、全局快捷键与轻量模式 / Native notifications, tray menu, a native quick panel, global shortcuts and lightweight mode
- 应用内自动更新（签名校验）/ In-app self-updates with signature verification
- 界面支持 15 种语言 / An interface in 15 languages

#### 🖥️ Windows

- 提供 x64 与 ARM64 的 NSIS 安装包 / NSIS installers for x64 and ARM64

#### 🍎 macOS

- 提供 Apple 芯片与 Intel 芯片分开的 DMG 安装包，最低支持 macOS 12 / Separate DMG installers for Apple silicon and Intel, requires macOS 12 or later

#### 🐧 Linux

- 提供 DEB、RPM、Arch 软件包与 AppImage，支持 x64 与 ARM64 / DEB, RPM and Arch packages plus AppImage, for x64 and ARM64

### ⚠️ 已知问题 / Known Issues

- 测试版尚未在全部平台实机验证 TUN、服务安装与系统代理切换，如遇问题请提交 Issue / TUN, service installation and the system-proxy switch are not yet verified on real hardware on every platform; please file an issue if anything breaks
- macOS 版本未经 Apple 公证，首次打开需在「系统设置 → 隐私与安全性」中允许 / The macOS build is not notarized; on first launch, allow it in System Settings → Privacy & Security

## 0.1.0

The first preview of MyGO-Clash.

- The mihomo core with rule, global and direct modes, the system proxy and TUN
- Subscriptions and local profiles, with merges and scripts
- A built-in Tailscale node
- End-to-end encrypted sync of profiles and settings through WebDAV
- Native system notifications, a tray menu, a quick panel and global shortcuts
- Updates of the app itself
- An interface in 15 languages

MyGO-Clash 的首个预览版：mihomo 内核与三种代理模式、系统代理与 TUN、订阅与配置扩展、内置 Tailscale、经 WebDAV 端到端加密同步、系统原生通知、托盘与快捷面板、应用自动更新，界面支持 15 种语言。

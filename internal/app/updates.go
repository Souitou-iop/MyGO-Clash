package app

// Updates of the app itself. mygo's updater plugin draws the window that
// offers a new version (it is not Sparkle, but works like it on every
// platform) and installs updates once their signature checks out. The app
// schedules the background checks itself, as often as the user chose; the
// plugin's own, once a day, stay off.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"golang.org/x/mod/semver"
)

// ReleasesURL is where every version can be downloaded, for installs that
// cannot update themselves.
const ReleasesURL = "https://github.com/Souitou-iop/MyGO-Clash/releases"

const releasesAPI = "https://api.github.com/repos/Souitou-iop/MyGO-Clash/releases"

const firstNativeRelease = "v1.0.0"

// ReleaseNote is one published GitHub release.
type ReleaseNote struct {
	Version     string
	Name        string
	Body        string
	URL         string
	PublishedAt time.Time
}

type githubRelease struct {
	TagName     string    `json:"tag_name"`
	Name        string    `json:"name"`
	Body        string    `json:"body"`
	HTMLURL     string    `json:"html_url"`
	Draft       bool      `json:"draft"`
	PublishedAt time.Time `json:"published_at"`
	CreatedAt   time.Time `json:"created_at"`
}

// ReleaseNotes fetches every published release from the native rewrite onward.
func (s UpdateService) ReleaseNotes(ctx context.Context) ([]ReleaseNote, error) {
	var notes []ReleaseNote
	for page := 1; ; page++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, releasesAPI+"?per_page=100&page="+strconv.Itoa(page), nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Accept", "application/vnd.github+json")
		req.Header.Set("User-Agent", "MyGO-Clash")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, err
		}
		if resp.StatusCode >= 300 {
			body, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
			resp.Body.Close()
			return nil, fmt.Errorf("GitHub releases: %s: %s", resp.Status, strings.TrimSpace(string(body)))
		}
		var raw []githubRelease
		err = json.NewDecoder(io.LimitReader(resp.Body, 16<<20)).Decode(&raw)
		resp.Body.Close()
		if err != nil {
			return nil, err
		}
		for _, r := range raw {
			if r.Draft || !releaseVersionAtLeast(r.TagName, firstNativeRelease) {
				continue
			}
			published := r.PublishedAt
			if published.IsZero() {
				published = r.CreatedAt
			}
			notes = append(notes, ReleaseNote{
				Version:     strings.TrimPrefix(r.TagName, "v"),
				Name:        strings.TrimSpace(r.Name),
				Body:        cleanReleaseBody(r.Body),
				URL:         r.HTMLURL,
				PublishedAt: published,
			})
		}
		if len(raw) < 100 {
			break
		}
	}
	sort.SliceStable(notes, func(i, j int) bool {
		return notes[i].PublishedAt.After(notes[j].PublishedAt)
	})
	return notes, nil
}

func releaseVersionAtLeast(tag, minimum string) bool {
	version := "v" + strings.TrimPrefix(strings.TrimSpace(tag), "v")
	return semver.IsValid(version) && semver.Compare(version, minimum) >= 0
}

func cleanReleaseBody(body string) string {
	lines := strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n")
	kept := make([]string, 0, len(lines))
	for _, line := range lines {
		head := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(head, "## 📥 下载地址"),
			strings.HasPrefix(head, "## Downloads"),
			strings.HasPrefix(head, "## ❓ 常见问题"),
			strings.HasPrefix(head, "## FAQ"):
			return trimRule(strings.Join(kept, "\n"))
		default:
			kept = append(kept, line)
		}
	}
	return trimRule(strings.Join(kept, "\n"))
}

// trimRule drops the rule that closes a release's notes above its
// downloads.
func trimRule(body string) string {
	body = strings.TrimSpace(body)
	for strings.HasSuffix(body, "---") {
		body = strings.TrimSpace(strings.TrimSuffix(body, "---"))
	}
	return body
}

// releaseNotesIn keeps the half of each line of body in the interface's
// language: the notes say everything twice, Chinese first, then " / " and
// English. Lines that are not split that way stay whole.
func releaseNotesIn(body string, chinese bool) string {
	lines := strings.Split(body, "\n")
	for i, line := range lines {
		zh, en, ok := splitBilingual(line)
		if !ok {
			continue
		}
		if chinese {
			lines[i] = zh
		} else {
			lines[i] = markdownPrefix(line) + en
		}
	}
	for i, line := range lines {
		if strings.HasPrefix(line, "#") {
			lines[i] = plainHeading(line)
		}
	}
	return strings.Join(lines, "\n")
}

// plainHeading drops the emoji a heading starts with: the headings show as
// quiet labels.
func plainHeading(line string) string {
	prefix := markdownPrefix(line)
	text := strings.TrimLeftFunc(line[len(prefix):], func(r rune) bool {
		return unicode.IsSpace(r) || unicode.Is(unicode.So, r) || unicode.Is(unicode.Sk, r) || unicode.Is(unicode.Mn, r) || r == 0xFE0F || r == 0x200D
	})
	if text == "" {
		return line
	}
	return prefix + text
}

// splitBilingual splits a line at the first "/ " with Chinese before it
// and none after, keeping the Markdown of the line's start on the Chinese
// half.
func splitBilingual(line string) (zh, en string, ok bool) {
	for i := 0; ; {
		j := strings.Index(line[i:], "/ ")
		if j < 0 {
			return "", "", false
		}
		at := i + j
		left, right := line[:at], line[at+2:]
		if containsHan(left) && !containsHan(right) && strings.TrimSpace(right) != "" {
			return strings.TrimRight(left, " "), strings.TrimSpace(right), true
		}
		i = at + 2
	}
}

// markdownPrefix is the heading or list marker a line starts with.
func markdownPrefix(line string) string {
	t := strings.TrimLeft(line, " ")
	indent := line[:len(line)-len(t)]
	switch {
	case strings.HasPrefix(t, "#"):
		n := len(t) - len(strings.TrimLeft(t, "#"))
		return indent + strings.Repeat("#", n) + " "
	case strings.HasPrefix(t, "- "), strings.HasPrefix(t, "* "):
		return indent + t[:2]
	}
	return indent
}

func containsHan(s string) bool {
	return strings.IndexFunc(s, func(r rune) bool { return unicode.Is(unicode.Han, r) }) >= 0
}

// updateIntervals are the times between background checks, by the names
// of config.Updates.Interval.
var updateIntervals = map[string]time.Duration{
	"hourly":  time.Hour,
	"daily":   24 * time.Hour,
	"weekly":  7 * 24 * time.Hour,
	"monthly": 30 * 24 * time.Hour,
}

// firstCheckWait is the least time before a background check, so that
// launching the app is not slowed by one.
const firstCheckWait = 20 * time.Second

// UpdateState tells the page about updates of the app.
type UpdateState struct {
	// Supported is whether this install updates itself. When it does not,
	// Reason says why: "dev" for development builds, "package" for apps
	// that a package manager or an AppImage holds.
	Supported bool   `json:"supported"`
	Reason    string `json:"reason,omitempty"`
	// AutomaticDownloads installs updates found in the background without
	// asking.
	AutomaticDownloads bool `json:"automaticDownloads"`
	// LastCheck is when the app last checked successfully, in Unix
	// milliseconds; 0 for never.
	LastCheck int64 `json:"lastCheck"`
	// Checking is set during a background check.
	Checking bool `json:"checking"`
	// Ready is the version installed in the background, which runs when
	// the app restarts.
	Ready string `json:"ready,omitempty"`
}

// UpdateEvent tells pages that UpdateState changed.
var UpdateEvent = mygo.NewEvent[UpdateState]("update")

// useUpdater installs the updater plugin, before the app runs: its window
// speaks the language of the interface at launch.
func useUpdater() {
	mygo.Use(updater.New(updater.Options{
		Language:               updaterLanguage(matchLanguage(launchLanguage())),
		Strings:                updaterStrings,
		DisableAutomaticChecks: true, // the app schedules them
	}))
}

// updateChecker checks for updates in the background, as the settings say.
type updateChecker struct {
	a    *App
	file string // keeps the time of the last check

	mu       sync.Mutex
	timer    *time.Timer
	last     time.Time // the last check that worked
	failed   time.Time // the last that failed, since
	checking bool
	ready    string
	backedUp string // the version whose update a backup has been taken for
}

func newUpdateChecker(a *App) *updateChecker {
	c := &updateChecker{a: a, file: filepath.Join(a.dirs.Data, "update-check.json")}
	var saved struct {
		LastCheck time.Time `json:"lastCheck"`
		BackedUp  string    `json:"backedUp,omitempty"`
	}
	if b, err := os.ReadFile(c.file); err == nil && json.Unmarshal(b, &saved) == nil {
		c.last = saved.LastCheck
		c.backedUp = saved.BackedUp
	}
	if updater.AutomaticChecks() {
		updater.SetAutomaticChecks(false) // this schedule instead
	}
	updater.OnChange(c.changed)
	c.backupForUpdate()
	// Timers stop while the computer sleeps: see what is due on waking.
	mygo.Power.OnResume(func() { go c.schedule() })
	c.schedule()
	return c
}

// backupForUpdate takes the settings backup of an update that is in place
// and not backed up yet: the restart that applies it should not be able to
// lose the profiles and settings to a bad upgrade. One backup per version.
func (c *updateChecker) backupForUpdate() {
	v := updater.AvailableVersion()
	if v == "" {
		return
	}
	c.mu.Lock()
	if c.backedUp == v {
		c.mu.Unlock()
		return
	}
	c.backedUp = v
	c.save()
	c.mu.Unlock()
	name, err := c.a.createLocalBackup()
	if err != nil {
		log.Printf("the backup before the update to %s failed: %v", v, err)
		return
	}
	log.Printf("backup before the update to %s: %s", v, name)
}

func (c *updateChecker) state() UpdateState {
	st := UpdateState{Supported: mygo.Updater.Enabled(), AutomaticDownloads: updater.AutomaticDownloads()}
	switch {
	case st.Supported:
	case mygo.IsDev():
		st.Reason = "dev"
	default:
		st.Reason = "package"
	}
	c.mu.Lock()
	last := c.last
	st.Checking, st.Ready = c.checking, c.ready
	c.mu.Unlock()
	if t := updater.LastCheck(); t.After(last) {
		last = t // a check the user asked for
	}
	if !last.IsZero() {
		st.LastCheck = last.UnixMilli()
	}
	return st
}

// changed tells the pages about the state.
func (c *updateChecker) changed() {
	c.backupForUpdate()
	st := c.state()
	_ = UpdateEvent.Broadcast(st)
	if win := c.a.main.window(); win != nil {
		win.Update(func() { c.a.main.setUpd(&st) })
	}
}

// schedule arms the timer of the next background check: an interval after
// the last one that worked, at most an hour after one that failed.
func (c *updateChecker) schedule() {
	st := c.a.settings.Get().Updates
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.timer != nil {
		c.timer.Stop()
		c.timer = nil
	}
	if !st.AutoCheck || c.ready != "" || !mygo.Updater.Enabled() {
		return
	}
	now := time.Now()
	if c.last.After(now) { // the clock went back
		c.last = now
	}
	interval := updateIntervals[st.Interval]
	due := c.last.Add(interval)
	if retry := c.failed.Add(min(interval, time.Hour)); !c.failed.IsZero() && retry.After(due) {
		due = retry
	}
	c.timer = time.AfterFunc(max(due.Sub(now), firstCheckWait), c.check)
}

// check looks for a new version. Unless the user skipped it, the update
// window offers it; with automatic downloads, it is installed without
// asking and runs at the next launch.
func (c *updateChecker) check() {
	c.mu.Lock()
	if c.checking {
		c.mu.Unlock()
		return
	}
	c.checking = true
	c.mu.Unlock()
	c.changed()

	ctx, cancel := context.WithTimeout(c.a.ctx, 15*time.Minute)
	defer cancel()
	up, err := mygo.Updater.Check(ctx)
	ready := ""
	switch {
	case err != nil:
		log.Printf("checking for updates: %v", err)
	case up == nil, up.Version == skippedVersion():
	case updater.AutomaticDownloads():
		if err := up.Install(ctx, nil); err != nil {
			log.Printf("installing version %s: %v", up.Version, err)
			updater.CheckForUpdates() // the window offers it again, and says what fails
		} else {
			ready = up.Version
		}
	default:
		updater.CheckForUpdates()
	}

	c.mu.Lock()
	c.checking = false
	if err != nil {
		c.failed = time.Now()
	} else {
		c.failed, c.last = time.Time{}, time.Now()
		c.save()
	}
	if ready != "" {
		c.ready = ready
	}
	c.mu.Unlock()
	if ready != "" {
		c.a.notify(Notice{Level: "success", Message: fmt.Sprintf(tr(c.a, "updateReady"), ready), Action: "relaunch", Page: "settings/advanced", Important: true})
	}
	c.changed()
	c.schedule()
}

// save keeps the time of the last check, and the version backed up.
// c.mu is held.
func (c *updateChecker) save() {
	b, _ := json.Marshal(map[string]any{"lastCheck": c.last, "backedUp": c.backedUp})
	if err := os.WriteFile(c.file, b, 0o600); err != nil {
		log.Printf("update check: %v", err)
	}
}

// skippedVersion is the version the user skipped in the update window,
// which the plugin keeps in updater.json among the user's data.
func skippedVersion() string {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return ""
	}
	var st struct {
		SkippedVersion string `json:"skippedVersion"`
	}
	b, err := os.ReadFile(filepath.Join(dir, "updater.json"))
	if err != nil || json.Unmarshal(b, &st) != nil {
		return ""
	}
	return st.SkippedVersion
}

// launchLanguage is the language setting, read before the settings are
// open, or the system's.
func launchLanguage() string {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err == nil {
		var st struct {
			Language string `json:"language"`
		}
		b, err := os.ReadFile(filepath.Join(dir, "settings.json"))
		if err == nil && json.Unmarshal(b, &st) == nil && st.Language != "" {
			return st.Language
		}
	}
	return mygo.App.Locale()
}

// updaterLanguage turns a language of the interface into the plugin's tag.
func updaterLanguage(l string) string {
	switch l {
	case "zh-CN":
		return "zh-Hans"
	case "zh-TW":
		return "zh-Hant"
	}
	return l
}

// UpdateService checks for updates of the app.
type UpdateService struct{ a *App }

// State returns the state of updates.
func (s UpdateService) State(ctx context.Context) (UpdateState, error) {
	if err := s.a.waitReady(ctx); err != nil {
		return UpdateState{}, err
	}
	return s.a.updates.state(), nil
}

// Check checks for an update now, in the update window, which also says
// when the app is up to date or why it cannot update itself.
func (s UpdateService) Check() { updater.CheckForUpdates() }

// SetAutomaticDownloads installs updates found in the background without
// asking, or not.
func (s UpdateService) SetAutomaticDownloads(on bool) error {
	if !mygo.Updater.Enabled() {
		return errors.New("this install does not update itself")
	}
	updater.SetAutomaticDownloads(on)
	return nil
}

// ReleasesURL returns the page to download versions from.
func (s UpdateService) ReleasesURL() string { return ReleasesURL }

package app

import (
	"bytes"
	"context"
	"errors"
	"image/png"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mygo-clash/mygo-clash/internal/art"
	"github.com/mygo-clash/mygo-clash/internal/config"
	"github.com/mygo-clash/mygo-clash/internal/coreapi"
	"github.com/mygo-clash/mygo-clash/internal/coremgr"
	"github.com/mygo-clash/mygo-clash/internal/paths"
	"github.com/mygo-clash/mygo-clash/internal/sysproxy"
)

func waitUntil(t *testing.T, timeout time.Duration, cond func() bool, desc string) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", desc)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestTrayExpectHoldsDuringInFlightApply(t *testing.T) {
	a := &App{}
	var painted [][]byte
	var mu sync.Mutex
	tr := &trayUI{
		a:       a,
		variant: art.Off,
		setIcon: func(png []byte, _ bool) error {
			mu.Lock()
			painted = append(painted, png)
			mu.Unlock()
			return nil
		},
	}
	defer tr.waitPaint()

	offPNG := art.Tray(trayPx(), art.Off, template)
	sysPNG := art.Tray(trayPx(), art.SystemProxy, template)
	tunPNG := art.Tray(trayPx(), art.Tun, template)

	// Simulate clicking system proxy ON while sysproxy.Set is still in flight.
	a.sysApplying.Add(1)
	tr.expectSwitch(true, false)
	waitUntil(t, time.Second, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(painted) == 1
	}, "initial expected icon paint")

	// Stale AppState (SystemProxy=false) refreshes mid-apply must not revert it.
	tr.refresh()
	tr.refresh()
	time.Sleep(30 * time.Millisecond)
	mu.Lock()
	if len(painted) != 1 || !bytes.Equal(painted[0], sysPNG) {
		t.Fatalf("unexpected paints during in-flight sys apply: count=%d matchesSys=%v", len(painted), len(painted) > 0 && bytes.Equal(painted[0], sysPNG))
	}
	mu.Unlock()

	// If apply failed and sysApplying returns to 0 with AppState.SystemProxy=false,
	// refresh corrects the tray back to Off.
	a.sysApplying.Add(-1)
	tr.refresh()
	waitUntil(t, time.Second, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(painted) == 2
	}, "revert paint after failed apply")
	mu.Lock()
	if !bytes.Equal(painted[1], offPNG) {
		t.Fatalf("expected revert to Off icon after failed apply")
	}
	mu.Unlock()

	// Core restart for TUN holds art.Tun while tunApplying > 0 even though Core
	// momentarily reports StatusStopped and AppState.Tun=false.
	a.tunApplying.Add(1)
	tr.expectSwitch(false, true)
	waitUntil(t, time.Second, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(painted) == 3
	}, "expected TUN paint")
	tr.refresh()
	time.Sleep(30 * time.Millisecond)
	mu.Lock()
	if len(painted) != 3 || !bytes.Equal(painted[2], tunPNG) {
		t.Fatalf("TUN icon flickered during restart: count=%d", len(painted))
	}
	mu.Unlock()

	a.updateState(func(s *AppState) {
		s.Core.Status = coremgr.StatusRunning
		s.Tun = true
	})
	a.tunApplying.Add(-1)
	tr.refresh()
	time.Sleep(30 * time.Millisecond)
	mu.Lock()
	if len(painted) != 3 {
		t.Fatalf("unexpected redundant repaint after TUN became active: count=%d", len(painted))
	}
	mu.Unlock()
}

func TestTrayPaintCoalescesAndSerializes(t *testing.T) {
	a := &App{}
	var active atomic.Int32
	var overlap atomic.Bool
	var mu sync.Mutex
	var painted [][]byte
	entered := make(chan struct{}, 1)
	release := make(chan struct{})

	tr := &trayUI{
		a:       a,
		variant: art.Off,
		setIcon: func(png []byte, _ bool) error {
			if active.Add(1) > 1 {
				overlap.Store(true)
			}
			defer active.Add(-1)
			select {
			case entered <- struct{}{}:
			default:
			}
			<-release
			mu.Lock()
			painted = append(painted, png)
			mu.Unlock()
			return nil
		},
	}
	defer tr.waitPaint()

	// First transition starts painting and blocks in setIcon.
	tr.expectSwitch(true, false)
	<-entered
	// Rapid toggles while painting is busy must coalesce cleanly and end on Off.
	tr.expectSwitch(false, true)
	tr.expectSwitch(false, false)
	close(release)

	offPNG := art.Tray(trayPx(), art.Off, template)
	waitUntil(t, time.Second, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(painted) >= 2 && bytes.Equal(painted[len(painted)-1], offPNG)
	}, "coalesced final Off paint")
	if overlap.Load() {
		t.Fatalf("setIcon was called concurrently")
	}
	mu.Lock()
	if len(painted) != 2 {
		t.Fatalf("expected intermediate state to coalesce to 2 paints, got %d", len(painted))
	}
	mu.Unlock()
}

func TestTraySpeedNoZeroFlashOnStartup(t *testing.T) {
	a := &App{}
	st, err := config.Load(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = st.Update(func(s *config.Settings) {
		s.SystemProxy.Enabled = true
	})
	if err != nil {
		t.Fatal(err)
	}
	a.settings = st
	a.traffic = newHub(func(ctx context.Context, emit func(coreapi.Traffic)) error {
		<-ctx.Done()
		return ctx.Err()
	})

	var nowNs atomic.Int64
	t0 := time.Unix(1_700_000_000, 0)
	nowNs.Store(t0.UnixNano())

	var readCount atomic.Int32
	var mu sync.Mutex
	var painted [][]byte

	tr := &trayUI{
		a:            a,
		variant:      art.Off,
		osName:       "darwin",
		primeDelay:   25 * time.Millisecond,
		samplePeriod: 500 * time.Millisecond,
		nowFn:        func() time.Time { return time.Unix(0, nowNs.Load()) },
		countersFn: func() (map[string]ifBytes, error) {
			n := readCount.Add(1)
			if n == 1 {
				return map[string]ifBytes{"en0": {in: 1000, out: 500}}, nil
			}
			// 0.25s elapsed: +75,000 in (300 KB/s down), +25,000 out (100 KB/s up)
			nowNs.Store(t0.Add(250 * time.Millisecond).UnixNano())
			return map[string]ifBytes{"en0": {in: 1000 + 75_000, out: 500 + 25_000}}, nil
		},
		setIcon: func(png []byte, _ bool) error {
			mu.Lock()
			painted = append(painted, png)
			mu.Unlock()
			return nil
		},
	}

	wantZero := speedIcon(art.Tray(trayPx(), art.Off, template), 0, 0, true)
	wantReal := speedIcon(art.Tray(trayPx(), art.Off, template), 100_000, 300_000, true)

	tr.speed(true)
	defer func() {
		tr.speed(false)
		tr.waitPaint()
	}()

	waitUntil(t, time.Second, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(painted) >= 1
	}, "initial primed speed paint")

	mu.Lock()
	defer mu.Unlock()
	if bytes.Equal(painted[0], wantZero) {
		t.Fatalf("startup painted 0 B/s before first real rate sample")
	}
	if !bytes.Equal(painted[0], wantReal) {
		t.Fatalf("expected first speed paint to match 100 KB/s up / 300 KB/s down")
	}
}

func TestTraySpeedSmoothToggleTransition(t *testing.T) {
	a := &App{}
	now := time.Unix(1_700_000_000, 0)
	tr := &trayUI{
		a:           a,
		variant:     art.Off,
		osName:      "darwin",
		speedOn:     true,
		speedPrimed: true,
		nowFn:       func() time.Time { return now },
	}
	tr.sys.up, tr.sys.down = 50_000, 250_000

	// Even if settings say SystemProxy=true before core & sysproxy finish,
	// takeover stays false until Core is running and AppState.SystemProxy=true.
	a.state = AppState{Core: coremgr.State{Status: coremgr.StatusRunning}, SystemProxy: false}
	tr.core, tr.coreAt = coreapi.Traffic{Up: 0, Down: 0}, now
	tr.refreshSpeed()
	if tr.up != 50_000 || tr.down != 250_000 {
		t.Fatalf("expected sys rate before OS proxy becomes active, got %d/%d", tr.up, tr.down)
	}

	// Proxy becomes active while core /traffic still reports 0 during migration.
	a.state = AppState{Core: coremgr.State{Status: coremgr.StatusRunning}, SystemProxy: true}
	now = now.Add(time.Second)
	tr.core, tr.coreAt = coreapi.Traffic{Up: 0, Down: 0}, now
	tr.refreshSpeed()
	if tr.up != 50_000 || tr.down != 250_000 {
		t.Fatalf("expected interface rate hold right after toggle ON, got %d/%d", tr.up, tr.down)
	}

	// Core starts carrying real traffic -> switches immediately to core rate.
	now = now.Add(time.Second)
	tr.core, tr.coreAt = coreapi.Traffic{Up: 80_000, Down: 400_000}, now
	tr.coreLive = true
	tr.coreNonZero, tr.coreNonZeroAt = tr.core, now
	tr.refreshSpeed()
	if tr.up != 80_000 || tr.down != 400_000 {
		t.Fatalf("expected core rate once flowing, got %d/%d", tr.up, tr.down)
	}

	// After core was live, if core legitimately drops to idle (0, 0), show 0 B/s.
	now = now.Add(time.Second)
	tr.core, tr.coreAt = coreapi.Traffic{Up: 0, Down: 0}, now
	tr.sys.up, tr.sys.down = 0, 0
	tr.refreshSpeed()
	if tr.up != 0 || tr.down != 0 {
		t.Fatalf("expected 0 when core went idle, got %d/%d", tr.up, tr.down)
	}

	// Restore active core flow, then toggle proxy OFF while sys is briefly 0.
	now = now.Add(time.Second)
	tr.core, tr.coreAt = coreapi.Traffic{Up: 90_000, Down: 450_000}, now
	tr.coreNonZero, tr.coreNonZeroAt = tr.core, now
	tr.refreshSpeed()

	now = now.Add(500 * time.Millisecond)
	a.state.SystemProxy = false
	tr.sys.up, tr.sys.down = 0, 0
	tr.refreshSpeed()
	if tr.up != 90_000 || tr.down != 450_000 {
		t.Fatalf("expected brief hold instead of 0 flash on toggle OFF, got %d/%d", tr.up, tr.down)
	}

	// Once sys sample recovers, switch cleanly back to sys rate.
	now = now.Add(500 * time.Millisecond)
	tr.sys.up, tr.sys.down = 70_000, 350_000
	tr.refreshSpeed()
	if tr.up != 70_000 || tr.down != 350_000 {
		t.Fatalf("expected sys rate once interface counters recover, got %d/%d", tr.up, tr.down)
	}
}

func TestApplySystemProxySerializesAndConverges(t *testing.T) {
	store, err := config.Load(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	var active atomic.Int32
	var overlap atomic.Bool
	var calls []bool
	var mu sync.Mutex
	firstStarted := make(chan struct{})
	firstRelease := make(chan struct{})
	var firstOnce sync.Once

	a := &App{
		settings: store,
		setSysProxy: func(p sysproxy.Proxy) error {
			if active.Add(1) > 1 {
				overlap.Store(true)
			}
			defer active.Add(-1)
			mu.Lock()
			calls = append(calls, p.Enabled)
			mu.Unlock()
			firstOnce.Do(func() {
				close(firstStarted)
				<-firstRelease
			})
			return nil
		},
	}

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		_, _, _ = store.Update(func(s *config.Settings) { s.SystemProxy.Enabled = true })
		_ = a.applySystemProxy(store.Get())
	}()

	<-firstStarted
	// While first networksetup is running, flip OFF then ON quickly.
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, _, _ = store.Update(func(s *config.Settings) { s.SystemProxy.Enabled = false })
		_ = a.applySystemProxy(store.Get())
	}()
	time.Sleep(15 * time.Millisecond)
	go func() {
		defer wg.Done()
		_, _, _ = store.Update(func(s *config.Settings) { s.SystemProxy.Enabled = true })
		_ = a.applySystemProxy(store.Get())
	}()

	time.Sleep(15 * time.Millisecond)
	close(firstRelease)
	wg.Wait()

	if overlap.Load() {
		t.Fatalf("applySystemProxy ran concurrently")
	}
	if !a.snapshot().SystemProxy {
		t.Fatalf("expected final AppState.SystemProxy=true")
	}
	mu.Lock()
	defer mu.Unlock()
	if len(calls) != 1 || !calls[0] {
		t.Fatalf("expected coalesced calls [true], got %v", calls)
	}
}

func TestPanelSwitchQueueCoalescesInOrder(t *testing.T) {
	var sw panelSwitch
	var started, finished atomic.Int32
	var applied []bool
	var mu sync.Mutex
	firstRunning := make(chan struct{})
	releaseFirst := make(chan struct{})
	done := make(chan struct{})
	var once sync.Once

	apply := func(on bool) {
		mu.Lock()
		applied = append(applied, on)
		mu.Unlock()
		once.Do(func() {
			close(firstRunning)
			<-releaseFirst
		})
	}

	sw.trigger(true, func() { started.Add(1) }, apply, func() {
		finished.Add(1)
		close(done)
	})
	<-firstRunning
	if !sw.busy() {
		t.Fatalf("expected panelSwitch to report busy while worker is running")
	}
	// Click OFF then ON while first apply is still running; intermediate OFF is coalesced.
	sw.trigger(false, func() { started.Add(1) }, apply, nil)
	sw.trigger(true, func() { started.Add(1) }, apply, nil)
	close(releaseFirst)

	<-done
	if sw.busy() {
		t.Fatalf("expected panelSwitch not busy after draining")
	}
	if started.Load() != 1 || finished.Load() != 1 {
		t.Fatalf("expected onStart/onFinish once, got start=%d finish=%d", started.Load(), finished.Load())
	}
	mu.Lock()
	defer mu.Unlock()
	if len(applied) != 2 || !applied[0] || !applied[1] {
		t.Fatalf("expected [true true], got %v", applied)
	}
}

func TestSetSystemProxyRetriesAfterError(t *testing.T) {
	store, err := config.Load(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = store.Update(func(s *config.Settings) {
		s.Language = "en"
		s.Notifications = false
	})
	if err != nil {
		t.Fatal(err)
	}

	var calls atomic.Int32
	a := &App{
		dirs:     paths.Dirs{Data: t.TempDir()},
		settings: store,
		syncer:   &syncer{},
		setSysProxy: func(p sysproxy.Proxy) error {
			if calls.Add(1) == 1 {
				return errors.New("networksetup failed")
			}
			return nil
		},
	}

	// First attempt fails: settings save true, AppState records SystemProxy=false and error.
	a.setSystemProxy("quick panel", true)
	st := a.snapshot()
	if st.SystemProxy || st.SystemProxyError == "" {
		t.Fatalf("expected failed AppState after error, got %+v", st)
	}

	// Retrying with on=true re-runs applySystemProxy and clears the error.
	a.setSystemProxy("quick panel", true)
	st = a.snapshot()
	if !st.SystemProxy || st.SystemProxyError != "" {
		t.Fatalf("expected SystemProxy=true and cleared error after retry, got %+v", st)
	}
	if calls.Load() != 2 {
		t.Fatalf("expected 2 setSysProxy attempts, got %d", calls.Load())
	}
}

func TestTraySpeedDisabledOutsideDarwin(t *testing.T) {
	for _, goos := range []string{"windows", "linux"} {
		t.Run(goos, func(t *testing.T) {
			a := &App{}
			a.traffic = newHub(func(ctx context.Context, emit func(coreapi.Traffic)) error {
				<-ctx.Done()
				return ctx.Err()
			})

			var mu sync.Mutex
			var painted [][]byte
			tr := &trayUI{
				a:            a,
				variant:      art.Off,
				osName:       goos,
				primeDelay:   10 * time.Millisecond,
				samplePeriod: 50 * time.Millisecond,
				countersFn: func() (map[string]ifBytes, error) {
					return map[string]ifBytes{"eth0": {in: 2048, out: 1024}}, nil
				},
				setIcon: func(b []byte, _ bool) error {
					mu.Lock()
					painted = append(painted, b)
					mu.Unlock()
					return nil
				},
			}
			defer tr.waitPaint()

			// Even with Tray.ShowSpeed=true synced from macOS and a non-nil setIcon,
			// non-darwin must never activate tray speed or paint wide speedIcon PNGs.
			tr.speed(true)
			time.Sleep(30 * time.Millisecond)
			tr.mu.Lock()
			speedOn, speedStop := tr.speedOn, tr.speedStop
			tr.mu.Unlock()
			if speedOn || speedStop != nil {
				t.Fatalf("%s activated tray speed despite non-darwin guard", goos)
			}

			tr.expectSwitch(true, false)
			waitUntil(t, time.Second, func() bool {
				mu.Lock()
				defer mu.Unlock()
				return len(painted) == 1
			}, "square icon paint")

			wantSys := art.Tray(trayPx(), art.SystemProxy, template)
			mu.Lock()
			got := painted[0]
			mu.Unlock()
			if !bytes.Equal(got, wantSys) {
				t.Fatalf("%s painted unexpected icon bytes (len=%d, want=%d)", goos, len(got), len(wantSys))
			}
			cfg, err := png.DecodeConfig(bytes.NewReader(got))
			if err != nil {
				t.Fatal(err)
			}
			if cfg.Width != cfg.Height {
				t.Fatalf("%s painted non-square tray icon %dx%d", goos, cfg.Width, cfg.Height)
			}

			// Even if speed state were set directly, paintLoop must still skip speedIcon.
			tr.mu.Lock()
			tr.speedOn, tr.speedPrimed = true, true
			tr.up, tr.down = 100_000, 300_000
			tr.mu.Unlock()
			tr.refreshSpeed()
			tr.expectSwitch(false, true)
			waitUntil(t, time.Second, func() bool {
				mu.Lock()
				defer mu.Unlock()
				return len(painted) == 2
			}, "square TUN icon paint")
			wantTun := art.Tray(trayPx(), art.Tun, template)
			mu.Lock()
			gotTun := painted[1]
			mu.Unlock()
			if !bytes.Equal(gotTun, wantTun) {
				t.Fatalf("%s composited speedIcon onto TUN icon", goos)
			}
		})
	}
}

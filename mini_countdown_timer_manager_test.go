package mini_countdown_timer_manager

import (
	"errors"
	"testing"
	"time"
)

// fakeClock is a deterministic clock the tests advance by hand.
type fakeClock struct {
	now time.Time
}

func (c *fakeClock) Now() time.Time { return c.now }

func (c *fakeClock) Advance(d time.Duration) { c.now = c.now.Add(d) }

func newTestManager() (*Manager, *fakeClock) {
	c := &fakeClock{now: time.Unix(1_700_000_000, 0)}
	return New(c.Now), c
}

func TestAddAndLen(t *testing.T) {
	m, _ := newTestManager()
	if m.Len() != 0 {
		t.Fatalf("new manager Len = %d, want 0", m.Len())
	}
	if err := m.Add("a", time.Minute); err != nil {
		t.Fatalf("Add returned %v", err)
	}
	if err := m.Add("b", 2*time.Minute); err != nil {
		t.Fatalf("Add returned %v", err)
	}
	if m.Len() != 2 {
		t.Fatalf("Len = %d, want 2", m.Len())
	}
}

func TestAddDuplicate(t *testing.T) {
	m, _ := newTestManager()
	if err := m.Add("a", time.Minute); err != nil {
		t.Fatalf("first Add returned %v", err)
	}
	if err := m.Add("a", time.Hour); !errors.Is(err, ErrDuplicateTimer) {
		t.Fatalf("second Add err = %v, want ErrDuplicateTimer", err)
	}
	// The original duration must be preserved.
	r, err := m.Remaining("a")
	if err != nil {
		t.Fatalf("Remaining returned %v", err)
	}
	if r != time.Minute {
		t.Fatalf("Remaining = %v, want %v", r, time.Minute)
	}
}

func TestRemainingUnknownTimer(t *testing.T) {
	m, _ := newTestManager()
	if _, err := m.Remaining("nope"); !errors.Is(err, ErrUnknownTimer) {
		t.Fatalf("err = %v, want ErrUnknownTimer", err)
	}
}

func TestRemainingBeforeStart(t *testing.T) {
	m, _ := newTestManager()
	if err := m.Add("a", 90*time.Second); err != nil {
		t.Fatalf("Add returned %v", err)
	}
	if m.Started() {
		t.Fatal("fresh manager reports Started")
	}
	// Before Start, no time has elapsed, so Remaining is the full duration.
	r, err := m.Remaining("a")
	if err != nil {
		t.Fatalf("Remaining returned %v", err)
	}
	if r != 90*time.Second {
		t.Fatalf("Remaining = %v, want %v", r, 90*time.Second)
	}
}

func TestRemainingAfterStart(t *testing.T) {
	m, c := newTestManager()
	if err := m.Add("a", time.Minute); err != nil {
		t.Fatalf("Add returned %v", err)
	}
	m.Start()
	if !m.Started() {
		t.Fatal("Started = false after Start")
	}
	c.Advance(20 * time.Second)
	r, err := m.Remaining("a")
	if err != nil {
		t.Fatalf("Remaining returned %v", err)
	}
	if r != 40*time.Second {
		t.Fatalf("Remaining = %v, want %v", r, 40*time.Second)
	}
}

func TestRemainingExpiredIsNegative(t *testing.T) {
	m, c := newTestManager()
	if err := m.Add("a", 10*time.Second); err != nil {
		t.Fatalf("Add returned %v", err)
	}
	m.Start()
	c.Advance(25 * time.Second)
	r, err := m.Remaining("a")
	if err != nil {
		t.Fatalf("Remaining returned %v", err)
	}
	if r != -15*time.Second {
		t.Fatalf("Remaining = %v, want %v", r, -15*time.Second)
	}
}

func TestStartIsIdempotent(t *testing.T) {
	m, c := newTestManager()
	if err := m.Add("a", time.Minute); err != nil {
		t.Fatalf("Add returned %v", err)
	}
	m.Start()
	c.Advance(30 * time.Second)
	// A second Start must not move the shared reference point.
	m.Start()
	r, err := m.Remaining("a")
	if err != nil {
		t.Fatalf("Remaining returned %v", err)
	}
	if r != 30*time.Second {
		t.Fatalf("Remaining = %v, want %v", r, 30*time.Second)
	}
}

func TestNonPositiveDurationExpiresImmediately(t *testing.T) {
	m, _ := newTestManager()
	if err := m.Add("zero", 0); err != nil {
		t.Fatalf("Add returned %v", err)
	}
	if err := m.Add("neg", -time.Second); err != nil {
		t.Fatalf("Add returned %v", err)
	}
	m.Start()

	expired, err := m.Expired("zero")
	if err != nil {
		t.Fatalf("Expired returned %v", err)
	}
	if !expired {
		t.Fatal("zero-duration timer not expired at start")
	}
	expired, err = m.Expired("neg")
	if err != nil {
		t.Fatalf("Expired returned %v", err)
	}
	if !expired {
		t.Fatal("negative-duration timer not expired at start")
	}
}

func TestExpiredBoundary(t *testing.T) {
	m, c := newTestManager()
	if err := m.Add("a", time.Minute); err != nil {
		t.Fatalf("Add returned %v", err)
	}
	m.Start()

	expired, err := m.Expired("a")
	if err != nil {
		t.Fatalf("Expired returned %v", err)
	}
	if expired {
		t.Fatal("timer expired at t=0")
	}

	// Exactly at the deadline the timer counts as expired.
	c.Advance(time.Minute)
	expired, err = m.Expired("a")
	if err != nil {
		t.Fatalf("Expired returned %v", err)
	}
	if !expired {
		t.Fatal("timer not expired exactly at deadline")
	}
}

func TestExpiredUnknownTimer(t *testing.T) {
	m, _ := newTestManager()
	if _, err := m.Expired("nope"); !errors.Is(err, ErrUnknownTimer) {
		t.Fatalf("err = %v, want ErrUnknownTimer", err)
	}
}

func TestSharedStartSemantics(t *testing.T) {
	m, c := newTestManager()
	if err := m.Add("short", 10*time.Second); err != nil {
		t.Fatalf("Add returned %v", err)
	}
	if err := m.Add("long", 10*time.Minute); err != nil {
		t.Fatalf("Add returned %v", err)
	}
	m.Start()
	c.Advance(5 * time.Second)

	short, err := m.Remaining("short")
	if err != nil {
		t.Fatalf("Remaining returned %v", err)
	}
	long, err := m.Remaining("long")
	if err != nil {
		t.Fatalf("Remaining returned %v", err)
	}
	// Both timers lose exactly the same elapsed amount.
	if short != 5*time.Second {
		t.Fatalf("short Remaining = %v, want %v", short, 5*time.Second)
	}
	if long != 9*time.Minute+55*time.Second {
		t.Fatalf("long Remaining = %v, want %v", long, 9*time.Minute+55*time.Second)
	}
}

func TestNames(t *testing.T) {
	m, _ := newTestManager()
	if got := m.Names(); len(got) != 0 {
		t.Fatalf("Names on empty manager = %v, want empty", got)
	}
	if err := m.Add("a", time.Second); err != nil {
		t.Fatalf("Add returned %v", err)
	}
	if err := m.Add("b", time.Second); err != nil {
		t.Fatalf("Add returned %v", err)
	}
	got := m.Names()
	if len(got) != 2 {
		t.Fatalf("Names len = %d, want 2", len(got))
	}
	seen := map[string]bool{}
	for _, n := range got {
		seen[n] = true
	}
	if !seen["a"] || !seen["b"] {
		t.Fatalf("Names = %v, want a and b", got)
	}
}

func TestNilClockDefaultsToTimeNow(t *testing.T) {
	m := New(nil)
	if err := m.Add("a", time.Hour); err != nil {
		t.Fatalf("Add returned %v", err)
	}
	m.Start()
	// We do not assert on wall-clock values; we only check that Remaining
	// succeeds and is not obviously wrong (it can only have decreased).
	r, err := m.Remaining("a")
	if err != nil {
		t.Fatalf("Remaining returned %v", err)
	}
	if r > time.Hour {
		t.Fatalf("Remaining = %v, want <= %v", r, time.Hour)
	}
}

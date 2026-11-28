// Package mini_countdown_timer_manager provides a manager for multiple named
// countdown timers that share a single start instant.
//
// All timers created by a Manager are started at the same moment, so the
// remaining time for any timer is simply its duration minus the elapsed time
// since the shared start. This makes the relative ordering of timers stable
// and lets callers reason about a single reference point instead of one
// per-timer start time.
package mini_countdown_timer_manager

import (
	"errors"
	"time"
)

// ErrUnknownTimer is returned when a caller refers to a timer name that has
// not been registered with the manager.
var ErrUnknownTimer = errors.New("mini_countdown_timer_manager: unknown timer")

// ErrDuplicateTimer is returned when a caller tries to register a name that
// already exists. Names are the lookup key, so silently overwriting one would
// hide a likely bug in the caller.
var ErrDuplicateTimer = errors.New("mini_countdown_timer_manager: duplicate timer")

// Clock returns the current time. It exists so tests can supply a deterministic
// time source instead of depending on the wall clock.
type Clock func() time.Time

// Manager holds a set of named countdown timers that all share one start
// instant. The zero value is not usable; construct one with New.
type Manager struct {
	clock   Clock
	started bool
	start   time.Time
	timers  map[string]time.Duration
}

// New returns a Manager that reads time from clock. If clock is nil,
// time.Now is used.
func New(clock Clock) *Manager {
	if clock == nil {
		clock = time.Now
	}
	return &Manager{
		clock:  clock,
		timers: make(map[string]time.Duration),
	}
}

// Add registers a countdown named name that lasts d. It returns
// ErrDuplicateTimer if the name is already present. A non-positive duration is
// allowed: such a timer is already expired at start.
func (m *Manager) Add(name string, d time.Duration) error {
	if _, ok := m.timers[name]; ok {
		return ErrDuplicateTimer
	}
	m.timers[name] = d
	return nil
}

// Start records the shared start instant. Calling Start more than once has no
// effect: the first call wins, so the shared reference point cannot drift.
func (m *Manager) Start() {
	if m.started {
		return
	}
	m.started = true
	m.start = m.clock()
}

// Started reports whether Start has been called.
func (m *Manager) Started() bool {
	return m.started
}

// Remaining returns how much time is left on the timer named name at the
// current clock reading. It returns ErrUnknownTimer if the name is not
// registered. If the manager has not been started, Remaining returns the full
// duration of the timer, since no time has elapsed yet. A negative result
// means the timer has expired; the value is never clamped to zero so callers
// can see by how much it was missed.
func (m *Manager) Remaining(name string) (time.Duration, error) {
	d, ok := m.timers[name]
	if !ok {
		return 0, ErrUnknownTimer
	}
	if !m.started {
		return d, nil
	}
	return d - m.clock().Sub(m.start), nil
}

// Expired reports whether the timer named name has run out. It returns
// ErrUnknownTimer if the name is not registered. An unstarted manager reports
// every timer as not expired, because no time has elapsed.
func (m *Manager) Expired(name string) (bool, error) {
	r, err := m.Remaining(name)
	if err != nil {
		return false, err
	}
	return r <= 0, nil
}

// Names returns the registered timer names. The order is unspecified, matching
// Go's map iteration semantics.
func (m *Manager) Names() []string {
	out := make([]string, 0, len(m.timers))
	for name := range m.timers {
		out = append(out, name)
	}
	return out
}

// Len returns the number of registered timers.
func (m *Manager) Len() int {
	return len(m.timers)
}

# mini_countdown_timer_manager

Tracks multiple named countdowns that share one start instant, and answers how much time each has left.

```go
package main

import (
	"fmt"
	"time"

	mctm "mini_countdown_timer_manager"
)

func main() {
	m := mctm.New(nil) // nil means use time.Now
	if err := m.Add("session", 30*time.Minute); err != nil {
		panic(err)
	}
	if err := m.Add("warning", 25*time.Minute); err != nil {
		panic(err)
	}

	m.Start()

	left, err := m.Remaining("warning")
	if err != nil {
		panic(err)
	}
	fmt.Println("warning has", left)

	expired, err := m.Expired("session")
	if err != nil {
		panic(err)
	}
	fmt.Println("session expired:", expired)
}
```

## Why this exists

A common pattern is a session timeout plus a warning that fires shortly before it. If each timer records its own start time, the warning can drift relative to the session when the two are created at slightly different moments, and comparing them later means juggling two reference points. `Manager` records a single start instant for every timer it knows about, so all remaining times are computed from the same reference and stay consistent with each other.

The trade-off is that timers cannot be added with different start offsets. Everything registered before `Start` shares that one instant. If you need staggered starts, use one `Manager` per group.

## API

- `New(clock Clock) *Manager` — returns a manager. Pass `nil` to use `time.Now`.
- `(*Manager) Add(name string, d time.Duration) error` — registers a timer. Returns `ErrDuplicateTimer` if the name exists. Non-positive durations are allowed and count as already expired once started.
- `(*Manager) Start()` — records the shared start instant. Idempotent: the first call wins, so a later call cannot move the reference point.
- `(*Manager) Started() bool` — whether `Start` has been called.
- `(*Manager) Remaining(name string) (time.Duration, error)` — time left. Returns `ErrUnknownTimer` for an unregistered name. Before `Start`, returns the full duration. After expiry the value is negative, not clamped, so you can see how far past the deadline you are.
- `(*Manager) Expired(name string) (bool, error)` — whether the timer has run out. A timer is expired when `Remaining <= 0`, so it is expired exactly at its deadline.
- `(*Manager) Names() []string` — registered names, in unspecified order.
- `(*Manager) Len() int` — number of registered timers.

`Clock` is `func() time.Time`. Supplying one is how tests stay deterministic; production code can pass `nil`.

## The awkward edge

`Remaining` is not clamped at zero. If a timer expired 15 seconds ago, you get `-15s`, not `0`. This is deliberate: callers who only care about "expired or not" should use `Expired`, and callers who want to log lateness get the actual overrun for free. Clamping would throw that information away.

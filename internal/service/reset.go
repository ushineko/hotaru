package service

import (
	"context"
	"errors"
	"fmt"
	"time"
)

/*
ResetWait is how long a reset waits for the device to come back before it
answers that it has not yet. The Kraken Elite V2 was found again about 0.2 s
after its reset on the bench and about a second later by the service's own
search (spec 088); this is the bound on the request, not on the search, which
carries on.
*/
const ResetWait = 15 * time.Second

// ErrCannotReset is a device hotaru draws that it cannot reset: the cooler is
// the only one so far (spec 088).
var ErrCannotReset = errors.New("hotaru cannot reset this device")

// Reset is what a reset came to: the device, whether it came back within
// ResetWait, and how long it took.
type Reset struct {
	Device string
	Back   bool
	Took   time.Duration
}

// resetter is a cooler that can be reset: *cooler.Cooler, whose device is a
// sanshoku.Resetter.
type resetter interface {
	Resets() bool
	Reset(ctx context.Context) error
}

/*
ResetDevice resets a device by name, as unplugging it and plugging it back in
would, and waits up to ResetWait for it to come back (spec 088).

Only the cooler can be reset. The reset ends the cooler's handle, which the
daemon sees as the cooler going: it finds it again and puts back what it was
showing, as after an unplug. This waits for that, and says whether it happened
in time. A device that is not there is NoDevice; one that is there and cannot
be reset is ErrCannotReset, and nothing is written to it.
*/
func (s *Service) ResetDevice(ctx context.Context, name string) (Reset, error) {
	s.mu.Lock()
	c := s.cooler
	if c == nil || c.Device().Name != name {
		s.mu.Unlock()
		return Reset{}, s.notResettable(ctx, name)
	}
	r, ok := c.(resetter)
	if !ok || !r.Resets() {
		s.mu.Unlock()
		return Reset{}, fmt.Errorf("%s: %w", name, ErrCannotReset)
	}
	if s.attached == nil {
		s.attached = make(chan struct{})
	}
	back := s.attached
	wait := s.after
	s.mu.Unlock()

	if wait == nil {
		wait = time.After
	}
	start := time.Now()
	if err := r.Reset(ctx); err != nil {
		return Reset{Device: name}, fmt.Errorf("reset %s: %w", name, err)
	}
	select {
	case <-back:
		return Reset{Device: name, Back: true, Took: time.Since(start)}, nil
	case <-wait(ResetWait):
		return Reset{Device: name, Took: time.Since(start)}, nil
	case <-ctx.Done():
		return Reset{Device: name, Took: time.Since(start)}, fmt.Errorf("waiting for %s: %w", name, ctx.Err())
	}
}

// notResettable says why name cannot be reset: it is a device hotaru draws
// that cannot be, or no device at all.
func (s *Service) notResettable(ctx context.Context, name string) error {
	views, err := s.List(ctx)
	if err == nil {
		for _, v := range views {
			if v.Device.Name == name {
				return fmt.Errorf("%s: %w", name, ErrCannotReset)
			}
		}
	}
	return &NoDevice{Name: name}
}

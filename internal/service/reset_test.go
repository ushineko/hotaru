package service_test

import (
	"errors"
	"image"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ushineko/hotaru/internal/cooler"
	"github.com/ushineko/hotaru/internal/cooler/coolertest"
	"github.com/ushineko/hotaru/internal/service"
	"github.com/ushineko/hotaru/internal/service/servicetest"
	"github.com/ushineko/sanshoku"
)

// never is a reset clock that does not run out, for a test where the device
// comes back.
func never(time.Duration) <-chan time.Time { return nil }

/*
A reset ends the cooler's handle, so the daemon sees it go, and answers once a
cooler is set again: the daemon's search finding it, here done by the fake's
reset hook (spec 088, R1.1, R2).
*/
func TestAResetIsBackWhenTheCoolerIsSetAgain(t *testing.T) {
	svc := servicetest.New(t, nil)
	svc.SetResetClock(never)
	dev := coolertest.NewResettable()
	c := cooler.New(dev)
	svc.SetCooler(c)
	dev.OnReset = func() { go svc.SetCooler(cooler.New(coolertest.NewResettable())) }

	got, err := svc.ResetDevice(t.Context(), "fake cooler")

	require.NoError(t, err)
	assert.Equal(t, service.Reset{Device: "fake cooler", Back: true, Took: got.Took}, got)
	assert.Equal(t, 1, dev.Resets())
	select {
	case <-c.Gone():
	default:
		t.Fatal("the reset cooler was not reported gone, so the daemon would not look for it")
	}
	assert.True(t, dev.Closed(), "the reset cooler's handle was left open")
}

// After a reset no frame reaches the old handle: it is ErrGone, which the
// dashboard drops (R2).
func TestNoFrameReachesAResetCooler(t *testing.T) {
	dev := coolertest.NewResettable()
	c := cooler.New(dev)
	require.NoError(t, c.Frame(t.Context(), image.NewRGBA(image.Rect(0, 0, 1, 1))))

	require.NoError(t, c.Reset(t.Context()))

	err := c.Frame(t.Context(), image.NewRGBA(image.Rect(0, 0, 1, 1)))
	require.ErrorIs(t, err, sanshoku.ErrGone)
	assert.Equal(t, 1, dev.Frames())
}

// A cooler that has not come back within the wait is an answer, not an error:
// the reset happened, and the daemon is still looking (R1.4).
func TestACoolerThatDoesNotComeBackIsNotBack(t *testing.T) {
	svc := servicetest.New(t, nil)
	waited := make(chan time.Duration, 1)
	svc.SetResetClock(func(d time.Duration) <-chan time.Time {
		waited <- d
		now := make(chan time.Time, 1)
		now <- time.Now()
		return now
	})
	svc.SetCooler(cooler.New(coolertest.NewResettable()))

	got, err := svc.ResetDevice(t.Context(), "fake cooler")

	require.NoError(t, err)
	assert.False(t, got.Back)
	assert.Equal(t, service.ResetWait, <-waited)
}

// A refused reset is reported, and the cooler is gone all the same: its
// handle was closed before the reset was asked for.
func TestARefusedResetIsAnError(t *testing.T) {
	svc := servicetest.New(t, nil)
	dev := coolertest.NewResettable()
	dev.Refused = errors.New("operation not permitted")
	c := cooler.New(dev)
	svc.SetCooler(c)

	_, err := svc.ResetDevice(t.Context(), "fake cooler")

	require.ErrorContains(t, err, "operation not permitted")
	select {
	case <-c.Gone():
	default:
		t.Fatal("a cooler whose handle is closed was not reported gone")
	}
}

// A cooler whose driver offers no reset is ErrCannotReset, and nothing is
// written to it (R1.3).
func TestACoolerWithoutAResetIsRefused(t *testing.T) {
	svc := servicetest.New(t, nil)
	dev := coolertest.NewFramePanel()
	svc.SetCooler(cooler.New(dev))

	_, err := svc.ResetDevice(t.Context(), "fake cooler")

	require.ErrorIs(t, err, service.ErrCannotReset)
	assert.False(t, dev.Closed())
}

// A name that is no device at all is NoDevice; with no cooler, the cooler's
// own name is no device too (R1.3).
func TestAnUnknownDeviceIsNoDevice(t *testing.T) {
	svc := servicetest.New(t, nil)
	var missing *service.NoDevice

	_, err := svc.ResetDevice(t.Context(), "no such thing")
	require.ErrorAs(t, err, &missing)

	svc.SetCooler(cooler.New(coolertest.NewResettable()))
	_, err = svc.ResetDevice(t.Context(), "no such thing")
	require.ErrorAs(t, err, &missing)
}

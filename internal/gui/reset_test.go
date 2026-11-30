package gui_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/stretchr/testify/require"
	"github.com/ushineko/fynedesygn/fynetest"
	"github.com/ushineko/fynedesygn/shell"
	"github.com/ushineko/hotaru/internal/api"
	"github.com/ushineko/hotaru/internal/gui"
)

/*
The cooler's card offers a reset (spec 088, R5). It asks first, since the
screen goes dark and the lights go out, and the service is asked only once
somebody says yes.
*/
func TestTheCoolerCardResetsAfterAsking(t *testing.T) {
	a := test.NewApp()
	t.Cleanup(a.Quit)

	routes := healthy()
	routes["POST /"+api.Version+"/devices/{name}/reset"] = api.ResetResponse{Device: "NZXT Kraken", Back: true, TookMS: 1040}
	reset := "POST /" + api.Version + "/devices/NZXT Kraken/reset"
	client, asked := watching(t, routes)
	app := gui.New(client)
	opts := app.Options("s")
	opts.SettingsPath = filepath.Join(t.TempDir(), "gui.yml")
	sh := shell.Headless(a, opts)
	app.Refresh(context.Background())

	window := test.NewWindow(widget.NewLabel("behind"))
	t.Cleanup(window.Close)
	window.Resize(fyne.NewSize(1000, 800))
	sh.Window = window

	section := &gui.SystemSection{}
	gui.OpenSystem(section, app)
	built := section.Build(sh)

	button := fynetest.FindButton(built, "Reset the cooler")
	require.NotNil(t, button, "the cooler's card offers no reset")
	drain(asked)
	test.Tap(button)

	shown := window.Canvas().Overlays().Top()
	require.NotNil(t, shown, "the reset did not ask first")
	require.Contains(t, fynetest.Text(shown), "Reset NZXT Kraken?")
	require.False(t, saw(asked, reset), "the reset was sent before anybody said yes")

	yes := fynetest.FindButton(shown, "Reset")
	require.NotNil(t, yes)
	test.Tap(yes)

	require.Eventually(t, func() bool { return saw(asked, reset) },
		3*time.Second, 20*time.Millisecond, "saying yes did not reach the service")
}

// A machine with no cooler has no reset to offer.
func TestNoCoolerNoReset(t *testing.T) {
	a := test.NewApp()
	t.Cleanup(a.Quit)

	routes := healthy()
	routes["GET /"+api.Version+"/cooling"] = api.Cooling{Absent: true}
	client, _ := watching(t, routes)
	app := gui.New(client)
	opts := app.Options("s")
	opts.SettingsPath = filepath.Join(t.TempDir(), "gui.yml")
	sh := shell.Headless(a, opts)
	app.Refresh(context.Background())

	section := &gui.SystemSection{}
	gui.OpenSystem(section, app)
	built := section.Build(sh)

	require.Nil(t, fynetest.FindButton(built, "Reset the cooler"))
}

// saw reports whether route has been asked for since the last drain, taking
// what it reads.
func saw(asked <-chan string, route string) bool {
	for {
		select {
		case got := <-asked:
			if got == route {
				return true
			}
		default:
			return false
		}
	}
}

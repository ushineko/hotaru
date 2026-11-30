package gui

import (
	"context"
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	fd "github.com/ushineko/fynedesygn"
	"github.com/ushineko/fynedesygn/shell"
	"github.com/ushineko/fynedesygn/widgets"
	"github.com/ushineko/hotaru/internal/api"
)

/*
coolingCard is the cooler's numbers, for the System section to draw.

It was a section of its own and was too small to be one: four readings about
a device the same page already lists, with its own entry in the navigation.
Folded in, it sits under the machine it belongs to.
*/
func coolingCard(got Snapshot, actions ...fyne.CanvasObject) fyne.CanvasObject {
	if got.Cooling.Absent {
		/*
			Not an error, and drawn as such.

			"This machine has no cooler" is a fact somebody wants, and most
			machines are that machine. Showing it as a failure would put a
			red mark on every ordinary desktop.
		*/
		detail := got.Cooling.Detail
		if detail == "" {
			detail = "No supported liquid cooler on this machine."
		}
		return widgets.Note(detail, fd.StatusInfo)
	}

	status := fd.StatusGood
	if got.Cooling.PumpRPM == 0 {
		// The most alarming number this program can show, and the reason the
		// alert exists at all: a pump died silently once and the processor
		// throttled to 0.20 GHz behind a plausible-looking screen.
		status = fd.StatusBad
	}

	rows := []fyne.CanvasObject{
		widgets.FactRow("Coolant", fmt.Sprintf("%.1f °C", got.Cooling.Coolant), coolantStatus(got.Cooling.Coolant)),
		widgets.FactRow("Pump", fmt.Sprintf("%d rpm (%d%%)", got.Cooling.PumpRPM, got.Cooling.PumpDuty), status),
		widgets.PlainRow("Fans", fmt.Sprintf("%d rpm (%d%%)", got.Cooling.FanRPM, got.Cooling.FanDuty)),
		widgets.PlainRow("Taken", taken(got.Cooling.Taken)),
		display(got.Cooling),
	}
	if got.Cooling.ScreenDetail != "" {
		rows = append(rows, widgets.Note(got.Cooling.ScreenDetail, fd.StatusWarn))
	}
	rows = append(rows, actions...)
	return widgets.Card(got.Cooling.Device, rows...)
}

/*
resetCooler is the button that resets the cooler, as unplugging it would
(spec 088), for a screen that has stopped drawing.

It asks first. The panel goes dark and the ring goes out for about a second,
which is alarming on a cooler if nobody said it would happen. The answer says
whether the cooler came back, in the CLI's words.
*/
func resetCooler(sh *shell.Shell, client *api.Client, device string) fyne.CanvasObject {
	button := widget.NewButtonWithIcon("Reset the cooler", theme.ViewRefreshIcon(), func() {
		ask := dialog.NewConfirm("Reset "+device+"?",
			"Its screen goes dark and its lights go out for about a second.\n"+
				"hotaru then puts back what they were showing.",
			func(yes bool) {
				if !yes {
					return
				}
				sh.Perform("resetting "+device, func(ctx context.Context) error {
					done, err := client.Reset(ctx, device)
					if err != nil {
						return err //nolint:wrapcheck // the client names the request
					}
					status := fd.StatusGood
					if !done.Back {
						status = fd.StatusWarn
					}
					onScreen(func() { sh.Flash(done.Words(), status) })
					return nil
				})
			}, sh.Window)
		ask.SetConfirmText("Reset")
		ask.SetDismissText("Cancel")
		ask.Show()
	})
	button.Importance = widget.MediumImportance
	return button
}

/*
display names the panel hotaru found on the cooler.

Worth a row of its own: everything else this window does with the screen --
dashboards, pictures, a scene that sets one -- is drawn on it, and a machine
whose cooler has no panel, or one hotaru cannot claim, otherwise finds that
out by watching nothing happen.
*/
func display(cooling api.Cooling) fyne.CanvasObject {
	switch {
	case cooling.Screen == "":
		return widgets.PlainRow("Display", "none")
	case cooling.ScreenDetail != "":
		return widgets.FactRow("Display", cooling.Screen+", not reachable", fd.StatusWarn)
	}
	return widgets.FactRow("Display", cooling.Screen, fd.StatusGood)
}

/*
coolantStatus grades the coolant, at the same thresholds the dashboard and the
alerts use.

One set of numbers across the program. A screen showing calm green while a
notification says critical is worse than either alone.
*/
func coolantStatus(c float64) fd.Status {
	switch {
	case c >= 60:
		return fd.StatusBad
	case c >= 50:
		return fd.StatusWarn
	}
	return fd.StatusGood
}

func taken(at time.Time) string {
	if at.IsZero() {
		return "never"
	}
	since := time.Since(at).Round(time.Second)
	if since < time.Second {
		return "just now"
	}
	return fmt.Sprintf("%s ago", since)
}

// cooler reports whether this machine has one, for the status bar.
func cooler(got Snapshot) (api.Cooling, bool) {
	return got.Cooling, got.Err == nil && !got.Cooling.Absent
}

package api

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/ushineko/hotaru/internal/colour"
	"github.com/ushineko/hotaru/internal/config"
	"github.com/ushineko/hotaru/internal/cooler"
	"github.com/ushineko/hotaru/internal/devices"
	"github.com/ushineko/hotaru/internal/images"
	"github.com/ushineko/hotaru/internal/readings"
	"github.com/ushineko/hotaru/internal/scenes"
	"github.com/ushineko/hotaru/internal/service"
	"github.com/ushineko/hotaru/internal/version"
)

/*
Routes lists every route the service serves.

Enumerated rather than implied, so a test can assert that both shells can reach
all of them. Parity is otherwise a thing people mean to keep and do not: a
capability added to the API and wired into only the GUI looks finished from
every angle except a terminal.
*/
func Routes() []string {
	return []string{
		"GET /" + Version + "/health",
		"GET /" + Version + "/devices",
		"POST /" + Version + "/devices/{name}/reset",
		"GET /" + Version + "/status",
		"GET /" + Version + "/cooling",
		"POST /" + Version + "/screen",
		"POST /" + Version + "/lighting/apply",
		"POST /" + Version + "/lighting/release",
		"POST /" + Version + "/lighting/length",
		"GET /" + Version + "/scenes",
		"PUT /" + Version + "/scenes/{name}",
		"DELETE /" + Version + "/scenes/{name}",
		"POST /" + Version + "/scenes/{name}/apply",
		"POST /" + Version + "/scenes/{name}/capture",
		"POST /" + Version + "/scenes/{name}/rename",
		"GET /" + Version + "/readings",
		"GET /" + Version + "/dashboards",
		"PUT /" + Version + "/dashboards/{name}",
		"DELETE /" + Version + "/dashboards/{name}",
		"POST /" + Version + "/dashboards/{name}/use",
		"POST /" + Version + "/dashboards/{name}/preview",
		"POST /" + Version + "/dashboards/{name}/rename",
		"POST /" + Version + "/dashboards/{name}/clone",
		"GET /" + Version + "/images",
		"POST /" + Version + "/images/preview",
		"PUT /" + Version + "/images/{name}",
		"DELETE /" + Version + "/images/{name}",
		"POST /" + Version + "/images/{name}/rename",
		"POST /" + Version + "/images/{name}/scene",
		"POST /" + Version + "/dashboards/{name}/scene",
		"POST /" + Version + "/images/{name}/colours",
		"POST /" + Version + "/dashboards/{name}/colours",
		"POST /" + Version + "/scenes/{name}/recolour",
		"POST /" + Version + "/scenes/{name}/effects",
		"POST /" + Version + "/images/{name}/show",
		"GET /" + Version + "/keys",
		"POST /" + Version + "/keys/bind",
		"POST /" + Version + "/preview",
		"POST /" + Version + "/preview/renew",
		"POST /" + Version + "/preview/release",
		"POST /" + Version + "/reconcile",
		"POST /" + Version + "/reload",
		"POST /" + Version + "/rules/device",
	}
}

/*
Handler serves the API over any transport an http.Server can take.

A plain http.Handler rather than a bespoke server, so the socket is a detail of
how it is listened on and a test can drive it with httptest. The service is the
only thing it holds: this layer parses, calls, and encodes.
*/
func Handler(svc *service.Service) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /"+Version+"/health", func(w http.ResponseWriter, r *http.Request) {
		health := svc.Health(r.Context())
		write(w, http.StatusOK, Health{
			State:    string(health.State),
			Detail:   health.Detail,
			Remedies: health.Remedies,
			Devices:  health.Devices,
			InScope:  health.InScope,
			Version:  version.Version,
			Canvases: canvases(health.Canvases),
		})
	})

	mux.HandleFunc("GET /"+Version+"/devices", func(w http.ResponseWriter, r *http.Request) {
		views, err := svc.List(r.Context())
		if err != nil {
			fail(w, err)
			return
		}
		out := DevicesResponse{Devices: make([]Device, 0, len(views))}
		for _, view := range views {
			out.Devices = append(out.Devices, describe(view))
		}
		write(w, http.StatusOK, out)
	})

	/*
		A reset that ran and whose device has not come back yet is a 200 with
		back false: the reset happened, and the service is still looking. A
		device hotaru draws and cannot reset is a 409, and nothing is written
		to it (spec 088).
	*/
	mux.HandleFunc("POST /"+Version+"/devices/{name}/reset", func(w http.ResponseWriter, r *http.Request) {
		done, err := svc.ResetDevice(r.Context(), r.PathValue("name"))
		if errors.Is(err, service.ErrCannotReset) {
			write(w, http.StatusConflict, Error{Error: err.Error()})
			return
		}
		if err != nil {
			fail(w, err)
			return
		}
		write(w, http.StatusOK, ResetResponse{Device: done.Device, Back: done.Back, TookMS: done.Took.Milliseconds()})
	})

	mux.HandleFunc("POST /"+Version+"/lighting/apply", func(w http.ResponseWriter, r *http.Request) {
		var req ApplyRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			write(w, http.StatusBadRequest, Error{Error: "that request does not decode", Detail: err.Error()})
			return
		}

		parsed, err := parse(req)
		if err != nil {
			write(w, http.StatusBadRequest, Error{Error: err.Error()})
			return
		}

		results, err := svc.Apply(r.Context(), parsed)
		if err != nil {
			fail(w, err)
			return
		}

		out := ApplyResponse{Results: make([]Result, 0, len(results))}
		for _, got := range results {
			if got.Applied {
				out.Changed++
			}
			out.Results = append(out.Results, result(got))
		}
		write(w, http.StatusOK, out)
	})

	/*
		Handing a canvas device's lighting back to its firmware.

		Something a person asks for and never a side effect (spec 060 R4):
		on the first such device it reboots the board.
	*/
	mux.HandleFunc("POST /"+Version+"/lighting/length", func(w http.ResponseWriter, r *http.Request) {
		var req LengthRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			write(w, http.StatusBadRequest, Error{Error: "that request does not decode", Detail: err.Error()})
			return
		}
		err := svc.SetLength(r.Context(), req.Device, req.Zone, req.Lights)
		var bad *service.BadLength
		switch {
		case errors.As(err, &bad):
			write(w, http.StatusBadRequest, Error{Error: err.Error()})
		case err != nil:
			fail(w, err)
		default:
			write(w, http.StatusOK, req)
		}
	})

	mux.HandleFunc("POST /"+Version+"/lighting/release", func(w http.ResponseWriter, r *http.Request) {
		var req ReleaseRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			write(w, http.StatusBadRequest, Error{Error: "that request does not decode", Detail: err.Error()})
			return
		}
		if req.Device == "" {
			write(w, http.StatusBadRequest, Error{Error: "name the device to hand back"})
			return
		}
		name, err := svc.ReleaseCanvas(r.Context(), req.Device)
		switch {
		case errors.Is(err, service.ErrNoCanvas):
			write(w, http.StatusNotFound, Error{Error: err.Error()})
			return
		case err != nil:
			fail(w, err)
			return
		}
		detail := name + " shows its own lighting again. It re-enumerates first, so it drops off the bus " +
			"for a moment; hotaru finds it again and sends it nothing until a scene asks."
		if svc.Stays(name) {
			detail = name + " keeps the colours it was showing, stored in the device. hotaru stays " +
				"attached and sends it nothing until a scene asks."
		}
		write(w, http.StatusOK, ReleaseResponse{Device: name, Detail: detail})
	})

	mux.HandleFunc("GET /"+Version+"/status", func(w http.ResponseWriter, _ *http.Request) {
		desired := svc.Desired()
		status := Status{
			Version:    version.Version,
			RulesFile:  svc.RulesPath(),
			Scene:      svc.Applied(),
			Showing:    svc.Showing(),
			Remembered: sortedNames(desired.Names()),
		}
		write(w, http.StatusOK, status)
	})

	/*
		The cooler, or the fact that there is not one.

		A machine with no cooler answers 200 with Absent set, rather than 404
		or an error: "this machine has no cooler" is a fact a consumer wants,
		and making it an error means every caller writes the same special
		case. The same goes for a cooler that is present and would not answer
		-- that is Detail, not a failed request.
	*/
	mux.HandleFunc("GET /"+Version+"/cooling", func(w http.ResponseWriter, r *http.Request) {
		status, device, err := svc.Cooling(r.Context())
		switch {
		case errors.Is(err, cooler.ErrNoCooler):
			write(w, http.StatusOK, Cooling{Absent: true, Detail: err.Error()})
		case err != nil:
			write(w, http.StatusOK, Cooling{Device: device.Name, Absent: true, Detail: err.Error()})
		default:
			// The panel travels with the reading: what somebody wants to know
			// about a cooler includes whether hotaru can draw on it.
			screen, wrong := svc.Panel()
			out := Cooling{
				Device:   device.Name,
				Coolant:  status.Coolant,
				PumpRPM:  status.PumpRPM,
				PumpDuty: status.PumpDuty,
				FanRPM:   status.FanRPM,
				FanDuty:  status.FanDuty,
				Taken:    status.Taken,
				Screen:   screen,
			}
			if wrong != nil {
				out.ScreenDetail = wrong.Error()
			}
			write(w, http.StatusOK, out)
		}
	})

	mux.HandleFunc("POST /"+Version+"/screen", func(w http.ResponseWriter, r *http.Request) {
		var in ScreenRequest
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			fail(w, fmt.Errorf("read the request: %w", err))
			return
		}
		gif, err := base64.StdEncoding.DecodeString(in.Image)
		if err != nil {
			fail(w, fmt.Errorf("the image is not base64: %w", err))
			return
		}
		err = svc.Draw(r.Context(), service.Screen{
			Image: gif, Readout: in.Readout, Dashboard: in.Dashboard,
			Brightness: in.Brightness, Orientation: in.Orientation,
		})
		if err != nil {
			fail(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	mux.HandleFunc("GET /"+Version+"/scenes", func(w http.ResponseWriter, _ *http.Request) {
		saved, err := svc.Scenes()
		if err != nil {
			fail(w, err)
			return
		}
		out := ScenesResponse{Scenes: make([]Scene, 0, len(saved))}
		for _, scene := range saved {
			out.Scenes = append(out.Scenes, asScene(scene))
		}
		write(w, http.StatusOK, out)
	})

	mux.HandleFunc("PUT /"+Version+"/scenes/{name}", func(w http.ResponseWriter, r *http.Request) {
		var in Scene
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			write(w, http.StatusBadRequest, Error{Error: "that request does not decode", Detail: err.Error()})
			return
		}
		in.Name = r.PathValue("name")
		if err := svc.SaveScene(r.Context(), fromScene(in)); err != nil {
			fail(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	mux.HandleFunc("DELETE /"+Version+"/scenes/{name}", func(w http.ResponseWriter, r *http.Request) {
		if err := svc.DeleteScene(r.PathValue("name")); err != nil {
			fail(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	/*
		A rename, which is a rename plus every reference to the old name.

		A verb on a sub-path rather than a PUT to the new name, because that
		is how every other operation here that is not CRUD is spelled --
		`/use`, `/apply`, `/capture` -- and because the response is what the
		rename changed rather than the thing renamed.
	*/
	mux.HandleFunc("POST /"+Version+"/scenes/{name}/rename", func(w http.ResponseWriter, r *http.Request) {
		var in NameRequest
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			write(w, http.StatusBadRequest, Error{Error: "that request does not decode", Detail: err.Error()})
			return
		}
		out, err := svc.RenameScene(r.PathValue("name"), in.To)
		if err != nil {
			fail(w, err)
			return
		}
		write(w, http.StatusOK, asRenamed(out))
	})

	mux.HandleFunc("POST /"+Version+"/scenes/{name}/capture", func(w http.ResponseWriter, r *http.Request) {
		var in CaptureRequest
		if r.Body != nil {
			_ = json.NewDecoder(r.Body).Decode(&in)
		}
		scene, err := svc.SceneFrom(r.PathValue("name"), in.Screen)
		if err != nil {
			fail(w, err)
			return
		}
		if err := svc.SaveScene(r.Context(), scene); err != nil {
			fail(w, err)
			return
		}
		write(w, http.StatusOK, asScene(scene))
	})

	mux.HandleFunc("POST /"+Version+"/scenes/{name}/apply", func(w http.ResponseWriter, r *http.Request) {
		var in SceneRequest
		if r.Body != nil {
			// An empty body is an ordinary apply: a caller with nothing to
			// say should not have to send "{}".
			_ = json.NewDecoder(r.Body).Decode(&in)
		}
		name := r.PathValue("name")

		if !in.Preview {
			outcome, err := svc.ApplyScene(r.Context(), name)
			if err != nil {
				fail(w, err)
				return
			}
			write(w, http.StatusOK, asOutcome(outcome))
			return
		}

		outcome, err := svc.PreviewScene(r.Context(), name, holderOf(in, r), in.Hold)
		if err != nil {
			fail(w, err)
			return
		}
		if !in.Hold || outcome.Lease == nil {
			write(w, http.StatusOK, asOutcome(outcome))
			return
		}

		/*
			The caller said it would sit on this request, so the lease is the
			connection. The response goes out now -- the client wants to know
			the draft is up -- and the handler then waits, doing nothing, until
			the socket closes. That close is the client going away, reported by
			the kernel, with no clock and no heartbeat involved.
		*/
		hold(w, r, svc, outcome)
	})

	mux.HandleFunc("GET /"+Version+"/dashboards", func(w http.ResponseWriter, _ *http.Request) {
		stored, err := svc.Dashboards()
		if err != nil {
			fail(w, err)
			return
		}
		out := DashboardsResponse{
			Dashboards:   make([]Dashboard, 0, len(stored)),
			Arrangements: arrangements(),
			Themes:       themeNames(),
		}
		for _, one := range stored {
			out.Dashboards = append(out.Dashboards, asDashboard(one))
		}
		if active, err := svc.ActiveDashboard(); err == nil {
			out.Active = active.Name
		}
		write(w, http.StatusOK, out)
	})

	mux.HandleFunc("PUT /"+Version+"/dashboards/{name}", func(w http.ResponseWriter, r *http.Request) {
		var in Dashboard
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			write(w, http.StatusBadRequest, Error{Error: "that request does not decode", Detail: err.Error()})
			return
		}
		in.Name = r.PathValue("name")
		// A motion or interval this version does not know is the caller's
		// mistake, not the service's (spec 081).
		if err := toDashboard(in).Check(); err != nil {
			write(w, http.StatusBadRequest, Error{Error: err.Error()})
			return
		}
		if err := svc.SaveDashboard(toDashboard(in)); err != nil {
			fail(w, err)
			return
		}
		write(w, http.StatusOK, in)
	})

	mux.HandleFunc("DELETE /"+Version+"/dashboards/{name}", func(w http.ResponseWriter, r *http.Request) {
		if err := svc.DeleteDashboard(r.PathValue("name")); err != nil {
			fail(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	mux.HandleFunc("POST /"+Version+"/dashboards/{name}/rename", func(w http.ResponseWriter, r *http.Request) {
		var in NameRequest
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			write(w, http.StatusBadRequest, Error{Error: "that request does not decode", Detail: err.Error()})
			return
		}
		out, err := svc.RenameDashboard(r.PathValue("name"), in.To)
		if err != nil {
			fail(w, err)
			return
		}
		write(w, http.StatusOK, asRenamed(out))
	})

	/*
		A copy of a screen under another name.

		Shipped ones included, which is the one way to start from one: the
		copy is in somebody's file and is not shipped, and it is not put on
		the panel, because copying a screen is not asking to see it.
	*/
	mux.HandleFunc("POST /"+Version+"/dashboards/{name}/clone", func(w http.ResponseWriter, r *http.Request) {
		var in NameRequest
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			write(w, http.StatusBadRequest, Error{Error: "that request does not decode", Detail: err.Error()})
			return
		}
		one, err := svc.CloneDashboard(r.PathValue("name"), in.To)
		if err != nil {
			fail(w, err)
			return
		}
		write(w, http.StatusOK, asDashboard(one))
	})

	mux.HandleFunc("POST /"+Version+"/dashboards/{name}/use", func(w http.ResponseWriter, r *http.Request) {
		if err := svc.UseDashboard(r.PathValue("name")); err != nil {
			fail(w, err)
			return
		}
		one, err := svc.ActiveDashboard()
		if err != nil {
			fail(w, err)
			return
		}
		write(w, http.StatusOK, asDashboard(one))
	})

	/*
		A frame of a dashboard, saved or not.

		The name says which, and a body -- when there is one -- says what it
		would look like edited. Both halves are wanted: the window previews
		an unsaved draft, which is the whole point of an editor with a
		preview in it, and a terminal previews a stored one without having to
		send its description back.
	*/
	mux.HandleFunc("POST /"+Version+"/dashboards/{name}/preview", func(w http.ResponseWriter, r *http.Request) {
		one, err := svc.Dashboard(r.PathValue("name"))
		if err != nil {
			fail(w, err)
			return
		}
		var in Dashboard
		switch err := json.NewDecoder(r.Body).Decode(&in); {
		case errors.Is(err, io.EOF): // no body: the stored one
		case err != nil:
			write(w, http.StatusBadRequest, Error{Error: "that request does not decode", Detail: err.Error()})
			return
		default:
			in.Name = one.Name
			one = toDashboard(in)
		}

		frame, err := svc.RenderDashboard(r.Context(), one)
		if err != nil {
			fail(w, err)
			return
		}
		// The floor is the panel's, for a GIF. A machine with no cooler has
		// none to report, and a panel that takes frames has none (spec 080);
		// both say zero.
		var floor time.Duration
		if frame.Format == "gif" {
			floor, _ = svc.Floor(len(frame.Image))
		}
		write(w, http.StatusOK, PreviewedDashboard{
			Image:  base64.StdEncoding.EncodeToString(frame.Image),
			Format: frame.Format,
			Bytes:  len(frame.Image),
			Floor:  floor.Seconds(),
		})
	})

	mux.HandleFunc("GET /"+Version+"/readings", func(w http.ResponseWriter, r *http.Request) {
		taken := svc.Readings(r.Context())
		out := ReadingsResponse{Readings: make([]ReadingValue, 0, len(readings.All))}
		for _, source := range readings.All {
			label, unit := readings.Describe(source)
			value, known := taken.Value(source)
			out.Readings = append(out.Readings, ReadingValue{
				Source: string(source), Label: label, Unit: unit,
				Value: value, Known: known, Text: taken.Text(source),
			})
		}
		write(w, http.StatusOK, out)
	})

	mux.HandleFunc("GET /"+Version+"/images", func(w http.ResponseWriter, _ *http.Request) {
		stored, err := svc.Images()
		if err != nil {
			fail(w, err)
			return
		}
		out := ImagesResponse{Images: make([]Image, 0, len(stored))}
		for _, image := range stored {
			out.Images = append(out.Images, Image{
				Name: image.Name, Path: image.Path, Bytes: image.Bytes,
				Frames: image.Frames, Added: image.Added, Source: image.Source,
			})
		}
		write(w, http.StatusOK, out)
	})

	mux.HandleFunc("POST /"+Version+"/images/preview", func(w http.ResponseWriter, r *http.Request) {
		var in ImageRequest
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			write(w, http.StatusBadRequest, Error{Error: "that request does not decode", Detail: err.Error()})
			return
		}
		source, err := base64.StdEncoding.DecodeString(in.Image)
		if err != nil {
			write(w, http.StatusBadRequest, Error{Error: "the image is not base64", Detail: err.Error()})
			return
		}

		converted, frames, err := svc.PreviewImage(source)
		if err != nil {
			fail(w, err)
			return
		}
		write(w, http.StatusOK, ConvertedImage{
			Image:  base64.StdEncoding.EncodeToString(converted),
			Bytes:  len(converted),
			Frames: frames,
		})
	})

	mux.HandleFunc("PUT /"+Version+"/images/{name}", func(w http.ResponseWriter, r *http.Request) {
		var in ImageRequest
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			write(w, http.StatusBadRequest, Error{Error: "that request does not decode", Detail: err.Error()})
			return
		}
		stored, err := kept(svc, r.PathValue("name"), in)
		if err != nil {
			fail(w, err)
			return
		}
		write(w, http.StatusOK, Image{
			Name: stored.Name, Path: stored.Path, Bytes: stored.Bytes,
			Frames: stored.Frames, Added: stored.Added, Source: stored.Source,
		})
	})

	mux.HandleFunc("DELETE /"+Version+"/images/{name}", func(w http.ResponseWriter, r *http.Request) {
		if err := svc.RemoveImage(r.PathValue("name")); err != nil {
			fail(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	mux.HandleFunc("POST /"+Version+"/images/{name}/rename", func(w http.ResponseWriter, r *http.Request) {
		var in NameRequest
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			write(w, http.StatusBadRequest, Error{Error: "that request does not decode", Detail: err.Error()})
			return
		}
		out, err := svc.RenameImage(r.PathValue("name"), in.To)
		if err != nil {
			fail(w, err)
			return
		}
		write(w, http.StatusOK, asRenamed(out))
	})

	mux.HandleFunc("POST /"+Version+"/images/{name}/scene", func(w http.ResponseWriter, r *http.Request) {
		var in SceneFromImageRequest
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			write(w, http.StatusBadRequest, Error{Error: "that request does not decode", Detail: err.Error()})
			return
		}

		scene, err := svc.SceneFromImageOn(r.Context(), r.PathValue("name"), in.Scene, in.Screen,
			in.Distance, in.Effects)
		if err != nil {
			fail(w, err)
			return
		}
		write(w, http.StatusOK, asScene(scene))
	})

	mux.HandleFunc("POST /"+Version+"/dashboards/{name}/scene", func(w http.ResponseWriter, r *http.Request) {
		var in SceneFromImageRequest
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			write(w, http.StatusBadRequest, Error{Error: "that request does not decode", Detail: err.Error()})
			return
		}

		scene, err := svc.SceneFromDashboard(r.Context(), r.PathValue("name"), in.Scene, in.Distance, in.Effects)
		if err != nil {
			fail(w, err)
			return
		}
		write(w, http.StatusOK, asScene(scene))
	})

	/*
		The colours Make a scene would give an effect, before it makes
		anything (spec 061 R5.3): what the window shows under an effect that
		takes colours, from the same picture and distance the scene will use.
	*/
	mux.HandleFunc("POST /"+Version+"/images/{name}/colours", func(w http.ResponseWriter, r *http.Request) {
		var in PickColoursRequest
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			write(w, http.StatusBadRequest, Error{Error: "that request does not decode", Detail: err.Error()})
			return
		}
		picked, err := svc.Picked(r.PathValue("name"), in.Count, in.Distance)
		if err != nil {
			fail(w, err)
			return
		}
		write(w, http.StatusOK, PickColoursResponse{Colours: orEmpty(picked)})
	})

	mux.HandleFunc("POST /"+Version+"/dashboards/{name}/colours", func(w http.ResponseWriter, r *http.Request) {
		var in PickColoursRequest
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			write(w, http.StatusBadRequest, Error{Error: "that request does not decode", Detail: err.Error()})
			return
		}
		picked, err := svc.PickedFromDashboard(r.Context(), r.PathValue("name"), in.Count, in.Distance)
		if err != nil {
			fail(w, err)
			return
		}
		write(w, http.StatusOK, PickColoursResponse{Colours: orEmpty(picked)})
	})

	/*
		A scene's lights, built again from whatever it shows.

		For the knob that has no right answer: somebody sets a separation,
		looks at the case, and wants it further apart -- and what they are
		adjusting is not on screen anywhere except the machine itself.
	*/
	mux.HandleFunc("POST /"+Version+"/scenes/{name}/recolour", func(w http.ResponseWriter, r *http.Request) {
		var in RecolourRequest
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			write(w, http.StatusBadRequest, Error{Error: "that request does not decode", Detail: err.Error()})
			return
		}

		scene, err := svc.RecolourScene(r.Context(), r.PathValue("name"), in.Distance)
		if err != nil {
			fail(w, err)
			return
		}
		write(w, http.StatusOK, asScene(scene))
	})

	/*
		One scene's style, given to others.

		A style and a colour are different things -- a mode per device
		against a colour per light -- and somebody who decides their keyboard
		should be reactive has decided that about the keyboard rather than
		about one scene.
	*/
	mux.HandleFunc("POST /"+Version+"/scenes/{name}/effects", func(w http.ResponseWriter, r *http.Request) {
		var in CopyEffectsRequest
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			write(w, http.StatusBadRequest, Error{Error: "that request does not decode", Detail: err.Error()})
			return
		}

		changed, err := svc.CopyEffects(r.PathValue("name"), in.To)
		if err != nil {
			fail(w, err)
			return
		}
		write(w, http.StatusOK, CopyEffectsResponse{Scenes: changed})
	})

	mux.HandleFunc("POST /"+Version+"/images/{name}/show", func(w http.ResponseWriter, r *http.Request) {
		if err := svc.ShowImage(r.Context(), r.PathValue("name")); err != nil {
			fail(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	mux.HandleFunc("GET /"+Version+"/keys", func(w http.ResponseWriter, _ *http.Request) {
		keys, err := svc.Keys()
		if err != nil {
			fail(w, err)
			return
		}
		out := KeysResponse{Reserved: keys.Reserved, Desktop: keys.Desktop}
		for _, binding := range keys.Bindings {
			out.Bindings = append(out.Bindings, Binding{
				Key: binding.Key, Scene: binding.Scene, Missing: binding.Missing,
			})
		}
		for _, claim := range keys.Claimed {
			out.Claimed = append(out.Claimed,
				fmt.Sprintf("%s holds %s (in %s)", claim.Entry, claim.Key, claim.Component))
		}
		write(w, http.StatusOK, out)
	})

	mux.HandleFunc("POST /"+Version+"/keys/bind", func(w http.ResponseWriter, r *http.Request) {
		var in BindRequest
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			write(w, http.StatusBadRequest, Error{Error: "that request does not decode", Detail: err.Error()})
			return
		}
		if err := svc.Bind(in.Key, in.Scene); err != nil {
			fail(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	/*
		Previewing a scene that has no name.

		The editor's route: a draft is not a saved scene and must not have to
		become one to be looked at. Everything else is the named form's, lease
		included.
	*/
	mux.HandleFunc("POST /"+Version+"/preview", func(w http.ResponseWriter, r *http.Request) {
		var in DraftRequest
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			write(w, http.StatusBadRequest, Error{Error: "that request does not decode", Detail: err.Error()})
			return
		}

		/*
			A token makes this a change to the draft already up.

			The same route because it is the same sentence -- this scene is
			what the preview shows -- and both halves go through the one
			light() that knows what an effect is.
		*/
		outcome, err := preview(r, svc, in)
		if err != nil {
			fail(w, err)
			return
		}
		if !in.Hold || outcome.Lease == nil {
			write(w, http.StatusOK, asOutcome(outcome))
			return
		}
		hold(w, r, svc, outcome)
	})

	mux.HandleFunc("POST /"+Version+"/preview/renew", func(w http.ResponseWriter, r *http.Request) {
		var in PreviewRequest
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			write(w, http.StatusBadRequest, Error{Error: "that request does not decode", Detail: err.Error()})
			return
		}
		if err := svc.Renew(in.Token); err != nil {
			fail(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	mux.HandleFunc("POST /"+Version+"/preview/release", func(w http.ResponseWriter, r *http.Request) {
		var in PreviewRequest
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			write(w, http.StatusBadRequest, Error{Error: "that request does not decode", Detail: err.Error()})
			return
		}
		restore, err := svc.Release(r.Context(), in.Token)
		if err != nil {
			fail(w, err)
			return
		}
		write(w, http.StatusOK, RestoreResponse{
			Applied: restore.Applied, Missing: restore.Missing, Complete: restore.Complete(),
		})
	})

	mux.HandleFunc("POST /"+Version+"/reconcile", func(w http.ResponseWriter, r *http.Request) {
		restore, err := svc.Reconcile(r.Context(), nil)
		if err != nil {
			fail(w, err)
			return
		}
		out := RestoreResponse{
			Applied:  restore.Applied,
			Missing:  restore.Missing,
			Complete: restore.Complete(),
		}
		for _, got := range restore.Results {
			out.Results = append(out.Results, result(got))
		}
		write(w, http.StatusOK, out)
	})

	/*
		Bouncing the server is the one request that changes the machine.

		It is a POST somebody makes deliberately, for the case nothing else
		reaches: a device unplugged and plugged back in, which the server
		cannot see until it enumerates again. See spec 058.
	*/

	mux.HandleFunc("POST /"+Version+"/rules/device", func(w http.ResponseWriter, r *http.Request) {
		var req RuleRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			write(w, http.StatusBadRequest, Error{Error: "that request does not decode", Detail: err.Error()})
			return
		}
		change := service.RuleChange{Follow: req.Follow, Lead: req.Lead, Pace: req.Pace, Lengths: req.Lengths, Shapes: req.Shapes, Fans: req.Fans}
		for name, seg := range req.Segments {
			if change.Segments == nil {
				change.Segments = map[string]*config.Segment{}
			}
			if seg == nil {
				change.Segments[name] = nil
				continue
			}
			named := &config.Segment{Zone: seg.Zone}
			if seg.First != nil || seg.Last != nil {
				named.LEDs = &config.LEDs{First: deref(seg.First), Last: deref(seg.Last)}
			}
			change.Segments[name] = named
		}
		match, err := svc.SetRule(r.Context(), req.Device, change)
		var bad *service.BadRule
		switch {
		case errors.As(err, &bad):
			write(w, http.StatusBadRequest, Error{Error: err.Error()})
		case err != nil:
			fail(w, err)
		default:
			write(w, http.StatusOK, RuleResponse{RulesFile: svc.RulesPath(), Match: match})
		}
	})

	mux.HandleFunc("POST /"+Version+"/reload", func(w http.ResponseWriter, _ *http.Request) {
		problems, err := svc.Reload()
		if err != nil {
			fail(w, err)
			return
		}
		out := ReloadResponse{RulesFile: svc.RulesPath()}
		for _, problem := range problems {
			out.Problems = append(out.Problems, problem.Error())
		}
		write(w, http.StatusOK, out)
	})

	return mux
}

func sortedNames(in []string) []string {
	out := append([]string(nil), in...)
	sortStrings(out)
	return out
}

// parse turns the wire's strings into the service's types. A client sends what
// a person would type; the knowledge of what those words mean lives here.
func parse(req ApplyRequest) (service.Request, error) {
	out := service.Request{
		Off: req.Off, Devices: req.Devices,
		Mode: req.Mode, Exactly: req.Exactly, Preview: req.Preview,
		Brightness: req.Brightness, Pace: req.Pace, Restart: req.Restart,
		Effects: req.Effects,
	}
	if req.Colour != "" {
		col, err := colour.Parse(req.Colour)
		if err != nil {
			return service.Request{}, fmt.Errorf("colour %q: %w", req.Colour, err)
		}
		out.Colour = &col
	}
	for _, a := range req.Assignments {
		target, err := devices.ParseTarget(a.Target)
		if err != nil {
			return service.Request{}, fmt.Errorf("target %q: %w", a.Target, err)
		}
		col, err := colour.Parse(a.Colour)
		if err != nil {
			return service.Request{}, fmt.Errorf("colour %q: %w", a.Colour, err)
		}
		out.Assignments = append(out.Assignments, devices.Assignment{Target: target, Colour: col})
	}
	if len(out.Assignments) == 0 && out.Colour == nil && !out.Off && len(out.Effects) == 0 {
		return service.Request{}, errors.New("nothing to apply: give a colour, assignments, effects, or off")
	}
	return out, nil
}

func describe(view service.View) Device {
	device := Device{
		Name:       view.Device.Name,
		LEDs:       view.Device.LEDCount,
		Modes:      view.Device.ModeNames(),
		ActiveMode: view.Device.ActiveMode,
		InScope:    view.InScope,
	}
	for _, mode := range view.Device.Modes {
		if mode.Brightness {
			device.Dimmable = append(device.Dimmable, mode.Name)
		}
		// A mode that shows one colour of its own, which is what makes an
		// editor's colour-per-light picture a promise the device will not
		// keep. Asked of the mode, never of the device: a keyboard is both.
		if mode.ModeColour && !mode.PerLED {
			device.OneColour = append(device.OneColour, mode.Name)
		}
		if mode.Stored {
			device.Stored = append(device.Stored, mode.Name)
			device.WritesStorage = device.WritesStorage || mode.WritesStorage
		}
		// How many colours of its own the mode takes, for the editor's
		// pickers. Asked of every mode, not only those that show one colour:
		// a Spectrum hotaru draws takes eight and shows the wheel without.
		// Not of a mode that takes a colour per light, whose colour is the
		// frame and whose own slot, where it has one, the device does not show.
		if least, most := mode.Slots(); most > 0 && !mode.PerLED {
			if device.Coloured == nil {
				device.Coloured = map[string]ColourSlots{}
			}
			device.Coloured[mode.Name] = ColourSlots{Least: least, Most: most}
		}
		if mode.Speed != nil {
			if device.Paced == nil {
				device.Paced = map[string]Speed{}
			}
			device.Paced[mode.Name] = Speed{
				Slowest: mode.Speed.Slowest, Fastest: mode.Speed.Fastest, Now: mode.Speed.Now,
			}
		}
	}
	for _, zone := range view.Device.Zones {
		device.Zones = append(device.Zones, Zone{
			Name: zone.Name, Shape: string(zone.Shape), First: zone.First, Count: zone.Count,
			Parts: append([]int(nil), zone.Parts...), Max: zone.Max,
		})
	}
	for _, col := range view.Device.Colours {
		device.Colours = append(device.Colours, col.String())
	}
	device.Preview = asPreview(view.Preview)
	device.Follows = view.Rule.Follow
	device.Leads = view.Rule.Lead
	if len(view.Rule.Pace) > 0 {
		device.Pace = maps.Clone(view.Rule.Pace)
	}
	if view.Rule.Reassert > 0 {
		device.Reassert = view.Rule.Reassert.String()
	}
	for name, seg := range view.Rule.Segments {
		device.Segments = append(device.Segments, name)
		part := NamedPart{Name: name, RuleSegment: RuleSegment{Zone: seg.Zone}}
		if seg.LEDs != nil {
			first, last := seg.LEDs.First, seg.LEDs.Last
			part.First, part.Last = &first, &last
		}
		device.Named = append(device.Named, part)
	}
	sortStrings(device.Segments)
	slices.SortFunc(device.Named, func(a, b NamedPart) int { return strings.Compare(a.Name, b.Name) })
	device.Toggles = append(device.Toggles, view.Rule.Toggles...)
	device.LEDNames = view.Device.LEDNames
	device.HandedTo = view.Device.HandedTo
	if drawn := view.Device.Canvas; drawn != nil {
		device.Canvas = asCanvas(service.CanvasState{
			Device: view.Device.Name, Effect: view.Device.ActiveMode, Canvas: *drawn,
		})
	}
	return device
}

func canvases(in []service.CanvasState) []Canvas {
	out := make([]Canvas, 0, len(in))
	for _, c := range in {
		out = append(out, *asCanvas(c))
	}
	return out
}

func asCanvas(c service.CanvasState) *Canvas {
	out := &Canvas{Device: c.Device, Effect: c.Effect, Drawing: c.Drawing, Rate: c.Rate, Frames: c.Frames, Own: c.Own,
		Failing: c.Failing}
	if c.Drawing {
		out.Interval = c.Interval.String()
	}
	if w := c.Watch; w != nil {
		out.Watch = &Watch{Answering: w.Answering, Asked: stamp(w.Asked), PutBack: stamp(w.PutBack)}
	}
	return out
}

// stamp is a time for the wire, or "" for never.
func stamp(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(time.RFC3339)
}

func result(got service.Result) Result {
	out := Result{
		Device:      got.Device,
		Applied:     got.Applied,
		Mode:        got.Mode,
		Skipped:     got.Skipped,
		HandedTo:    got.HandedTo,
		Superseded:  got.Superseded,
		Unconfirmed: got.Unconfirmed,
		Problems:    got.Problems,
	}
	if got.Err != nil {
		out.Error = got.Err.Error()
	}
	for _, attempt := range got.Attempts {
		out.Attempts = append(out.Attempts, Attempt{
			Mode:     attempt.Mode,
			Accepted: attempt.Accepted,
			Active:   attempt.Active,
			Showing:  attempt.Showing,
			Why:      attempt.Why,
		})
	}
	return out
}

/*
fail maps a service error onto a status. A device hotaru does not draw is 404:
the request named something that is not there.
*/
func fail(w http.ResponseWriter, err error) {
	var missing *service.NoDevice
	if errors.As(err, &missing) {
		write(w, http.StatusNotFound, Error{Error: err.Error()})
		return
	}
	write(w, http.StatusInternalServerError, Error{Error: err.Error()})
}

func write(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ") // a transcript is read by people
	_ = enc.Encode(body)
}

func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}

// ReadTimeout and friends are the server's manners, kept here so the daemon and
// any test server share them.
const (
	ReadHeaderTimeout = 5 * time.Second
	IdleTimeout       = 60 * time.Second
)

/*
kept stores a picture, or several as one slideshow.

One route rather than two, because the difference is how many pictures were
sent and a client that has to choose a path for that is a client doing the
service's arithmetic.
*/
func kept(svc *service.Service, name string, in ImageRequest) (images.Image, error) {
	if len(in.Images) > 0 {
		sources := make([][]byte, 0, len(in.Images))
		for i, encoded := range in.Images {
			source, err := base64.StdEncoding.DecodeString(encoded)
			if err != nil {
				return images.Image{}, fmt.Errorf("picture %d is not base64: %w", i+1, err)
			}
			sources = append(sources, source)
		}
		return svc.AddSlideshow(name, sources)
	}

	source, err := base64.StdEncoding.DecodeString(in.Image)
	if err != nil {
		return images.Image{}, fmt.Errorf("the image is not base64: %w", err)
	}
	return svc.AddImage(name, source)
}

// asScene is a saved scene on the wire.
// asRenamed is what a rename changed, on the wire. The line is rendered here
// rather than by each caller, so the CLI and the window say it the same way.
/*
preview puts a draft up, or changes the one that is up.

Split out of the route so the two are visibly one operation: a client that has
a lease says so with a token, and everything else about the call is the same.
*/
func preview(r *http.Request, svc *service.Service, in DraftRequest) (service.SceneOutcome, error) {
	if in.Token != "" {
		return svc.Redraft(r.Context(), in.Token, fromScene(in.Scene))
	}
	return svc.Preview(r.Context(), fromScene(in.Scene),
		holderOf(SceneRequest{Holder: in.Holder}, r), in.Hold)
}

func asRenamed(r service.Renamed) Renamed {
	return Renamed{
		From: r.From, To: r.To,
		Scenes: r.Scenes, Screens: r.Screens, Keys: r.Keys,
		Active: r.Active, Changed: r.Changed(),
	}
}

func asScene(scene scenes.Scene) Scene {
	out := Scene{
		Name: scene.Name, Colour: scene.Colour, Off: scene.Off,
		Shipped: scene.Shipped, Effects: scene.Effects, Screen: scene.Screen,
		Distance: scene.Distance,
	}
	for _, a := range scene.Assignments {
		out.Assignments = append(out.Assignments, SceneAssignment{Target: a.Target, Colour: a.Colour})
	}
	return out
}

// fromScene is the reverse, for a client saving one.
func fromScene(in Scene) scenes.Scene {
	out := scenes.Scene{
		Name: in.Name, Colour: in.Colour, Off: in.Off, Distance: in.Distance,
		Effects: in.Effects, Screen: in.Screen,
	}
	for _, a := range in.Assignments {
		out.Assignments = append(out.Assignments, scenes.Assignment{Target: a.Target, Colour: a.Colour})
	}
	return out
}

// asOutcome is what a scene did, on the wire.
func asOutcome(outcome service.SceneOutcome) SceneResponse {
	out := SceneResponse{Scene: outcome.Scene, Problems: outcome.Problems, Screen: outcome.Screen}
	for _, got := range outcome.Results {
		out.Results = append(out.Results, result(got))
	}
	out.Preview = asPreview(outcome.Lease)
	return out
}

// asPreview is a lease on the wire.
func asPreview(lease *service.Lease) *Preview {
	if lease == nil {
		return nil
	}
	out := &Preview{
		Token: lease.Token, Scene: lease.Scene,
		Holder: lease.Holder, Devices: lease.Devices,
	}
	if !lease.Expires.IsZero() {
		expires := lease.Expires
		out.Expires = &expires
	}
	return out
}

/*
holderOf names who is looking at a draft.

The caller's own description where it gave one, because "hotaru-gui on this
desktop" is more use in a listing than anything this layer can work out. A
caller that said nothing gets the truthful minimum.
*/
func holderOf(in SceneRequest, r *http.Request) string {
	if in.Holder != "" {
		return in.Holder
	}
	if agent := r.UserAgent(); agent != "" {
		return agent
	}
	return "an API client"
}

/*
hold keeps a preview alive for as long as the caller keeps the request open.

The response is written and flushed first: the client is waiting to hear that
the draft is up, and a body nobody sends is a client that blocks forever. After
that this goroutine does nothing at all until the request context ends, which
happens when the socket closes -- deliberately, or because the process on the
other end died.
*/
func hold(w http.ResponseWriter, r *http.Request, svc *service.Service, outcome service.SceneOutcome) {
	write(w, http.StatusOK, asOutcome(outcome))
	if flusher, ok := w.(http.Flusher); ok {
		flusher.Flush()
	}

	<-r.Context().Done()

	/*
		The request's context is already cancelled, so the revert cannot use
		it: every write it makes would be cancelled before it left. A fresh
		context with a bound of its own is the difference between putting
		somebody's lights back and merely intending to.
	*/
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), revertWithin)
	defer cancel()
	if outcome.Lease != nil {
		_, _ = svc.Release(ctx, outcome.Lease.Token)
	}
}

// revertWithin bounds putting the lights back after a preview's holder goes
// away. Long enough for every device, short enough not to pile up.
const revertWithin = 30 * time.Second

// orEmpty is a list that encodes as [] rather than null, so a client reads
// "no colours" without a special case for absent.
func orEmpty(list []string) []string {
	if list == nil {
		return []string{}
	}
	return list
}

// deref is a number, or 0 where there is none.
func deref(n *int) int {
	if n == nil {
		return 0
	}
	return *n
}

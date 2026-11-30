# Spec 088: reset a device when asked

**Issue**: [#249](https://github.com/ushineko/hotaru/issues/249)

## Status: COMPLETE

## Executive Summary

A person can reset the cooler from the CLI (`hotaru device reset <name>`), the
window (a Reset button on the cooler's card, behind a confirmation) and the
API (`POST /v1/devices/{name}/reset`). The reset goes through sanshoku 0.7.0's
new `Resetter`. hotaru's existing re-attach puts the dashboard and the lights
back, and the request waits up to 15 s to say whether the cooler returned.
sanshoku 0.7.0 also sends frames in 64 KiB transfers, which removes the
failure that froze the panel. Reviewers should look first at
`internal/service/reset.go` and `Cooler.Reset` in `internal/cooler/cooler.go`.

## Context

On 2026-11-30 the Kraken's panel froze after a night of failed frame writes
(`ENOMEM` from usbfs under memory pressure; ushineko/sanshoku#124). When
memory recovered, hotaru's writes succeeded again but the panel drew nothing
new. These did not fix it:

- `hotaru screen dashboard`
- `hotaru screen readout` and back (the readout drew)
- restarting `hotaru serve`

Only a USB reset from outside hotaru (`usbreset 1e71:3012`) brought it back.
hotaru saw the cooler go (`sanshoku.ErrGone`), `attach` found it again about
a second later, and `serveCooler` put the dashboard back. That path has
existed since spec 059. What is missing is a way to ask for the reset.

sanshoku spec 048 adds the reset: an optional `sanshoku.Resetter` capability
that the Kraken implements where it has a usbfs node. After `Reset` the
handle is `ErrGone`, which is the signal hotaru already handles.

## Requirements

- **R1 The route.** `POST /v1/devices/{name}/reset`, where `{name}` is the
  device's name as `GET /v1/devices` lists it.
  - R1.1 hotaru resets the device through sanshoku, then waits until the
    device is attached again, for up to 15 s.
  - R1.2 The answer says whether the device came back and how long it took:
    `{"device": "...", "back": true, "took_ms": 1040}`.
  - R1.3 A device that is not attached is `404`. A device that cannot be
    reset (no `Resetter`, or not the cooler in this spec) is `409` with why.
    Neither is forced.
  - R1.4 A device that was reset and has not come back within 15 s is `200`
    with `"back": false`. The attach loop keeps looking, as for an unplug.
- **R2 The cooler resets.** `cooler.Cooler` gains `Reset(ctx)`. It asserts
  `sanshoku.Resetter` on its device and closes `Gone`, so `attach` treats it
  as an unplug. No frame is cut in half: sanshoku's driver holds the device's
  lock across each frame and across the reset, so a frame being drawn
  finishes first, and every frame after the reset is `ErrGone`, which the
  dashboard drops. Stopping the dashboard first would add nothing to that.
- **R3 Put back what it showed.** After it comes back, the cooler shows what
  it showed before: the dashboard or picture (`RestoreScreen`) and its
  lights. This already happens on re-attach. The spec verifies it rather
  than adding to it.
- **R4 The CLI.** `hotaru device reset <name>` calls the route and prints
  one line: `NZXT Kraken Elite V2 is back (1.0 s).`, or that it has not come
  back yet and hotaru is still looking. Device names complete from
  `GET /v1/devices`.
- **R5 The window.** The cooler's card in the System section gains a Reset
  control. It asks for confirmation first, since the panel blanks and the
  lights go out for about a second. The card shows the result in the same
  words as the CLI.
- **R6 Parity.** The route is in `internal/api`'s route list, and
  `internal/cli/parity_test.go` and `internal/api/guard_test.go` pass with
  it.
- **R7 Docs.** `docs/api.md` (the route), `docs/hardware.md` (the Kraken
  can be reset, and when to), README changelog under Unreleased with the
  spec and issue links.
- **R8 sanshoku.** `go.mod` moves to the sanshoku release that carries spec
  048. That release also brings the 64 KiB transfer change, so the
  incident's cause is fixed too.

## Acceptance Criteria

- [x] `make test`, `make lint` and `make lint-windows` pass; GUI tests pass
      with `-tags migrated_fynedo`.
- [x] Tests (no device, `coolertest.Resettable` added): a reset closes `Gone`
      and answers `back: true` once a cooler is set again
      (`TestAResetIsBackWhenTheCoolerIsSetAgain`, and through the route in
      `TestAResetCoolerThatComesBackIsBack`); a cooler without `Resetter` is
      `ErrCannotReset` and a `409`, and an unknown name `NoDevice` and a
      `404` (`TestACoolerWithoutAResetIsRefused`,
      `TestAnUnknownDeviceIsNoDevice`, `TestAResetThatCannotBeDoneSaysWhy`);
      a cooler that never comes back answers `back: false` after the wait,
      with an injected clock (`TestACoolerThatDoesNotComeBackIsNotBack`); no
      frame reaches a reset cooler (`TestNoFrameReachesAResetCooler`, per R2);
      a refused reset is an error and the cooler is still gone
      (`TestARefusedResetIsAnError`).
- [x] Parity tests pass with the new route (`device reset` added to
      `TestEveryRouteTheServiceServesIsReachableFromTheCommandLine`); both
      outcomes' words are tested (`TestTheWordsForACoolerNotBackYet`).
- [x] Live, a person watching: `hotaru device reset "NZXT Kraken Elite V2"`
      resets the cooler, it comes back, and the dashboard and the lights
      return. Time recorded.
- [x] Live: the same from the window's Reset control, with the
      confirmation (`TestTheCoolerCardResetsAfterAsking` covers it without
      a device).
- [x] `docs/api.md`, `docs/hardware.md` and the README updated in the same
      branch.

## Out of scope

- Other devices. Each needs its own sanshoku capability first.
- Resetting by itself after a run of failed frames. That may follow once
  the 64 KiB change has had time to show whether the freeze recurs.
- A `--all` form. With one device that can be reset, it would be the same
  command.
- Pump and fan curves. hotaru does not set them; a program that does should
  set them again after a reset.

## Risks & Assumptions

- **Assumed: one cooler.** hotaru drives at most one, as `attach` does today.
- **Lighting blinks.** The cooler's ring goes dark until `lightCooler` draws
  again; spec 086's no-blink rule is about restores that wait, not this.
- **A reset while a picture upload is under way** interrupts it. The panel
  is stopped first (R2), so no frame is mid-write.
- **The 15 s wait** is about fifteen times the one observed return (about
  1 s). It bounds the HTTP call only, not the attach loop.
- **Depends on a sanshoku release.** Tagging sanshoku is the maintainer's
  call; this spec cannot finish before it.
- **Rollback:** revert. The route is additive and nothing calls it on its
  own.

## Verification

### Live (2026-11-30, Kraken Elite V2, firmware 1.2.12)

The service ran this branch's build under a user-unit drop-in, which was
removed afterwards.

```
$ hotaru device reset "NZXT Kraken Elite V2"
NZXT Kraken Elite V2 is back (0.2 s).
```

The maintainer watched: the panel and the ring went dark, then the dashboard
and the lights came back. The service log shows the cooler found again and
drawn on.

From the window: the System section's cooler card showed "Reset the cooler".
It asked "Reset NZXT Kraken Elite V2?", Cancel did nothing, and Reset reset
the cooler. The screen and ring came back, and the window said the cooler was
back. The service log recorded the re-attach at 09:29:32 and the drawing at
09:29:33. Confirmed by the maintainer.

Pump and fan curves, which another program on this machine sets, were applied
again after each reset, as `docs/api.md` says a person should.

### sanshoku

sanshoku spec 048, released as 0.7.0, carries the reset and the 64 KiB
transfers with its own bench runs.

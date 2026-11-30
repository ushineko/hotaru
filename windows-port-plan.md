# Porting hotaru to Windows: plan

Written 2026-10-10 from a Windows 11 (26200) checkout at `7e06559`, Go 1.27.0,
MSYS2 UCRT64 gcc. This file is a working plan, not a spec. Each item below
becomes an issue and a spec under the usual convention before any code lands.

## Status, 2026-11-29

Checked at `2915575` (release 2.3.4), Go 1.27.2, MSYS2 UCRT64 gcc. The
service and CLI build with cgo off and `go test ./...` passes. The window
builds with cgo on, and `go test -tags migrated_fynedo ./internal/gui/...`
passes.

- **Item 1 (builds and passes):** spec 067, PR #200. Still INCOMPLETE on
  one criterion: a second local Windows user trying the socket.
- **The F75 (from phase 1):** spec 071, PR #201. Complete; the battery
  measurement is still open as #199.
- **Items 3 and 7, reversed decision 1:** spec 072, PR #203. Complete.
  Someone watched the window and the lights through the installed service,
  and `Restart-Service hotaru` put the lights back. The spec has no
  criterion for a restart of the computer, and none is recorded.
  hotaru is a Windows service as `NT SERVICE\hotaru`, installed by fynstall
  (`make installer`). There is still no published installer; it is built
  from a checkout.
- **OpenRGB is gone (specs 073 to 076, release 2.0).** sanshoku draws every
  device, and PR #217 deleted the `openrgb` package, `stale`, `light
  rescan`, `light probe` and `serve --openrgb`. hotaru builds for Linux,
  Windows and macOS with no OpenRGB code. Records and scenes made through
  OpenRGB still apply through `formerly` and the zone fit. Spec 076 still
  reads INCOMPLETE on one live criterion, and spec 073 on a tagged sanshoku
  release; the code for both is merged. Much of this plan's OpenRGB
  material below (the device table, issue 191, twin matching, elevation) is
  now history.
- **The board and memory without OpenRGB (specs 082, 083, 085).** The MSI
  header and the Vengeance modules are reached through PawnIO, which serves
  only SYSTEM and administrators. A second service, `hotaru-pawnio`, runs as
  LocalSystem and draws what `hotaru serve` sends over a restricted pipe.
  The installer adds it and ships the three PawnIO modules, pinned by hash.
  The helper also runs each device's own effects (Breathing and the rest),
  so nothing is sent once they are set. Spec 084 fixed frames for one device
  waiting behind another's in the helper.
- **Devices on this machine, 2.x:** the F75, the board's strip and both
  memory modules are lit. The Razer Basilisk Ultimate and its dock are not
  yet checked on 2.x.
- **Found on the way:** LibreHardwareMonitor starting after OpenRGB stopped
  the MSI board's strip (#197). Closed on 2026-11-29 as not planned, since
  hotaru no longer uses OpenRGB. Whether LibreHardwareMonitor disturbs the
  PawnIO helper's writes is unmeasured. The first request after an OpenRGB
  restart failing (#198) is closed.
- **Not started:** items 2 (readings), 4 (hotkeys, now a client in the
  user's session calling the API), 5 and 6 (phase 2), sleep and resume on
  Windows. See the TODO below.
- **Checks on Linux, 2026-11-29, at `03ffd0b`:** `make test`, `make lint`
  and `make lint-windows` pass on the Linux development machine.

## TODO

Written 2026-11-29. Only #199 has an issue; the rest need one each before a
spec, per the project's convention. The VM for phase 2 is not available at
the moment, so the first two groups come first.

### On this machine, without the VM

- [ ] **Readings (item 2).** sanshoku 0.6.2, which `go.mod` already
      requires, has `gpu` and `lhm` (sanshoku spec 018); no hotaru code
      imports them yet. Write CPU load (`GetSystemTimes`) and memory
      (`GlobalMemoryStatusEx`) in hotaru, and Windows sources for
      `internal/readings` and the cooler's temperatures. Start any child
      process (`nvidia-smi`) with `CREATE_NO_WINDOW`. Measure the cost at
      the dashboard's two-second tick.
- [ ] **Hotkeys (item 4).** `internal/desktop` has no Windows files. The
      service runs in session 0, so hotkeys need a client in the signed-in
      user's session that registers them (`RegisterHotKey`) and calls the
      API. The item 4 text below still describes a hidden window inside the
      service, which no longer applies.
- [ ] **Sleep and resume on Windows.** No work item exists yet. Write one:
      what the service hears (power broadcasts through the service control
      handler), and what it puts back on resume.
- [ ] **Spec 067's last criterion.** A second local Windows user cannot
      connect to the socket. Needs a second account on this machine.
- [ ] **Razer Basilisk Ultimate and its dock on 2.x.** Listed in
      `docs/hardware.md` as not yet checked since OpenRGB was removed.
- [ ] **LibreHardwareMonitor and the PawnIO helper.** Start
      LibreHardwareMonitor while the helper draws the board's strip, and
      see whether the strip stops. This is what remains of #197.
- [ ] **The F75's battery cost** of a firmware effect and a drawn frame
      (#199).
- [ ] **Publish the installer (item 7).** `make installer` builds it, but
      releases carry no Windows installer. Decide where it is attached and
      add it to the release steps.

### Phase 2, in the Windows VM on the development machine

- [ ] **Cooler telemetry and the Apex (item 5).** Live checks of the
      Kraken's telemetry and the Apex's frames and 56 ms pace on Windows. A
      presence check for an idle Apex that rebooted, which is a sanshoku
      change first. Measure contention with NZXT CAM and SteelSeries GG.
      Twin matching against OpenRGB's locations no longer applies.
- [ ] **The Kraken's screen (item 6).** sanshoku's `usbfs` has no Windows
      backend. Measure which driver Windows binds to the bulk interface,
      then a WinUSB backend in sanshoku. Can be dropped without affecting
      the rest.

### Not Windows, but open

- [ ] Spec 076's live run after #217, with someone watching.
- [ ] Spec 073: its last criterion (a tagged sanshoku release carrying
      sanshoku specs 024 and 025) is met by 0.6.2, which `go.mod` requires.
      Tick it and mark the spec COMPLETE.

## Summary

- The port is smaller than the Linux-only wording in the docs suggests. With
  the two ushineko dependencies moved to their current releases, **both
  binaries already compile on Windows**, and all but 13 tests pass.
- The service core, API, CLI, window, OpenRGB client, renderers, dashboards
  and stores are portable as written. The Linux-only surface is five areas:
  paths, the sensors under `/proc` and `/sys`, the KWin hotkeys, the systemd
  advice, and how the service is started and stopped.
- Two device features depend on sanshoku work, not hotaru work: the Kraken's
  screen (no usbfs on Windows) and noticing an idle canvas device that
  rebooted.
- **The work runs in two phases, by where the hardware is.** Phase 1 is this
  machine, bare-metal Windows, with the devices it has. Phase 2 takes the
  work to the development machine in a Windows VM, for the Kraken and the
  Apex. See "Where each piece is tested".

## What was measured

All builds and tests used a scratch `go.mod` with `replace` lines pointing at
the local sanshoku (0.1.12) and fynedesygn (0.1.96) checkouts. The repository
was not modified.

| Check | Result |
|---|---|
| `go build ./cmd/hotaru` at the pinned sanshoku 0.1.5 | Fails: `sanshoku/usbfs` and `sanshoku/hidraw` call `unix.Syscall` with no build constraint |
| Same, against sanshoku 0.1.12 | Builds, cgo off, 20 MB |
| `go build -tags migrated_fynedo ./cmd/hotaru-gui`, cgo on | Builds against fynedesygn 0.1.96 with no source change, 51 MB |
| `go test` on every non-GUI package | 13 failures in 5 packages, listed below. Every other package passes, including the root `style_test.go` and `readme_test.go` |
| `go test -tags migrated_fynedo ./internal/gui/...` | 3 failures, all the socket path length |
| AF_UNIX on Windows through Go's `net` | Listen, dial, stale-socket detection and the events stream work in the API tests |
| `nvidia-smi` | Present at `C:\Windows\System32\nvidia-smi.exe` |
| LibreHardwareMonitor | Installed and running here |

### The failing tests

| Package | Count | Cause |
|---|---|---|
| `internal/openrgb` | build | `exchange_internal_test.go:53` uses `syscall.Socketpair` |
| `internal/config` | 4 | `paths_test.go` expects XDG fallbacks under `HOME`, and uses `/tmp/cfg`, which is not absolute on Windows. `RuntimeDir` has no Windows answer |
| `internal/api` | 3 | One asserts mode `0600` on the socket (Windows reports `0666`). Two hit the 103-character socket path limit, because `t.TempDir()` under `%TEMP%` is long |
| `internal/cli` | 2 | Socket path length |
| `internal/desktop` | 1 | Asserts mode `0600` on the KWin script |
| `internal/gui` | 3 | Socket path length |

## What is Linux-specific, and what replaces it

| Area | Where | On Windows |
|---|---|---|
| Directories | `internal/config/paths.go` | Rules, scenes, dashboards in `%APPDATA%\hotaru`. State, images and the socket under `%LOCALAPPDATA%\hotaru`. XDG variables still win when set, which keeps tests portable (the nmsbonker and hayami convention) |
| The socket | `internal/api/serve.go`, `client.go` | Keep AF_UNIX (see Decisions). The directory's ACL replaces mode `0600` |
| CPU load, memory | `internal/readings/cpu.go`, `memory.go` | `GetSystemTimes` and `GlobalMemoryStatusEx` through `golang.org/x/sys/windows`. No cgo |
| CPU and GPU temperature, GPU load | `internal/cooler/hwmon.go`, `gpu.go`, `readings/gpu.go` | hayami already solved these: D3DKMT for GPU temperature, PDH for GPU load, LibreHardwareMonitor's `data.json` on `127.0.0.1:8085` for the CPU. That code is in hayami's `internal/`, so it cannot be imported |
| Hotkeys | `internal/desktop` (godbus, KWin script) | `RegisterHotKey` on a thread with a message loop inside the service |
| OpenRGB advice and restart | `internal/systemd`, `internal/stale` | Stubs already exist (`systemd_other.go`, `handles_other.go`), so this compiles and reports nothing. Windows wording is new work |
| Starting and stopping | `packaging/hotaru.service`, `cmd/hotaru/main.go` | A per-user process started at logon. See Decisions |
| Lost connection detection | `internal/openrgb/conn.go:190` | `isGone` matches `syscall.EPIPE` and `ECONNRESET`. Windows reports `WSAECONNRESET` (10054) and `WSAECONNABORTED` (10053), which I expect not to match. Needs a test before it is trusted |
| Canvas presence check | `internal/canvas/canvas.go:222` | `kernelNode` reads `/sys/class/hidraw`. On Windows it returns `""`, so `Present()` is always true and only a failed frame reveals a reboot |
| Twin matching | `internal/service/canvas.go:429` | Compares OpenRGB's `HID: /dev/hidrawN` with the canvas path. Windows paths are `\\?\HID#VID_…` per collection; the comparison needs measuring |
| Service page text | `internal/gui/service.go:144` | Prints `systemctl --user start hotaru` |
| Packaging | `packaging/`, `docs/packaging.md`, udev rules | Not used. An install script and a zip replace them |

Not affected: `internal/service`, `render`, `dashboard`, `scenes`, `state`,
`images`, `queue`, `devices`, `colour`, and the OpenRGB protocol code.

## Dependencies

| Dependency | State on Windows | Work |
|---|---|---|
| sanshoku 0.1.5 → 0.1.12 | HID works through the class driver since spec 012. No cgo. CI runs its tests on `windows-latest` | Bump. hotaru compiles against 0.1.12 unchanged |
| sanshoku `nzxt` | Listed "expected": coolant, pump and fans over HID. Unmeasured on Windows | Live check |
| sanshoku `usbfs` | Stub returning `ErrUnsupported`. `hidraw.Node.USBPath` is not set on Windows, so the driver offers no screen | New WinUSB backend, in sanshoku. See item 6 |
| sanshoku `steelseries` lighting | Listed "expected" for the Apex Pro TKL Gen 3. Unmeasured | Live check, including the 56 ms frame pace |
| sanshoku `hwmon` | Linux only, finds nothing on Windows | Windows sensors need a home. See Decisions |
| fynedesygn 0.1.43 → 0.1.96 | Already has Windows files for theme, fonts, dialogs, restart | Bump. The window compiles unchanged |
| Fyne 2.8.1 | Supported. Needs cgo and a mingw gcc | Build flag `-H windowsgui`, an icon resource |
| go-openrgb-sdk | Pure Go over TCP | None |
| godbus | Compiles on Windows. sanshoku spec 012 found it dials TCP there | Keep it behind a `linux` build tag in hotaru |
| OpenRGB server | Runs on Windows, same SDK port 6742. Often needs elevation for SMBus devices | Document how to start it with `--server`. Device names and locations differ from Linux, so rules and scenes do not carry across by name |

## Decisions to make first

Each has a recommendation. The first three shape item 1 and item 3.

1. **Process model: per-user process at logon, not a Windows service.**
   A service runs in session 0. It cannot register hotkeys, and config and the
   socket are per-user. The cost is that lights return at logon, not at boot.
   That is the same behaviour as Linux without lingering.
2. **IPC: keep AF_UNIX.** It works today, keeps one transport on both systems,
   and keeps `curl --unix-socket`. The API relies on filesystem permissions,
   not peer credentials, so angou's reason for refusing AF_UNIX on Windows
   does not apply. The alternative is a named pipe with a DACL, which is a
   second transport to test. Whichever is chosen, a test must show that
   another local user cannot connect.
3. **Where the Windows sensors live.** Decided and done: the card and the
   CPU-temperature readers are in sanshoku as `gpu` and `lhm` (sanshoku spec
   018, PR #51, merged, not yet in a tagged release). CPU load and memory stay
   with the consumer, as `/proc/stat` and `/proc/meminfo` do on Linux.
4. **The Kraken's screen.** It needs WinUSB bound to the cooler's bulk
   interface. Whether Windows binds it unaided is unknown and is the first
   measurement of item 6. If it does not, the choices are a documented Zadig
   step or no screen on Windows.
5. **How it is installed.** Recommended: hayami's shape. A PowerShell script
   that builds from source into `%LOCALAPPDATA%\Programs\hotaru`, with an
   optional Startup shortcut, then nmsbonker's zip on the release. fynstall
   has no Windows service or autostart support yet.

## Where each piece is tested

### Phase 1: this machine

MSI B450 Tomahawk Max, Ryzen 5 2600X, RTX 3060 Ti, Corsair Vengeance RGB Pro
memory. Attached: a Razer Basilisk Ultimate with its dock, the AULA F75's
2.4 GHz receiver, a DualSense. LibreHardwareMonitor and `nvidia-smi` are
present. OpenRGB 1.0.0 is installed.

Done here: items 1 to 4 and the install script from item 7. Bare metal is
what makes this the right place for three things a VM cannot show:

- **OpenRGB devices that are not USB.** The memory is driven over SMBus, and
  the board and card may be too. On Windows that needs OpenRGB elevated and
  its kernel driver. A VM cannot reach any of them.
- **Sensors.** CPU temperature through LibreHardwareMonitor, and the GPU's
  temperature and load. hayami already reads all of these on this machine,
  so the readers are proven here; hotaru's work is reaching them.
- **Hotkeys, autostart, logoff**, which need a real session.

OpenRGB 1.0.0's server on `127.0.0.1:6742` answers hotaru's own client
(protocol 3, six devices, listed in 1 ms). Measured 2026-10-10:

| Device | Reached through | LEDs | Modes |
| --- | --- | --- | --- |
| Corsair Vengeance RGB, two sticks (0x5A, 0x5B) | SMBus, by PawnIO | 1 each | Static, Fade, Pulse |
| Razer Basilisk Ultimate (Wireless) | HID | 14 in 4 zones | Direct, Off, Static, Breathing, Spectrum Cycle, Wave |
| Razer Mouse Dock Chroma | HID | 1 | Direct, Off, Static, Breathing, Spectrum Cycle |
| Sony DualSense | HID | 6 in 2 zones | Direct, Mic Off, Mic Pulse |
| MSI B450 TOMAHAWK MAX | Super I/O | 1 | Direct |

Measured 2026-10-11: on the MSI board, hotaru's `SetFrame` (one
`UpdateZoneLeds` request per zone) returned no error and changed nothing; the
colour read back black and the strip stayed dark. OpenRGB's own command line
(`--device ... --mode direct --color`) lit it. `SetMode` worked on the memory
and both Razer devices.

The same day, `hotaru light set red` from the Windows build (spec 067) turned
the memory and the Razer dock red. The Razer mouse and the board's strip did
not change.

The board is explained: it is a fault in the OpenRGB 1.0 server, issue 191.
Protocol 3 names a device by position, and the 1.0 server reads that position
as the device's id. A device had left the list, so the board was at position
4 with id 5, and hotaru's writes went nowhere. The command line speaks
protocol 6 and was not affected. On OpenRGB `master` at `4d17bac5` the strip
showed red and then blue through hotaru's own write path. OpenRGB 1.1
(2026-10-16) has the fix (commit `2a9fca19`), so the remedy is to upgrade
OpenRGB on this machine and check the strip again. A protocol 6 client in
hotaru was specced (069) and dropped once 1.1 was found.

The mouse is unexplained; its position and id matched. It may have been
asleep. It needs a retest and, if it reproduces, an issue.

Item 1 is implemented on branch `feat/windows-build` as spec 067, issue 190.
It kept `internal/desktop` compiled on Windows and skipped the hotkey wiring
there; the interface the plan describes moves to item 4.

Not listed: the RTX 3060 Ti and the AULA F75. The memory sticks have no
Direct mode, so they take a mode and a colour and no frames. Device locations
are Windows HID interface paths, which is what twin matching has to parse
here. Nothing was written to any device.

**The AULA F75 can be a canvas device, through its receiver.** sanshoku's
`aula` driver reads its battery and nothing else today, and OpenRGB 1.0.0 does
not list the keyboard. A throwaway prototype on 2026-10-10 streamed frames to
it over 2.4 GHz with the vendor's realtime command, watched at the desk:

- Command `0x88` on the receiver's 20-byte report `0x13` draws a frame. Mode 2
  is one colour for the board. Mode 1 is groups of `R G B count slot...`,
  where a slot is column times 6 plus row and row 0 is the F row.
- A frame replaces the one before it. Keys it does not name are dark.
- Nothing is stored. When frames stop, the firmware effect returns within a
  second or two. The config block and palette read back unchanged afterwards.
- The keyboard sends no acknowledgement. A packet costs about 3 ms: a
  16-colour frame is 12 packets and 37 ms, and looked smooth at 13 frames a
  second. Typing was unaffected.
- One message holds about 240 bytes. A 480-byte frame lit only the left half,
  and the same frame as two messages flickered. A whole-board frame therefore
  has to fit one message: one byte for each key and four for each colour,
  which allows about 36 colours on the board at once.
- The model query (`0x05`) answers `0xcd`, the F75's id.

That makes it the canvas device for phase 1. The work is a sanshoku spec: a
`lighting.Canvas` for the receiver that reduces a frame to the colours one
message holds and keeps sending while a scene is up. Open questions for that
spec: the exact message limit, how often a still frame must be repeated to
hold, the battery cost of streaming all day, and the cable's model question, which is read from OpenRGB's draft and not yet measured. The cable is in the same spec (sanshoku 019, issue 52).

On its cable (`258a:010c`) the keyboard takes a different frame, measured the
same day: a 520-byte feature report with a colour for each of 126 slots and no
limit of colours. A frame costs 66 ms to write, so about 15 a second at most.
It fades like the receiver's: one frame reverts, and one every 500 ms holds.

### Phase 2: the development machine, in a Windows VM

Done there: items 5 and 6, and whatever phase 1 left open.

- **What a VM can show**: anything passed through as a USB device. That is the
  Kraken (telemetry, the WinUSB question, the screen), the Apex (canvas
  frames, the 56 ms pace, presence after a reboot), and the USB devices
  OpenRGB drives (MM700, G502, Keychron, the Kraken's lighting), which covers
  twin matching.
- **What it cannot**: the 4090's lighting, the board's SMBus devices, and any
  host sensor. The guest sees no real CPU or GPU temperature. Phase 1 has to
  close those.
- **A device passed to the guest leaves the host.** hotaru on Linux loses the
  cooler and the Apex while the VM holds them, and reattaches afterwards. The
  host's dashboard has no coolant reading for that time.
- **Frame timing in a VM is not the hardware's.** USB passthrough adds
  latency, so a cost or pacing figure measured there is an upper bound, not
  the number for `docs/hardware.md`.

## Work items

Each item is one issue, one spec, one PR. Linux behaviour does not change in
any of them: new code is in `_windows.go` files or behind small interfaces.
Rollback for every item is reverting the PR.

### Item 1: builds and passes on Windows

Outcome: `hotaru serve` in a terminal drives OpenRGB lighting. The CLI and the
window work against it.

- Bump sanshoku and fynedesygn.
- `internal/config`: Windows directories, with XDG overrides kept.
- Tests: a short-path socket helper, mode assertions moved to Unix-only files,
  `paths_test.go` on `t.TempDir()`, the socketpair test rebuilt on a loopback
  connection. The sandbox sets `APPDATA`, `LOCALAPPDATA` and `USERPROFILE`.
- `isGone`: add the Winsock errors, with a test that closes a real connection.
- `internal/desktop` and godbus behind a `linux` tag. `internal/service` stops
  importing `desktop.Claim` directly and takes a small interface.
- The socket directory gets an explicit owner-only ACL, with the test from
  decision 2.
- `.gitattributes` pins LF. This checkout has `core.autocrlf=true` and no
  attributes file.
- `make lint` gains a `GOOS=windows` run.
- Live criterion: one scene applied through OpenRGB on Windows, with someone
  watching.

### Item 2: readings

Mostly calls into sanshoku. It needs a sanshoku release that carries spec
018, which is on sanshoku's `main` and not tagged.

- **Already shared, through sanshoku**: the HID transport on Windows and the
  device drivers. hayami uses them here for the Razer and AULA batteries.
  hotaru gets them with the version bump in item 1.
- **Now shared**: `sanshoku/gpu` (the card's name, temperature and load) and
  `sanshoku/lhm` (CPU temperature from LibreHardwareMonitor, and what the
  machine has of it when the server does not answer). Measured on this
  machine: about 1 ms for a card reading after a 200 ms warm-up, and 6 to
  11 ms for a CPU reading.
- **Written in hotaru**: CPU load (`GetSystemTimes`) and memory
  (`GlobalMemoryStatusEx`), one call each, and the sentences shown when a
  source is missing. hayami has a CPU load reader to copy from and no memory
  reader.
- `internal/readings` and `internal/cooler` call these on Windows where they
  read `/proc` and hwmon on Linux. The `gpu.Reader` is kept for the life of
  the service and closed on shutdown.
- Any child process (`nvidia-smi`) starts with `CREATE_NO_WINDOW`. Without it
  a console flashes every two seconds once the service has no console.
- Cost stated and measured at the dashboard's two-second tick, as the cost
  rule requires. hayami's cadence is not hotaru's.

### Item 3: runs in the background

- The service built a second time with `-H windowsgui`, so logon does not open
  a console.
- A log file under `%LOCALAPPDATA%\hotaru`, with a size cap. Today the journal
  holds the service's output.
- A clean stop. `signal.NotifyContext` only sees console events. A hidden
  window receives `WM_CLOSE` and `WM_ENDSESSION` and cancels the context, so
  `state.Flush` runs at logoff.
- Autostart through a Startup shortcut. Upgrade renames the running binary,
  as hayami's installer does.
- Windows text for the remedies and for the window's Service page.

### Item 4: hotkeys

- `RegisterHotKey` for the scene bindings, on the hidden window's thread from
  item 3. A refused registration is reported the way a KWin claim is.
- `hotaru keys` and the window's binder work unchanged above the interface
  from item 1.
- To measure: numpad keys report different virtual keys with Num Lock off.
- Live criterion: a bound key applies its scene.

### Item 5: cooler telemetry and the Apex

- Live checks of the two sanshoku drivers listed "expected".
- A presence check for an idle canvas device on Windows. This is a sanshoku
  change first.
- Twin matching against the location strings OpenRGB reports on Windows.
- Contention with NZXT CAM and SteelSeries GG, measured and documented.

### Item 6: the Kraken's screen

- Measure which driver Windows binds to the bulk interface.
- A WinUSB backend in sanshoku through `winusb.dll` and `x/sys/windows`, no
  cgo, and `USBPath` filled on Windows nodes.
- hotaru needs no change if the driver then offers `screen`.
- This item can be dropped without affecting the others. The dashboard and
  pictures stay Linux-only until it lands.

### Item 7: release

- `scripts/install_windows.ps1` and a zip artefact.
- An icon resource generated with go-winres, as hayami does.
- `docs/architecture.md`, `docs/hardware.md` (a Windows column),
  `docs/packaging.md`, `docs/api.md` (where the socket is), README.

Items 2 and 3 can run in parallel after item 1. Item 4 needs item 3. Items 5
and 6 wait for phase 2, and item 6 needs item 5.

## Risks

- **No canvas device in phase 1.** The animator and canvas path run only
  against `canvastest` until phase 2, unless the F75 gains a lighting driver.
- **OpenRGB on this machine** needs elevation and a kernel driver for SMBus.
  Its device list here is unknown until it is installed.
- **WinUSB binding** may need a third-party driver installer. That would be the
  first step in hotaru's install that needs elevation.
- **OpenRGB elevation.** A server started elevated cannot be restarted by an
  unelevated hotaru. The restart route answers "not ours" there, which the
  code already models.
- **Vendor software.** CAM and GG write to the same devices. The inert rule
  holds, but the one-actor rule cannot be enforced against them.
- **LibreHardwareMonitor's web server** listens on every interface and accepts
  fan writes (hayami spec 036). hotaru reads loopback only and adds no
  firewall rule.
- **Non-atomic writes.** The stores write files in place. Defender briefly
  holding a new file is a known fault in the sibling repositories; a retry
  wrapper may be needed.

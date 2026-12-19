# hotaru (蛍)

*lights, cooler, action!*

**Version**: 2.4.1

RGB lighting and AIO cooler control for Linux and Windows, as a CLI, a
background service and a desktop GUI.

It drives every device itself, through
[sanshoku](https://github.com/ushineko/sanshoku): the lighting on the desk's
devices and, on Linux, an NZXT Kraken Elite and its LCD screen, over
`/dev/hidraw`, usbfs and I2C. The user can set colours down to individual fans, define scenes, put a
live dashboard on the cooler's screen, and bind it all to keys.

> **Status**: working on Linux: lighting, the cooler, its screen, scenes,
> the hotkeys, the CLI, the service and its API, and the window. Tested on two Linux machines with different hardware.
> **On Windows**: the AULA F75, scenes, the CLI, the window and the service
> work. The other lit devices are expected and not yet tested there. The
> cooler, readings and hotkeys do not work yet. See
> [What it runs on](#what-it-runs-on) and the [Roadmap](#roadmap).

## Contents

- [What it does](#what-it-does)
- [Install](#install)
- [Architecture](#architecture)
- [What it runs on](#what-it-runs-on)
- [Hardware: what works and how to help](#hardware-what-works-and-how-to-help)
- [Roadmap](#roadmap)
- [Where it comes from](#where-it-comes-from)
- [Documentation](#documentation)
- [Licence](#licence)
- [Changelog](#changelog)

## What it does

| | |
|---|---|
| **Lighting** | Drives the devices sanshoku supports directly, addressed by device, zone, LED range, or a segment. The user can label devices in plain words, e.g. "top fan red, bottom fan blue" |
| **Scenes** | A named set of colour assignments, an effect per device and what the screen shows, applied as a previewable unit. |
| **The cooler** | Coolant and CPU temperature, pump and fan speeds, read from the device directly. |
| **The screen** | The cooler's LCD: its own readout, an image, an animation, or a live dashboard rendered from the telemetry |
| **Hotkeys** | Scenes on global shortcuts: nine shipped on `Ctrl+Alt+Num1`–`Num9`, the shifted row left free. Only out of the box supported on KDE Plasma through a KWin script. Other desktop environments can have cli commands bound to their native hotkeys if needed. |
| **A window** | `hotaru-gui`: the machine's devices and zones drawn as a picture of what each is showing. A scene editor you point at a fan, a screen editor, a picture library, and the hotkey binder on the row that shows the key |

## Install

### Arch, and anything using the AUR

```console
$ paru -S hotaru hotaru-gui     # or hotaru alone, on a machine with no desktop
```

[`hotaru`](https://aur.archlinux.org/packages/hotaru) is one PKGBUILD building both, from the release tarball.

`hotaru` is the CLI and the service and needs no graphics stack, so it
installs on a headless box; `hotaru-gui` is the window. hotaru draws every
device it supports itself, through sanshoku, and needs no other daemon. See
[docs/packaging.md](docs/packaging.md).

Hotaru supports direct device integration with the NZXT Kraken Elite cooler: its LCD screen, its ring and its fans. Other cooler LCD screens are not currently supported by hotaru.

### Anywhere else

```console
$ go install github.com/ushineko/hotaru/cmd/hotaru@latest
$ go install github.com/ushineko/hotaru/cmd/hotaru-gui@latest   # needs cgo and OpenGL
```

The service unit, the desktop entry and the udev rule are in
[`packaging/`](packaging/) to copy into place. A release also carries built
binaries.

### Then, once (Linux)

```console
$ systemctl --user enable --now hotaru
$ loginctl enable-linger $USER    # so lighting comes back at boot, not at login
```

Starting the daemon and turning on the user
manager at boot is the prerequisite. `hotaru light health` will tell you if anything is missing.

The devices need no root. logind puts an ACL on a device the package's udev
rule tags, but the rule only applies to a device plugged in after it lands.
The first run after installing may want a reboot or
`udevadm trigger`. `hotaru light health` will report the devices it can see.

### Windows

There is no published Windows installer yet. Build one from a checkout with
Go and a C compiler for the window (MSYS2's UCRT64 gcc works):

```console
> make installer      # writes the installer to dist\
```

Run it as an administrator. It installs `hotaru.exe` and `hotaru-gui.exe` on
the `PATH`, a Start Menu entry for the window, and the Windows service
`hotaru`. The service starts with the computer as `NT SERVICE\hotaru` and
keeps its files in `%ProgramData%\hotaru`. Any user signed in at the machine
can use it, from the CLI or the window, with no flag.

hotaru draws the devices it supports itself and needs no other program. The
uninstaller keeps `%ProgramData%\hotaru`, so a reinstall puts the lights back
as they were. [docs/packaging.md](docs/packaging.md#windows-the-installer) has
the details.

### And then

```console
$ hotaru light list        # what it found
$ hotaru light set red     # it works
```

On a board with addressable headers, give each header with lights on it its
length: `hotaru light length <board>/<header>` lights it, and you move the
red end onto the strip's last light. `hotaru light fans` says a header holds
fans. Naming parts is optional: `hotaru light name <device>` goes through
them, and a scene can always say `device/zone`. The window's System section
has the same on each device's card. With no configuration at all, every
device hotaru finds is in scope and every decision comes from what the
hardware says about itself.

## Architecture

Three components: a resident service that owns the hardware, and a CLI
and GUI that are clients of it.

```mermaid
%%{init: {"theme":"base","themeVariables":{
  "background":"#202326",
  "primaryColor":"#292c30","primaryTextColor":"#fcfcfc","primaryBorderColor":"#3c4045",
  "secondaryColor":"#1d1f22","tertiaryColor":"#141618",
  "lineColor":"#a1a9b1","textColor":"#fcfcfc","titleColor":"#fcfcfc",
  "clusterBkg":"#141618","clusterBorder":"#3c4045",
  "edgeLabelBackground":"#202326","nodeTextColor":"#fcfcfc",
  "fontFamily":"Noto Sans, Segoe UI, sans-serif","fontSize":"14px"
}}}%%
flowchart TB
    KEY["global shortcut"] --> KWIN["KWin script<br/>KDE"]
    SM["systemd or the<br/>Windows service manager"] -->|"start · stop"| svc
    GUI["hotaru-gui"] --> API
    CLI["hotaru CLI"] --> API
    KWIN -->|"D-Bus: the only IPC<br/>KWin scripting has"| DOOR

    subgraph svc["hotaru serve — the only actor on the hardware"]
        API["HTTP/JSON API<br/>unix socket · /v1 · event stream"]
        DOOR["D-Bus door<br/>hotkeys only"]
        CORE["service core"]
        STATE["desired state<br/>one frame per device"]
        RECON["reconcilers<br/>re-assert · dashboard · keepalive"]
        MBOX["per-device mailboxes<br/>latest frame wins"]
    end

    API --> CORE
    DOOR --> CORE
    CORE --> STATE --> RECON --> MBOX
    CORE --> MBOX
    MBOX -->|"renderer + frame"| CANV["sanshoku drivers<br/>hidraw · I2C"]
    MBOX -->|"dashboard frames"| HID["cooler · hidraw + usbfs<br/>Linux"]
    CORE -->|"telemetry"| HID
    CANV --> LIT["lit devices"]
    HID --> COOL["cooler + LCD"]

    classDef s fill:#292c30,stroke:#3daee9,color:#fcfcfc
    classDef b fill:#1d1f22,stroke:#3c4045,color:#fcfcfc
    classDef h fill:#141618,stroke:#3c4045,color:#a1a9b1
    class API,DOOR,CORE,STATE,RECON,MBOX s
    class CANV,HID,SM b
    class LIT,COOL h
```

Salient design decisions:

- **The service is the only writer.** No shell ever holds a device handle. Two
  callers cannot fight over a device because there is only ever one caller.
- **The API is the contract.** HTTP and JSON over a Unix socket, in
  `$XDG_RUNTIME_DIR` on Linux and in `%ProgramData%\hotaru\run` for the
  Windows service.
- **Machine, not desktop scoped.** On Linux the service is a user unit with
  no session dependency. On Windows it is a service of the machine. Either
  way the lights come back at boot. hotaru waits for each device to appear before it puts the lights back.
- **The service reconciles state.** hotaru maintains the scene as an active daemon so devices can't drift or fail to configure.
- **It is fast.** Native Go device drivers, through sanshoku; the backend is REST over UNIX domain sockets. No external programs needed. No python needed.
- **Plays nice with others.** With nothing recorded, hotaru discovers your
  hardware and touches none of it until asked.
- **Designed to work out of the box.** Built in setup commands, config, and diagnostics. Implements reasonable defaults. 

Full detail is in [docs/architecture.md](docs/architecture.md).

## What it runs on

**Linux**, KDE Plasma 6.x. Developed on Arch/CachyOS but may work on other distros. You will have the best experience on KDE Plasma/CachyOS.

**Windows 11**, in part. The service, the CLI, the window, scenes and the
AULA F75 work, and the service runs at boot. The other lit devices are
expected through sanshoku and not yet tested; the RTX 4090's driver is Linux
only. Not yet:
the Kraken and its screen, readings for the dashboard, the hotkeys, and
putting the lights back after sleep. The port is tracked in specs 067, 071
and 072.

**Supported hardware is what sanshoku drives.** On the development desk that
is the NZXT Kraken Elite, the SteelSeries Apex Pro TKL Wireless Gen 3, the
AULA F75, an ASUS Aura mainboard (the Z790 Hero), the Corsair MM700, the
Keychron K4 HE, the MSI RTX 4090 Suprim Liquid X (Linux only) and the Logitech
G502 X PLUS. hotaru speaks to each device directly, with no daemon between
(specs 012, 075 and 076). [docs/hardware.md](docs/hardware.md) lists what has
actually been tested, and points at sanshoku's device list for everything else.

Nothing is assumed about your hardware. All features should work consistently everywhere. However, some functions such as the ability to display the LCD dashboards, pictures, and animated GIFs, require a supported cooler display.

## Hardware: what works and how to help

sanshoku's [device list](https://github.com/ushineko/sanshoku/blob/main/docs/devices.md)
puts every device in one of three places:

- **Tested**: run on real hardware, with the results recorded. The devices on
  the development desk are all here.
- **Expected**: the protocol is known from public sources, and the driver
  opens it, but nobody has run it yet. The MSI cards beside the RTX 4090, the
  Kraken 2024 Plus, more ASUS Aura controllers and the MM700 3XL are here.
- **Not listed**: hotaru does not open it at all.

**A device that is not listed is left alone.** hotaru writes nothing to it,
reports no error, and lights everything else as usual. Its own software, or
its last colour, stays in charge of it.

**Since 2.0 that includes devices only OpenRGB drove.** Before 2.0, hotaru
lit anything OpenRGB supported. It now drives every device itself, through
sanshoku, so a device sanshoku has no driver for stays dark in hotaru. Many
Corsair coolers and controllers are in that group. A device without a
sanshoku driver needs one written; see below.

### How to help

You do not need to write code to move a device forward.

- **You own an expected device:** install `sanshoku-bench` and send a
  [device report](https://github.com/ushineko/sanshoku/issues/new?template=device-report.yml).
  `scan` and `read` only read; the report says how to run the light test as
  well. One clean report moves a device from expected to tested.
- **Your device is not listed:** send the same report, with a USB capture of
  the vendor's own app changing a colour if you can make one. The report
  explains how. A driver starts from what the device is seen to accept.
- **hotaru lights a device wrongly, or not at all:** open an
  [issue here](https://github.com/ushineko/hotaru/issues/new/choose) with
  what `hotaru light list` and `hotaru light health` print.

Bench output never contains a serial number or a Bluetooth address. Code is
welcome too: [CONTRIBUTING.md](CONTRIBUTING.md) here, and sanshoku's own for
drivers.

## Roadmap

| Spec | | |
|---|---|---|
| 001 | Scope, migration contract, and the baseline: the service, its API, and lighting | **done** — [#1](https://github.com/ushineko/hotaru/issues/1) |
| 008 | The mapping wizard: naming a machine's lights by looking at them | **done** — [#10](https://github.com/ushineko/hotaru/issues/10) |
| 002 | Cooler telemetry behind the same API | **done** — [#2](https://github.com/ushineko/hotaru/issues/2), and replaced by [spec 012](specs/012-the-cooler-without-liquidctl.md): hotaru reads the cooler itself |
| 003 | The LCD and the dashboard | **done** — [#3](https://github.com/ushineko/hotaru/issues/3) |
| 004 | Scenes, preview and leases | **done** — [#4](https://github.com/ushineko/hotaru/issues/4) |
| 005 | The GUI on [fynedesygn](https://github.com/ushineko/fynedesygn) | **done** — [#5](https://github.com/ushineko/hotaru/issues/5), built out over specs 017 to 034 |
| 006 | Hotkeys and the cutover | **done** — [#6](https://github.com/ushineko/hotaru/issues/6) |
| 007 | Packaging and release | **done** — [#7](https://github.com/ushineko/hotaru/issues/7) |
| 067 | Windows: the service, the CLI and the window build and run | **done** — [#190](https://github.com/ushineko/hotaru/issues/190) |
| 071 | The AULA F75 | **done** — [#193](https://github.com/ushineko/hotaru/issues/193) |
| 072 | Windows: a service at boot, and an installer | **done** — [#202](https://github.com/ushineko/hotaru/issues/202) |
| 075 | Every device through sanshoku | **done** — [#211](https://github.com/ushineko/hotaru/issues/211) |
| 076 | OpenRGB removed | **merged** in 2.0; a live check with someone watching is open — [#215](https://github.com/ushineko/hotaru/issues/215) |
| — | Windows: readings, hotkeys, the Kraken, sleep and resume | not started |


## Where it comes from

The progenitor of this project is  `peripheral-battery-monitor`, a KDE tray widget for
peripheral battery levels that grew a cooling monitor, an LCD dashboard, an RGB
controller and a hotkey host. It was big and ugly, and this is not.

hotaru is a ground-up rearchitecture. Hardware learnings are carried over.

The cooler driver hotaru wrote for itself (spec 012) now lives in
[sanshoku](https://github.com/ushineko/sanshoku), a Go module of device
drivers shared with hayami. hotaru reads and draws on the Kraken through its
`nzxt` package (spec 059), and draws every lit device through sanshoku's
lighting capability, `lighting.Canvas` (specs 060 and 075). hotaru drove
lighting through [OpenRGB](https://openrgb.org/) until spec 076.

## Documentation

* [specs/](specs/) - design decisions and feature development, one file per
  change.
* [docs/architecture.md](docs/architecture.md) - the shape of the system and
  the decisions behind it.
* [docs/api.md](docs/api.md) - the HTTP and JSON API, route by route.
* [docs/hardware.md](docs/hardware.md) - what has been tested, and the known
  faults of particular devices.
* [docs/packaging.md](docs/packaging.md) - the AUR packages and the Windows
  installer.
* [docs/migration.md](docs/migration.md) - the move from
  `peripheral-battery-monitor`.
* [docs/gallery.md](docs/gallery.md) - what the window looks like, section by
  section. Kept out of this file on purpose: the About section renders this
  README, and a gallery of the window inside the window is a program showing
  pictures of itself.
* [docs/style.md](docs/style.md) - how the documents in `docs/` are written,
  and which of them have been converted. The specs, the changelog below and
  the doc comments in the Go source are left as they were written.
* [docs/credits.md](docs/credits.md) - the projects the device protocols were
  learned from and the libraries the program is built on, with their
  licences.

## Licence

MIT. See [LICENSE](LICENSE).

## Changelog

### 2.4.1 (2026-12-19)

- **Share a Razer device with a battery reader**
  ([sanshoku#126](https://github.com/ushineko/sanshoku/issues/126)). A Razer
  device keeps one reply, and hotaru's lighting frames took the replies meant
  for hayami's battery reads, so the mouse went missing from hayami. sanshoku
  0.8.0 holds the lock Razer programs share around each request and its reply:
  OpenRGB's named mutex on Windows, an `flock` on the node on Linux. A frame
  whose lock is held for 25 ms is skipped and the next one is sent.

### 2.4.0 (2026-11-30)

- **Reset the cooler when its screen stops drawing** (spec 088,
  [#249](https://github.com/ushineko/hotaru/issues/249)). After a night of
  failed frame writes, a Kraken's panel took every new frame and drew none of
  them. Only unplugging it fixed it. `hotaru device reset <name>`, the System
  section's Reset button on the cooler's card, and `POST
  /v1/devices/{name}/reset` now reset it over USB. hotaru finds it again and
  puts back the dashboard and the lights. The failed writes are fixed too:
  sanshoku 0.7.0 sends frames in 64 KiB transfers, which a busy machine can
  always allocate.

### 2.3.4 (2026-11-23)

- **The Effects dialog applies and saves** (spec 087,
  [#242](https://github.com/ushineko/hotaru/issues/242)). A change to a
  scene's effects showed on the hardware as it was picked, and was kept only
  after Save in the editor and Save again in the name form. A change that
  looked applied could be lost. Picks now change the draft only. Preview shows
  it until dismissed, and Apply saves the scene and puts it on the machine. A
  new scene is asked for its name first.

### 2.3.3 (2026-11-22)

- **No blink while a restore waits** (spec 086,
  [#240](https://github.com/ushineko/hotaru/issues/240)). A restore waiting
  for a recorded device that stayed away tried again every 30 seconds, and
  each try started every effect again, so every breathing device dropped to
  dark at once. It now looks for the device and writes nothing until one
  appears.

### 2.3.2 (2026-11-21)

- **Hardware effects on the Windows test machine's board and memory** (spec
  085, [#238](https://github.com/ushineko/hotaru/issues/238)). Drawn frame by
  frame, Breathing stepped on the MSI header's sixteen levels and the
  Vengeance memory's few frames a second. sanshoku now offers their own
  effects (the header's pulse, blink and colour cycle; the modules' Pulse and
  Fade), and the PawnIO helper runs them, so they breathe smoothly with
  nothing sent once set. sanshoku 0.6.2.

### 2.3.1 (2026-11-21)

- **A leader for the rest, and effects in step** (spec 084,
  [#236](https://github.com/ushineko/hotaru/issues/236)). Any device can lead
  the others, for a machine with no cooler: `lead: true` in its rule, its
  card's Leads the rest, or `hotaru light lead <device>`. Every device with no
  leader of its own follows it. An apply or a scene that gives several
  devices an effect now starts them all together, so a memory module already
  breathing no longer runs out of step with the rest.
- **Fixes:** an EVGA card's lights are its OpenRGB zones again (Front Logo
  and the rest), so scenes made under OpenRGB light it (sanshoku #118). On
  Windows, the PawnIO helper gives each device its own connection, so the
  board's frames no longer wait behind the memory's, and the memory is drawn
  again after a fault that left the bus lock held (sanshoku #120). sanshoku
  0.6.1.

### 2.3.0 (2026-11-20)

- **A PawnIO helper on Windows** (spec 083,
  [#234](https://github.com/ushineko/hotaru/issues/234)). An MSI board's
  RGB header and Corsair memory are reached through PawnIO, which serves
  only SYSTEM and administrators. The installer adds a second service,
  `hotaru-pawnio`, that runs as LocalSystem, holds those devices and draws
  what hotaru's service sends it, over a pipe only that service may open.
  It needs PawnIO installed (`winget install namazso.PawnIO`); the three
  signed modules it loads ship with hotaru, pinned by hash.

- **The test machines' devices** (spec 082,
  [#231](https://github.com/ushineko/hotaru/issues/231)). sanshoku 0.6.0's
  drivers draw a Gigabyte board's RGB Fusion 2 controllers, an EVGA RTX 30
  card, Corsair DDR5 memory, Razer mice and docks, and an MSI board's RGB
  header (Windows). The Linux test machine is lit without OpenRGB again. The
  udev rule adds Razer, the Gigabyte controller and the chipset's SMBus.

### 2.2.0 (2026-11-19)

- **Dashboards that move** (spec 081,
  [#228](https://github.com/ushineko/hotaru/issues/228)). On the Kraken
  Elite a dashboard's `motion` makes its changing numbers melt, morph or roll
  into the new value and its rings sweep or swing like a comet, at 20 frames
  a second. Only what changed moves. The trail drifts smoothly between
  samples, and its interval is the dashboard's (`trail.every`: 1, 2 or 5 s,
  1 by default, over the same five minutes). An animated picture behind a
  dashboard plays. Every dashboard frame on the Kraken Elite is now a Q565
  motion frame (sanshoku 0.4.0): 16-bit colour, tens of kilobytes where a
  full-colour frame was 1.2 MB. The window's editor and `hotaru dashboard
  save` set all of it, and the shipped dashboards do not move. A frame is now
  drawn in layers, which moved 3430 pixels of the shipped golden by one level.

### 2.1.0 (2026-11-18)

- **The dashboard is in full colour, sent as frames** (spec 080,
  [#226](https://github.com/ushineko/hotaru/issues/226)). hotaru paints every
  dashboard in full colour. On the Kraken Elite it sends the dashboard as
  streamed frames, as NZXT CAM does: a change shows within about a second, and
  photographs and gradients are no longer held to 256 colours. The firmware
  returns to its readout 30 s after a frame, so hotaru sends the same frame
  again every 25 s. The preview in the window and `hotaru dashboard preview`
  show the panel's format, a PNG for frames. The image library keeps a
  full-colour copy of each still picture added from now on, for dashboards;
  add a picture again from its original to get one. Pictures from `hotaru
  screen show` still go to the panel as GIFs. The shipped GIF moved at the edges of
  text (522 pixels).

- The README says what hardware works and how an owner can help: what
  tested, expected and not listed mean, that a device sanshoku has no driver
  for is left alone, and that since 2.0 that includes devices only OpenRGB
  drove. Issue forms in hotaru and sanshoku ask for what a device needs.
- The window's tests draw on one thread (spec
  [079](specs/079-gui-tests-one-thread.md),
  [#219](https://github.com/ushineko/hotaru/issues/219)). Fyne's test driver
  drew workers' hand-backs beside the test, and the text shaper panicked now
  and then; the tests now draw them on their own goroutine, pass every run,
  and report no race. The window itself is unchanged.

### 2.0.0 (2026-11-17)

- `hotaru light map` is replaced by commands that show their answer (spec
  [078](specs/078-replace-light-map.md),
  [#220](https://github.com/ushineko/hotaru/issues/220)). `light length`
  lights a header with its last light red, moved until it sits on the strip's
  end; `light fans` and `light strip` say what a header holds; `light name`
  names a part once it is seen lit, or goes through a device's parts. Each
  device's card in the window has Headers and Names. `light map` says what
  replaced it. A keyboard that cannot go dark, and a brightness, are set by
  hand in the rules.
- Effects follow across devices (spec
  [077](specs/077-effects-follow-across-devices.md),
  [#218](https://github.com/ushineko/hotaru/issues/218)). Every device hotaru
  draws runs the Kraken's fourteen effects, matched by eye beside the cooler;
  a rule's `follow` makes a device take its leader's effect, colours and
  speed, in step, and a device with one light takes its closest own effect.
  Firmware effects take all their colours and their speed, and one held in
  memory is put back after a restart. `hotaru light match` sets a device's
  `pace` by eye, from the CLI or a follower's card in the window, and `hotaru
  light follow` or the card's Follows sets what a device follows, written to
  the rules by the service. An effect with no colours of its own runs in the
  scene's, spread apart where they sit close. `shapes` says what a header
  holds. A `reassert` rule reaches a device hotaru draws. A device that
  refuses every frame is said in health, the list and the window, and opened
  again ([#221](https://github.com/ushineko/hotaru/issues/221)).
- OpenRGB is gone (spec [076](specs/076-remove-the-openrgb-backend.md),
  [#215](https://github.com/ushineko/hotaru/issues/215)). hotaru supports what
  sanshoku drives, and draws every device itself. `light rescan`, `light
  probe` and their routes are removed, with the `--openrgb` flag of `serve`.
  Health has three states: `no-devices`, `none-in-scope` and `healthy`.
  Status has no `connected`, `address` or `protocol`; a result has no
  `resized`, an attempt no `settled`. A request for a device hotaru does not
  draw is a 404. A rules file with `twin` still loads, and the key is ignored.
  Records and scenes made through OpenRGB still apply, through `formerly` and
  the zone fit.
- hotaru draws every device it supports through sanshoku, and OpenRGB is
  optional (spec [075](specs/075-every-device-through-sanshoku.md),
  [#211](https://github.com/ushineko/hotaru/issues/211)): the ASUS Aura
  mainboard, the Corsair MM700, the Keychron K4 HE, the G502 X PLUS and the
  MSI RTX 4090, beside the Apex, the F75 and the Kraken. Zones are named as
  OpenRGB named them; a header's length is a `lengths` rule; a record in
  OpenRGB's Direct restores in Static, fitted zone by zone to the new
  lengths; the keyboard's own effects come back. With no OpenRGB server and
  devices drawn, `hotaru light health` is healthy. The package no longer
  depends on `openrgb`, and the udev rules grant the new devices.
- The devices hotaru draws itself (the Apex, the F75, the Kraken's lights)
  work with no OpenRGB server: listed, lit by scenes and colours, and
  restored at start (spec
  [074](specs/074-sanshoku-devices-without-openrgb.md),
  [#210](https://github.com/ushineko/hotaru/issues/210)). The first step of
  retiring OpenRGB
  ([#212](https://github.com/ushineko/hotaru/issues/212)).
- hotaru draws the Kraken's ring and fans itself, through sanshoku, on the
  handle that reads its telemetry and draws its panel (spec
  [073](specs/073-the-kraken-drawn-through-sanshoku.md),
  [#208](https://github.com/ushineko/hotaru/issues/208)). OpenRGB's detector
  for the cooler is switched off. A rule's `formerly` keeps scenes written
  for OpenRGB's listing working. The 12 s resend of spec 070 is gone,
  because sanshoku stores the frame before the screen's readout puts the
  stored lighting back. The cooler's 14 firmware effects are listed and run
  from a scene's `effects` (sanshoku spec 025). Fixes
  [#206](https://github.com/ushineko/hotaru/issues/206).
- The README and the docs describe Windows: how to build and run the
  installer, what works there and what does not yet, and the Windows test
  machine in `docs/hardware.md`.
- hotaru runs as a Windows service, and ships a Windows installer (spec 072,
  [#202](https://github.com/ushineko/hotaru/issues/202)). The service starts
  with the computer as `NT SERVICE\hotaru` and keeps its files under
  `%ProgramData%\hotaru`. Any user signed in at the machine may use it. The
  CLI and the window find it with no flag. `make installer` builds the
  installer with fynstall 0.2.7. One package, `internal/host`, hides which
  service manager started hotaru, and `internal/systemd` became
  `internal/services`, with a Windows half for OpenRGB's service. Nothing
  changes on Linux.
- The first step of a Windows port (spec 067,
  [#190](https://github.com/ushineko/hotaru/issues/190)). The service, the
  CLI and the window build on Windows and their tests pass there. Files go
  under `%APPDATA%\hotaru` and `%LOCALAPPDATA%\hotaru`, the socket is
  restricted to its user by its access list, and a lost OpenRGB server is
  recognised from the errors Windows reports. `hotaru serve` in a terminal
  drives lights through OpenRGB. Readings from the machine, hotkeys, running
  in the background and an installer are not there yet. Nothing changes on
  Linux. fynedesygn moves to 0.1.96.
- `docs/hardware.md` says to use any OpenRGB release except 1.0. The 1.0
  release sends a write from hotaru to the wrong device, or nowhere, once a
  device has left its list
  ([#191](https://github.com/ushineko/hotaru/issues/191)). OpenRGB 1.1 fixes
  it.
- `docs/hardware.md` says that on Windows, LibreHardwareMonitor starting
  after OpenRGB stops an MSI board's strip, and that restarting OpenRGB
  brings it back ([#197](https://github.com/ushineko/hotaru/issues/197)).
- `make build` and `make gui` name their output `.exe` on Windows.
- The AULA F75 is lit through its 2.4 GHz receiver (spec 071,
  [#193](https://github.com/ushineko/hotaru/issues/193)). Its own effects are
  modes like any other: `light set purple` keeps the effect the keyboard runs
  and makes it purple, and a scene can name an effect and a colour. The
  effect and colour are stored in the keyboard, so hotaru writes them only
  when a person asks, at most once in two seconds, and never to reconcile or
  preview. hotaru's own effects draw frames over the keyboard's, and a still
  frame is sent again before the keyboard takes its lights back. After a
  power cycle, which loads the factory settings, hotaru puts the effect and
  colour back. `light list` marks the keyboard's own effects with `*`.

### 0.1.29 (2026-10-28)

- The Kraken's ring is sent its colours again after the cooler's screen
  changes hands (spec 070, [#24](https://github.com/ushineko/hotaru/issues/24)).
  The firmware can turn one ring LED green some seconds after the screen goes
  to its own readout, and only a later frame clears it. hotaru now sends the
  ring its recorded frame 12 s after the service takes the screen, and 12 s
  after each switch to the readout somebody asks for. That the same fix covers
  the green seen after a reboot is inferred, not yet tested.
- sanshoku 0.1.16. The dashboard no longer leaves the screen for the
  firmware readout about every 8.5 minutes to make room, which was the most
  frequent cause of the green LED (sanshoku spec 021).

### 0.1.28 (2026-10-27)

- A board's addressable headers get their size back after a restart (spec
  069, [#194](https://github.com/ushineko/hotaru/issues/194)). OpenRGB 1.1
  did not read the zone sizes 1.0 had saved, so an ASUS board's headers came
  up at 0 LEDs. hotaru wrote the colours to the one LED left and reported the
  board restored. hotaru now records each zone's size with the colours, and
  a restore resizes a zone that came back smaller. `light health`, `hotaru
  reconcile` and the service log name a device whose colours no longer fit.

### 0.1.27 (2026-10-12)

- The Kraken's ring no longer loses writes (spec 068,
  [#24](https://github.com/ushineko/hotaru/issues/24)). (Corrected: this
  entry also said the ring no longer stuck on one green LED. That green had
  a second cause, the screen's switch to the readout; see spec 070.) hotaru sent a
  mode packet before every frame. OpenRGB 1.0 finishes a mode change on
  another thread, and the frame behind it interleaved with it on the ring's
  channel. A device already in Direct now takes the frame alone, and a frame
  after a mode change waits 120 ms for it to settle. See
  [docs/hardware.md](docs/hardware.md).

### 0.1.26 (2026-10-06)

- Lights that wash out can be corrected (spec 066,
  [#186](https://github.com/ushineko/hotaru/issues/186)). A graphics card's
  LEDs showed a pale colour close to white, while the fans showed it as
  written. A `colour` rule pushes a device's saturation and value toward
  100% and curves each channel. A scene keeps the colour that was meant, so
  matching lights look the same in the editor too. See
  [docs/hardware.md](docs/hardware.md#lights-that-wash-out).

### 0.1.25 (2026-10-06)

- Colouring from the Scenes editor does what it says (spec 064,
  [#183](https://github.com/ushineko/hotaru/issues/183)).
  - A colour for the whole device or a whole zone replaces the colours set
    inside it. A scene's lines were written out sorted, so a mouse mat's
    per-light lines were applied after the whole-mat colour and hid it.
    Lines now keep the order they were set in, and the newest shows.
  - The editor draws each light in the colour that covers it, including a
    whole-device colour. Editing a one-light line such as `Mouse LEDs[5]`
    edits that light, not its zone.
  - The service remembers the scene applied last across a restart. Saving
    that scene lights it again, and no longer needs a second apply.
  - Make a scene spreads a device's one-light zones across the picture. A
    mat whose edges and logo are separate zones no longer comes out in one
    colour three times.
- The cooler's screen comes back after the service restarts (spec 065,
  [#184](https://github.com/ushineko/hotaru/issues/184)). hotaru records what
  the panel was last asked to show and puts it back when the cooler attaches:
  a picture, the readout, or the dashboard. The System card's Scene and
  Screen no longer read empty after a restart. Showing a stored picture, or
  one sent with `hotaru screen show`, now updates Screen too. `hotaru status`
  prints the scene and the screen, as the window does.

### 0.1.24 (2026-10-05)

- The service no longer hangs when the OpenRGB server dies in the middle of
  a request (spec 063, [#181](https://github.com/ushineko/hotaru/issues/181)).
  The SDK does not wake a request whose socket closes, so the request waited
  forever and held the connection's lock. Health, status and the reconnect
  of spec 058 all waited behind it. Every request now has a five-second
  deadline, and one that runs out marks the connection gone, so the service
  redials and restores. A caller that hangs up no longer abandons a request
  halfway, which could leave a healthy connection unusable.

### 0.1.23 (2026-10-04)

- Drop a picture on Screen or Scenes (spec 062,
  [#179](https://github.com/ushineko/hotaru/issues/179)). The picture is kept
  in Pictures first, with the same questions. Then the window offers the
  saved screens as layouts, each drawn with the picture behind it. On Screen
  the editor opens on a new screen with that layout and the picture behind
  it. On Scenes, Make a scene opens; "Make it" saves the screen and a scene
  that shows it, with the lights from the picture. A file the library
  already holds is used rather than kept twice: the library records the
  SHA-256 of each file it converts (`source_sha256` in `GET /v1/images`).
  `hotaru image scene --screen <name>` makes a scene from a picture that
  shows a saved screen.

### 0.1.22 (2026-10-01)

- Every mode its colours. A scene's effect carries a list of colours, and
  each mode says how many it takes: a firmware mode as OpenRGB reports it
  (a graphics card's Breathing takes two, a cooler's up to eight, a stick of
  RAM's Color Shift exactly two), and hotaru's own renderers as they draw
  them. Breathing on a canvas device takes up to four, one breath each;
  Spectrum and Rainbow Wave take up to eight and move through them. Several
  colours fill a firmware mode's slots in order, and reconcile puts every one
  back. The scene editor and Make a scene show a colour picker per slot.
  Make a scene gives an effect that takes colours the picture's most
  prominent ones, shows them before the scene is made, and marks them
  `colours_from: picture` so a recolour picks them again; colours somebody
  chose are kept. `--effect-colour device="#ff0000,#0000ff"` sets several from
  the terminal, and `hotaru image colours` and `hotaru dashboard colours`
  print what a picture or dashboard would give. A scene with one colour is
  written exactly as before, and a scene with several still reads in an older
  build in its first colour (spec 061,
  [#177](https://github.com/ushineko/hotaru/issues/177)).

### 0.1.21 (2026-10-01)

- Scenes written before a canvas device existed light it again. A picture
  scene colours a keyboard's OpenRGB listing light by light, and hotaru no
  longer writes that listing once it draws the keyboard itself, so the
  keyboard dropped out of every such scene and an effect chosen for it did
  nothing. The colours are now carried to the canvas device by key name, a
  whole-listing colour becomes a whole-device one, and the scene editor and
  effect picker no longer offer the handed listing as a second device
  (spec 060).

### 0.1.20 (2026-10-01)

- Effects hotaru draws itself, for a keyboard that has none of its own. The
  SteelSeries Apex Pro TKL Wireless Gen 3 offers OpenRGB two modes, Direct
  and Onboard, because its vendor's software draws every effect on the PC and
  streams the frames. hotaru now does the same through sanshoku's
  `lighting.Canvas`: the board is listed as a device whose modes are Static,
  Breathing, Spectrum, Rainbow Wave and Off, and a scene names them as it
  names any firmware mode. A scene that does not move is one frame, because
  the board holds its last frame; a moving one streams at 56 ms, the pace of
  the vendor's own software, and a `frame_interval` rule changes it. OpenRGB's
  listing of the same board is shown as handed over and is never written to,
  matched by its hidraw path or by a `twin` rule where OpenRGB's location has
  gone stale. Stopping hotaru leaves the last frame showing; `hotaru light
  release <device>` and a button on the device's card in the window hand the
  lighting back to the firmware. A board that reboots, as the Apex does
  whenever OpenRGB exits, is attached again and its scene put back. The
  package's udev rule now tags SteelSeries hidraw nodes `uaccess` (spec 060,
  [#172](https://github.com/ushineko/hotaru/issues/172)).

- `docs/credits.md`: the projects the device protocols were learned from
  (liquidctl, OpenRGB, the kernel) and the libraries the program is built on,
  with their licences.

- The cooler is driven through [sanshoku](https://github.com/ushineko/sanshoku)
  rather than hotaru's own copy of the driver. The protocol, the node search,
  the panel claim, the image placement and the push floor moved there with
  their measurements, and hayami reads the same cooler through the same code.
  `internal/cooler` is now an adapter of under two hundred lines, and the
  dashboard asks the panel for its push floor rather than keeping the table
  itself (spec 059, [#169](https://github.com/ushineko/hotaru/issues/169)).

- A cooler unplugged while the service runs is let go and found again. The
  service used to hold the dead handle until it was restarted; now the device
  reports that it has gone, the cooler is detached as absent, and the same
  wait that finds it at boot finds it again, with the dashboard drawing on it
  once more (spec 059).

- The CPU temperature is read from sanshoku's list of sensors, which adds
  AMD's `k10temp` and `zenpower` after Intel's `coretemp` (spec 059).

### 0.1.19 (2026-09-29)

- A device unplugged and plugged back in can be recovered, and says so rather
  than leaving somebody to work it out. OpenRGB detects hardware once, when it
  starts, so a device replugged since then leaves the server holding a
  connection to a node the kernel has removed: it stays in the listing with its
  LED count and its modes, every write succeeds, and nothing lights. Health
  reported `6 of 6 devices are in scope` for as long as it went unnoticed.
  There is now a state for it that names the device, and
  `hotaru light rescan` -- in the window as "Look for replugged devices" --
  restarts the server and puts the lights back
  (spec 058, [#167](https://github.com/ushineko/hotaru/issues/167)).

- The service reconnects to a server that went away. It retried only until its
  first success and then stopped watching, so any OpenRGB restart -- an
  upgrade, a crash, the bounce above -- left it holding a socket to a process
  that no longer existed, and recovering meant restarting hotaru as well as
  the server. A connection now knows when it has gone, which is the socket
  rather than the answer: a missing device, an absent mode and a frame of the
  wrong length are answers, and all three are left alone (spec 058).

- A system unit is bounced where this user already holds that one command
  without a password, and gets the command to type where they do not. Nothing
  in this asks for a password, at a terminal that may be nobody's (spec 058).

- Telling a dead connection apart is done by the command line and the window
  rather than by the service, which is the one verdict about the machine that
  is not the service's. Reading another process's descriptors has to happen in
  that process's mount namespace, and the service runs sandboxed into one of
  its own -- where the descriptor directory lists every entry and then refuses
  to resolve any of them. The first attempt took that for an answer and
  reported that it had looked and found nothing wrong. The unit is unchanged:
  the six options that would have to go to make it work there include the one
  whose comment records it catching an earlier bug (spec 058).

### 0.1.18 (2026-09-26)

- Scenes, screens and pictures can be renamed, and a screen can be copied
  under another name. A name in hotaru is a key -- the map key in `scenes.yml`,
  the map key in `dashboards.yml`, the filename in the image directory -- so
  changing one by hand lost whatever pointed at the old name, silently. A
  rename now carries its references with it and says how many it moved: the
  keys bound to a scene, the scenes naming a screen, the screen the panel
  draws, and a picture's path in every scene and background that names it.
  Shipped entries are refused, because their names are in the binary; cloning
  a screen is what to do with one instead, and is the same dozen decisions
  with a different picture behind them (spec 053, [#157](https://github.com/ushineko/hotaru/issues/157)).

- A draft being edited changes through the same path a saved scene applies
  through. The window took a preview lease once and then wrote each change to
  the plain lighting route, which has no effects in it at all, so the first
  change to any draft took a keyboard out of its effect and into Direct --
  invisibly, because a keyboard in Direct lit in the scene's colours looks
  like one doing what it was told (spec 054, [#158](https://github.com/ushineko/hotaru/issues/158)).

- An effect's colour survives arriving from an all-lit scene. The packet
  carries the mode and its colour together and the device takes them as two
  operations, so it keeps the colour when it is already in the mode and loses
  it when it is arriving -- which is why the mode is written twice. The second
  packet only works with a gap before it, and finding that took sending
  hotaru's own packets from outside hotaru, one variable at a time, and
  looking at the keyboard after each: the frame's position, the frame's
  contents and the speed field all looked like the cause and were each ruled
  out. Three earlier attempts are reverted with it. A device already in the
  mode is written once and does not wait, so the re-assert loop and an
  editor's keystrokes cost nothing (spec 057, [#162](https://github.com/ushineko/hotaru/issues/162)).

- A mode showing a colour of its own is asked whether it is displaying the
  colour it was given, rather than the colour of a frame it was never going to
  show. Every apply of an effect with a colour concluded the device was not
  showing its frame and paid for a settle -- a pause and a second write --
  for hardware doing exactly what it was told (spec 057).

### 0.1.17 (2026-09-25)

- An effect's colour survives arriving from an all-lit scene. Between two
  scenes that both name an effect it was right; coming from a scene where the
  keyboard was in Direct, the mode was entered and its colour was not, and
  nothing hotaru could read said so -- the mode read back as active holding
  the colour it was given. A scene built to disagree with itself (every key
  blue in the buffer, green in the mode's colour slot) showed green, so the
  buffer was never the cause and the transition was: the packet carries the
  mode and its colour together, and the keyboard honours the colour only when
  it is already in the mode. The packet goes again after the frame now, which
  makes the second one that case. Spec 010 from the other side, and only for
  the modes that cannot show a frame (spec 052, #153).

### 0.1.16 (2026-09-25)

- An effect a scene names is applied even when the scene gives that device a
  colour per LED. Resolution read the frame first and discarded every mode
  that could not carry it, so a keyboard asked for a hundred colours and a
  reactive mode was lit in the colours, reported as applied, and left in
  Direct with the effect nowhere. An effect is a decision about the device and
  the colours are what it runs in, so the frame is what gives way -- reduced
  to the colour most of it is. Re-assertion had the same hole one step later
  (spec 050, #148).

- An effect has a colour and a speed of its own. A mode that shows one colour
  was lit in whatever the frame reduced to, which is a reduction and not a
  choice; a scene can name both now, in the file, the CLI (`--effect-colour`,
  `--effect-speed`) and the API. `Device: Mode` still means what it meant and
  is still what gets written where nothing else was set, so scenes on disk are
  unchanged (spec 051, #149).

- The editor offers one colour for a device under a one-colour effect, in
  place of its zones and its lights, and a speed where the mode has one.
  Drawing a hundred keys as targets for a mode that shows one of them is a
  promise the hardware refuses. The scene's own colours are kept and come back
  when the effect comes off, and "Make a scene" gives such a device one
  representative colour from the picture (spec 051, #149).

- Desired state keeps everything a device was recorded with. The snapshot
  copied devices field by field, so a field added to the record was dropped
  from every copy of it: the mode's own colour and speed were remembered and
  then lost, and a re-assert put the right mode back in the wrong colour
  (spec 051, #149).

### 0.1.15 (2026-09-24)

- The big number has a size of its own, over the readings'. One size scaled
  the arrangement's proportions together, which spec 037 chose deliberately;
  this is for the desk that wants the relationship changed, and shrinking the
  headline is how the rows under it get room. Unset is the readings' size, so
  nothing anybody has saved changes (spec 048, #144).

- A pair takes the room it reserved, so a third digit moves nothing. `8% ·
  52°C` and `100% · 100°C` put their separator, their units and their digits
  in different columns: spec 044 packed the widths it measured rather than
  the ones it reserved, which held each number's edge against the separator
  and let everything else wander. A number is held against the right of its
  reservation now, so the slack falls outside the pair on the left and
  between the separator and the figure on the right, where nothing is drawn
  (spec 049, #144).

- Nothing is drawn where the bezel covers it. The frame is square and the
  panel is not: at the height a stacked headline's digits begin, the circle
  allows 461 pixels where the rectangular inset allowed 576, so `48% · 100°C`
  put 127 inked pixels outside the circle and `48% · 38°C` put none. The
  headline is fitted to the width its band has inside the circle. A paired
  stacked headline loses about a sixth of its height, which is the part that
  was behind the bezel (spec 048, #144).

### 0.1.14 (2026-09-24)

- A pair is fitted to the shape it is drawn in. `48% · 100°C` hung past the
  headline's inset and into the bezel while `48% · 38°C` sat well inside it:
  the fit laid every field end to end, and the drawing centres the separator
  and packs each half outward, so the wider half decides both sides. The two
  agree only when the halves are the same width. Reserved widths rather than
  measured ones, so the headline does not change size as a temperature passes
  a hundred. It costs about two pixels of digit height and cannot overflow at
  any value this machine can report (#140).

### 0.1.13 (2026-09-24)

- The cooler is waited for rather than opened once. A `uaccess` udev rule
  grants its ACL to an active seat session, and `enable-linger` starts the
  service with the machine -- sixteen seconds before the login that makes the
  device openable, on the machine this was found on. Opened once, that
  failure was permanent: after a reboot the lights came back and the panel
  did not, until somebody restarted the service. It now keeps looking, on the
  backoff the OpenRGB server waits on, and says so once rather than every
  tick (#136).

- Saving a scene lights it again when it is the one the machine is showing.
  Saving used to write the file and nothing else, so editing the scene on your
  machine and pressing Save left the lights as they were, and the remedy was
  to apply another scene and come back. Saving a scene nobody is showing still
  writes a file and leaves the machine alone. `hotaru scene save` is fixed by
  the same line, because the join is in the service rather than the window
  (#134).

  A save over a preview no longer repaints the old colours either. Ending a
  preview puts the devices back to desired state, and the save is what puts
  the edit there.

### 0.1.12 (2026-09-23)

- A trail of a reading that has not moved is drawn along the floor of its
  band rather than across the middle of it. The band invents a range when a
  reading has none, and centring the invented one put a steady coolant at
  mid-height with the wash filling half the band: a quiet machine drew a
  solid bar on every screen. Anchored at the lowest value it saw, a steady
  reading is a thin line and any movement lifts it off (spec 046, #124).

### 0.1.11 (2026-09-23)

- Every screen draws where its readings have been. Five minutes of it, in the
  band each arrangement leaves empty, as a line with the area under it filled.
  Each point is the mean of the readings that arrived in its five seconds,
  because a processor that reads 51, then 82, then 60 within six seconds
  cannot be drawn from one sample per point. A bucket nothing arrived in is a
  gap rather than a zero (spec 046, #124).

  The band takes two: one growing from the bottom and one hanging from the
  top, inverted, so GPU and CPU can share it and be told apart by which way
  they hang. The editor chooses both, and whether the band is drawn at all. A
  dashboard that says nothing draws its headline's own reading.

- A scene's line shows what it puts on the panel, beside the colour it puts
  on the lights. The row said it in words -- `screen: berserk-slide` -- which
  is a name somebody has to remember the look of. Nothing is drawn for a
  scene that leaves the screen alone, one that asks for the cooler's own
  readout, one naming a picture or a dashboard that is gone, or on a machine
  with no panel to draw on (spec 047).

- The documents in `docs/` are being converted to plain technical English:
  plain verbs, the active voice, the simple present, no idiom or metaphor,
  and a ceiling of thirty words in a sentence. The rules are fynedesygn's,
  which takes them from ASD-STE100 without claiming to comply with it. A
  document opts in by name when somebody has read it against the rules, and
  all six are now on that list. The specs, this changelog and the doc
  comments in the Go source are left as they were written: they carry
  argument and a record, which is the part these rules serve least well. See
  [docs/style.md](docs/style.md).

- fynedesygn 0.1.43.

### 0.1.10 (2026-09-23)

- The screen editor's second button shows rather than saves. `Save` and `Save
  and show it` both wrote the dashboard and both closed the editor, so the
  word somebody reaches for when they want to look at their work saved it as a
  side effect. `Show` draws the draft on the panel, writes nothing, and leaves
  the editor open: asking to see a thing is not asking to stop editing it. It
  is a still, and the editor says so (spec 045, #120).

- The readings size applies to a stacked dashboard's numbers. The word column
  took the wider of the widest label and a fixed 160 pixels and the numbers
  were fitted to what was left, which with big labels is a band they cannot
  fit at any size -- so they were drawn at the floor at 50%, 100% and 150%
  alike. The numbers ask first now and the words take what is left, down to a
  floor, drawn at a size that fits it rather than through the figures beside
  them (spec 045, #120).

- A unit stands a hair off the number it belongs to. Spec 044 packed the two
  as one run and `12%` came out reading as a single token (spec 045, #120).

### 0.1.9 (2026-09-23)

- A dashboard can show what each number is measured in, beside it. `12% ·
  63°C` rather than a label reading `CPU % · °C` above a value reading `12 ·
  63` and an eye that has to pair the halves off in order. One per half,
  because a pair is exactly the case where the two are measured differently.
  Drawn small and on the separator's line, because at the headline's size a
  full-size `%` reads as a second number. Off by default, so nothing anybody
  has changes (spec 044, #116).

  With units on, a slot with no label of its own stops carrying the unit --
  it is beside the number now. An author's own label is never touched.

- The stacked rows line their separators up. Each row sized its own first
  number, so `2709 ·` and `12 ·` put their dots in different columns and four
  rows read as a table with a bend in it. Every field is now as wide as the
  widest of that field across every row: one dot column, one right edge, one
  size. A row with fewer fields aligns from the left, under the other rows'
  first numbers rather than their second (spec 044, #116).

### 0.1.8 (2026-09-22)

- The window can aim at a keyboard's lock keys. A rule names which of its
  segments are switches rather than decoration, and the editor gives them a
  row of their own -- a hundred-key zone is drawn as twenty-four blocks of
  four or five keys, so Caps Lock was a fifth of a block somebody would be
  guessing at. The CLI could always address it; the window could not
  (spec 043, #110).

  The colour is the scene's, not the rule's: one scheme wants the toggles
  shouting and the next wants them lighting like the rest of the board. The
  rule says only which lights they are.

  ```yaml
    - match: "keychron"
      segments:
        caps: {zone: "Keyboard", leds: [55, 55]}
      toggles: [caps]
  ```

  **Why a colour and not a dark key**: this keyboard paints its lock keys
  white while they are engaged, over whatever is written, and will not give
  them up -- deliberately, since an indicator software can switch off is one
  that will be off when it matters. So hotaru does not try. It gives that
  white something to be seen against.

- fynedesygn 0.1.39. A top navigation is drawn in the header rather than in a
  strip of its own beneath it, so the window in that shape is a row shorter
  and does not say the program's name twice; and every dialog closes from its
  corner, which the screen chooser and the colour wheel both get for free.
  Nothing to set, and the left-hand navigation is unchanged.

### 0.1.7 (2026-09-22)

- The big number stops moving while it renders. It was one centred string, so
  every character shifted when the character count changed -- `9` to `10`,
  `99` to `100` -- and on a pair both halves moved whenever either did. The Go
  fonts are tabular, so nothing moves because of *which* digits are drawn;
  each number is given a field as wide as it can ever need and drawn
  right-aligned in it, so the digits already there stay put and the new one
  arrives beside them. Padding the string with spaces would not do it: a space
  is 44 pixels against a digit's 88 (spec 042, #106).

- A centred pair hugs its separator, growing outward from it, and a paired
  headline keeps clear of the panel's edges. Both found by rendering it and
  looking: right-aligning both halves left a blank character each side of the
  dot, and reserving three characters a side made the assembly wide enough to
  touch both edges (spec 042, #106).

- **` · ` is the default separator** rather than ` / `. A dashboard that never
  set one will draw the dot from now on; one that set a separator keeps it.
  The shipped labels follow (spec 042, #106).

### 0.1.6 (2026-09-22)

- A dashboard slot can show two readings. CPU load and CPU temperature are one
  thought, and `11 / 59` under a label saying `CPU % / C` answers it in the
  room one number used to take. Every slot, not only the big one; the
  separator is the author's, defaulting to ` / `; colour and the headline's
  ring grade on the first of the pair, so the order says what the colour
  means (spec 041, #102).

- **The unit line under every value is gone, and your panel will change on
  upgrade.** It was taken from the readings package and editable nowhere,
  which is one line spent saying something the author never chose. The label
  says it now: a slot with no label of its own reads `CPU °C` rather than
  `CPU` with `°C` beneath it, and one that has a label says exactly what its
  author wrote. A saved dashboard whose author wrote a label without a unit
  will say less than it did; there is no migration, because rewriting
  somebody's labels for them is a worse answer than this paragraph
  (spec 041, #102).

- Memory usage is a reading, as a percentage and in gigabytes, from
  `/proc/meminfo`. `MemAvailable` rather than `MemFree`: free memory on a
  machine that has been up an hour is small on every Linux box, because the
  kernel spends what nobody is using on cache, and a panel drawing that would
  read alarming on a healthy machine (spec 041, #102).

- The stacked rows are set as a table: the words hard left, the numbers hard
  right, and one point size for the column settled by the widest number in
  it. Centred in their own bands they were ragged down the column -- "2709 /
  90" is fifty pixels wider than "12 / 63", so four rows were four left edges
  and four right ones. A wide label pushes the numbers across rather than
  being drawn through them (spec 041, #102).

- A value too wide for its band is drawn smaller rather than over its
  neighbour. `column`'s comment has recorded a four-digit pump reading
  colliding with the next column since spec 013, fixed at the time by making
  the font smaller for every dashboard; a pair makes overflow certain rather
  than an edge case (spec 041, #102).

- The shipped `load` and `cooling` dashboards pair their readings, and all
  four carry their units in their labels. **The default screen therefore
  moves**, which breaks spec 023's promise that a machine upgrading and
  touching nothing sees exactly what it saw. That is deliberate: there is no
  version of removing a line that leaves the default screen alone, and keeping
  the line alive for the shipped four would have kept the promise by keeping
  the redundancy in the screens most people are looking at (spec 041, #102).

- Dragging the colour wheel no longer floods the devices or sticks the window.
  The picker's throttle measured the gap from the moment a send *started* and
  then made the send synchronously on the UI thread, so the gap was spent
  inside the send: hardware slow enough to need spacing got none, and the
  wheel ran a continuous back-to-back apply loop. The gap is measured from the
  previous send's completion now, one apply is in flight at a time, colours
  produced during it collapse to the latest, and the last one is never the one
  dropped. The sliders and the number boxes went through the same funnel
  unlimited (spec 040, #100).

- The scenes section's `picker` field was never assigned, so `stopPicking` had
  been nilling a permanent nil and `Detach` had been doing nothing since the
  field was added. Both go. `Detach` stays as an empty method because the shell
  calls it before every rebuild and two things have now been put there by
  mistake; its comment and a test that holds it empty are the point of it
  (spec 040, #100).

- Numpad shortcuts do not fire on a machine whose keyboard is shared over
  deskflow. Everything else about them works: the script loads, the actions
  register, and invoking one applies the scene. Non-numpad bindings work
  there. Documented in
  [docs/hardware.md](docs/hardware.md#the-numpad-over-a-shared-keyboard);
  forwarded keyboards commonly lose modifier and lock state, which is a class
  of problem rather than one tool's bug.

### 0.1.5 (2026-09-22)

- A gallery: [docs/gallery.md](docs/gallery.md), one image per part of the
  window, captured by `tools/screenshot.sh` rather than by hand. `make
  screenshots` refreshes the set. `hotaru-gui` takes `--section` and
  `--scheme` for it, which is also a way to open the window where you want it
  (spec 039, #97).

- The status bar follows the machine on every section. It was repainted when
  a section was rebuilt, and a section that watches little is never rebuilt --
  so a new window sat on Pictures reading "0 of 0 devices" with six of them in
  scope. Found by the gallery, in its first run (spec 039, #97).

### 0.1.4 (2026-09-22)

- The scene editor sets what each device does with the colours. A scene has
  carried a mode per device since spec 015 and only the wizard ever asked; the
  window could do less than `hotaru scene write --effect`. Each row says what
  the device is doing now, because "leave it alone" means nothing on its own
  (spec 038, #94).

- A scene's style can be given to other scenes. `hotaru scene style <from>
  <to>...`, and the same from the editor. It replaces rather than merges, and
  a wrong name changes nothing at all (spec 038, #94).

- `hotaru image scene --effect` and the window's "Make a scene" take effects.
  A picture says what colour each light should be and nothing about the mode a
  device runs. Recolouring keeps them (spec 038, #94).

- Create opens on Scenes, then Pictures, then Screen. A picture becomes a
  screen and a screen goes in a scene exactly once per picture; the scene list
  is what the window gets opened for.

- A build that is not the release says so: `0.1.3-1a2b3c4-dev` unless HEAD is
  on the version's tag with a clean tree. Packages stamp their own version and
  are unaffected.

### 0.1.3 (2026-09-21)

Both found by building the package, whose `check()` runs the test suite.

- Opening the screen editor no longer edits the screen. Two of the new
  choosers did not check whether anything had moved, so drawing the form wrote
  a font into the dashboard and requested a frame (spec 037).

- The window's tests wait for the work they start. Fyne's test driver runs
  `fyne.Do` inline, so a goroutine outliving its test shaped text while the
  next test drew, and the shaper panicked. It failed one package build in
  three.

### 0.1.2 (2026-09-21)

- The screen builder sets the lettering: the font, and a size, a colour and an
  outline for the labels and the readings separately. Size is a percentage of
  what the arrangement draws, so its proportions survive. The coolant keeps
  its own green, amber and red, because that colour carries the alert
  thresholds (spec 037, #88).

- A picture with more colours than a GIF holds no longer draws nothing. The
  palette was 33 interface colours plus up to 236 from the picture, which is
  269, and the encoder's error was discarded: a busy photograph came back as a
  zero-byte frame (spec 037).

### 0.1.1 (2026-09-21)

Everything here was found by installing 0.1.0 on a second machine.

- A key that is not on the numpad can be bound from the window. Every shipped
  key is a numpad key, and the chooser offered only those eighteen, so a
  machine without a numpad had nine shortcuts it could not press.
  `hotaru keys bind` always took any sequence (spec 035, #83).

- A picture dropped on the window lands on the part that takes it. "Pictures"
  stopped being a section when it moved under Create, and asking for it by
  that name sent the window to the service page (spec 036, #84).

- On fynedesygn v0.1.38, whose `Shell.Select` now ignores a title no section
  has instead of navigating to the first one.

- The service makes its own directories. `ProtectHome=read-only` grants a
  `ReadWritePaths` entry only if the directory already exists, so a fresh
  install could not create `~/.local/share/hotaru` and the first picture
  failed with "read-only file system" (spec 007).

- A service with no image library says why. The reason was in the startup log
  and nowhere the user would look.

### 0.1.0 (2026-09-21)

The first tagged release: lighting through OpenRGB down to a single LED, a
liquid cooler read and driven directly, its screen showing a picture or a live
dashboard, scenes on global shortcuts, a mapping wizard, and a window for all
of it.

- The window's hold on the hardware has a test, against a real service: the
  lease is taken once and kept across colours, and releasing it puts the
  lights back (spec 018).

- The AUR package, the udev rule that lets the service open the cooler without
  root, and an Install section in this README. Without the rule hotaru finds
  the cooler and cannot open it, so lighting works and telemetry and the
  screen do not (spec 007, #7).

- Pictures are a grid of tiles rather than a column of cards. The grid reflows
  to the window's width, and thumbnails are drawn from the shared cache and
  decoded off the drawing thread (spec 034, #77).

- Listing pictures does not decode them. `Image.Frames` was counted with
  `gif.DecodeAll`, which decompresses every frame of every file: 110 MB of
  animation took 1.28 seconds, and the window requests that list whenever the
  Pictures section is drawn. Counting image descriptors takes 0.019 seconds
  (spec 034, #77).

- System states which display was found: the panel the cooler model has,
  "none" for a cooler without one, or the panel and the reason it cannot be
  reached. `hotaru cooling` reports the same (spec 032, #73).

- A screen that will not open is an absence rather than a fault. Previously
  every scene reported a permission error permanently, and the dashboard loop
  retried every two seconds for the life of the service. The lights still
  work, the loop stops after one refusal, and screens can still be built and
  previewed (spec 032, #73).

- `hotaru scene adopt` copies the pictures scenes point at into the library, so
  they can be chosen in the window and survive the original moving. The
  original file is left in place (spec 033, #74).

- Colours taken from a picture can be pushed apart. The mean of each slice is
  weighted by chroma, and a separation slider scales each colour away from the
  picture's average hue. `hotaru scene recolour` does it at the terminal, and
  a dashboard works as a source the same way a picture does (spec 029, #70).

- Pictures, Screen and Scenes are one entry called Create, and Cooling is part
  of System. System also states what is loaded: the scene last applied and
  what the panel is showing, refreshed on the poll rather than rebuilt
  (spec 030, #71).

- A row's buttons sit beside its content rather than at the window's edge: 4
  pixels from the last column against 1,471. Every column holds a width, so
  rows line up down the list (spec 031, #72).

- The screen chooser opens immediately. It requested the pictures and
  dashboards once for the list and again for every line in it, 30 round trips
  on the drawing thread; the list is now fetched once and refreshed on
  arrival. Its thumbnails line up with the options (spec 031, #72).

- The window has an Appearance section: the scheme, the font, the text size
  and the interface scale.

- Tables in the About section render as tables, from fynedesygn v0.1.34.

- A scene's shortcut is changed from the row that shows it. The chooser offers
  every key with what it currently holds. Moving one is an unbind and a bind,
  and binding reinstalls the desktop's script, which carries the scene name
  rather than the key (#66).

- Dialogs holding a list open at most of the window, through fynedesygn's
  `dialogs.Roomy`.

- Choosing a dashboard takes the screen back. Anything that puts a picture on
  the panel holds the dashboard, and only asking for the dashboard releases
  it. Saving a dashboard does not take the screen (#64).

- Thumbnails are decoded once, small, and shared. The Pictures section cached
  file bytes and handed them to Fyne, which decodes a GIF in full to draw a
  96-pixel square. A minute of switching sections peaks at 271 MB of live heap
  against 444 MB, with images down from 202 MB to 21.6 MB (spec 027, #60).

- Ctrl+1 to Ctrl+9 switch sections, from fynedesygn's shell.

- A scene's lines are a list rather than a column. A scene naming lights
  individually has 225 of them, each seven objects Fyne measured on every
  layout. Resizing the editor with that scene loaded fell from 9.16 s of CPU
  in a 25-second drag to 6.10 s, and from 18.84 s before this work
  (spec 026, #59).

- Resizing the scene editor costs half what it did. Each light block was a
  rectangle with an invisible button over it, five objects per block; they are
  `widgets.Swatch` now, one widget each. A 25-second drag fell from 18.84 s of
  samples to 9.16 s (spec 025, #57).

- The window is built without Fyne's thread-safety check, which was 82% of the
  CPU of a window drag: Fyne calls `runtime.Stack` on every canvas refresh to
  identify its goroutine. Resize work fell 3.8x. Safe because
  `internal/gui/thread_test.go` fails the build if anything inside a `Perform`
  callback touches the interface unwrapped. Use `make install`; `go install`
  misses the tag (spec 024, #55).

- The window can be profiled. `HOTARU_PPROF=:6060 hotaru-gui` serves
  `net/http/pprof` on loopback, under a soft 512 MiB ceiling that `GOMEMLIMIT`
  and `HOTARU_MEMLIMIT` override. Both come from fynedesygn's `profiling`
  package, whose
  [performance guidance](https://github.com/ushineko/fynedesygn/blob/main/docs/performance.md)
  covers reading the output.

- The cooler's screen is configurable. Named dashboards, saved and switched
  like scenes: four arrangements, any of the nine readings per slot with its
  own label, rings that each track a reading, four themes, a caption, and a
  starfield, plain colour or picture background. Text over a picture is
  outlined. `hotaru dashboard list|show|save|use|preview|delete`, an editor in
  the window with a live preview, and `screen: dashboard:quiet` in a scene so
  one keypress changes the lights and the screen together (spec 023, #52).

- Five more readings: CPU and GPU utilisation, the pump and fan duty cycles,
  and fan RPM. `hotaru readings` prints all nine with their units. A reading
  is looked up by name, because a dashboard slot holds a name (spec 022, #51).

- Branding: the byline is "lights, cooler, action!", and the bulb's filament is
  an italic H rather than a zigzag that read as an N. A firefly kanji was tried
  and rejected: it draws well at 128 pixels and smudges at 22 (#49).

- The window has an About section, and it is this README: embedded, with the
  architecture diagram rendered at build time and a link to the project.
  `make generate` renders the diagrams (spec 021, #49).

- A scene can be deleted from the window, except a shipped one.

- A scene from a picture. `hotaru image scene <picture> <name>`, and the same
  in the window, lights every zone with the picture's own colours, read across
  the image rather than averaged, and puts the picture on the panel. Each
  slice is weighted by how much colour it carries (spec 020, #47).

- A dropped stack of files all arrives. Four photographs used to process the
  first and discard the rest; they queue now, and more than one is a question:
  four pictures, or one slideshow (spec 020, #47).

- Pictures for the cooler's screen. `hotaru image add <name> <file>` converts
  any JPEG, PNG or GIF to the 640x640 GIF the panel takes, cropped to the
  middle, and keeps it under `$XDG_DATA_HOME`. The window has the same, with a
  file chooser, drag and drop, and a preview of the conversion before anything
  is kept (spec 019, #5).

- The palette is chosen from the picture rather than fixed. Plan 9's 256
  colours spend half their entries on colours a given photograph does not
  contain (spec 019).

- A scene can name a stored picture for the screen, chosen in the editor
  alongside the dashboard and the cooler's own display (spec 019, #5).

- The GUI has a scene editor: click a device or a zone in the picture, give it
  a colour, show the draft on the hardware, save it with a name. Three states
  rather than two: a draft lives in the window, a preview is on the hardware,
  and saving makes it a scene (spec 018, #5).

- Editing a scene keeps what the editor does not edit. A scene's effect per
  device and its screen state pass through untouched (spec 018).

- `POST /v1/preview` previews a scene that was never saved, and `hotaru scene
  preview kraken=red keychron=black` does the same from a terminal. `--detach`
  leaves it up under a token instead of holding it (spec 018, #5).

- `hotaru-gui` has an icon: a lit bulb, flat and geometric because it is drawn
  at 22 pixels in a panel more often than at 128 in a launcher. It ships as a
  desktop entry named for the window's app_id and an SVG in the icon theme,
  which KDE needs before it will draw either (spec 017, #5).

- `hotaru-gui` offers every navigation shape fynedesygn has: labels, icons
  alone, or hidden, on the left or along the top (spec 017, #5).

- `hotaru-gui`, the window: a Service section with health and its remedies, a
  System view drawing every device with its zones proportional to their LED
  counts and in the colours they are showing, and the cooler's numbers beside
  them. A client like the CLI: it holds no device handle, and a test over the
  import graph asserts it (spec 017, #5).

- The window keeps view state in `gui.yml` and nothing else. The service owns
  the rules, the scenes and the desired state (spec 017).

- An image that is not the panel's size is scaled to fit before it is sent. The
  cooler displays nothing at all for an image of the wrong size, with no error
  on either side, which had silently blanked five of the development machine's
  nine LCD animations (spec 016).

- An image larger than four megabytes reaches the cooler's screen. usbfs takes
  one contiguous kernel allocation per transfer, so a bulk write is split into
  one-megabyte pieces. Four of the development machine's nine animations are
  between 9 and 20 MB and none had ever been sent (spec 016).

- Scenes on hotkeys. Nine shipped scenes — red, green, blue, purple, cyan,
  orange, white, magenta and off — on `Ctrl+Alt+Num1` to `Num9`, read out of
  `peripheral-battery-monitor`'s own configuration rather than reinvented.
  `Ctrl+Alt+Shift+Num1..9` are left free (spec 016, #6).

- `hotaru keys` states what is bound, what is reserved, and what else holds
  those sequences, which is the fault that makes a shortcut register
  successfully and then do nothing. `hotaru keys release` removes another
  program's stale entries, in the user's own process rather than the service's.
  `hotaru keys bind` and `unbind` change what a key does (spec 016, #6).

- The KWin script is installed on every appearance of KWin rather than once at
  start-up: the shortcuts live exactly as long as the loaded script, so a KWin
  restart used to take them silently (spec 016, #6).

- A scene can turn the lights off. "Off" resolves the device's own Off mode and
  handles the keyboard that treats black as a dead backlight (spec 016, #6).

- A machine with no cooler does not report a problem when a scene names a
  screen state. Absence is an ordinary answer, and all nine shipped scenes name
  one (spec 016).

- Scenes: `hotaru scene write`, `apply`, `preview`, `save`, `list`, `show` and
  `delete`. A scene is colours addressed at whatever depth was meant, an effect
  per device, and what the cooler's screen shows, applied as a unit and kept,
  so it survives a reboot and hardware that forgets. A scene that says nothing
  about the screen leaves it alone (spec 015, #4).

- `hotaru scene preview` shows a scene without keeping it, and hotaru stops
  re-asserting colours to the devices it covers so the draft is not corrected
  underneath. The preview ends when the command does, including when it is
  killed, and the lights return to what was last applied. `hotaru preview`
  states who holds one; `hotaru preview release` ends it (spec 015, #4).

- A re-assert restores the mode as well as the colours. Invisible while every
  scene was a solid colour, and wrong as soon as one carries an effect
  (spec 015).

- The README, the architecture diagram and the hardware page no longer state
  that the cooler is reached through liquidctl, or that CPU temperature comes
  from OpenLinkHub. Neither has been true since spec 012.

- The cooler's screen shows a live dashboard: coolant temperature with a
  severity-coloured ring, the processor, the graphics card and the pump, over a
  starfield. `peripheral-battery-monitor`'s design, ported constant for
  constant. hotaru pushes only when the picture would differ and never faster
  than the panel settles, a floor set by the encoded frame size. 0.6% of one
  core, measured (spec 013, #3).

- `hotaru screen dashboard` puts the dashboard back after `hotaru screen show`
  or `hotaru screen readout` has taken the panel. The screen holds one picture,
  so it has one author at a time (spec 013, #3).

- `hotaru screen` puts a picture on the cooler's panel, sets its brightness and
  orientation, and hands it back. hotaru hands it back on exit too, so a
  machine no longer running it is not left showing a stale picture
  (spec 012, #2).

- `hotaru cooling` reads the liquid cooler without liquidctl: coolant
  temperature, pump and fan, over `/dev/hidraw` in about two milliseconds
  against 105 through a Python interpreter. A machine with no cooler says so
  and everything else is unaffected (spec 012, #2).

- The wizard ends by offering to light the machine with what it just learned.
  A device named for the first time has no remembered state, so a first run
  used to finish with a written file and a dark keyboard (#34).

- `hotaru light map --devices`, with nothing after it, offers the list to pick
  from. Device names are the hardware's own, long enough to mistype, and a
  mistyped one maps nothing while appearing to work.

- The wizard waits for the hardware before asking what is visible, and asks
  what it never asked before: whether the lights actually go off, what to do
  when they do not, and whether a device that can be dimmed should be. A
  keyboard that takes its lighting back when told to go dark is found and
  recorded rather than leaving `hotaru light off` quietly not working
  (spec 014, #20, #25).

- `hotaru light health` names the OpenRGB unit the machine actually uses. A
  later candidate overwrote an earlier one, so a machine with the user unit
  installed but stopped was told to start the system one (#30).

- A frame is written one request per zone rather than one for the whole device.
  An NZXT cooler's two channels are independent controllers behind one USB
  endpoint, and a single array spanning both was never delivered together: one
  channel held a stale colour, frames rendered torn along a chain of fans, and
  a run of writes stopped the device responding for minutes (spec 011, #24).

- The mode packet is sent on every write, including to a device already in that
  mode. It looks redundant and is the commit: suppressing it stopped an NZXT
  cooler changing colour at all (spec 010, #23).

- `--preview` on `hotaru light set` and `hotaru light off`: write a colour to
  the hardware without making it the state the machine returns to (#18).

- A solid colour is set on the mode as well as on the device's buffer, where
  the mode carries its own. Without it a device showed the colour its vendor
  last stored there: asked for purple, an NZXT cooler lit three radiator fans
  red and every check reported success. hotaru also prefers a mode whose colour
  it sets per LED, because that is the one it can read back and verify
  (spec 009, #16).

- The wizard asks how many things are chained on a part only where that part is
  a line of lights. A keyboard's keys are addressable and are not a chain
  (spec 008, #15).

- The mapping wizard: `hotaru light map` lights one thing at a time and asks
  what is visible, and the names given become the ones used. Tested end to end
  on a machine the author has never seen (spec 008, #10).

- Desired state, and the reconciler that restores it: at boot, when a device
  wakes having forgotten, and when a server hands devices back with no colour.
  A fresh install remembers nothing and so writes to nothing.

- `hotaru light probe`, `status`, `reconcile` and `reload`; per-device write
  queues where a newer request replaces a waiting one rather than queueing
  behind it; and the systemd user unit, which depends on no OpenRGB unit and no
  desktop session.

- `hotaru serve` and the CLI: the service on its Unix socket, `/v1` for health,
  devices and lighting, and `hotaru light list|set|off|health` as its first
  client. The client commands import no device package, which a test asserts.

- Spec 001: project scope, the migration contract from
  `peripheral-battery-monitor`, the KDE hotkey rules, and the baseline of
  service, API and lighting
  ([#1](https://github.com/ushineko/hotaru/issues/1)).

- The architecture and the packaging plan, decided ahead of implementation.

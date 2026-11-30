# The API

hotaru's service serves HTTP and JSON over a Unix socket at
`$XDG_RUNTIME_DIR/hotaru/hotaru.sock`. It opens no TCP listener. The socket's
`0600` permissions are the whole of the authentication, and adding a port
would mean inventing an authentication scheme for a program that changes the
colour of lights.

On Windows a file mode says nothing, so the socket's access list does the
same job. The installed service listens at
`%ProgramData%\hotaru\run\hotaru.sock`. Its list lets any user signed in at
the machine connect, and no service or network sign-in (spec 072). A
`hotaru serve` in a terminal listens at
`%LOCALAPPDATA%\hotaru\run\hotaru.sock`, with one entry, for its user. The CLI
and the window look for the installed service first. `XDG_RUNTIME_DIR`, when
set, wins on both systems.

**This is an interface, not a convenience.** The CLI is its first client, the
window is its second, and a future Go rewrite of the battery monitor is
intended as its third. Changing a field here breaks those clients.

Everything on the wire is something a person could have typed: targets such as
`kraken/fan-top`, and colours such as `#ff8800` or `red`. The service parses
them, so a client needs no knowledge of devices at all.

Somebody recorded the transcripts below rather than writing them by hand. The
reads come from a live service on the development machine, and the write comes
from the test suite against in-memory devices. Each one fixed a behaviour
before any consumer depended on it, which is why they are recorded here.

## GET /v1/health

Why nothing is happening, in a sentence written for a person. Three states,
each with its own remedy: `no-devices`, `none-in-scope`, `healthy`.

```console
$ curl -s --unix-socket $XDG_RUNTIME_DIR/hotaru/hotaru.sock http://hotaru/v1/health
{
  "state": "healthy",
  "detail": "6 of 6 devices are in scope",
  "devices": 6,
  "in_scope": 6,
  "version": "0.0.0"
}
```

A recorded device whose LED count differs from its recorded colours stays
`healthy`, because hotaru can still drive it. `detail` names it with both
numbers, and `remedies` says to check the header's `lengths` rule (spec 075).

`health` answers when nothing else can, which is why it is a route of its own.
With no device found, it says what to check: that the device is one hotaru
supports, and that its udev rules are installed.

```json
{
  "state": "no-devices",
  "detail": "hotaru has found no device to draw on.",
  "remedies": [
    "Check that the device is one hotaru supports: docs/hardware.md lists them.",
    "Check that hotaru's udev rules are installed (packaging/60-hotaru.rules); without them a device is found and cannot be opened."
  ],
  "devices": 0,
  "in_scope": 0,
  "version": "0.0.0"
}
```

## GET /v1/devices

Every device hotaru draws, with what it shows and whether hotaru drives it. `in_scope` is here so that one listing answers "why did nothing happen to
this one?" without a second call.

```console
$ curl -s --unix-socket $XDG_RUNTIME_DIR/hotaru/hotaru.sock http://hotaru/v1/devices
{
  "devices": [
    {
      "name": "MSI GeForce RTX 4090 Suprim Liquid X",
      "leds": 1,
      "modes": ["Off", "Direct", "Rainbow Wave", "Magic", "Color Cycle", "..."],
      "active_mode": "Direct",
      "zones": [
        { "name": "GPU", "first": 0, "count": 1 }
      ],
      "colours": ["#ff5500"],
      "one_colour": ["Static"],
      "coloured": {
        "Breathing": { "least": 1, "most": 2 },
        "Color Cycle": { "least": 1, "most": 3 }
      },
      "paced": { "Rainbow Wave": { "slowest": 0, "fastest": 255, "now": 127 } },
      "in_scope": true
    }
  ]
}
```

`one_colour` and `paced` are asked of the mode rather than of the device,
exactly as `dimmable` is: a keyboard paints a hundred keys in Direct and shows
one colour in a reactive mode, and it is the same keyboard. A client drawing an
editor needs both before it draws, so that a colour per light is offered where
the device can show one and not where it cannot. `paced` gives each mode's own
range: the numbers come from the mode and go back to it, and `slowest` may be
the larger of the two on a driver that counts down.

**`coloured` is how many colours of its own each mode takes** (spec 061).
`least` is how many the mode needs and `most` is how many it accepts. A mode
that takes a colour per light is not listed, because its colour is the frame.
A firmware effect takes one colour, or none where it draws its own. A
renderer's counts are its own. An editor
draws one colour picker per slot from this. `one_colour` still says which
modes show one colour of their own in place of the frame.

`colours` is what each light shows, as the colour that was meant. For a
device with a `colour` rule, the service writes a corrected colour and lists
the one it was asked for (spec 066).

A zone is a contiguous run in device LED order, as the device's driver names
it. A segment named in the rules file appears in `segments`. A device
whose colour hotaru rewrites on a timer carries the interval in `reassert`.

**Every device is a canvas device**: hotaru draws it itself (specs 060 and
075). It carries `canvas`, which says what the drawing is doing, and
`led_names`, its own names for its keys. Its `modes` are hotaru's renderers.
With `drawing` false the device is holding the one frame it was sent.
`failing` says why every frame to it has failed for 2 seconds or more: it is
not showing what it is said to draw. After 10 seconds hotaru opens it again,
and `health` names it (#221). A name a
rule says the device was formerly called (spec 073) is listed too, with
`handed_to` naming the device that draws it, and hotaru writes nothing to it.

A canvas device with effects of its own (spec 071) lists them first in
`modes`, and names them again in `stored`. Choosing one writes the device's
storage. While one shows, `active_mode` is that effect and `canvas.own` is
true. `canvas.watch` is the power-cycle watcher on such a device:
`answering`, and `asked` and `put_back` as RFC 3339 times.

```json
{
  "name": "AULA F75",
  "leds": 80,
  "modes": ["Off", "Fixed on", "Respire", "...", "Self-define",
            "Static", "Breathing", "Spectrum", "Rainbow Wave"],
  "active_mode": "Ripples shining",
  "stored": ["Off", "Fixed on", "Respire", "...", "Self-define"],
  "canvas": { "device": "AULA F75", "effect": "Ripples shining", "drawing": false,
              "frames": 0, "own": true,
              "watch": { "answering": true, "asked": "2026-11-10T21:40:12-08:00" } },
  "in_scope": true
}
```

```json
{
  "name": "SteelSeries Apex Pro TKL Wireless Gen 3",
  "leds": 85,
  "modes": ["Static", "Breathing", "Spectrum", "Rainbow Wave", "Off"],
  "active_mode": "Rainbow Wave",
  "zones": [{ "name": "Keys", "shape": "grid", "first": 0, "count": 85 }],
  "one_colour": ["Breathing"],
  "coloured": {
    "Breathing": { "least": 0, "most": 4 },
    "Spectrum": { "least": 0, "most": 8 },
    "Rainbow Wave": { "least": 0, "most": 8 }
  },
  "paced": {
    "Breathing": { "slowest": 0, "fastest": 100, "now": 50 },
    "Spectrum": { "slowest": 0, "fastest": 100, "now": 50 },
    "Rainbow Wave": { "slowest": 0, "fastest": 100, "now": 50 }
  },
  "led_names": ["A", "B", "C", "..."],
  "canvas": { "device": "SteelSeries Apex Pro TKL Wireless Gen 3", "effect": "Rainbow Wave",
              "drawing": true, "interval": "56ms", "rate": 17.8, "frames": 1068 },
  "in_scope": true
}
```

`/v1/health` lists the same `canvas` object for every canvas device, under
`canvases`.

A renderer needs no colours of its own. Breathing breathes the frame's
colour without them, and one breath per colour in turn with several.
Spectrum goes round the colour wheel without them, and round the colours
given with them. Rainbow Wave is the full rainbow without them, and a moving
gradient through the colours given with them.

Each zone has a `shape`: `single`, `line`, `ring` (a fan), `grid` (a keyboard)
or `set` (lights in no order, a mouse's). `parts` are the lights of each fan
in a zone where the device counts them, and `max` is the most lights a zone
whose length is set may have. A device whose own effects are kept in storage
that wears says `writes_storage` (spec 077). `follows` is the device a
device's rule follows, `leads` is a device whose rule says it leads the rest
(spec 084), and `pace` its pace per effect, by the effect's name in lower
case. `named` lists the device's named parts, with the zone and the
lights each covers.

## POST /v1/lighting/apply

`colour` sets everything in scope. `assignments` are the exceptions. `off`
turns devices off rather than colouring them black, which is a different thing
on hardware with a backlight. `devices` narrows the request to named hardware.

`preview` writes without remembering. What it lights is not what the machine
restores at boot. That is how `hotaru light length` and `light name` light a
part while somebody looks, without it becoming their configuration. `hotaru light set
--preview` does the same thing from the command line.

```console
$ curl -s --unix-socket $XDG_RUNTIME_DIR/hotaru/hotaru.sock \
    -H 'Content-Type: application/json' \
    -d '{"colour":"blue","assignments":[{"target":"ASUS/Addressable 1[0:0]","colour":"red"}]}' \
    http://hotaru/v1/lighting/apply
{
  "results": [
    {
      "device": "ASUS ROG MAXIMUS Z790 HERO",
      "applied": true,
      "mode": "Static",
      "attempts": [
        {
          "mode": "Static",
          "accepted": true,
          "active": "Static",
          "showing": true
        }
      ]
    }
  ],
  "changed": 1
}
```

Each attempt is a mode tried and what reading the device back found. A mode
the device does not take moves hotaru to the next candidate, and every
attempt is recorded, so that a user learns what their hardware does.

`pace` trims the pace of each named device's drawn effect for this request
only, by any part of the device's name: `{"maximus": 1.2}` is a fifth slower.
`restart` starts every effect in the request again from its beginning. `hotaru
light match` sends both while somebody matches a pace by eye (spec 077).

A device whose rule says `follow` takes its leader's effect, colours and speed
whenever a request gives the leader one. A device whose rule says `lead` is the
leader of every device whose rule names no leader of its own (spec 084). The
request names an effect for the follower to override it. The leader is written
first, and every effect in the request restarts, so they start in step. A
request that gives more than one device an effect restarts them all as well,
leader or not.

`changed` counts the devices that changed, so a client exits non-zero without
counting the results itself. **A request that changed nothing does not report
success.** Three devices skipped for three good reasons is still a scene that
lit nothing.

Each result is one of three things, and they are kept apart deliberately:

| Field | Means |
|---|---|
| `applied` with `mode` | written, and confirmed by reading the device back |
| `skipped` | the device cannot express this, and why. Not a failure, not worth retrying |
| `handed_to` | with `skipped`: the device that draws this hardware, for a name it was formerly called. The same device listed twice, so a count leaves it out |
| `error` | the hardware went wrong |

## GET /v1/status

What the service *is*, rather than what it can see. `health` answers "why is
nothing happening". This route answers "what is running, and what does it
remember".

```console
$ curl -s --unix-socket $XDG_RUNTIME_DIR/hotaru/hotaru.sock http://hotaru/v1/status
{
  "version": "0.0.0",
  "rules_file": "/home/you/.config/hotaru/hotaru.yml"
}
```

`remembered` lists the devices hotaru puts back. It is absent above because
that is a fresh install that nobody has asked for anything. Such an install
restores nothing, which is why installing hotaru cannot disturb lighting that
was configured elsewhere.

`scene` is the scene applied last, and `showing` is what the cooler's panel
was last asked to show. hotaru keeps both in its state file, so they survive
a restart. When the cooler attaches, hotaru puts the panel back the way
`showing` describes: a picture, the cooler's own readout, or the dashboard.

## GET /v1/scenes

Every saved scene. A scene holds colour assignments addressed at whatever
depth somebody meant them, an effect per device, and what the cooler's screen
shows.

```console
$ curl -s --unix-socket … http://hotaru/v1/scenes
{
  "scenes": [
    {
      "name": "evening",
      "assignments": [
        { "target": "kraken",   "colour": "#201040" },
        { "target": "keychron", "colour": "#100820" }
      ],
      "effects": {
        "keychron": {
          "mode": "Solid Reactive",
          "colour": "#0000ff",
          "speed": 127
        },
        "graphics": {
          "mode": "Breathing",
          "colour": "#ff2000",
          "colours": ["#ff2000", "#2040ff"],
          "colours_from": "picture"
        },
        "kraken": "Breathing"
      },
      "screen": "dashboard"
    }
  ]
}
```

`screen` is `dashboard`, `readout`, or a path to a GIF. **When it is absent,
the scene says nothing about the screen, and applying it changes nothing about
the screen.** A lighting scene must not remove somebody's dashboard because
its author never considered the panel.

`effects` names a mode the device advertises, keyed by any part of the
device's name. **Either a mode's name on its own, or an object naming the mode
with the colour and speed to run it at** -- both forms are read, and the short
one is written wherever nothing else was set.

An effect is written even when the scene gives that device more colours than
the mode can show: the mode is the thing being asked for, and the frame is what
gives way. Such a mode is lit in `colour` where the scene names one and in the
colour most of the frame is otherwise. `speed` is in the device's own units,
within the range `paced` gives for that mode, and is ignored by a mode that
advertises no speed.

**An effect with several colours lists them in `colours`**, first to last
(spec 061). The first is also written as `colour`, so an older hotaru runs
the effect in its first colour. One colour is written as `colour` alone, as
before. The colours fill the mode's slots in order, up to `most` in
`coloured`. Fewer than `least` repeat the last one. One colour fills every
slot the mode has, so a mode that takes two shows that colour twice.

`colours_from: picture` marks colours that hotaru picked from the picture or
dashboard the scene was made from. `POST /v1/scenes/{name}/recolour` picks
those again. Colours without the mark are somebody's choice, and a recolour
keeps them.

A name the device does not have costs the effect rather than the scene, and
appears in that device's `problems`, as does a colour that will not parse.

## PUT /v1/scenes/{name}

Writes a scene under a name, replacing one already there. The body is a scene
without its name, which comes from the path.

hotaru applies a scene's assignments in order. Where two cover the same light,
the later one shows. Saving the scene that was applied last lights it again.
hotaru keeps that scene's name in its state file, so this also works after a
restart.

## DELETE /v1/scenes/{name}

Removes one. Deleting a scene that is not there is not an error.

## POST /v1/scenes/{name}/rename

Renames a scene, and repoints every key bound to it. The body is
`{"to": "dusk"}`.

A rename is a rename plus every reference to the old name. A key names the
scene it fires, and the script installed into the desktop carries the name
rather than the key, so a rename that left the binding behind would leave a
keypress firing a scene that is not there.

The reply says what else changed:

```console
$ curl -s --unix-socket … -X POST -d '{"to":"dusk"}' \
    http://hotaru/v1/scenes/evening/rename
{
  "from": "evening",
  "to": "dusk",
  "keys": 1,
  "changed": "1 key updated"
}
```

A shipped scene cannot be renamed: its name is in the binary, and there is
nothing in a file to move. Renaming onto a name that is taken is refused, and
nothing is written.

## POST /v1/scenes/{name}/capture

Saves what the lights are showing now, under a name, from desired state. The
body may carry `screen`, which is what the saved scene should say about the
panel.

## POST /v1/scenes/{name}/apply

Lights a scene. hotaru records it as what the machine should show, so it
survives a reboot and hotaru writes it again to hardware that forgets.

```console
$ curl -s --unix-socket … -X POST http://hotaru/v1/scenes/evening/apply
{
  "scene": "evening",
  "results": [
    {
      "device": "NZXT Kraken 2024 ELITE Series RGB",
      "applied": true,
      "mode": "Direct",
      "attempts": [ { "mode": "Direct", "accepted": true, "active": "Direct", "showing": true } ]
    },
    {
      "device": "Keychron K4 HE",
      "applied": true,
      "mode": "Solid Splash",
      "attempts": [ { "mode": "Solid Splash", "accepted": true, "active": "Solid Splash", "showing": true } ]
    }
  ],
  "screen": "dashboard"
}
```

### Previewing

`{"preview": true}` lights the scene **without meaning it**. hotaru records
nothing, and suspends its rewrite timer for the devices the scene covers. That
timer exists to correct hardware that forgets, and it must not correct the
person looking at a draft.

A preview is a lease, and it ends when its holder does. There are two ways to
hold one, and a client uses whichever it already has:

- `{"preview": true, "hold": true}` sends the response as soon as the draft is
  up and **keeps the request open**. The lease is that connection. The kernel
  reports the socket closing, which is the client going away, and no clock is
  involved. `hotaru scene preview` works this way, so `kill -9` on it puts the
  lights back.
- `{"preview": true}` alone gives the lease an expiry that the holder renews.
  This is for a client that cannot sit on a connection.

```console
$ curl -s --unix-socket … -X POST -d '{"preview":true,"holder":"a shell"}' \
    http://hotaru/v1/scenes/loud/apply
{
  "scene": "loud",
  "results": [ … ],
  "preview": {
    "token": "3d87ebe9ee7025f8",
    "scene": "loud",
    "holder": "a shell",
    "devices": ["NZXT Kraken 2024 ELITE Series RGB", "Keychron K4 HE"],
    "expires": "2026-09-20T18:39:00.918882713-07:00"
  }
}
```

No `expires` means the lease is bound to a connection instead.

A device showing a draft carries that draft in `GET /v1/devices`. Without it,
a device whose rewrite timer is suspended looks exactly like one that is
behaving:

```console
$ curl -s --unix-socket … http://hotaru/v1/devices
{
  "devices": [
    {
      "name": "Keychron K4 HE",
      "in_scope": true,
      "preview": { "token": "3d87ebe9ee7025f8", "scene": "loud", "holder": "a shell", … }
    }
  ]
}
```

## POST /v1/preview

Previews a scene **that has no name**. The scene travels in the body instead.

This is the editor's route. A draft in a window is in nobody's scene file, and
saving it there in order to look at it would put a half-finished thing in
somebody's list. "Saved" would then mean nothing.

```console
$ curl -s --unix-socket … -X POST http://hotaru/v1/preview \
    -d '{"scene":{"assignments":[{"target":"kraken","colour":"#201040"}]},"holder":"an editor"}'
```

With `token`, this changes the draft a preview is already showing rather than
taking a second lease. An editor takes the lease once and then says what the
draft is now on every change, because taking it again would release it first
and flash the previous colours back. Devices the edited scene has started
naming are taken into the lease; one held by somebody else is refused, exactly
as a new lease is.

It is the same route because it is the same sentence -- this scene is what the
preview shows -- and a scene becoming lights by a second route is how a
scene's effects get left behind. `POST /v1/lighting/apply` carries colours and
not effects, and is for `hotaru light set` and the setup commands rather than
for scenes.

`hold` behaves as it does on the named route. With it, the request stays open
and the lease is that connection. Without it, the lease carries an expiry to
renew. Everything else is the same machinery: the suspended rewrite timer, the
revert, and one preview per device.

## POST /v1/preview/renew

Pushes a lease's expiry out. `{"token": "…"}`. hotaru does not revive a lease
that has already lapsed, because the devices may belong to somebody else by
now.

## POST /v1/preview/release

Ends a preview and puts the lights back to what was last applied, answering
with the same shape as `/v1/reconcile`. `{"token": "…"}`.

## GET /v1/dashboards

Everything the panel can draw, which one it draws now, and what an editor
offers. That means the arrangements, with the number of readings and rings
each has room for, and the themes by name. The lists come from here so that a
window carries no copy of its own and cannot show eight of nine after somebody
adds a sensor.

## PUT /v1/dashboards/{name}

Writes one, replacing any of the same name. Saving over a name hotaru ships
replaces it for as long as the saved one exists.

Each slot holds a `source`, an optional `second`, an optional `separator` and
an optional `label`. The headline and the smaller readings take the same
shape:

```json
{"source": "cpu_pct", "second": "cpu_c", "separator": " / ", "label": "CPU % / °C"}
```

A slot with a `second` draws both numbers, joined by the separator, which
defaults to `" / "`. The colour and the headline's ring grade on `source`, so
the order is the author's choice about what the colour means. An empty `label`
means the readings' own words, carrying what they are measured in: `CPU °C`
for one reading, and `CPU % / °C` for that pair.

There is no `unit` field. The label is the only text drawn. A saved dashboard
that carries a `unit` keeps it in the file, and hotaru ignores it.

`motion` says how a change moves on a panel that takes motion frames, the
Kraken Elite (spec 081). `numbers` is `melt`, `morph` or `roll`, and `ring` is
`sweep` or `comet`. Empty is a jump, which is what every dashboard did before.
Only the text that changed moves.

`trail.every` is how many seconds a point of the trail covers: 1, 2 or 5. The
trail spans five minutes either way, so a shorter interval draws more points.
Empty is 1, the default since spec 081.

```json
{"motion": {"numbers": "melt", "ring": "comet"}, "trail": {"above": "gpu_pct", "every": 1}}
```

The route refuses another value with 400 and names the values it accepts.

## DELETE /v1/dashboards/{name}

Forgets one. Deleting an override of a shipped name brings the shipped one
back.

## POST /v1/dashboards/{name}/use

Makes it the dashboard the panel draws, and answers with it.

## POST /v1/dashboards/{name}/rename

Renames a dashboard, rewrites every scene naming it, and follows the panel
when it was the one being drawn. The body is `{"to": "ours"}`, and the reply
is the same shape as a scene rename.

A scene spells a particular dashboard as `dashboard:<name>`. That is the
reference a rename has to carry, or the scene puts up a dashboard that is no
longer there.

## POST /v1/dashboards/{name}/clone

Copies a dashboard under another name, and answers with the copy. The body is
`{"to": "mine"}`.

The shipped ones can be cloned, which is how somebody starts from one. The
copy is in the file and is not shipped, so it can be edited, renamed and
deleted. It is not put on the panel: copying a dashboard is not asking to see
it.

## POST /v1/dashboards/{name}/preview

A rendered frame, base64-encoded, with its size and the seconds the panel
needs between frames of that size. With a body, it draws that unsaved edit
instead of the stored dashboard, which is what an editor with a preview in it
needs. With no body, it draws the stored one.

The service renders the frame rather than the client. A second renderer would
be a second answer about what the screen shows.

The frame is in the panel's own format, named by `format`. A panel that takes
frames receives the dashboard in full colour, so the route returns a PNG, and
`floor_seconds` is 0 (spec 080). A panel that takes only GIFs receives a
640x640 GIF, so the route returns that GIF and its floor.

```console
$ curl -s --unix-socket … -X POST http://hotaru/v1/dashboards/coolant/preview
{"image":"iVBORw0KGgo…","format":"png","bytes":113971,"floor_seconds":0}
```

## GET /v1/readings

Every number this machine can put on the panel, each with its label, its unit
and whether the machine had it to give.

```console
$ curl -s --unix-socket … http://hotaru/v1/readings
{
  "readings": [
    {"source": "coolant",  "label": "Coolant", "unit": "°C",  "value": 38.5, "known": true, "text": "38.5"},
    {"source": "cpu_pct",  "label": "CPU",     "unit": "%",   "value": 3,    "known": true, "text": "3"},
    {"source": "mem_pct",  "label": "Memory",  "unit": "%",   "value": 43.7, "known": true, "text": "44"},
    {"source": "mem_gb",   "label": "Memory",  "unit": "GB",  "value": 13.6, "known": true, "text": "14"},
    {"source": "gpu_pct",  "label": "GPU",     "unit": "%",   "known": false, "text": "--"}
  ]
}
```

`known` is the field to read. A sensor that has gone away is absent rather
than zero, because a pump drawn at 0 RPM is the most alarming number this
machine can show, and it would rest on no evidence. A client shows `text`,
which already reads `--` in that case.

Utilisation is a rate. It is the share of the interval since the last time
anything asked, which between dashboard ticks is about two seconds.

## GET /v1/images

The pictures stored for the cooler's screen, already converted.

```console
$ curl -s --unix-socket … http://hotaru/v1/images
{
  "images": [
    {
      "name": "wallpaper",
      "path": "/home/you/.local/share/hotaru/images/wallpaper.gif",
      "bytes": 202752,
      "frames": 1,
      "added": "2026-09-20T22:53:41-07:00",
      "source_sha256": "9f2c…"
    }
  ]
}
```

Read `bytes`. The panel's refresh floor scales with frame size rather than
being a fixed rate limit, so a large picture is a slow one.

`source_sha256` is the SHA-256 of the file that hotaru converted. A client
compares it with a file it holds to find out whether the library already has
that file. The stored GIF cannot answer this, because two conversions of one
file can differ. A slideshow has no `source_sha256`, and neither has a
picture that a release before 0.1.23 stored.

## PUT /v1/images/{name}

Converts a picture and keeps it. `{"image": "<base64>"}`, as any JPEG, PNG or
GIF. hotaru crops it to the middle, scales it to 640x640, and reduces it to
256 colours chosen from the picture itself. A name that already exists is
replaced. The reply is the picture as `GET /v1/images` lists it.

`{"images": ["<base64>", …]}` makes a slideshow out of several instead. Each
picture holds, crossfades into the next, and the last one fades back into the
first. hotaru shortens the fade until the reel fits the panel's memory,
because a slideshow missing a photograph is not the one somebody asked for.

## POST /v1/images/preview

The same conversion, returned rather than kept:
`{"image": "<base64>", "bytes": 202752, "frames": 1}`.

What a client shows somebody before they decide. A wallpaper is wide and the
panel is square, so the cooler receives the middle of the picture. Only the
person looking can say whether that is still the picture they wanted, and they
answer it in front of the result.

## DELETE /v1/images/{name}

Forgets one.

## POST /v1/images/{name}/rename

Renames a stored picture, and everything that names it. The body is
`{"to": "aurora"}`, and the reply is the same shape as a scene rename.

Two references move with it. A scene keeps the path, because it is what the
panel is handed; a dashboard keeps the name, because a background is chosen
from the library. A rename that moved only the file would show up later as a
scene with no picture and a dashboard with a plain colour where a photograph
was.

The name is cleaned before it becomes a filename, so the reply carries the
name as stored.

## POST /v1/images/{name}/scene

Builds a scene whose lights match a stored picture, and keeps it.
`{"scene": "jovian"}`; the scene comes back in the reply.

Every zone gets a run across the picture rather than one colour for the whole
machine. Light *i* of *n* takes the *i*th vertical slice, so a ring carries
the image's own left-to-right sweep. A device's zones of one light form one
run together, in the device's order, so a mouse mat's three edges take three
slices. hotaru weights each slice by how much
colour its pixels carry. Half of every slice through a photograph is
background, and averaging that in reads a rust planet as grey-brown. hotaru
then lifts the value to something a light can show, because a photograph is
mostly shadow. The scene names the picture as its screen, so applying it makes
the whole machine agree.

**An effect that takes colours, and was sent with none, gets the picture's.**
`effects` in the body names what each device does, as in a scene. hotaru
gives such an effect the picture's most prominent distinct colours. It gives
as many as the mode takes, four at most, and the colour that covers most of
the picture comes first. A pixel counts by how much colour it has, so a dark
background does not count as a colour. `distance` decides how far apart two
colours must be to count as two. Those colours carry `colours_from:
picture`. `POST /v1/dashboards/{name}/scene` does the same with the frame the
dashboard draws.

**`screen` puts a saved dashboard on the panel instead of the picture.**
`{"scene": "jovian", "screen": "dashboard:jovian"}` takes the lights from the
picture and shows the dashboard when the scene is applied. hotaru refuses a
dashboard that does not exist, and keeps no scene. The window uses this for a
picture dropped on Scenes, after it saves a dashboard with the picture behind
it.

## POST /v1/images/{name}/colours

The colours a scene made from the picture would give an effect, without
making a scene. The window shows them in Make a scene before the scene
exists. `count` is how many the mode takes, and `distance` is the scene's.

```console
$ curl -s --unix-socket … -X POST http://hotaru/v1/images/sunset/colours \
    -d '{"count": 2, "distance": 1}'
{ "colours": ["#f83000", "#2040f8"] }
```

Fewer colours than `count` is a picture with fewer distinct colours. An
empty list is a picture with nothing to pick. `POST
/v1/dashboards/{name}/colours` does the same for a dashboard. The CLI reaches
both as `hotaru image colours` and `hotaru dashboard colours`.

## POST /v1/images/{name}/show

Puts a stored picture on the panel, taking it from the dashboard.
`POST /v1/screen` with `{"dashboard": true}` gives it back. hotaru records
the picture, as it does for every change of the screen, and shows it again
after a restart.

## GET /v1/keys

The shortcuts, what they apply, and what is in the way. The third part is why
this is one call rather than three. A key bound to a scene that no longer
exists, and a key another program still claims, both look exactly like a
working binding from anywhere else.

```console
$ curl -s --unix-socket … http://hotaru/v1/keys
{
  "bindings": [
    { "key": "Ctrl+Alt+Num+1", "scene": "red" },
    { "key": "Ctrl+Alt+Num+9", "scene": "off" }
  ],
  "reserved": ["Ctrl+Alt+Shift+Num+1", "…", "Ctrl+Alt+Shift+Num+9"],
  "claimed": ["AIOScene11 holds Ctrl+Alt+Shift+Num+1 (in kwin)"]
}
```

hotaru reads `claimed` out of `~/.config/kglobalshortcutsrc`, and never writes
that file. KDE keeps one entry per registered shortcut, and **those entries
outlive the program that made them**. While such an entry is there, hotaru's
own registration succeeds and the key does nothing at all. hotaru checks the
`reserved` sequences as well as the bound ones, because that is where
somebody's own scenes go next.

`desktop`, when present, says why the KWin integration is not running: no
session bus, no KWin yet, or another hotaru holding the bus name.

## POST /v1/keys/bind

`{"key": "Ctrl+Alt+Shift+Num+1", "scene": "evening"}`. An empty scene name
unbinds the key, including one of the nine shipped ones.

No route clears a claim. The service reads the desktop's file and cannot write
it, because its unit gives it write access to its own two directories and
nothing else. `hotaru keys release` therefore edits in the caller's own
process, after showing them what is in the way. The window does the same.

## The hotkey door

This door is not HTTP. A KWin script reaches the outside world only through
`callDBus`, so hotaru puts one D-Bus object with exactly one method on the
session bus:

	org.ushineko.hotaru  /Scenes  org.ushineko.hotaru.Scenes.Apply(scene)

It hands the name to the same service call that `POST
/v1/scenes/{name}/apply` makes. One flow, two doors, and the narrow door
exists because KWin offers no other.

## POST /v1/reconcile

Puts the lights back to what was asked for last. This is not an apply. Nothing
here is a new user choice, so desired state does not change, and nobody can
mistake a rewrite for an instruction.

```console
$ curl -s --unix-socket … -X POST http://hotaru/v1/reconcile
{
  "applied": 0,
  "complete": true
}
```

`complete: false`, with `missing` naming devices, is an **unfinished restore**
rather than a failure: a cold boot has found two devices of six. hotaru
retries, and completes when the rest appear.

**A record is fitted to the zones as they are now** (spec 075). A header's
length is a rule's, and a record made with other sizes has each zone's colours
stretched over its length. A device whose record still does not fit is written
anyway, and `problems` says so with both numbers.

## POST /v1/reload

Reads the rules file again, and reports what is wrong with it entry by entry
rather than refusing the whole file.

```console
$ curl -s --unix-socket … -X POST http://hotaru/v1/reload
{
  "rules_file": "/home/you/.config/hotaru/hotaru.yml"
}
```

## POST /v1/rules/device

Changes one device's rule: what it follows, and its pace per effect. The
window's Follows and Match pace use it, and so do `hotaru light follow` and
`hotaru light match`. The service writes the rules file and uses it at once.

```console
$ curl -s --unix-socket $XDG_RUNTIME_DIR/hotaru/hotaru.sock \
    -d '{"device":"maximus","follow":"kraken","pace":{"Breathing":2.16}}' \
    http://hotaru/v1/rules/device
{"rules_file":"/home/you/.config/hotaru/hotaru.yml","match":"maximus"}
```

- `follow` names the device to follow, by any part of its name. An empty
  string stops following, and an absent one leaves it as it is. A device
  given a leader takes the leader's current effect at once, in step.
- `lead`: `true` makes the device the leader of every device whose rule
  names no leader of its own, and takes the lead from any other device; a
  leader follows nothing. `false` stops it leading. The followers take its
  current effect at once, in step. `hotaru light lead` and the window's
  Leads the rest use it (spec 084).
- `pace` sets the pace for each effect named, from above 0 to 10. A pace of 0
  removes it.
- `lengths` gives a zone whose length the device cannot count a length, in
  use at once; 0 removes it. `fans` divides a zone into that many equal
  fans, each a ring and named, keeping a name already on the same lights.
  `shapes` says a zone holds `ring` or `line`; `""` removes it.
- `segments` names parts: `{"rear-fan": {"zone": "Addressable RGB Header
  3"}}`, or with `first` and `last` for lights of a zone. `null` removes a
  name. Names are lowercase words and dashes.
- The rule changed is the last one that matches the device, or a new one.
  The file before is kept as `hotaru.yml.bak`. Comments in the file are not
  kept.

A device hotaru does not list is a 404. A leader that is not there, or a pace
out of range, is a 400, and nothing is written.

## POST /v1/lighting/length

Gives a zone whose length its device cannot count a length, until the service
stops: an addressable header's strip or fans. `hotaru light length` uses it
while a person moves a header's end. The rules' `lengths` are what a restart
uses, and `POST /v1/rules/device` writes them.

```console
$ curl -s --unix-socket $XDG_RUNTIME_DIR/hotaru/hotaru.sock \
    -d '{"device":"ASUS ROG MAXIMUS Z790 HERO","zone":"Addressable RGB Header 3","lights":20}' \
    http://hotaru/v1/lighting/length
{"device":"ASUS ROG MAXIMUS Z790 HERO","zone":"Addressable RGB Header 3","lights":20}
```

A device hotaru does not draw is a 404. A length the zone does not take, or a
zone that is not one whose length is set, is a 400.

## POST /v1/lighting/release

Hands a canvas device's lighting back to its firmware. hotaru never does this
on its own. When the service stops, the device keeps the last frame it was
sent. On the Apex this reboots the board, which comes back on another hidraw
node showing its onboard effect. hotaru forgets what the device was last
asked to show, attaches it again, and sends it nothing until a scene asks.

```console
$ curl -s --unix-socket … -X POST -d '{"device":"apex"}' http://hotaru/v1/lighting/release
{
  "device": "SteelSeries Apex Pro TKL Wireless Gen 3",
  "detail": "SteelSeries Apex Pro TKL Wireless Gen 3 shows its own lighting again. ..."
}
```

`device` is any part of the name. A name that matches no canvas device is a
404, and the error lists the devices hotaru draws.

## POST /v1/devices/{name}/reset

Resets a device as unplugging it and plugging it back in would, without
cutting its power (spec 088). For a cooler screen that takes frames and draws
none of them. hotaru never does this on its own. The cooler is the only
device it can reset.

The service resets the device, then waits up to 15 seconds for it to come
back. Once it is back, hotaru puts back what it was showing: the dashboard or
picture, and its lights.

```console
$ curl -s --unix-socket … -X POST "http://hotaru/v1/devices/NZXT%20Kraken%20Elite%20V2/reset"
{
  "device": "NZXT Kraken Elite V2",
  "back": true,
  "took_ms": 1040
}
```

`{name}` is the whole name, as `GET /v1/devices` lists it. A cooler that has
not come back within the wait is a 200 with `back` false: the reset happened,
and the service is still looking for it. A device hotaru draws and cannot
reset is a 409, and nothing is written to it. A name that is no device is a
404.

Pump and fan curves that another program set may not survive a reset. hotaru
does not set them, so it does not put them back.

## Status codes

| Code | When |
|---|---|
| 200 | the request was understood, whatever the devices did with it |
| 400 | the request does not decode, or names a colour or target that does not parse. Nothing is written |
| 404 | a release or a reset names a device that hotaru does not draw |
| 409 | a reset names a device that hotaru cannot reset. Nothing is written |
| 500 | the hardware went wrong |

A device that is not there is a 404, not a 500. The client asked for
something that does not exist on this machine, and nothing is broken. A write
that names a device or zone that is not there is a 200, and the result's
problems say what was not found.

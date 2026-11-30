/*
Package api is the contract between hotaru's service and everything that talks
to it.

HTTP and JSON over a Unix socket in $XDG_RUNTIME_DIR. A microservice in shape —
versioned paths, a request per operation — over a transport scoped to one user's
session. There is no TCP listener: the socket is what makes an unauthenticated
API defensible, because filesystem permissions already say "this user's session
and nothing else", and adding a port would mean adding authentication to go with
it for a program that changes the colour of lights.

Being HTTP still pays. `curl --unix-socket` is a debugging session, every
language has a client, and the shapes below are readable by a person reading a
transcript.

**These types are an interface, not a convenience.** The CLI is the first
client, the GUI is the second, and a future Go rewrite of the battery monitor is
meant to be the third. Changing a field here is a breaking change.

Everything on the wire is a string a person could have typed: targets like
"kraken/fan-top", colours like "#ff8800" or "red". Parsing happens on the
service's side of the socket, so a client needs no device knowledge at all —
and a transcript reads as what someone meant.
*/
package api

import (
	"fmt"
	"time"

	"github.com/ushineko/hotaru/internal/scenes"
)

/*
Effect is what one device should be doing: a mode, and the colour and speed to
run it at.

An alias rather than a copy of the shape. The wire form is a mode's name on its
own, or a mapping of mode, colour and speed -- and that form is the scene file's
too, because the settings codec encodes through these same json tags. Two
declarations of it would be two places to keep one format, and the first drift
between them would be silent in a file somebody had already saved.
*/
type Effect = scenes.Effect

// Version is the path prefix every route sits under.
const Version = "v1"

// Device is one controller, as a client sees it.
type Device struct {
	Name       string   `json:"name"`
	LEDs       int      `json:"leds"`
	Modes      []string `json:"modes"`
	ActiveMode string   `json:"active_mode,omitempty"`
	Zones      []Zone   `json:"zones,omitempty"`
	Colours    []string `json:"colours,omitempty"`

	// InScope is whether hotaru would drive this device. Present so a listing
	// answers "why did nothing happen to this one?" without a second call.
	/*
		Dimmable is the modes that take a brightness, by name.

		Not a single flag for the device. A Keychron's Direct mode -- the one
		hotaru writes a colour in -- takes no brightness, while its animated
		cycle modes all do. Asked as "can this device be dimmed?", the answer
		is yes and the dimming does nothing: offered, demonstrated, written
		down, and inert. The question is only answerable about a mode.
	*/
	Dimmable []string `json:"dimmable,omitempty"`

	InScope bool `json:"in_scope"`

	// Preview, when set, is who is holding a draft on this device and what
	// they are looking at. A device whose re-assertion is suspended otherwise
	// looks identical to one that is simply behaving.
	Preview *Preview `json:"preview,omitempty"`

	// Reassert, when set, is how often this device's colour is re-sent,
	// because it does not hold what it is told.
	Reassert string `json:"reassert,omitempty"`
	// Segments are the names this machine's owner gave parts of the device.
	Segments []string `json:"segments,omitempty"`
	// Named are the device's named parts, with what each covers, so a
	// client can show and change them (spec 078).
	Named []NamedPart `json:"named,omitempty"`
	// Follows is the device this one's rule follows, as the rule says it;
	// Pace its pace per effect, by the effect's name lowercased (spec 077).
	Follows string             `json:"follows,omitempty"`
	Pace    map[string]float64 `json:"pace,omitempty"`
	// Leads is a device whose rule says it leads the rest (spec 084).
	Leads bool `json:"leads,omitempty"`

	// Toggles are the segments that are switches rather than decoration, so
	// an editor can offer them their own control.
	Toggles []string `json:"toggles,omitempty"`

	/*
		OneColour is the modes that show a single colour of their own, by name.

		Asked as "can this device show a picture?", the answer depends on which
		mode it is in, exactly as Dimmable does: a keyboard paints a hundred
		keys in Direct and shows one colour in Solid Reactive. An editor needs
		it to stop offering a colour per light that the device will not show.
	*/
	OneColour []string `json:"one_colour,omitempty"`

	/*
		Stored is the modes the device's own firmware runs, by name (spec
		071).
	*/
	Stored []string `json:"stored,omitempty"`

	/*
		WritesStorage is a device whose own effects are kept in storage that
		wears (the F75's flash), so setting one writes it, which a listing
		says before somebody chooses one. Absent for a device that holds its
		effect in memory (spec 077).
	*/
	WritesStorage bool `json:"writes_storage,omitempty"`

	/*
		Coloured is the modes that take colours of their own, by name, with
		how many each takes (spec 061 R1.3).

		Separate from OneColour, which is about the picture of the device: a
		Spectrum hotaru draws takes up to eight colours and needs none, and a
		mode that shows one colour may take two. An editor offers a picker per
		slot from this, the first Least of them always and the rest up to Most.
	*/
	Coloured map[string]ColourSlots `json:"coloured,omitempty"`

	// Paced is the modes that take a speed, by name, with the range each one
	// accepts. A client offering a slider needs the bounds from the mode
	// rather than a number hotaru made up.
	Paced map[string]Speed `json:"paced,omitempty"`

	// LEDNames are the device's own names for its lights, in order, where it
	// gives them. A device hotaru draws names its keys.
	LEDNames []string `json:"led_names,omitempty"`

	/*
		Canvas is what hotaru's drawing of the device is doing (spec 060):
		its modes are hotaru's renderers, and its device's own effects.
		Absent on a name a device was formerly called.
	*/
	Canvas *Canvas `json:"canvas,omitempty"`

	// HandedTo, when set, is the device hotaru draws under this name's
	// place: a name a rule says it was formerly called (spec 073).
	HandedTo string `json:"handed_to,omitempty"`
}

/*
Canvas is what hotaru's drawing on one device is doing.

Drawing is an animated effect being streamed, at Rate frames a second with
Interval between them. Not drawing is holding: the device was sent one frame
and shows it, and nothing is being sent.
*/
type Canvas struct {
	Device   string  `json:"device,omitempty"`
	Effect   string  `json:"effect,omitempty"`
	Drawing  bool    `json:"drawing"`
	Interval string  `json:"interval,omitempty"`
	Rate     float64 `json:"rate,omitempty"`
	Frames   int     `json:"frames"`
	// Own is the device showing its firmware's own stored effect, Effect,
	// with nothing drawn (spec 071).
	Own bool `json:"own,omitempty"`
	// Failing is why every frame to the device has failed for a while: it
	// is not showing what it is said to be drawing (hotaru #221).
	Failing string `json:"failing,omitempty"`
	// Watch is the power-cycle watcher's notes, for a device it watches.
	Watch *Watch `json:"watch,omitempty"`
}

/*
Watch is the power-cycle watcher on a device with a stored effect (spec 071
R6): whether the device answered its last question and when, and when the
watcher last put its effect back. Times are RFC 3339; empty is never.
*/
type Watch struct {
	Answering bool   `json:"answering"`
	Asked     string `json:"asked,omitempty"`
	PutBack   string `json:"put_back,omitempty"`
}

// ColourSlots is how many colours of its own a mode takes.
type ColourSlots struct {
	// Least is how many colours the mode needs. Fewer are filled from the
	// last, or from the frame where there are none.
	Least int `json:"least"`
	// Most is how many it takes.
	Most int `json:"most"`
}

/*
Speed is the range a mode accepts, in the device's own units.

Not normalised to a percentage. The numbers come from the mode and go back to
it, and a "medium" that means 127 on a keyboard and 2 on a fan controller would
be hotaru inventing a unit for hardware that already has one.

Slowest may be the larger number: some drivers count down. A client that wants
a slider draws it from Slowest to Fastest and lets the ends mean what they say.
*/
type Speed struct {
	Slowest int `json:"slowest"`
	Fastest int `json:"fastest"`
	// Now is what the mode is set to at the moment, so a control opens where
	// the device already is.
	Now int `json:"now"`
}

/*
Zone shapes, as a device describes its own.

On the wire because a client needs them and cannot import the device packages:
only a line of lights can be several separate things on one connector, which is
the difference between a question worth asking somebody and one that invites
the answer "a hundred keys".
*/
const (
	ShapeSingle = "single"
	ShapeLine   = "line"
	ShapeGrid   = "grid"
	ShapeRing   = "ring"
	ShapeSet    = "set"
)

// Zone is a contiguous run of LEDs, as the device groups them.
type Zone struct {
	Name string `json:"name"`
	// Shape is "single", "line", "ring", "grid" or "set". Only a line or a
	// ring can be several separate things sharing one connector; a grid or a
	// set is one object with many lights.
	Shape string `json:"shape,omitempty"`
	First int    `json:"first"`
	Count int    `json:"count"`
	// Parts are the lights of each thing chained in the zone, where the
	// device knows them (spec 077).
	Parts []int `json:"parts,omitempty"`
	// Max is the most lights a zone whose length is set may have; absent
	// for a zone the device counts (spec 077 R4.3).
	Max int `json:"max,omitempty"`
}

/*
RuleRequest is the body of POST /v1/rules/device: a change to one device's
rule (spec 077 R3.2, R3.9). Follow names a device to follow, empty to stop;
absent leaves it. Pace sets the pace for each effect named, zero to remove it.
*/
type RuleRequest struct {
	Device string  `json:"device"`
	Follow *string `json:"follow,omitempty"`
	// Lead makes the device lead every device with no leader of its own;
	// false stops it; absent leaves it (spec 084).
	Lead *bool              `json:"lead,omitempty"`
	Pace map[string]float64 `json:"pace,omitempty"`
	// Lengths gives zones a length, in use at once; 0 removes one. Shapes
	// says a zone holds "ring" (fans) or "line" (a strip); "" removes it.
	// Segments names parts of the device; null removes a name (spec 078).
	Lengths map[string]int `json:"lengths,omitempty"`
	// Fans divides each named zone into that many equal fans, each a ring
	// and named, a name on the same lights kept (spec 078 R2.1).
	Fans     map[string]int          `json:"fans,omitempty"`
	Shapes   map[string]string       `json:"shapes,omitempty"`
	Segments map[string]*RuleSegment `json:"segments,omitempty"`
}

// NamedPart is a named part of a device, as the listing gives it.
type NamedPart struct {
	Name string `json:"name"`
	RuleSegment
}

// RuleSegment is a named part: a zone, or lights First to Last of it.
type RuleSegment struct {
	Zone  string `json:"zone"`
	First *int   `json:"first,omitempty"`
	Last  *int   `json:"last,omitempty"`
}

// RuleResponse says which rule was changed, and in which file.
type RuleResponse struct {
	RulesFile string `json:"rules_file"`
	Match     string `json:"match"`
}

/*
LengthRequest is the body of POST /v1/lighting/length: a zone of a device
hotaru draws, by the device's full name and the zone's, given a length until
the service stops (spec 077 R4.3). The rules' lengths are what lasts.
*/
type LengthRequest struct {
	Device string `json:"device"`
	Zone   string `json:"zone"`
	Lights int    `json:"lights"`
}

// DevicesResponse is the body of GET /v1/devices.
type DevicesResponse struct {
	Devices []Device `json:"devices"`
}

/*
Assignment is one colour applied to one target.

Target is "device", "device/zone", "device/zone[first:last]" or
"device/segment". Colour is a name or hex.
*/
type Assignment struct {
	Target string `json:"target"`
	Colour string `json:"colour"`
}

/*
ApplyRequest is the body of POST /v1/lighting/apply.

Off turns devices off rather than colouring them; it is a separate field rather
than a magic colour value, because "off" is an intent a device may be unable to
express, and black is not the same thing as off on hardware with a backlight.
*/
type ApplyRequest struct {
	// Colour applies to every device in scope, before any assignments. A
	// client that wants "everything red" says so here rather than listing the
	// devices it would have to have fetched first.
	Colour string `json:"colour,omitempty"`

	Assignments []Assignment `json:"assignments,omitempty"`
	Off         bool         `json:"off,omitempty"`
	Devices     []string     `json:"devices,omitempty"`

	// Mode is a mode to prefer over hotaru's usual order. The mapping wizard
	// uses it once a person has told it which mode actually lights a device --
	// a question no read-back can settle, since the mode it would otherwise
	// choose is accepted and reported back while nothing lights.
	//
	// Preferred, not forced: a mode that cannot carry the frame is skipped
	// rather than used to show one colour where several were asked for.
	Mode string `json:"mode,omitempty"`

	// Preview writes without remembering. What the mapping wizard lights is
	// not what the user wants their machine to look like: it is a question
	// being asked, and recording it would mean "put the lights back" put back
	// the questions.
	Preview bool `json:"preview,omitempty"`

	// Brightness overrides the rule's, for this write only. The wizard needs
	// it to show somebody what "turned down" looks like before there is a
	// rule saying so -- demonstrating rather than asking for a number.
	Brightness *int `json:"brightness,omitempty"`

	// Exactly stops the fall-through, so the answer is about the mode that was
	// asked for and no other. The wizard needs this: "what does Custom do on
	// this device" cannot be answered by quietly trying Direct instead and
	// reporting that it worked.
	Exactly bool `json:"exactly,omitempty"`

	/*
		Pace trims the pace of the effect each named device's copy runs, by
		any part of its name, for this request only (spec 077 R3.9): how
		light match tries a trim before it is written to the rules.
	*/
	Pace map[string]float64 `json:"pace,omitempty"`

	// Restart starts each effect again from its beginning, even where
	// nothing about it changed: how effects are started in step.
	Restart bool `json:"restart,omitempty"`

	// Effects name what each device should be doing, by any part of its
	// name, as a scene's do: how a match gives the leader an effect in its
	// colours, and its followers take it (spec 077).
	Effects map[string]Effect `json:"effects,omitempty"`
}

/*
Result is what happened to one device.

Applied, skipped and failed are three different things and stay three different
fields. A skip is a device saying it cannot do this and why — not an error, and
not something to retry.
*/
type Result struct {
	Device  string `json:"device"`
	Applied bool   `json:"applied"`
	Mode    string `json:"mode,omitempty"`
	Skipped string `json:"skipped,omitempty"`
	// HandedTo is the canvas device that draws this device's hardware, so a
	// count of devices lit leaves this listing out (spec 060).
	HandedTo string `json:"handed_to,omitempty"`
	// Superseded is a write replaced by a newer one for the same device before
	// it ran. Not a failure, and not a device declining: the caller asked for
	// something else immediately afterwards, and that is what happened.
	Superseded bool      `json:"superseded,omitempty"`
	Error      string    `json:"error,omitempty"`
	Attempts   []Attempt `json:"attempts,omitempty"`
	// Unconfirmed is a device that accepted the write and will not say what it
	// is showing. Some hardware reports a stale buffer while displaying
	// exactly what it was sent, so this is a note rather than a failure.
	Unconfirmed string `json:"unconfirmed,omitempty"`

	// Problems are assignments that named something the device does not have.
	// Present even on a write that succeeded: an exception that did not apply
	// is a scene quietly doing something other than what was asked.
	Problems []string `json:"problems,omitempty"`
}

// Attempt is one mode that was tried, and what the device did with it.
type Attempt struct {
	Mode     string `json:"mode"`
	Accepted bool   `json:"accepted"`
	Active   string `json:"active,omitempty"`
	// Showing is whether the device was displaying the colours it was sent.
	// False with Active matching Mode is a device that took the mode and
	// ignored the frame -- which looks like success to everything but a read.
	Showing bool   `json:"showing"`
	Why     string `json:"why,omitempty"`
}

// ApplyResponse is the body of POST /v1/lighting/apply.
type ApplyResponse struct {
	Results []Result `json:"results"`
	// Changed is how many devices actually changed. A request that changed
	// nothing does not report success, so a client can exit non-zero without
	// counting the results itself.
	Changed int `json:"changed"`
}

/*
Health is the body of GET /v1/health.

State is one of "no-devices", "none-in-scope", "healthy", and
Detail says what to do about it in a sentence meant for a person.
*/
type Health struct {
	State  string `json:"state"`
	Detail string `json:"detail"`
	// Remedies are things a person could do about it, each a sentence with a
	// command in it.
	Remedies []string `json:"remedies,omitempty"`
	Devices  int      `json:"devices"`
	InScope  int      `json:"in_scope"`
	Version  string   `json:"version"`

	// Canvases are the devices hotaru draws itself, and what each is doing.
	Canvases []Canvas `json:"canvases,omitempty"`
}

/*
Status is the body of GET /v1/status: what the service is, rather than what it
can see. Health answers "why is nothing happening"; this answers "what is
running, and what does it remember".
*/
type Status struct {
	Version string `json:"version"`
	/*
		Scene and Showing are the last scene applied and what the panel was
		last asked to draw.

		A label for the last thing that happened, not a claim about the
		present: something that changed the lights by another route leaves
		them saying what they said. The window shows them as "last applied"
		for that reason.
	*/
	Scene   string `json:"scene,omitempty"`
	Showing string `json:"showing,omitempty"`

	RulesFile  string   `json:"rules_file,omitempty"`
	Remembered []string `json:"remembered,omitempty"`
}

/*
ResetResponse is the body of POST /v1/devices/{name}/reset (spec 088): the
device, whether it came back within the service's wait, and how long the reset
and the wait took.
*/
type ResetResponse struct {
	Device string `json:"device"`
	Back   bool   `json:"back"`
	TookMS int64  `json:"took_ms"`
}

// Words is the reset's outcome in one line, as the CLI and the window say it.
func (r ResetResponse) Words() string {
	if !r.Back {
		return fmt.Sprintf("%s was reset and has not come back yet; hotaru is still looking for it.", r.Device)
	}
	return fmt.Sprintf("%s is back (%.1f s).", r.Device, float64(r.TookMS)/1000)
}

// RestoreResponse is the body of POST /v1/reconcile.
type RestoreResponse struct {
	Results  []Result `json:"results,omitempty"`
	Applied  int      `json:"applied"`
	Missing  []string `json:"missing,omitempty"`
	Complete bool     `json:"complete"`
}

/*
ReleaseRequest is the body of POST /v1/lighting/release: a device hotaru draws,
by any part of its name, to hand back to its firmware.
*/
type ReleaseRequest struct {
	Device string `json:"device"`
}

/*
ReleaseResponse is what a release did.

Detail says what happens next in a sentence for a person: on the first such
device the board reboots and re-enumerates, and hotaru attaches it again and
sends it nothing until a scene asks. The cooler's lights keep their colours
and stay attached (spec 073).
*/
type ReleaseResponse struct {
	Device string `json:"device"`
	Detail string `json:"detail"`
}

// ReloadResponse is the body of POST /v1/reload: what was wrong with the rules
// file, entry by entry.
type ReloadResponse struct {
	RulesFile string   `json:"rules_file,omitempty"`
	Problems  []string `json:"problems,omitempty"`
}

// Error is the body of anything that went wrong, with the same shape whatever
// the status code, so a client parses one thing.
type Error struct {
	Error  string `json:"error"`
	Detail string `json:"detail,omitempty"`
}

/*
DashboardsResponse is everything the panel can be asked to draw, and which of
them it is drawing.
*/
type DashboardsResponse struct {
	Dashboards []Dashboard `json:"dashboards"`
	// Active is the one the panel draws.
	Active string `json:"active"`
	// Arrangements and Themes are what an editor offers, named by the
	// service so a window does not carry its own copy of the list.
	Arrangements []Arrangement `json:"arrangements,omitempty"`
	Themes       []string      `json:"themes,omitempty"`
}

// Arrangement is one layout and how much it has room for.
type Arrangement struct {
	Name  string `json:"name"`
	Slots int    `json:"slots"`
	Rings int    `json:"rings"`
}

/*
Dashboard is one screen: where things go, what they say, and what is behind
them.

The same shape as the stored file rather than a flattened one, because the
window's editor and the file are editing the same thing and a translation
layer between them is a third place for a field to go missing.
*/
type Dashboard struct {
	Name        string `json:"name"`
	Shipped     bool   `json:"shipped,omitempty"`
	Arrangement string `json:"arrangement,omitempty"`
	Theme       string `json:"theme,omitempty"`

	Background DashboardBackground `json:"background,omitempty"`
	Headline   DashboardSlot       `json:"headline,omitempty"`
	Rings      []string            `json:"rings,omitempty"`
	Slots      []DashboardSlot     `json:"slots,omitempty"`
	Caption    string              `json:"caption,omitempty"`

	// Units draws what each number is measured in beside it, small, on the
	// line the separator sits on. Off is every dashboard written before it
	// existed.
	Units bool `json:"units,omitempty"`

	// Lettering is how the text is drawn, over what the arrangement and the
	// theme decided. Empty draws it their way.
	Lettering DashboardLettering `json:"lettering,omitempty"`

	// Trail is the history drawn in the arrangement's empty band. Absent
	// draws the headline's own reading, because that is what the band sits
	// under.
	Trail DashboardTrail `json:"trail,omitempty"`

	// Motion is how a change is drawn on a panel that takes motion frames
	// (spec 081). Empty is a jump.
	Motion DashboardMotion `json:"motion,omitempty"`
}

// DashboardMotion is how changed numbers and rings move: numbers "melt",
// "morph" or "roll", ring "sweep" or "comet", empty a jump. Another value is
// refused.
type DashboardMotion struct {
	Numbers string `json:"numbers,omitempty"`
	Ring    string `json:"ring,omitempty"`
}

/*
DashboardTrail is what the band draws, and whether it draws anything.

Two readings rather than one: the band has two halves, and `12% · 68°C` can
draw the share from the bottom and the temperature from the top, each against
its own scale, told apart by which way it hangs.

Off draws nothing. Below empty is the headline's own reading, and Above empty
draws nothing there, which leaves the whole band to the one below.
*/
type DashboardTrail struct {
	Off   bool   `json:"off,omitempty"`
	Below string `json:"below,omitempty"`
	Above string `json:"above,omitempty"`
	// Every is the seconds a point covers: 1, 2 or 5; zero is 1 (spec 081).
	Every int `json:"every,omitempty"`
}

// DashboardLettering is a dashboard's typography: the face, and a style for
// the words and one for the readings.
type DashboardLettering struct {
	// Font is "sans", "mono" or "smallcaps". Empty and unknown draw in the
	// default.
	Font   string        `json:"font,omitempty"`
	Labels DashboardText `json:"labels,omitempty"`
	Values DashboardText `json:"values,omitempty"`
	// Headline is the big number alone, over what Values decided. Empty is
	// Values, which is what every dashboard saved before it existed says.
	Headline DashboardText `json:"headline,omitempty"`
}

/*
DashboardText is one category's lettering.

Size is a percentage of what the arrangement draws, 0 meaning 100. Colour is
"#rrggbb", empty meaning the theme's. Outline is pixels of dark edge, and is
a pointer because "not set" and "set to none" are different answers: absent
means the background decides, which is two pixels over a picture and none
otherwise.
*/
type DashboardText struct {
	Size    int    `json:"size,omitempty"`
	Colour  string `json:"colour,omitempty"`
	Outline *int   `json:"outline,omitempty"`
}

/*
DashboardSlot is what one place on the panel says: one reading, or a pair.

An empty label is the readings' own words, carrying what they are measured in.
An empty second source is one reading, which is every dashboard written before
spec 041. An empty separator is " / ".
*/
type DashboardSlot struct {
	Source    string `json:"source"`
	Second    string `json:"second,omitempty"`
	Separator string `json:"separator,omitempty"`
	Label     string `json:"label,omitempty"`
}

// DashboardBackground is what is drawn behind the numbers.
type DashboardBackground struct {
	Kind    string `json:"kind,omitempty"`
	Picture string `json:"picture,omitempty"`
	Dim     int    `json:"dim,omitempty"`
}

// PreviewedDashboard is a rendered frame, base64-encoded, for somebody to
// look at before it goes on the panel.
type PreviewedDashboard struct {
	Image string `json:"image"`
	// Format is the image's encoding: "png" where the panel takes frames in
	// full colour, "gif" where it takes GIFs (spec 080).
	Format string `json:"format"`
	Bytes  int    `json:"bytes"`
	// Floor is how long the panel needs between pushes of a frame this size,
	// in seconds. A photograph behind the numbers costs refresh rate, and
	// this is where somebody finds that out.
	Floor float64 `json:"floor_seconds"`
}

/*
ReadingsResponse is every number this machine can put on the panel.

Each carries its own label and unit so a client draws the list without a table
of its own: the CLI and the window would otherwise have two names for one
number, and the one nobody updates is the one on screen.

`known` is the whole point of the shape. A sensor that has gone away is absent
rather than zero, because a pump drawn at 0 RPM is the most alarming number
this machine can show, on no evidence.
*/
type ReadingsResponse struct {
	Readings []ReadingValue `json:"readings"`
}

// ReadingValue is one number, or the absence of one.
type ReadingValue struct {
	Source string  `json:"source"`
	Label  string  `json:"label"`
	Unit   string  `json:"unit"`
	Value  float64 `json:"value"`
	Known  bool    `json:"known"`
	// Text is the value as the panel draws it, "--" when it is not known.
	Text string `json:"text"`
}

/*
Cooling is the body of GET /v1/cooling: what the liquid cooler reports.

Raw measurements and when they were taken, rather than what any one view needs.
The pump-failure alert moves here later and a future Go rewrite of
peripheral-battery-monitor reads the same snapshot, so a field nobody currently
draws is still worth carrying. See spec 012.
*/
type Cooling struct {
	// Device is what was found, empty on a machine with no cooler.
	Device string `json:"device,omitempty"`

	Coolant  float64 `json:"coolant_c"`
	PumpRPM  int     `json:"pump_rpm"`
	PumpDuty int     `json:"pump_duty"`
	FanRPM   int     `json:"fan_rpm"`
	FanDuty  int     `json:"fan_duty"`

	// Taken is when the cooler was read, so a consumer can judge staleness
	// rather than assuming the number is current.
	Taken time.Time `json:"taken"`

	// Absent says there is no cooler on this machine, which is an ordinary
	// state and not an error. Detail says why, when there is more to say.
	Absent bool   `json:"absent,omitempty"`
	Detail string `json:"detail,omitempty"`

	// Screen is the display found on the cooler -- "640x640 LCD" -- and empty
	// for a cooler with none. ScreenDetail is why it cannot be drawn on,
	// which is an ordinary state too: the lights are unaffected.
	Screen       string `json:"screen,omitempty"`
	ScreenDetail string `json:"screen_detail,omitempty"`
}

/*
ScreenRequest is the body of POST /v1/screen.

Exactly one thing at a time. A GIF arrives base64-encoded because this is JSON
and a picture is not text; the alternative is a second content type for one
route, which costs every client more than it saves.
*/
type ScreenRequest struct {
	// Image is a base64 GIF. Still pictures are not retained by the firmware,
	// so one frame of a GIF is how a static image is shown.
	Image string `json:"image,omitempty"`
	// Readout hands the panel back to the cooler's own display.
	Readout bool `json:"readout,omitempty"`
	// Dashboard gives the screen back to hotaru's dashboard.
	Dashboard bool `json:"dashboard,omitempty"`
	// Brightness is 0-100, Orientation one of 0, 90, 180, 270. The device
	// keeps both across restarts.
	Brightness  *int `json:"brightness,omitempty"`
	Orientation *int `json:"orientation,omitempty"`
}

/*
Preview is a draft somebody is holding on some devices.

A preview is what a person is looking at, never what they want, so it is
reported apart from desired state everywhere it appears.
*/
type Preview struct {
	// Token is what the holder renews and releases with.
	Token string `json:"token"`
	// Scene is the name being previewed, where it is a saved one.
	Scene string `json:"scene,omitempty"`
	// Holder is who has it, in a form a person can read.
	Holder string `json:"holder,omitempty"`
	// Devices are the devices it covers.
	Devices []string `json:"devices,omitempty"`
	// Expires is when it lapses unless renewed. Absent when the lease is
	// bound to a connection instead, which is the better signal where the
	// client can hold one.
	Expires *time.Time `json:"expires,omitempty"`
}

// Scene is a named lighting state, as a client sees it.
type Scene struct {
	Name string `json:"name"`
	// Colour is one colour across every device in scope, applied before any
	// assignments. What the nine shipped scenes are.
	Colour string `json:"colour,omitempty"`
	// Off turns lighting off rather than colouring it. Off is not a colour:
	// it resolves the device's own Off mode and honours the correction for a
	// keyboard that treats black as a dead backlight.
	Off bool `json:"off,omitempty"`
	// Shipped marks one of the nine hotaru carries in code. Saving a scene
	// under the same name replaces it; deleting that one brings it back.
	Shipped     bool              `json:"shipped,omitempty"`
	Assignments []SceneAssignment `json:"assignments,omitempty"`
	// Effects name what each device should be doing, by any part of its name:
	// a mode, with a colour and a speed where somebody has set them.
	Effects map[string]Effect `json:"effects,omitempty"`
	/*
		Distance is how far apart this scene's colours were pushed when it
		was built from a picture or a dashboard, where 1 is as measured.
		Zero on a scene nobody built that way.
	*/
	Distance float64 `json:"distance,omitempty"`

	// Screen is "dashboard", "readout", "dashboard:<name>", or a path to a
	// GIF. Empty means the scene says nothing about the screen, and the
	// screen does not change.
	Screen string `json:"screen,omitempty"`
}

// Screen states a scene can name, beyond a path to an image.
const (
	ScreenDashboard = "dashboard"
	ScreenReadout   = "readout"
	// ScreenDashboardPrefix names a particular dashboard --
	// "dashboard:load" -- where ScreenDashboard alone means whichever one
	// the panel is set to.
	ScreenDashboardPrefix = "dashboard:"
)

// ColoursFromPicture marks an effect's colours as picked from the picture or
// dashboard its scene was made from, so recolouring picks them again.
const ColoursFromPicture = scenes.ColoursFromPicture

// CaptureRequest saves what the lights are showing now as a named scene.
type CaptureRequest struct {
	// Screen is what the scene should say about the cooler's panel. Empty
	// means the scene says nothing and applying it leaves the screen alone.
	Screen string `json:"screen,omitempty"`
}

// SceneAssignment is one colour on one target, in the form somebody types.
type SceneAssignment struct {
	Target string `json:"target"`
	Colour string `json:"colour"`
}

// ScenesResponse is every scene, shipped ones included.
type ScenesResponse struct {
	Scenes []Scene `json:"scenes"`
}

/*
Binding is a key and the scene it applies.

The key is KDE's own spelling, as it appears in kglobalshortcutsrc, because
that string is what gets registered: translating it here would be one more
place for a key to be claimed and then do nothing.
*/
type Binding struct {
	Key   string `json:"key"`
	Scene string `json:"scene"`
	// Missing marks a binding whose scene is not there, which is a key that
	// will report rather than light something when it is pressed.
	Missing bool `json:"missing,omitempty"`
}

// KeysResponse is the shortcuts, what they do, and what is in the way.
type KeysResponse struct {
	Bindings []Binding `json:"bindings"`
	// Reserved are sequences hotaru deliberately leaves free, for scenes
	// somebody writes themselves.
	Reserved []string `json:"reserved,omitempty"`
	// Desktop says whether the KWin integration is installed, and why not.
	Desktop string `json:"desktop,omitempty"`
	/*
		Claimed are shortcuts another program still holds, which is how this
		class of bug presents: the registration succeeds and the key does
		nothing.

		Reported here and cleared elsewhere. The service reads the desktop's
		file and cannot write it -- its unit gives it write access to its own
		two directories and nothing else -- so removing an entry is done by
		whoever asked, in their own process. That is a property worth keeping
		rather than a limitation to work around.
	*/
	Claimed []string `json:"claimed,omitempty"`
}

// BindRequest points a key at a scene. An empty scene unbinds it.
type BindRequest struct {
	Key   string `json:"key"`
	Scene string `json:"scene,omitempty"`
}

/*
SceneRequest applies or previews a scene.

Preview and Hold are separate because they answer different questions: whether
this is a draft, and whether the caller can keep a connection open to hold it.
A GUI sets both; a shell script sets Preview alone and renews.
*/
type SceneRequest struct {
	// Preview writes the scene without meaning it: not recorded, not
	// reconciled over, and held under a lease that ends with its holder.
	Preview bool `json:"preview,omitempty"`
	// Hold says the caller is sitting on this request and the preview should
	// end when the connection does. Ignored unless Preview is set.
	Hold bool `json:"hold,omitempty"`
	// Holder is who to name in a listing. Optional; the route fills in
	// something honest when it is empty.
	Holder string `json:"holder,omitempty"`
}

/*
SceneResponse is what a scene did.

Per device, because "the scene worked" says nothing useful about six devices
when one of them is dark. Problems are the scene's own -- a line that would not
parse, a GIF that is not there -- and a scene that cannot be fully applied
applies the rest and reports them.
*/
type SceneResponse struct {
	Scene    string   `json:"scene"`
	Results  []Result `json:"results,omitempty"`
	Problems []string `json:"problems,omitempty"`
	// Screen is what the panel was set to, absent when the scene left it be.
	Screen string `json:"screen,omitempty"`
	// Preview is the lease, when this was a preview.
	Preview *Preview `json:"preview,omitempty"`
}

/*
DraftRequest previews a scene that has not been saved.

The editor's shape: the scene travels in the body rather than being named,
because a draft in a window is not in anybody's scene file and making it one to
look at it would be a saved scene nobody asked for.
*/
type DraftRequest struct {
	Scene Scene `json:"scene"`
	// Hold says the caller is sitting on this request and the preview ends
	// when the connection does.
	Hold bool `json:"hold,omitempty"`
	// Holder is who to name in a listing.
	Holder string `json:"holder,omitempty"`

	/*
		Token makes this a change to a preview already up, rather than a new
		one.

		An editor takes the lease once and then says "the draft is this now"
		on every change: re-taking it would release it first and flash the
		previous colours back. A field rather than a route of its own,
		because it is the same sentence -- this is the draft -- and a second
		route is a second place for a scene to become lights. See spec 054.
	*/
	Token string `json:"token,omitempty"`
}

// PreviewRequest renews or releases a lease by token.
type PreviewRequest struct {
	Token string `json:"token"`
}

/*
Image is a stored picture, converted to what the panel takes.

Path is on the wire because a scene names an image by its path, which is what a
scene already does with a GIF -- nothing new was needed in the scene format,
and a scene written before the library existed keeps working.
*/
type Image struct {
	Name string `json:"name"`
	Path string `json:"path"`
	// Bytes is its size on disk, which decides how often the panel can be
	// written: the push floor scales with frame size, not with a rate limit.
	Bytes int64 `json:"bytes"`
	// Frames is how many it has. More than one moves.
	Frames int       `json:"frames"`
	Added  time.Time `json:"added"`
	// Source is the SHA-256 of the file it was converted from, so a caller
	// holding a file can tell it is already stored (spec 062). Empty for a
	// slideshow and for a picture kept before 0.1.23.
	Source string `json:"source_sha256,omitempty"`
}

// ImagesResponse is the library.
type ImagesResponse struct {
	Images []Image `json:"images"`
}

/*
NameRequest is the new name, for a rename or a clone.

One request type for both and for all three kinds of thing, because "what
should it be called" is one question however it is asked. See spec 053.
*/
type NameRequest struct {
	To string `json:"to"`
}

/*
Renamed is what a rename changed besides the thing itself.

The counts are the point. A rename carries its references with it -- the keys
bound to a scene, the scenes naming a screen, the screens drawing a picture --
and a caller who is not told how many were rewritten has been asked to trust
that they were.
*/
type Renamed struct {
	From string `json:"from"`
	To   string `json:"to"`

	Scenes  int `json:"scenes,omitempty"`
	Screens int `json:"screens,omitempty"`
	Keys    int `json:"keys,omitempty"`

	// Active says the renamed screen was the one the panel draws.
	Active bool `json:"active,omitempty"`

	// Changed is the counts in a line, or empty when nothing else moved.
	// Rendered by the service so both shells say it the same way.
	Changed string `json:"changed,omitempty"`
}

/*
ImageRequest adds a picture, base64-encoded.

The same shape the screen route uses, for the same reason: this is JSON and a
picture is not text, and a second content type for one route costs every client
more than it saves.
*/
type ImageRequest struct {
	Image string `json:"image"`
	// Images, when there is more than one, makes a slideshow instead: each
	// picture held and crossfaded into the next, looping back to the first.
	Images []string `json:"images,omitempty"`
}

/*
ConvertedImage is a picture converted and not kept.

The bytes come back so a client can show what the panel would show, which is
the only preview worth having: a wallpaper that looked fine and survives being
cropped square is a different picture from one that did not.
*/
type ConvertedImage struct {
	// Image is the converted GIF, base64-encoded.
	Image  string `json:"image"`
	Bytes  int    `json:"bytes"`
	Frames int    `json:"frames"`
}

/*
SceneFromImageRequest builds a scene whose lights match a picture.

The quick way to a theme: picking six colours by hand and hoping they go
together is the tedious half, and the picture has already answered that
question.
*/
type SceneFromImageRequest struct {
	// Scene is what to call it. An existing name is replaced.
	Scene string `json:"scene"`
	/*
		Distance is how far apart to push the colours, where 1 is as
		measured and 3 is as far as it goes.

		A knob for the eye rather than a correction with a right answer: what
		a person picks and what an LED shows are not the same thing, because
		a strip's colour is filtered through a diffuser, a case window and
		whatever else is lit in the room.
	*/
	Distance float64 `json:"distance,omitempty"`

	/*
		Effects are what each device should be doing with the colours, by any
		part of its name, as a scene's own effects are.

		A picture says what colour each light should be and nothing about the
		mode a device runs, so a keyboard asked to ripple is a decision the
		caller makes. Empty leaves every device showing the colours it was
		given, which is what most scenes from a picture want.
	*/
	Effects map[string]Effect `json:"effects,omitempty"`

	/*
		Screen is what the scene puts on the panel instead of the picture:
		a saved dashboard, as `dashboard:<name>` (spec 062). Empty shows the
		picture. The lights come from the picture either way.

		Only on the picture's route. A scene from a dashboard already shows
		that dashboard.
	*/
	Screen string `json:"screen,omitempty"`
}

/*
CopyEffectsRequest gives other scenes the style of this one.

A style and a colour are different things: a scene names a colour per light
and a mode per device. Somebody who decides their keyboard should be reactive
has decided that about the keyboard rather than about one scene.

It replaces rather than merges, so "these scenes now look like that one" is
true of every device rather than of some of them.
*/
type CopyEffectsRequest struct {
	// To are the scenes to give this one's effects to. The source itself is
	// ignored if it is in the list.
	To []string `json:"to"`
}

// CopyEffectsResponse is the scenes that changed.
type CopyEffectsResponse struct {
	Scenes []string `json:"scenes"`
}

/*
PickColoursRequest asks for the colours Make a scene would give an effect,
from a stored picture or a dashboard, without making a scene (spec 061 R5.3).
*/
type PickColoursRequest struct {
	// Count is how many colours the mode takes. Make a scene picks no more
	// than four, however many it takes.
	Count int `json:"count"`
	// Distance is the same separation the scene would be made at, which also
	// decides how far apart two picked colours have to be.
	Distance float64 `json:"distance,omitempty"`
}

// PickColoursResponse is the picked colours, the one covering most of the
// picture first. Fewer than asked for is a picture with fewer distinct colours.
type PickColoursResponse struct {
	Colours []string `json:"colours"`
}

// RecolourRequest builds a scene's lights again from whatever it shows, at a
// different separation.
type RecolourRequest struct {
	Distance float64 `json:"distance,omitempty"`
}

// ShowImageRequest puts a stored picture on the panel.
type ShowImageRequest struct {
	Name string `json:"name"`
}

// Counted is how many devices a scene's results are about: every result but
// an OpenRGB listing whose hardware a canvas device draws, which is the same
// device counted twice.
func Counted(results []Result) int {
	n := 0
	for _, r := range results {
		if r.HandedTo == "" {
			n++
		}
	}
	return n
}

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"testing"
)

// Fixture colors are the raw mapped semantic colors of installed Omarchy
// themes: a near-grayscale theme, a theme whose accent equals its danger, a
// theme whose yellow sits close to its accent, a light theme with close state
// colors, and a light theme that already passes Infinitary's checks.
var fixtures = []struct {
	name  string
	seed  seed
	base  string
	fault bool
}{
	{
		name: "ash",
		seed: seed{"#121212", "#e0e0e0", "#626262", "#9e9e9e", "#8a8a8a", "#767676"},
		base: "dark", fault: true,
	},
	{
		name: "sakura-mochi",
		seed: seed{"#0b0d11", "#f0b7ca", "#f23888", "#d7be96", "#f23888", "#6f9485"},
		base: "dark", fault: true,
	},
	{
		name: "starship",
		seed: seed{"#1c1c1e", "#f5f5f7", "#ff9f0a", "#ffc27a", "#ff5f4a", "#a6dcef"},
		base: "dark", fault: true,
	},
	{
		name: "asayake",
		seed: seed{"#fbf5ee", "#282637", "#973757", "#885913", "#a5293f", "#176677"},
		base: "light", fault: true,
	},
	{
		name: "azure-automaton",
		seed: seed{"#eaf2fa", "#172e47", "#1864ab", "#825b0a", "#b03931", "#0e6c78"},
		base: "light", fault: false,
	},
}

func TestMapSeeds(t *testing.T) {
	// Live semantic keys from omarchy-theme-color --all on an Aether-generated theme.
	colors := map[string]string{
		"background": "#100f17", "foreground": "#e5dfef", "accent": "#c2aaf4",
		"yellow": "#e9c681", "red": "#f09598", "cyan": "#89d0d5",
	}
	want := seed{"#100f17", "#e5dfef", "#c2aaf4", "#e9c681", "#f09598", "#89d0d5"}
	if got := mapSeeds(colors); got != want {
		t.Fatalf("mapSeeds = %+v, want %+v", got, want)
	}
}

func TestRepairClearsInfinitaryFaults(t *testing.T) {
	for _, f := range fixtures {
		t.Run(f.name, func(t *testing.T) {
			raw := workOut(f.seed)
			if (len(raw.faults) > 0) != f.fault {
				t.Fatalf("raw faults = %v, expected fault=%t", raw.faults, f.fault)
			}
			fixed, ok := repair(f.seed)
			if !ok {
				t.Fatalf("repair failed for %s: raw faults %v", f.name, raw.faults)
			}
			w := workOut(fixed)
			if len(w.faults) != 0 {
				t.Fatalf("repaired palette still has faults: %v", w.faults)
			}
			if w.base != f.base {
				t.Fatalf("base = %s, want %s", w.base, f.base)
			}
			if fixed.Background != f.seed.Background || fixed.Text != f.seed.Text || fixed.Captain != f.seed.Captain {
				t.Fatalf("repair changed background, text or captain: %+v", fixed)
			}
			if w.margin < 0 {
				t.Fatalf("separation margin = %.4f, want >= 0", w.margin)
			}
		})
	}
}

func TestOwnThemeID(t *testing.T) {
	if got, want := ownThemeID("hinterlands"), "own-hinterlands"; got != want {
		t.Fatalf("ownThemeID = %s, want %s", got, want)
	}
	if got, want := ownThemeID("wallpaper-reel-eca7eb796b02aa62"), "own-wallpaper-reel-eca7eb796b02aa6"; got != want {
		t.Fatalf("ownThemeID = %s, want %s", got, want)
	}
	if got, want := ownThemeID(ownThemeName), "own-omarchy"; got != want {
		t.Fatalf("ownThemeID(ownThemeName) = %s, want %s", got, want)
	}
}

type fakeDoor struct {
	list     ownList
	look     map[string]json.RawMessage
	writes   []string
	order    []string
	rawCalls []json.RawMessage
}

func (d *fakeDoor) call(channel string, args any) (json.RawMessage, error) {
	payload, err := json.Marshal(args)
	if err != nil {
		return nil, err
	}
	d.rawCalls = append(d.rawCalls, payload)
	var params []json.RawMessage
	if err := json.Unmarshal(payload, &params); err != nil {
		return nil, err
	}
	switch channel {
	case "inf:settings:own-list:get":
		return json.Marshal(d.list)
	case "inf:settings:appearance:get":
		return json.Marshal(d.look)
	case "inf:settings:own-list:set":
		d.writes = append(d.writes, channel)
		d.order = append(d.order, "own-theme")
		var change struct {
			Themes []ownTheme `json:"themes"`
		}
		if err := json.Unmarshal(params[0], &change); err != nil {
			return nil, err
		}
		d.list.Themes = change.Themes
		return json.Marshal(d.list)
	case "inf:settings:appearance:set":
		d.writes = append(d.writes, channel)
		d.order = append(d.order, "theme")
		var look map[string]json.RawMessage
		if err := json.Unmarshal(params[0], &look); err != nil {
			return nil, err
		}
		d.look = look
		return json.Marshal(d.look)
	}
	return nil, fmt.Errorf("unexpected channel %s", channel)
}

func TestPublishOwnThemeThenThemeAndIdempotency(t *testing.T) {
	other := ownTheme{
		ID:     "own-other",
		Name:   "Other",
		Colors: seed{"#111111", "#eeeeee", "#88aaff", "#ffaa00", "#ff5555", "#55ffaa"},
		Look:   json.RawMessage(`{"corners":8}`),
	}
	door := &fakeDoor{
		list: ownList{Styles: []json.RawMessage{}, Themes: []ownTheme{other}},
		look: map[string]json.RawMessage{"theme": json.RawMessage(`"dark"`), "size": json.RawMessage(`110`)},
	}
	c := client{callFn: door.call}
	s := seed{"#100f17", "#e5dfef", "#c2aaf4", "#e9c681", "#f09598", "#89d0d5"}
	fixed, ok := repair(s)
	if !ok {
		t.Fatal("fixture failed Infinitary checks")
	}
	changed, err := publish(c, fixed, "dark")
	if err != nil {
		t.Fatal(err)
	}
	if !changed {
		t.Fatal("first publish reported no change")
	}
	if want := []string{"own-theme", "theme"}; !reflect.DeepEqual(door.order, want) {
		t.Fatalf("publish order = %v, want %v", door.order, want)
	}
	if len(door.list.Themes) != 2 || door.list.Themes[0].ID != "own-other" ||
		!bytes.Equal(door.list.Themes[0].Look, other.Look) {
		t.Fatalf("existing own theme or look lost: %+v", door.list.Themes)
	}
	if got := door.list.Themes[1]; got.ID != "own-omarchy" || got.Colors != fixed {
		t.Fatalf("saved theme = %+v, want own-omarchy with %+v", got, fixed)
	}
	if string(door.look["colorTheme"]) != `"own-omarchy"` || string(door.look["theme"]) != `"dark"` ||
		string(door.look["size"]) != `110` {
		t.Fatalf("appearance not worn correctly: %+v", door.look)
	}

	door.order = nil
	door.writes = nil
	changed, err = publish(c, fixed, "dark")
	if err != nil {
		t.Fatal(err)
	}
	if changed || len(door.writes) != 0 {
		t.Fatalf("rerun was not idempotent: changed=%t writes=%v", changed, door.writes)
	}
}

func TestPublishReplacesExistingWithoutDuplicating(t *testing.T) {
	door := &fakeDoor{
		list: ownList{Themes: []ownTheme{{ID: "own-omarchy", Name: "Omarchy", Colors: seed{"#000000", "#ffffff", "#112233", "#445566", "#778899", "#aabbcc"}}}},
		look: map[string]json.RawMessage{"theme": json.RawMessage(`"dark"`)},
	}
	c := client{callFn: door.call}
	s := seed{"#100f17", "#e5dfef", "#c2aaf4", "#e9c681", "#f09598", "#89d0d5"}
	if _, err := publish(c, s, "dark"); err != nil {
		t.Fatal(err)
	}
	if len(door.list.Themes) != 1 || door.list.Themes[0].Colors != s {
		t.Fatalf("theme duplicated or stale: %+v", door.list.Themes)
	}
}

func TestPublishStopsWhenDoorRefuses(t *testing.T) {
	c := client{callFn: func(channel string, args any) (json.RawMessage, error) {
		return nil, errors.New("not open")
	}}
	if _, err := publish(c, fixtures[0].seed, "dark"); err == nil {
		t.Fatal("expected error from closed command door")
	}
}

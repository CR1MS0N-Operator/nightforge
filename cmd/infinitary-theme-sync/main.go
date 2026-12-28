// Command infinitary-theme-sync maps the live Omarchy/Aether palette onto
// Infinitary's six own-theme seeds and publishes it through the own-theme and
// theme settings contracts.
//
// It is called by the single theme-set.d hook; every native theme set, refresh,
// mode switch and Aether apply goes through that hook.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type seed struct {
	Background string `json:"background"`
	Text       string `json:"text"`
	Accent     string `json:"accent"`
	Hot        string `json:"hot"`
	Danger     string `json:"danger"`
	Captain    string `json:"captain"`
}

type worked struct {
	base   string
	faults []string
	margin float64
}

// The floors and distances Infinitary's ownColorThemes and colorThemes enforce.
// Kept in sync with src/shared/colorThemes.ts (APART and FLOORS).
const (
	floorText   = 7.0
	floorState  = 3.0
	apartAccent = 0.12
	apartHot    = 0.06
)

var hexRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// --- OKLab / OKLCH and WCAG contrast, matching Infinitary's colorThemes.ts ---

type rgb [3]float64

func hexToRGB(hex string) rgb {
	h := strings.TrimPrefix(hex, "#")
	var out rgb
	for i := 0; i < 3; i++ {
		v, _ := strconv.ParseInt(h[i*2:i*2+2], 16, 64)
		out[i] = float64(v) / 255
	}
	return out
}

func rgbToHex(c rgb) string {
	var b strings.Builder
	b.WriteByte('#')
	for _, v := range c {
		n := int(math.Round(math.Min(1, math.Max(0, v)) * 255))
		fmt.Fprintf(&b, "%02x", n)
	}
	return b.String()
}

func linear(v float64) float64 {
	if v <= 0.04045 {
		return v / 12.92
	}
	return math.Pow((v+0.055)/1.055, 2.4)
}

func gamma(v float64) float64 {
	if v <= 0.0031308 {
		return 12.92 * v
	}
	return 1.055*math.Pow(v, 1/2.4) - 0.055
}

func rgbToOKLab(c rgb) rgb {
	r, g, b := linear(c[0]), linear(c[1]), linear(c[2])
	l := math.Cbrt(0.4122214708*r + 0.5363325363*g + 0.0514459929*b)
	m := math.Cbrt(0.2119034982*r + 0.6806995451*g + 0.1073969566*b)
	s := math.Cbrt(0.0883024619*r + 0.2817188376*g + 0.6299787005*b)
	return rgb{
		0.2104542553*l + 0.793617785*m - 0.0040720468*s,
		1.9779984951*l - 2.428592205*m + 0.4505937099*s,
		0.0259040371*l + 0.7827717662*m - 0.808675766*s,
	}
}

func oklabToRGB(c rgb) rgb {
	l := math.Pow(c[0]+0.3963377774*c[1]+0.2158037573*c[2], 3)
	m := math.Pow(c[0]-0.1055613458*c[1]-0.0638541728*c[2], 3)
	s := math.Pow(c[0]-0.0894841775*c[1]-1.291485548*c[2], 3)
	return rgb{
		gamma(4.0767416621*l - 3.3077115913*m + 0.2309699292*s),
		gamma(-1.2684380046*l + 2.6097574011*m - 0.3413193965*s),
		gamma(-0.0041960863*l - 0.7034186147*m + 1.707614701*s),
	}
}

type lch struct{ L, C, H float64 }

func toLCH(hex string) lch {
	c := rgbToOKLab(hexToRGB(hex))
	return lch{
		L: c[0],
		C: math.Hypot(c[1], c[2]),
		H: math.Mod(math.Atan2(c[2], c[1])*180/math.Pi+360, 360),
	}
}

func inGamut(c rgb) bool {
	return c[0] >= -0.0005 && c[0] <= 1.0005 &&
		c[1] >= -0.0005 && c[1] <= 1.0005 &&
		c[2] >= -0.0005 && c[2] <= 1.0005
}

func fromLCH(c lch) string {
	L := math.Min(1, math.Max(0, c.L))
	at := func(chroma float64) rgb {
		rad := c.H * math.Pi / 180
		return oklabToRGB(rgb{L, chroma * math.Cos(rad), chroma * math.Sin(rad)})
	}
	ch := c.C
	if !inGamut(at(ch)) {
		lo, hi := 0.0, ch
		for i := 0; i < 24; i++ {
			mid := (lo + hi) / 2
			if inGamut(at(mid)) {
				lo = mid
			} else {
				hi = mid
			}
		}
		ch = lo
	}
	return rgbToHex(at(ch))
}

func luminance(hex string) float64 {
	c := hexToRGB(hex)
	return 0.2126*linear(c[0]) + 0.7152*linear(c[1]) + 0.0722*linear(c[2])
}

func contrast(a, b string) float64 {
	x, y := luminance(a), luminance(b)
	if x < y {
		x, y = y, x
	}
	return (x + 0.05) / (y + 0.05)
}

func colorDistance(a, b string) float64 {
	p, q := rgbToOKLab(hexToRGB(a)), rgbToOKLab(hexToRGB(b))
	return math.Hypot(math.Hypot(p[0]-q[0], p[1]-q[1]), p[2]-q[2])
}

func leastContrast(color string, grounds []string) float64 {
	low := math.MaxFloat64
	for _, g := range grounds {
		if c := contrast(color, g); c < low {
			low = c
		}
	}
	return low
}

// lift moves lightness only, as Infinitary's lift does, to clear a contrast floor.
func lift(color string, grounds []string, floor float64, dark bool) string {
	if leastContrast(color, grounds) >= floor {
		return color
	}
	c := toLCH(color)
	lo, hi := c.L, 0.0
	if dark {
		hi = 1
	}
	out := color
	for i := 0; i < 24; i++ {
		mid := (lo + hi) / 2
		tried := fromLCH(lch{L: mid, C: c.C, H: c.H})
		if leastContrast(tried, grounds) >= floor {
			hi = mid
			out = tried
		} else {
			lo = mid
		}
	}
	return out
}

// workOut mirrors the surface, text and state-color calculations of
// workOutTheme (src/shared/colorThemes.ts) to reproduce its faults exactly.
func workOut(s seed) worked {
	bg := toLCH(s.Background)
	dark := bg.L < 0.6
	hue := bg.H
	if bg.C < 0.004 {
		hue = toLCH(s.Accent).H
	}
	step := []float64{0, 0.036, 0.066, 0.102}
	chroma := []float64{1, 1.45, 2.1, 2.6}
	least := []float64{0, 0.125, 0.16, 0.195}
	if !dark {
		step = []float64{0, 0.023, 0.042, -0.016}
		chroma = []float64{1, 0.6, 0.15, 1.4}
		least = []float64{0, 0, 0, 0}
	}
	cap := math.Max(0.06, bg.C)
	bg0 := strings.ToLower(s.Background)
	var bg2, bg3 string
	for i := 1; i < 4; i++ {
		L := math.Min(1, math.Max(bg.L+step[i], least[i]))
		c := fromLCH(lch{L: L, C: math.Min(cap, bg.C*chroma[i]), H: hue})
		switch i {
		case 2:
			bg2 = c
		case 3:
			bg3 = c
		}
	}
	worst := bg3
	if !dark {
		worst = bg0
	}
	fg1 := lift(strings.ToLower(s.Text), []string{worst}, floorText, dark)
	accent := lift(strings.ToLower(s.Accent), []string{bg2}, floorState, dark)
	hot := lift(strings.ToLower(s.Hot), []string{bg2}, floorState, dark)
	danger := lift(strings.ToLower(s.Danger), []string{bg2}, floorState, dark)

	distAH := colorDistance(accent, hot)
	distAD := colorDistance(accent, danger)
	distHD := colorDistance(hot, danger)
	textFloor := contrast(fg1, bg0) - floorText
	m := math.Min(math.Min(distAH-apartAccent, distAD-apartAccent), math.Min(distHD-apartHot, textFloor))

	var faults []string
	if distAH < apartAccent {
		faults = append(faults, "hot too close to accent")
	}
	if distAD < apartAccent {
		faults = append(faults, "danger too close to accent")
	}
	if distHD < apartHot {
		faults = append(faults, "danger too close to hot")
	}
	if contrast(fg1, bg0) < floorText {
		faults = append(faults, "text cannot reach 7:1 on background")
	}
	base := "dark"
	if !dark {
		base = "light"
	}
	return worked{base: base, faults: faults, margin: m}
}

type role struct {
	name string
	get  func(seed) string
	set  func(*seed, string)
}

var stateRoles = []role{
	{"accent", func(s seed) string { return s.Accent }, func(s *seed, v string) { s.Accent = v }},
	{"hot", func(s seed) string { return s.Hot }, func(s *seed, v string) { s.Hot = v }},
	{"danger", func(s seed) string { return s.Danger }, func(s *seed, v string) { s.Danger = v }},
}

// candidates returns gamut-safe OKLCH neighbors of a seed, closest first.
// The original color is always first, so an already-separating palette is never changed.
func candidates(hex string) []string {
	base := strings.ToLower(hex)
	orig := toLCH(base)
	type item struct {
		hex  string
		dist float64
	}
	seen := map[string]bool{base: true}
	items := []item{{hex: base, dist: 0}}
	add := func(h string) {
		h = strings.ToLower(h)
		if !hexRe.MatchString(h) || seen[h] {
			return
		}
		seen[h] = true
		items = append(items, item{h, colorDistance(base, h)})
	}
	for _, dL := range []float64{0, -0.04, 0.04, -0.08, 0.08, -0.14, 0.14} {
		for _, mul := range []float64{1, 0.7, 1.4, 2.2} {
			for h := 0; h < 360; h += 12 {
				c := lch{
					L: orig.L + dL,
					C: math.Max(orig.C*mul, 0.07*mul),
					H: float64(h),
				}
				add(fromLCH(c))
			}
		}
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].dist != items[j].dist {
			return items[i].dist < items[j].dist
		}
		return items[i].hex < items[j].hex
	})
	if len(items) > 480 {
		items = items[:480]
	}
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.hex
	}
	return out
}

// repair finds the smallest OKLab change to the three state seeds that clears
// every Infinitary fault, keeping background, text and captain untouched.
func repair(s seed) (seed, bool) {
	if len(workOut(s).faults) == 0 {
		return s, true
	}
	cur := s
	for pass := 0; pass < 6; pass++ {
		before := workOut(cur)
		if len(before.faults) == 0 {
			return cur, true
		}
		improved := false
		for _, r := range stateRoles {
			base := r.get(cur)
			var passHex string
			passDist := math.MaxFloat64
			var failHex string
			failMargin, failDist := before.margin, math.MaxFloat64
			for _, cand := range candidates(base) {
				trial := cur
				r.set(&trial, cand)
				w := workOut(trial)
				d := colorDistance(base, cand)
				if len(w.faults) == 0 && d < passDist {
					passHex, passDist = cand, d
				} else if len(w.faults) > 0 &&
					(w.margin > failMargin+1e-6 || (math.Abs(w.margin-failMargin) <= 1e-6 && d < failDist)) {
					failHex, failMargin, failDist = cand, w.margin, d
				}
			}
			choice := ""
			if passHex != "" {
				choice = passHex
			} else if failHex != "" {
				choice = failHex
			}
			if choice != "" && choice != base {
				r.set(&cur, choice)
				improved = true
			}
		}
		if !improved {
			break
		}
	}
	return cur, len(workOut(cur).faults) == 0
}

// --- Omarchy palette reading ---

func readLiveColors(omarchyBin string) (map[string]string, error) {
	out, err := exec.Command(omarchyBin, "--all").Output()
	if err != nil {
		return nil, fmt.Errorf("omarchy-theme-color --all: %w", err)
	}
	colors := make(map[string]string)
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		hex := strings.ToLower(fields[1])
		if hexRe.MatchString(hex) {
			colors[fields[0]] = hex
		}
	}
	for _, key := range []string{"background", "foreground", "accent", "yellow", "red", "cyan"} {
		if colors[key] == "" {
			return nil, fmt.Errorf("live palette missing %s", key)
		}
	}
	return colors, nil
}

// readSettledColors waits for two identical reads so an Aether apply's
// transient previous-theme restore is never published as the final palette.
func readSettledColors(omarchyBin string, maxWait time.Duration) (map[string]string, error) {
	first, err := readLiveColors(omarchyBin)
	if err != nil {
		return nil, err
	}
	deadline := time.Now().Add(maxWait)
	for time.Now().Before(deadline) {
		time.Sleep(400 * time.Millisecond)
		next, err := readLiveColors(omarchyBin)
		if err != nil {
			return nil, err
		}
		if maps.Equal(first, next) {
			return next, nil
		}
		first = next
	}
	return first, nil
}

func mapSeeds(colors map[string]string) seed {
	return seed{
		Background: colors["background"],
		Text:       colors["foreground"],
		Accent:     colors["accent"],
		Hot:        colors["yellow"],
		Danger:     colors["red"],
		Captain:    colors["cyan"],
	}
}

// ownThemeID matches Infinitary's ownStyleId (src/shared/ambientOwn.ts).
func ownThemeID(name string) string {
	slug := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			return r
		}
		return '-'
	}, strings.ToLower(name))
	slug = strings.Trim(slug, "-")
	if len(slug) > 30 {
		slug = strings.TrimRight(slug[:30], "-")
	}
	if slug != "" {
		return "own-" + slug
	}
	var hash uint32 = 2166136261
	for _, r := range name {
		hash = (hash ^ uint32(r)) * 16777619
	}
	return fmt.Sprintf("own-%d", hash)
}

// One stable own-theme tile tracks the live Omarchy/Aether palette. Naming it
// after each transient theme slug would pile up duplicate tiles on wallpaper
// rotation and break idempotency across refreshes.
const ownThemeName = "Omarchy"

// --- Infinitary command door ---

type client struct {
	bin    string
	dryRun bool
	callFn func(channel string, args any) (json.RawMessage, error)
}

func (c client) call(channel string, args any) (json.RawMessage, error) {
	if c.callFn != nil {
		return c.callFn(channel, args)
	}
	return c.axiCall(channel, args)
}

type apiReply struct {
	Value json.RawMessage `json:"value"`
}

// axiCall speaks to the person's own Infinitary through infinitary-axi, which
// authenticates on the local door. Task-shell variables are cleared so a theme
// set started by an agent is still the operator's own command.
func (c client) axiCall(channel string, args any) (json.RawMessage, error) {
	if c.dryRun {
		return nil, nil
	}
	payload, err := json.Marshal(args)
	if err != nil {
		return nil, err
	}
	tmp, err := os.CreateTemp("", "infinitary-theme-sync-*.json")
	if err != nil {
		return nil, err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.Write(payload); err != nil {
		tmp.Close()
		return nil, err
	}
	if err := tmp.Close(); err != nil {
		return nil, err
	}
	cmd := exec.Command(c.bin, "api", "--json", channel, "--input", name)
	cmd.Env = cleanEnv()
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = strings.TrimSpace(stdout.String())
		}
		return nil, fmt.Errorf("%s: %w: %s", channel, err, msg)
	}
	var reply apiReply
	if err := json.Unmarshal(stdout.Bytes(), &reply); err != nil {
		return nil, fmt.Errorf("parse %s reply: %w", channel, err)
	}
	return reply.Value, nil
}

func cleanEnv() []string {
	drop := map[string]bool{
		"INFINITARY_AXI_ADDRESS": true, "INFINITARY_AXI_KEY": true,
		"INFINITARY_AXI_VERSION": true, "INFINITARY_SHELL_ID": true,
		"INFINITARY_SHELL_CAP_MS": true, "INFINITARY_SHELL_STARTED_MS": true,
		"INFINITARY_LOAD_HOLD": true,
	}
	var out []string
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		if !drop[k] {
			out = append(out, kv)
		}
	}
	return out
}

type ownTheme struct {
	ID     string          `json:"id"`
	Name   string          `json:"name"`
	Colors seed            `json:"colors"`
	Look   json.RawMessage `json:"look,omitempty"`
}

type ownList struct {
	Styles []json.RawMessage `json:"styles"`
	Themes []ownTheme        `json:"themes"`
}

// publish saves the theme through own-theme's contract, then wears it through
// theme's contract. Identical reads produce no writes, so reruns are idempotent.
func publish(c client, s seed, base string) (bool, error) {
	name := ownThemeName
	id := ownThemeID(name)
	raw, err := c.call("inf:settings:own-list:get", []any{})
	if err != nil {
		return false, err
	}
	var list ownList
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &list); err != nil {
			return false, fmt.Errorf("parse own-list: %w", err)
		}
	}
	beforeThemes, err := json.Marshal(list.Themes)
	if err != nil {
		return false, err
	}
	ours := ownTheme{ID: id, Name: name, Colors: s}
	found := false
	for i, t := range list.Themes {
		if t.ID == id {
			ours.Look = t.Look
			list.Themes[i] = ours
			found = true
			break
		}
	}
	if !found {
		list.Themes = append(list.Themes, ours)
	}
	afterThemes, err := json.Marshal(list.Themes)
	if err != nil {
		return false, err
	}

	raw, err = c.call("inf:settings:appearance:get", []any{})
	if err != nil {
		return false, err
	}
	var appearance map[string]json.RawMessage
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &appearance); err != nil {
			return false, fmt.Errorf("parse appearance: %w", err)
		}
	}
	if appearance == nil {
		appearance = make(map[string]json.RawMessage)
	}
	delete(appearance, "ownColorThemes")
	delete(appearance, "ambientOwnStyles")
	beforeAppearance, err := json.Marshal(appearance)
	if err != nil {
		return false, err
	}
	appearance["theme"], _ = json.Marshal(base)
	appearance["colorTheme"], _ = json.Marshal(id)
	afterAppearance, err := json.Marshal(appearance)
	if err != nil {
		return false, err
	}

	if bytes.Equal(beforeThemes, afterThemes) && bytes.Equal(beforeAppearance, afterAppearance) {
		return false, nil
	}
	if !bytes.Equal(beforeThemes, afterThemes) {
		if _, err := c.call("inf:settings:own-list:set", []any{map[string]any{"themes": list.Themes}}); err != nil {
			return false, err
		}
	}
	if !bytes.Equal(beforeAppearance, afterAppearance) {
		if _, err := c.call("inf:settings:appearance:set", []any{appearance}); err != nil {
			return false, err
		}
	}
	return true, nil
}

func main() {
	dryRun := false
	settle := false
	var args []string
	for _, a := range os.Args[1:] {
		switch a {
		case "--dry-run":
			dryRun = true
		case "--settle":
			settle = true
		default:
			if strings.HasPrefix(a, "-") {
				fmt.Fprintf(os.Stderr, "infinitary-theme-sync: unknown option %s\n", a)
				os.Exit(2)
			}
			args = append(args, a)
		}
	}
	slug := ""
	if len(args) > 0 {
		slug = args[0]
	}

	omarchyBin := "omarchy-theme-color"
	if path, err := exec.LookPath(omarchyBin); err != nil {
		fmt.Fprintf(os.Stderr, "infinitary-theme-sync: %s not found\n", omarchyBin)
		os.Exit(1)
	} else {
		omarchyBin = path
	}
	var colors map[string]string
	var err error
	if settle {
		colors, err = readSettledColors(omarchyBin, 8*time.Second)
	} else {
		colors, err = readLiveColors(omarchyBin)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "infinitary-theme-sync: %v\n", err)
		os.Exit(1)
	}
	mapped := mapSeeds(colors)
	fixed, ok := repair(mapped)
	if !ok {
		fmt.Fprintf(os.Stderr, "infinitary-theme-sync: no separating palette for %s: %v\n", slug, workOut(mapped).faults)
		os.Exit(1)
	}
	axiBin := "infinitary-axi"
	if path, err := exec.LookPath(axiBin); err != nil {
		fmt.Fprintf(os.Stderr, "infinitary-theme-sync: %s not found\n", axiBin)
		os.Exit(1)
	} else {
		axiBin = path
	}
	c := client{bin: axiBin, dryRun: dryRun}
	if dryRun {
		w := workOut(fixed)
		out, _ := json.MarshalIndent(struct {
			ID     string `json:"id"`
			Name   string `json:"name"`
			Base   string `json:"base"`
			Colors seed   `json:"colors"`
			Repair bool   `json:"repaired"`
		}{ownThemeID(ownThemeName), ownThemeName, w.base, fixed, fixed != mapped}, "", "  ")
		fmt.Println(string(out))
		return
	}
	if _, err := publish(c, fixed, workOut(fixed).base); err != nil {
		fmt.Fprintf(os.Stderr, "infinitary-theme-sync: %v\n", err)
		os.Exit(1)
	}
	if home, err := os.UserHomeDir(); err == nil {
		state := filepath.Join(home, ".local", "state", "nightforge")
		_ = os.MkdirAll(state, 0o755)
		line := fmt.Sprintf("%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
			slug, fixed.Background, fixed.Text, fixed.Accent, fixed.Hot, fixed.Danger, fixed.Captain)
		_ = os.WriteFile(filepath.Join(state, "infinitary-theme-sync.last"), []byte(line), 0o644)
	}
}

// Package palette reads a theme's colors and fills in the ones it leaves out.
//
// The format is Omarchy's colors.toml, so themes made for Omarchy or OhMyDebn
// can be used as they are: named colors, or the older color0 to color15.
package palette

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"
)

// Names are in terminal order: color1 to color6, and color9 to color14 for
// their bright versions.
var Names = []string{"red", "green", "yellow", "blue", "magenta", "cyan"}

var hexColor = regexp.MustCompile(`^#[0-9a-f]{6}$`)

// Palette has every key listed in keys, always as lower case #rrggbb.
type Palette struct {
	Light  bool
	colors map[string]string
}

// Get returns a color. Asking for one that no palette has is a programming error.
func (p Palette) Get(name string) string {
	c, ok := p.colors[name]
	if !ok {
		panic("palette: no color named " + name)
	}
	return c
}

func Parse(data []byte) (Palette, error) {
	var raw map[string]any
	if err := toml.Unmarshal(data, &raw); err != nil {
		return Palette{}, err
	}
	c := make(map[string]string)
	for key, value := range raw {
		// Only a real color gets through: these end up inside config files.
		if s, ok := value.(string); ok {
			if s = strings.ToLower(s); hexColor.MatchString(s) {
				c[key] = s
			}
		}
	}
	if c["background"] == "" || c["foreground"] == "" {
		return Palette{}, errors.New("background and foreground are required, as #rrggbb")
	}
	bg, fg := c["background"], c["foreground"]
	missing := func(key string, values ...string) {
		for _, v := range append([]string{c[key]}, values...) {
			if v != "" {
				c[key] = v
				return
			}
		}
	}

	p := Palette{colors: c, Light: Luminance(bg) > 0.5}
	switch raw["mode"] {
	case "light":
		p.Light = true
	case "dark":
		p.Light = false
	}
	for i, name := range Names {
		missing(name, c[fmt.Sprintf("color%d", i+1)], fg)
		missing("bright_"+name, c[fmt.Sprintf("color%d", i+9)], c[name])
	}
	darker := 0.25
	if p.Light {
		darker = 0.04
	}
	missing("accent", c["blue"])
	missing("orange", Mix(c["red"], c["yellow"], 0.5))
	missing("bright_foreground", c["color15"], fg)
	missing("muted", c["color8"], Mix(bg, fg, 0.45))
	missing("selection", c["selection_background"], Mix(bg, c["accent"], 0.35))
	missing("lighter_background", Mix(bg, fg, 0.10))
	missing("dark_background", Mix(bg, "#000000", darker))
	missing("darker_background", Mix(bg, "#000000", darker*1.8))
	missing("cursor", c["bright_foreground"])
	missing("color0", bg)
	missing("color7", fg)
	return p, nil
}

// ANSI returns the 16 terminal colors, color0 to color15.
func (p Palette) ANSI() []string {
	out := []string{p.Get("color0")}
	for _, n := range Names {
		out = append(out, p.Get(n))
	}
	out = append(out, p.Get("color7"), p.Get("muted"))
	for _, n := range Names {
		out = append(out, p.Get("bright_"+n))
	}
	return append(out, p.Get("bright_foreground"))
}

// RGB splits a #rrggbb color.
func RGB(color string) (r, g, b int) {
	n, err := strconv.ParseUint(strings.TrimPrefix(color, "#"), 16, 32)
	if err != nil {
		panic("palette: not a color: " + color)
	}
	return int(n >> 16), int(n >> 8 & 0xff), int(n & 0xff)
}

// Mix blends two colors: amount 0 is a, 1 is b.
func Mix(a, b string, amount float64) string {
	r1, g1, b1 := RGB(a)
	r2, g2, b2 := RGB(b)
	ch := func(x, y int) int { return int(math.Round(float64(x) + float64(y-x)*amount)) }
	return fmt.Sprintf("#%02x%02x%02x", ch(r1, r2), ch(g1, g2), ch(b1, b2))
}

// Luminance and Contrast follow WCAG 2.
func Luminance(color string) float64 {
	ch := func(v int) float64 {
		c := float64(v) / 255
		if c <= 0.04045 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	r, g, b := RGB(color)
	return 0.2126*ch(r) + 0.7152*ch(g) + 0.0722*ch(b)
}

func Contrast(a, b string) float64 {
	hi, lo := Luminance(a), Luminance(b)
	if hi < lo {
		hi, lo = lo, hi
	}
	return (hi + 0.05) / (lo + 0.05)
}

// Readable moves color toward white or black just far enough to reach the
// contrast ratio on background.
func Readable(color, background string, ratio float64) string {
	target := Strongest(background, "#ffffff", "#000000")
	for step := 0; step < 20; step++ {
		if c := Mix(color, target, float64(step)/20); Contrast(c, background) >= ratio {
			return c
		}
	}
	return target
}

// Strongest returns the option that contrasts most with background.
func Strongest(background string, options ...string) string {
	best := options[0]
	for _, o := range options[1:] {
		if Contrast(o, background) > Contrast(best, background) {
			best = o
		}
	}
	return best
}

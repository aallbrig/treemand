package palette

import (
	"math"
	"strconv"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func luminance(hex string) float64 {
	var l float64
	for i, w := range []float64{0.2126, 0.7152, 0.0722} {
		v, _ := strconv.ParseUint(hex[1+2*i:3+2*i], 16, 8)
		c := float64(v) / 255
		if c <= 0.04045 {
			c /= 12.92
		} else {
			c = math.Pow((c+0.055)/1.055, 2.4)
		}
		l += w * c
	}
	return l
}

func contrast(a, b string) float64 {
	la, lb := luminance(a), luminance(b)
	return (math.Max(la, lb) + 0.05) / (math.Min(la, lb) + 0.05)
}

// backgrounds are the variants drawn behind text rather than as text.
var backgrounds = map[string]bool{"#00BFFF": true, ModalSelect: true}

// Every light variant reads on a white terminal: text at 4.5:1 against white,
// a background at 4.5:1 behind the terminal's black text.
func TestLightVariantsMeetWCAGOnWhite(t *testing.T) {
	for dark, light := range lightVariants {
		against := "#FFFFFF"
		if backgrounds[dark] {
			against = "#000000"
		}
		if r := contrast(light, against); r < 4.5 {
			t.Errorf("%s -> %s: %.2f:1 against %s, want >= 4.5", dark, light, r, against)
		}
	}
	if r := contrast(lightDim, "#FFFFFF"); r < 4.5 {
		t.Errorf("lightDim %s: %.2f:1 on white, want >= 4.5", lightDim, r)
	}
}

func TestColor(t *testing.T) {
	if got, want := Color("#50fa7b"), (lipgloss.AdaptiveColor{Light: "#2A8441", Dark: "#50fa7b"}); got != want {
		t.Errorf("Color(default green) = %#v, want %#v", got, want)
	}
	if got, want := Color("#123456"), lipgloss.Color("#123456"); got != want {
		t.Errorf("Color(user colour) = %#v, want %#v unchanged", got, want)
	}
}

func TestFaded(t *testing.T) {
	defer lipgloss.SetHasDarkBackground(true)

	lipgloss.SetHasDarkBackground(true)
	if s := Faded("#50FA7B"); !s.GetFaint() || s.GetForeground() != lipgloss.Color("#50FA7B") {
		t.Errorf("dark: Faded = faint %v fg %v, want faint #50FA7B", s.GetFaint(), s.GetForeground())
	}
	lipgloss.SetHasDarkBackground(false)
	if s := Faded("#50FA7B"); s.GetFaint() || s.GetForeground() != lipgloss.Color("#2A8441") {
		t.Errorf("light: Faded = faint %v fg %v, want #2A8441 without faint", s.GetFaint(), s.GetForeground())
	}
	if s := Faded(""); s.GetFaint() || s.GetForeground() != lipgloss.Color(lightDim) {
		t.Errorf("light: Faded(\"\") = faint %v fg %v, want %s", s.GetFaint(), s.GetForeground(), lightDim)
	}
}

package look

import (
	"math"
	"testing"
)

// Glass 100 is solid: the pane gradient starts 0.06 under the alpha.
func TestGlassAlpha(t *testing.T) {
	for glass, want := range map[int]float64{52: 0.52, 62: 0.62, 81: 0.84, 100: 1.06} {
		if got := Alpha(glass); math.Abs(got-want) > 1e-9 {
			t.Errorf("Alpha(%d) = %v, want %v", glass, got, want)
		}
	}
}

// A file from before with more see-through glass reads as the lowest value.
func TestLowGlassReadsAsLowest(t *testing.T) {
	if got := LoadSettings(lookFile(t, `{"glass":20}`)).Glass; got != 52 {
		t.Errorf("glass %d, want 52", got)
	}
}

package render_test

import (
	"testing"

	"stock/pkg/render"
)

func TestFormatChange(t *testing.T) {
	t.Parallel()

	for change, want := range map[float64]string{
		0.015097: "+1.51%", -0.0199438: "−1.99%", 0: "0.00%", -0.00001: "0.00%", 1.5: "+150.00%",
	} {
		if got := render.FormatChange(change); got != want {
			t.Errorf("FormatChange(%v) = %q, want %q", change, got, want)
		}
	}
}

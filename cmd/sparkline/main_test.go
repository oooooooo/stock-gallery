package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/image/font/gofont/goregular"

	"stock/pkg/render"
)

const twoStocks = `{"title": "Up", "rising": true, "columns": ["Long", "Short"], "stocks": [
	{"name": "Climber", "change": 0.05, "lines": [[100, 110, 120, 130], [130, 120]]},
	{"name": "Faller", "change": 0.01, "lines": [[130, 120, 110, 100], [100, 120]]}
]}`

func fontFile(t *testing.T) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "font.ttf")

	err := os.WriteFile(path, goregular.TTF, 0o600)
	if err != nil {
		t.Fatal(err)
	}

	return path
}

func drawn(t *testing.T, input string) image.Image {
	t.Helper()

	var stdout bytes.Buffer

	err := run([]string{"sparkline", "-font", fontFile(t)}, strings.NewReader(input), &stdout)
	if err != nil {
		t.Fatal(err)
	}

	img, err := png.Decode(&stdout)
	if err != nil {
		t.Fatalf("stdout is not a PNG: %v", err)
	}

	return img
}

// lineEnds returns the height of the line of the given color at its left and right end within area.
func lineEnds(img image.Image, area image.Rectangle, line color.RGBA) (int, int, bool) {
	var left, right int

	found := false

	for x := area.Min.X; x < area.Max.X; x++ {
		for y := area.Min.Y; y < area.Max.Y; y++ {
			if color.RGBAModel.Convert(img.At(x, y)) != line {
				continue
			}

			if !found {
				left, found = y, true
			}

			right = y

			break // the top of the line in this column
		}
	}

	return left, right, found
}

func TestRunDrawsTheTwoLinesOfEachStockSideBySideInTheGivenOrder(t *testing.T) {
	t.Parallel()

	img := drawn(t, twoStocks)

	// below the header of 128 px, rows of 104 px; the second line starts right of x=800
	for name, test := range map[string]struct {
		area   image.Rectangle
		climbs bool
	}{
		"first stock, long":   {image.Rect(0, 128, 800, 232), true},
		"first stock, short":  {image.Rect(800, 128, 1280, 232), false},
		"second stock, long":  {image.Rect(0, 232, 800, 336), false},
		"second stock, short": {image.Rect(800, 232, 1280, 336), true},
	} {
		left, right, found := lineEnds(img, test.area, render.RisingColor)
		if !found || left == right || (left > right) != test.climbs {
			t.Errorf("%s: the line goes from y=%d to y=%d (found: %t), want climbing: %t", name, left, right, found, test.climbs)
		}
	}
}

func TestRunDrawsFallingStocksInTheOtherColor(t *testing.T) {
	t.Parallel()

	img := drawn(t, strings.Replace(twoStocks, "true", "false", 1))

	if _, _, found := lineEnds(img, img.Bounds(), render.FallingColor); !found {
		t.Error("no line has the falling color")
	}

	if _, _, found := lineEnds(img, img.Bounds(), render.RisingColor); found {
		t.Error("a line has the rising color")
	}
}

func TestRunDrawsAStockWhosePriceNeverMoved(t *testing.T) {
	t.Parallel()

	img := drawn(t, `{"title": "Up", "rising": true, "columns": ["Long"], "stocks": [{"name": "Flat", "change": 0, "lines": [[100, 100]]}]}`)

	left, right, found := lineEnds(img, img.Bounds(), render.RisingColor)
	if !found || left != right {
		t.Errorf("the line goes from y=%d to y=%d (found: %t), want it flat", left, right, found)
	}
}

func TestRunWritesNothingOnFailure(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct{ font, input, want string }{
		"not JSON":     {fontFile(t), "Error", "parse JSON"},
		"extra line":   {fontFile(t), strings.Replace(twoStocks, `, "Short"`, "", 1), "Climber has 2 lines for 1 columns"},
		"no stocks":    {fontFile(t), `{"title": "Up", "stocks": []}`, "no stock data"},
		"missing font": {"/no/such/font.ttc", twoStocks, "/no/such/font.ttc"},
	} {
		var stdout bytes.Buffer

		err := run([]string{"sparkline", "-font", test.font}, strings.NewReader(test.input), &stdout)
		if err == nil || !strings.Contains(err.Error(), test.want) {
			t.Errorf("%s: the error is %v, want it to say %q", name, err, test.want)
		}

		if stdout.Len() != 0 {
			t.Errorf("%s: stdout has %d bytes, want nothing", name, stdout.Len())
		}
	}
}

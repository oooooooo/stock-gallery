package render

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"slices"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

// Red for a rise and blue for a fall, as Japanese stock pages show them.
var (
	RisingColor  = color.RGBA{0xc8, 0x32, 0x2b, 0xff}
	FallingColor = HighColor
)

// The image is twice as wide as it is shown, so that it stays sharp on a phone.
const (
	sparkWidth      = 1280
	sparkMargin     = 48
	sparkHeader     = 128
	sparkRow        = 104
	sparkHeight     = 68
	sparkTitleSize  = 40
	sparkTextSize   = 36
	sparkLabelSize  = 26
	sparkTitleY     = 62
	sparkColumnY    = 114
	sparkTextOffset = 13 // from the middle of a row to the baseline
)

// sparkColumns are the left and right ends of the lines, between the company name and the change.
var sparkColumns = [][2]float32{{430, 770}, {820, 1050}}

var errLines = errors.New("a stock needs one line for each column")

// SparkStock is one row: its name, its change (0.01 is 1%) and the prices of its line in each column.
type SparkStock struct {
	Name   string      `json:"name"`
	Change float64     `json:"change"`
	Lines  [][]float64 `json:"lines"`
}

// Sparklines is one image of stocks that all rose or all fell, in the order they are drawn.
// Columns are the labels above the lines, at most two.
type Sparklines struct {
	Title   string       `json:"title"`
	Rising  bool         `json:"rising"`
	Columns []string     `json:"columns"`
	Stocks  []SparkStock `json:"stocks"`
}

// FormatChange writes 0.0151 as "+1.51%", and a change that rounds to zero without a sign.
func FormatChange(change float64) string {
	percent := math.Round(change*10000) / 100

	switch {
	case percent > 0:
		return fmt.Sprintf("+%.2f%%", percent)
	case percent < 0:
		return fmt.Sprintf("−%.2f%%", -percent)
	}

	return "0.00%"
}

// RenderSparklines draws one row for each stock: its name, its lines and its change.
// fontData is a font file that has the characters of the names; the Go fonts have no Japanese.
func RenderSparklines(chart Sparklines, fontData []byte) (*image.RGBA, error) {
	if len(chart.Stocks) == 0 {
		return nil, errNoStocks
	}

	if len(chart.Columns) > len(sparkColumns) {
		return nil, fmt.Errorf("%w: got %d columns, at most %d", errLines, len(chart.Columns), len(sparkColumns))
	}

	for _, stock := range chart.Stocks {
		if len(stock.Lines) != len(chart.Columns) {
			return nil, fmt.Errorf("%w: %s has %d lines for %d columns", errLines, stock.Name, len(stock.Lines), len(chart.Columns))
		}
	}

	faces, err := loadSparkFaces(fontData)
	if err != nil {
		return nil, err
	}

	img := image.NewRGBA(image.Rect(0, 0, sparkWidth, sparkHeader+len(chart.Stocks)*sparkRow))
	draw.Draw(img, img.Bounds(), image.NewUniform(surface), image.Point{}, draw.Src)
	drawText(img, faces.title, primary, sparkMargin, sparkTitleY, chart.Title)

	for i, label := range chart.Columns {
		drawText(img, faces.small, secondary, int(sparkColumns[i][0]), sparkColumnY, label)
	}

	line := FallingColor
	if chart.Rising {
		line = RisingColor
	}

	for i, stock := range chart.Stocks {
		top := sparkHeader + i*sparkRow
		middle := top + sparkRow/2
		change := FormatChange(stock.Change)

		fillRect(img, image.Rect(sparkMargin, top, sparkWidth-sparkMargin, top+2), grid)
		drawText(img, faces.label, primary, sparkMargin, middle+sparkTextOffset, stock.Name)
		drawText(img, faces.label, primary, sparkWidth-sparkMargin-textWidth(faces.label, change), middle+sparkTextOffset, change)

		for column, closes := range stock.Lines {
			strokeLine(img, sparkPoints(closes, sparkColumns[column], middle), line)
		}
	}

	return img, nil
}

func loadSparkFaces(fontData []byte) (faces, error) {
	collection, err := opentype.ParseCollection(fontData)
	if err != nil {
		return faces{}, fmt.Errorf("parse font: %w", err)
	}

	// the first font of the Noto Sans CJK collection is the Japanese one
	parsed, err := collection.Font(0)
	if err != nil {
		return faces{}, fmt.Errorf("first font: %w", err)
	}

	var result faces

	for _, face := range []struct {
		target *font.Face
		size   float64
	}{{&result.title, sparkTitleSize}, {&result.label, sparkTextSize}, {&result.small, sparkLabelSize}} {
		*face.target, err = opentype.NewFace(parsed, &opentype.FaceOptions{Size: face.size, DPI: 72, Hinting: font.HintingFull})
		if err != nil {
			return faces{}, fmt.Errorf("font of size %v: %w", face.size, err)
		}
	}

	return result, nil
}

// sparkPoints spreads the prices over the width of a column, from the lowest price to the highest.
func sparkPoints(closes []float64, column [2]float32, middle int) []point {
	if len(closes) == 0 {
		return nil
	}

	low, high := slices.Min(closes), slices.Max(closes)
	points := make([]point, 0, len(closes))

	for i, value := range closes {
		height := 0.5 // a price that never moved is a line in the middle
		if high > low {
			height = (value - low) / (high - low)
		}

		points = append(points, point{
			column[0] + (column[1]-column[0])*float32(i)/float32(max(len(closes)-1, 1)),
			float32(middle) + sparkHeight*float32(0.5-height),
		})
	}

	return points
}

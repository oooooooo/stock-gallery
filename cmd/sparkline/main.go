// Command sparkline draws stocks that rose, or stocks that fell, as one PNG image
// with a row for each stock: its name, the lines of its prices and its change.
//
//	echo '{"title": "Up", "rising": true, "columns": ["5年", "2週間"],
//		"stocks": [{"name": "トヨタ自動車", "change": 0.01, "lines": [[90, 99, 100], [99, 100]]}]}' |
//		go run ./cmd/sparkline > up.png
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"image/png"
	"io"
	"os"

	"stock/pkg/render"
)

// defaultFont is where Debian and Ubuntu put the font of the package fonts-noto-cjk.
const defaultFont = "/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc"

func run(args []string, stdin io.Reader, stdout io.Writer) error {
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	fontPath := flags.String("font", defaultFont, "a font file that has the characters of the names")

	err := flags.Parse(args[1:])
	if err != nil {
		return fmt.Errorf("failed to parse flags: %w", err)
	}

	var chart render.Sparklines

	err = json.NewDecoder(stdin).Decode(&chart)
	if err != nil {
		return fmt.Errorf("failed to parse JSON: %w", err)
	}

	fontData, err := os.ReadFile(*fontPath)
	if err != nil {
		return fmt.Errorf("failed to read the font: %w", err)
	}

	img, err := render.RenderSparklines(chart, fontData)
	if err != nil {
		return fmt.Errorf("failed to render: %w", err)
	}

	// encoded in memory first, so a failure to draw or encode leaves nothing on stdout;
	// a failed write can still leave a part, so the exit status tells whether the PNG is whole
	var encoded bytes.Buffer

	err = png.Encode(&encoded, img)
	if err != nil {
		return fmt.Errorf("failed to encode PNG: %w", err)
	}

	_, err = encoded.WriteTo(stdout)
	if err != nil {
		return fmt.Errorf("failed to write PNG: %w", err)
	}

	return nil
}

func main() {
	err := run(os.Args, os.Stdin, os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

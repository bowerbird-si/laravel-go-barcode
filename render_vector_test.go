package barcode

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestMatrixVectorFixtureGrids(t *testing.T) {
	data, err := os.ReadFile("testdata/conformance/cases/2d.json")
	if err != nil {
		t.Fatal(err)
	}
	type fixture struct {
		ID, Method string
		Input      struct {
			W, H    float64
			Padding int
			Color   string
		}
		Expected struct {
			Output string
			Grid   struct {
				Cols, Rows int
				Hex        []string `json:"rows_hex"`
			}
		}
	}
	var fixtures []fixture
	// Filter vector cases before unmarshalling color since raster fixtures use RGB arrays.
	var rows []json.RawMessage
	if err := json.Unmarshal(data, &rows); err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		var kind struct{ Method string }
		if err := json.Unmarshal(row, &kind); err != nil {
			t.Fatal(err)
		}
		if kind.Method != "getBarcodeSVG" && kind.Method != "getBarcodeHTML" {
			continue
		}
		if !strings.Contains(string(row), "\"rows_hex\"") {
			continue
		}
		var entry fixture
		if err := json.Unmarshal(row, &entry); err != nil {
			t.Fatal(err)
		}
		fixtures = append(fixtures, entry)
	}
	for _, c := range fixtures {
		t.Run(c.ID, func(t *testing.T) {
			grid := c.Expected.Grid
			m := Matrix{width: grid.Cols, height: grid.Rows, modules: make([]bool, grid.Rows*grid.Cols)}
			for y, encoded := range grid.Hex {
				row, err := hex.DecodeString(encoded)
				if err != nil {
					t.Fatal(err)
				}
				for x := range grid.Cols {
					m.modules[y*grid.Cols+x] = row[x/8]&(0x80>>uint(x%8)) != 0
				}
			}
			opts := []Option2D{ModuleSize(c.Input.W, c.Input.H), Padding(c.Input.Padding)}
			if c.Input.Color != "" {
				opts = append(opts, ForegroundCSS(c.Input.Color))
			}
			g, err := New2D(opts...)
			if err != nil {
				t.Fatal(err)
			}
			format := SVGFormat
			if c.Method == "getBarcodeHTML" {
				format = HTMLFormat
			}
			out, err := g.Render(m, format)
			if err != nil {
				t.Fatal(err)
			}
			if string(out) != c.Expected.Output {
				t.Fatalf("render mismatch\nfirst bytes got: %.180q\nfirst bytes want: %.180q", out, c.Expected.Output)
			}
		})
	}
}

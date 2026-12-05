package barcode

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"strings"
	"testing"
)

func TestMatrixRasterAndErrors(t *testing.T) {
	for _, group := range []string{"2d", "files_and_errors"} {
		data, err := os.ReadFile("testdata/conformance/cases/" + group + ".json")
		if err != nil {
			t.Fatal(err)
		}
		var fixtures []struct {
			ID, Surface, Method string
			Input               struct {
				Code, Type string
				TypeHex    string `json:"type_hex"`
				Color      json.RawMessage
				BgColor    []byte
				W, H       float64
				Padding    int
				Logo       bool
				Fraction   float64 `json:"logo_width_percent"`
			}
			Expected struct {
				ErrorClass    string `json:"error_class"`
				ErrorMessage  string `json:"error_message"`
				Width, Height int
				Background    [4]uint8 `json:"background_rgba"`
				Bar           [4]uint8 `json:"bar_rgba"`
				Grid          struct {
					Cols, Rows int
					Hex        []string `json:"rows_hex"`
				}
				LogoBox *struct{ Left, Top, Width int } `json:"logo_box"`
			}
		}
		if err := json.Unmarshal(data, &fixtures); err != nil {
			t.Fatal(err)
		}
		for _, c := range fixtures {
			if c.Surface != "2d" || c.ID == "err-qr-literal-backslash-zero" {
				continue
			}
			if c.Method != "getBarcodePNG" && c.Expected.ErrorClass == "" && c.Input.TypeHex == "" {
				continue
			}
			t.Run(c.ID, func(t *testing.T) {
				if c.Input.TypeHex != "" {
					raw, err := hex.DecodeString(c.Input.TypeHex)
					if err != nil {
						t.Fatal(err)
					}
					if _, err := ParseType2D(string(raw)); !errors.Is(err, ErrInvalidOption) {
						t.Fatalf("expected invalid option, got %v", err)
					}
					return
				}
				typ, err := ParseType2D(c.Input.Type)
				if strings.HasPrefix(c.Expected.ErrorMessage, "Unsupported barcode type:") {
					if !errors.Is(err, ErrUnsupportedType) {
						t.Fatalf("expected unsupported type, got %v", err)
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				if c.Expected.ErrorClass != "" {
					if _, err := (Generator2D{}).Encode(c.Input.Code, typ); !errors.Is(err, ErrInvalidCode) {
						t.Fatalf("expected invalid code, got %v", err)
					}
					return
				}
				opts := []Option2D{ModuleSize(c.Input.W, c.Input.H), Padding(c.Input.Padding)}
				if len(c.Input.Color) > 0 {
					var rgb [3]uint8
					if err := json.Unmarshal(c.Input.Color, &rgb); err != nil {
						t.Fatal(err)
					}
					opts = append(opts, Foreground(color.NRGBA{R: rgb[0], G: rgb[1], B: rgb[2], A: 255}))
				}
				if rgb := c.Input.BgColor; len(rgb) == 3 {
					opts = append(opts, Background(color.NRGBA{R: rgb[0], G: rgb[1], B: rgb[2], A: 255}))
				}
				if c.Input.Logo {
					src := image.NewRGBA(image.Rect(0, 0, 8, 8))
					draw.Draw(src, src.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
					opts = append(opts, Logo(src, c.Input.Fraction))
				}
				g, err := New2D(opts...)
				if err != nil {
					t.Fatal(err)
				}
				grid := c.Expected.Grid
				m := Matrix{typ: typ, width: grid.Cols, height: grid.Rows, modules: make([]bool, grid.Cols*grid.Rows)}
				for y, row := range grid.Hex {
					bin, err := hex.DecodeString(row)
					if err != nil {
						t.Fatal(err)
					}
					for x := range grid.Cols {
						m.modules[y*grid.Cols+x] = bin[x/8]&(0x80>>uint(x%8)) != 0
					}
				}
				out, err := g.Render(m, PNGFormat)
				if err != nil {
					t.Fatal(err)
				}
				actual, err := png.Decode(bytes.NewReader(out))
				if err != nil {
					t.Fatal(err)
				}
				if actual.Bounds().Dx() != c.Expected.Width || actual.Bounds().Dy() != c.Expected.Height {
					t.Fatalf("bounds %v, want %d × %d", actual.Bounds(), c.Expected.Width, c.Expected.Height)
				}
				var logoBox image.Rectangle
				if box := c.Expected.LogoBox; box != nil {
					logoBox = image.Rect(box.Left, box.Top, box.Left+box.Width, box.Top+box.Width)
				}
				for y := range actual.Bounds().Dy() {
					for x := range actual.Bounds().Dx() {
						want := c.Expected.Background
						if x >= c.Input.Padding && y >= c.Input.Padding && m.At((x-c.Input.Padding)/int(c.Input.W), (y-c.Input.Padding)/int(c.Input.H)) {
							want = c.Expected.Bar
						}
						if image.Pt(x, y).In(logoBox) {
							want = [4]uint8{255, 255, 255, 255}
						}
						px := color.NRGBAModel.Convert(actual.At(x, y)).(color.NRGBA)
						if [4]uint8{px.R, px.G, px.B, px.A} != want {
							t.Fatalf("pixel (%d,%d) = %v, want %v", x, y, px, want)
						}
					}
				}
			})
		}
	}
}

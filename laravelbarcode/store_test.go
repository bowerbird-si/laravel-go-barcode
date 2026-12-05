package laravelbarcode

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-barcode"
)

func TestStoreFormatsAndNames(t *testing.T) {
	dir := t.TempDir()
	p, err := New(StoreDir(dir), StoreURL("https://example.test/barcodes/"))
	if err != nil {
		t.Fatal(err)
	}
	oracle, err := os.ReadFile("../testdata/conformance/cases/files_and_errors.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixtures []struct {
		ID, Surface string
		Expected    struct {
			Image struct {
				Width, Height int
				Transparent   bool
				Scanlines     map[string]struct {
					Y    int
					Runs [][2]int
				}
			}
		}
		Input struct {
			Code, Type, Filename string
			W, H                 float64
			Padding              int
			Background           []uint8 `json:"bgcolor"`
		}
	}
	if err := json.Unmarshal(oracle, &fixtures); err != nil {
		t.Fatal(err)
	}
	names := map[string]string{
		"file-1d-png-path-default-slug":          "sku-1042.png",
		"file-1d-png-path-custom-sanitized":      "label-42.png",
		"file-1d-jpg-path-custom-jpeg-ext":       "card-9.jpg",
		"file-1d-png-uri":                        "uri-1d-1.png",
		"file-1d-jpg-uri":                        "uri-1d-2.jpg",
		"file-2d-png-path-default-slug":          "httpsexampletestitem7qrcode.png",
		"file-2d-png-path-custom-filename":       "item-7.png",
		"file-2d-png-uri":                        "dm-uri-1datamatrix.png",
		"file-2d-png-path-same-symbol-in-memory": "dm-sample-12345datamatrix.png",
	}
	for _, fixture := range fixtures {
		name, ok := names[fixture.ID]
		if !ok {
			continue
		}
		delete(names, fixture.ID)
		t.Run(fixture.ID, func(t *testing.T) {
			in := fixture.Input
			var got Stored
			var rendered []byte
			var err error
			var background barcode.Option
			if len(in.Background) == 3 {
				background = barcode.Background(color.NRGBA{R: in.Background[0], G: in.Background[1], B: in.Background[2], A: 255})
			}
			if fixture.Surface == "1d" {
				opts := []barcode.Option1D{barcode.BarWidth(in.W), barcode.Height(in.H)}
				if background != nil {
					opts = append(opts, background)
				}
				typ, e := barcode.ParseType1D(in.Type)
				if e != nil {
					t.Fatal(e)
				}
				format := barcode.PNGFormat
				if strings.HasSuffix(name, ".jpg") {
					format = barcode.JPEGFormat
				}
				got, err = p.store1D(in.Filename, in.Code, typ, format, opts)
				if err != nil {
					t.Fatal(err)
				}
				g, e := p.linear.With(opts...)
				if e != nil {
					t.Fatal(e)
				}
				rendered, err = g.Generate(in.Code, typ, format)
			} else {
				opts := []barcode.Option2D{barcode.ModuleSize(in.W, in.H), barcode.Padding(in.Padding)}
				if background != nil {
					opts = append(opts, background)
				}
				typ, e := barcode.ParseType2D(in.Type)
				if e != nil {
					t.Fatal(e)
				}
				got, err = p.store2D(in.Filename, in.Code, typ, barcode.PNGFormat, opts)
				if err != nil {
					t.Fatal(err)
				}
				g, e := p.matrix.With(opts...)
				if e != nil {
					t.Fatal(e)
				}
				rendered, err = g.PNG(in.Code, typ)
				if err != nil {
					t.Fatal(err)
				}
				matrix, e := g.Encode(in.Code, typ)
				if e != nil {
					t.Fatal(e)
				}
				stored, e := os.Open(got.Path)
				if e != nil {
					t.Fatal(e)
				}
				img, _, e := image.Decode(stored)
				stored.Close()
				if e != nil {
					t.Fatal(e)
				}
				clear := color.NRGBA{R: 255, G: 255, B: 255}
				if rgb := in.Background; len(rgb) == 3 {
					clear = color.NRGBA{R: rgb[0], G: rgb[1], B: rgb[2], A: 255}
				}
				assertStoredModules(t, img, matrix, int(in.W), int(in.H), in.Padding, clear)
			}
			if err != nil {
				t.Fatal(err)
			}
			assertStored(t, got, name, dir, rendered)
			if fixture.Surface == "1d" && fixture.Expected.Image.Width > 0 {
				want := fixture.Expected.Image
				im, _, err := image.Decode(bytes.NewReader(rendered))
				if err != nil {
					t.Fatal(err)
				}
				if im.Bounds().Dx() != want.Width || im.Bounds().Dy() != want.Height {
					t.Fatalf("rendered dimensions %v, want %d × %d", im.Bounds(), want.Width, want.Height)
				}
				jpeg := strings.HasSuffix(name, ".jpg")
				for _, line := range want.Scanlines {
					x := 0
					for _, run := range line.Runs {
						for i := range run[1] {
							if jpeg && i != run[1]/2 {
								continue
							}
							r, _, _, alpha := im.At(x+i, line.Y).RGBA()
							if want.Transparent && run[0] == 0 {
								if alpha != 0 {
									t.Fatalf("expected transparency at (%d,%d)", x+i, line.Y)
								}
								continue
							}
							tolerance := uint32(0)
							if jpeg {
								tolerance = 24 * 257
							}
							if run[0] == 1 && r > tolerance || run[0] == 0 && r < 65535-tolerance {
								t.Fatalf("unexpected color at (%d,%d), bar flag %d, red %d", x+i, line.Y, run[0], r)
							}
						}
						x += run[1]
					}
					if x != im.Bounds().Dx() {
						t.Fatalf("fixture scanline has width %d, want %d", x, im.Bounds().Dx())
					}
				}
			}
		})
	}
	if len(names) != 0 {
		t.Fatalf("missing fixture IDs: %v", names)
	}
}

func assertStored(t *testing.T, got Stored, name, dir string, want []byte) {
	t.Helper()
	full := filepath.Join(dir, name)
	uri := "https://example.test/barcodes/" + name
	if got != (Stored{Name: name, Path: full, URI: uri}) {
		t.Fatalf("stored = %+v, want %s and %s", got, full, uri)
	}
	data, err := os.ReadFile(got.Path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, want) {
		t.Fatal("stored image differs from the in-memory rendering")
	}
}

func assertStoredModules(t *testing.T, img image.Image, m barcode.Matrix, width, height, padding int, clear color.NRGBA) {
	t.Helper()
	wantBounds := image.Rect(0, 0, m.Width()*width+2*padding, m.Height()*height+2*padding)
	if img.Bounds() != wantBounds {
		t.Fatalf("stored image bounds %v, want %v", img.Bounds(), wantBounds)
	}
	for y := 0; y < wantBounds.Dy(); y++ {
		for x := 0; x < wantBounds.Dx(); x++ {
			want := clear
			if x >= padding && y >= padding && m.At((x-padding)/width, (y-padding)/height) {
				want = color.NRGBA{A: 255}
			}
			if got := color.NRGBAModel.Convert(img.At(x, y)); got != want {
				t.Fatalf("pixel (%d,%d) = %v, want %v", x, y, got, want)
			}
		}
	}
}

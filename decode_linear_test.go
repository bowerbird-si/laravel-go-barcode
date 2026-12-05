package barcode

import (
	"bytes"
	"image/color"
	"image/png"
	"testing"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/oned"
)

func TestLinearStandardDecoders(t *testing.T) {
	for _, c := range []struct {
		kind          Type1D
		payload, want string
		reader        gozxing.Reader
		hints         map[gozxing.DecodeHintType]interface{}
	}{
		{C39, "alpha-42", "ALPHA-42", oned.NewCode39Reader(), nil},
		{C39Plus, "alpha-42", "ALPHA-42", oned.NewCode39ReaderWithFlags(true, false), nil},
		{C128, "A12345B", "A12345B", oned.NewCode128Reader(), nil},
		{C128A, "AB\x04", "AB\x04", oned.NewCode128Reader(), nil},
		{C128B, "item-7", "item-7", oned.NewCode128Reader(), nil},
		{C128C, "123456", "123456", oned.NewCode128Reader(), nil},
		{GS1128, "(10)LOT99(21)SER001", "]C110LOT99\x1d21SER001", oned.NewCode128Reader(), map[gozxing.DecodeHintType]interface{}{gozxing.DecodeHintType_ASSUME_GS1: true}},
		{Codabar, "C1234D", "1234", oned.NewCodaBarReader(), nil},
		{EAN8, "9638507", "96385074", oned.NewEAN8Reader(), nil},
		{EAN13, "590123412345", "5901234123457", oned.NewEAN13Reader(), nil},
		{UPCA, "04210000526", "042100005264", oned.NewUPCAReader(), nil},
		{UPCE, "123450", "01234505", oned.NewUPCEReader(), nil},
	} {
		t.Run(c.kind.String(), func(t *testing.T) {
			g, err := New1D(BarWidth(3), Height(48), Padding(36), Background(color.NRGBA{R: 255, G: 255, B: 255, A: 255}))
			if err != nil {
				t.Fatal(err)
			}
			data, err := g.PNG(c.payload, c.kind)
			if err != nil {
				t.Fatal(err)
			}
			im, err := png.Decode(bytes.NewReader(data))
			if err != nil {
				t.Fatal(err)
			}
			bitmap, err := gozxing.NewBinaryBitmapFromImage(im)
			if err != nil {
				t.Fatal(err)
			}
			decoded, err := c.reader.Decode(bitmap, c.hints)
			if err != nil {
				t.Fatal(err)
			}
			if decoded.GetText() != c.want {
				t.Fatalf("decoded %q, want %q", decoded.GetText(), c.want)
			}
		})
	}
}

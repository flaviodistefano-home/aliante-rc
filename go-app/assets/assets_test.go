package assets

import (
	"bytes"
	"image"
	"testing"

	"github.com/fyne-io/oksvg"
	"github.com/srwiley/rasterx"
)

func TestSVGAssetsLoadAndRenderWithOksvg(t *testing.T) {
	files := []struct {
		name string
		data []byte
	}{
		{"joystick-timone.svg", TimoneResource.Content()},
		{"joystick-coda.svg", CodaResource.Content()},
		{"joystick-alettoni.svg", AlettoniResource.Content()},
	}

	for _, f := range files {
		icon, err := oksvg.ReadReplacingCurrentColor(bytes.NewReader(f.data), "#000000")
		if err != nil {
			t.Errorf("%s failed oksvg.ReadReplacingCurrentColor: %v", f.name, err)
			continue
		}
		if icon.ViewBox.W <= 0 || icon.ViewBox.H <= 0 {
			t.Errorf("%s invalid ViewBox: %+v", f.name, icon.ViewBox)
			continue
		}
		if len(icon.SVGPaths) == 0 {
			t.Errorf("%s parsed 0 SVGPaths", f.name)
			continue
		}

		// Verifica anche il rendering completo (stesso percorso di fyne/internal/svg.Draw)
		w, h := 192, 96
		img := image.NewRGBA(image.Rect(0, 0, w, h))
		scanner := rasterx.NewScannerGV(int(icon.ViewBox.W), int(icon.ViewBox.H), img, img.Bounds())
		raster := rasterx.NewDasher(w, h, scanner)
		icon.SetTarget(0, 0, float64(w), float64(h))
		icon.Draw(raster, 1.0)
	}
}

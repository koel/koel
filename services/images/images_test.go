package images

import (
	"image"
	"image/color"
	"os"
	"testing"
)

func TestScalingDownKeepsEveryPartOfTheImageInPlace(t *testing.T) {
	const scale, width, height = 2, scalingBand + 30, 2*scalingBand + 10

	source := image.NewRGBA(image.Rect(0, 0, scale*width, scale*height).Add(image.Pt(31, -47)))
	for y := range scale * height {
		for x := range scale * width {
			shade := color.RGBA{R: uint8(x * 255 / (scale * width)), G: uint8(y * 255 / (scale * height)), A: 255}
			source.SetRGBA(source.Rect.Min.X+x, source.Rect.Min.Y+y, shade)
		}
	}

	scaled := scaleDown(source, width)
	if scaled.Bounds() != image.Rect(0, 0, width, height) {
		t.Fatalf("the scaled image covers %v", scaled.Bounds())
	}

	for y := range height {
		for x := range width {
			shade := scaled.At(x, y).(color.RGBA)
			horizontal, vertical := int(shade.R)-x*255/width, int(shade.G)-y*255/height
			if max(horizontal, -horizontal, vertical, -vertical) > 2 || shade.A != 255 {
				t.Fatalf("the pixel at %d,%d is %v", x, y, shade)
			}
		}
	}
}

func TestAnAVIFImageIsRead(t *testing.T) {
	avif, err := os.ReadFile("testdata/cover.avif")
	if err != nil {
		t.Fatal(err)
	}

	if !IsImage(avif) {
		t.Error("the AVIF image wasn't read")
	}
}

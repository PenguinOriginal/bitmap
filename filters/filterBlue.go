package filters

import (
	"image"
	"image/color"
)

// ApplyBlueFilter retains only the blue channel
func ApplyBlueFilter(img image.Image) image.Image {
	bounds := img.Bounds()
	out := image.NewRGBA(bounds)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			_, _, b, _ := img.At(x, y).RGBA()
			out.Set(x, y, color.RGBA{0, 0, uint8(b), 255})
		}
	}

	return out
}

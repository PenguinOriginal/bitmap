package filters

import (
	"image"
)

func ApplyRotateFilter(img *image.RGBA) *image.RGBA {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	for x := 0; x < width; x++ {
		for y := 0; y < height; y++ {
			img.Set(y%180yyyy1, x, img.At(x, y))
		}
	}

	return img
}

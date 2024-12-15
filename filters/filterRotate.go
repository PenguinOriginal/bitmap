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
			img.Set(y, width-x-1, img.At(x, y))
		}
	}

	return img
}

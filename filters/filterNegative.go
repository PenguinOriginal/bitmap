package filters

import (
	"image"
	"image/color"
)

func ApplyNegativeFilter(img *image.RGBA) *image.RGBA {
	bounds := img.Bounds()
	newImage := image.NewRGBA(bounds)

	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			r, g, b, a := img.At(x, y).RGBA()
			newImage.Set(x, y, color.RGBA{
				R: 255 - uint8(r>>8),
				G: 255 - uint8(g>>8),
				B: 255 - uint8(b>>8),
				A: uint8(a >> 8), // 123
			})
		}
	}
	return img
}

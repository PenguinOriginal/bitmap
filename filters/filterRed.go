package filters

import (
	"image"
	"image/color"
)

func ApplyRedFilter(img *image.RGBA) *image.RGBA {
	bounds := img.Bounds()
	for y := 0; y < bounds.Dy(); y++ {
		for x := 0; x < bounds.Dx(); x++ {
			c := img.At(x, y)
			r, _, _, a := c.RGBA()

			img.Set(x, y, color.RGBA{
				R: uint8(r >> 8), // красный цвет
				G: 0,
				B: 0,
				A: uint8(a >> 8),
			})
		}
	}
	return img
}

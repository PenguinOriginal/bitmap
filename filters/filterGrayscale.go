package filters

import (
	"image"
	"image/color"
)

func ApplyGrayscaleFilter(img *image.RGBA) *image.RGBA {
	bounds := img.Bounds()
	for y := 0; y < bounds.Dy(); y++ {
		for x := 0; x < bounds.Dx(); x++ {
			c := img.At(x, y)
			_, _, b, a := c.RGBA()

			img.Set(x, y, color.RGBA{
				R: 0,             // Красный канал = 0
				G: 0,             // Зеленый канал = 0
				B: uint8(b >> 8), // Синий канал = значение синего
				A: uint8(a >> 8), // Альфа канал остается прежним
			})
		}
	}
	return img
}

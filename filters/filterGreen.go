package filters

import (
	"image"
	"image/color"
)

func ApplyGreenFilter(img *image.RGBA) *image.RGBA {
	bounds := img.Bounds()
	width, height := bounds.Max.X, bounds.Max.Y

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			c := img.At(x, y)
			_, g, _, a := c.RGBA()
			img.Set(x, y, color.RGBA{
				R: 0,             // Красный канал = 0
				G: uint8(g >> 8), // Зеленый канал = 0
				B: 0,             // Синий канал = значение синего
				A: uint8(a >> 8), // Альфа канал остается прежним
			})
		}
	}
	return img
}

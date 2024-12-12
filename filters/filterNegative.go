package filters

import (
	"image"
	"image/color"
)

func ApplyNegativeFilter(img *image.RGBA) *image.RGBA {
	bounds := img.Bounds()
	width, height := bounds.Max.X, bounds.Max.Y

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			c := img.At(x, y)
			r, g, b, _ := c.RGBA()
			img.Set(x, y, color.RGBA{
				R: uint8(b >> 8), // Красный канал = 0
				G: uint8(g >> 8), // Зеленый канал = 0
				B: uint8(r >> 8), // Синий канал = значение синего
				A: 0,             // Альфа канал остается прежним
			})
		}
	}
	return img
}

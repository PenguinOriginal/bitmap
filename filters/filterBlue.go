package filters

import (
	"image"
	"image/color"
)

func ApplyBlueFilter(img *image.RGBA) *image.RGBA {
	bounds := img.Bounds()
	width, height := bounds.Max.X, bounds.Max.Y

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			c := img.At(x, y)
			_, _, b, a := c.RGBA()
			img.Set(x, y, color.RGBA{
				R: 0,         
				G: 0,             
				B: uint8(b >> 8), 
				A: uint8(a >> 8), 
			})
		}
	}
	return img
}

package filters

import (
	"image"
)

func ApplyMirrorV(img *image.RGBA) *image.RGBA {
	bounds := img.Bounds()
	width, height := bounds.Dx(), bounds.Dy()

	mirroredImg := image.NewRGBA(bounds)

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			topColor := img.At(x, y)
			bottomColor := img.At(x, height-y-1)

			mirroredImg.Set(x, y, bottomColor)
			mirroredImg.Set(x, height-y-1, topColor)
		}
	}

	return mirroredImg
}

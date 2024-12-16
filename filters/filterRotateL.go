package filters

import (
	"image"
)

func ApplyRotateFilterL(img *image.RGBA) *image.RGBA {
	bounds := img.Bounds()
	width, height := bounds.Dx(), bounds.Dy()

	rotatedImg := image.NewRGBA(image.Rect(0, 0, height, width))

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			pixelColor := img.At(x, y)

			rotatedImg.Set(y, width-1-x, pixelColor)
		}
	}

	return rotatedImg
}

package filters

import (
	"image"
	"image/color"
)

// ApplyGrayscaleFilter converts the image to grayscale.
func ApplyGrayscaleFilter(img image.Image) image.Image {
	bounds := img.Bounds()
	newImage := image.NewRGBA(bounds)

	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			r, g, b, a := img.At(x, y).RGBA()
			gray := uint8((r + g + b) / 3 >> 8)
			newImage.Set(x, y, color.RGBA{
				R: gray,
				G: gray,
				B: gray,
				A: uint8(a >> 8),
			})
		}
	}
	return img
}

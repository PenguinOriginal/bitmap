package filters

import (
	"image"
	"image/color"

	"golang.org/x/text/width"
)

func ApplyRotateFilter(img image.Image) image.Image {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	rotated := image.NewRGBA(image.Rect(0, 0, height, width))

	for x:= 0; x < bounds.Dx(); x++ {
		for y:= 0; y < bounds.Dy(); y++ {
           rotated.Set(y, width-x-1, img.At(x, y))
        }
    }

	return rotated 
}
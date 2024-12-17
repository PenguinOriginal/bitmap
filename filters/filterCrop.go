package filters

import (
	"fmt"
	"image"
)

func ApplyCropFilter(ofx, ofy, width, height int, img *image.RGBA) *image.RGBA {
	croppedImg := image.NewRGBA(image.Rect(0, 0, width, height))
	for cy := 0; cy < height; cy++ {
		fmt.Println(cy)
		for cx := 0; cx < width; cx++ {
			croppedImg.Set(cx, cy, img.At(ofx+cx, ofy+cy))
		}
	}
	return croppedImg
}

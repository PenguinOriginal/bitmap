package filters

import "image"

func ApplyCropFilter(x, y, width, height int, img *image.RGBA) *image.RGBA {
	croppedImg := image.NewRGBA(image.Rect(x, y, x+width, y+height))
	for cy := 0; cy < height; cy++ {
		for cx := 0; cx < width; cx++ {
			croppedImg.Set(cx, cy, img.At(x+cx, y+cy))
		}
	}
	return croppedImg
}

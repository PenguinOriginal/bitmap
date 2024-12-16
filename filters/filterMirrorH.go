package filters

import (
	"image"
)

func ApplyMirrorH(img *image.RGBA) *image.RGBA {
	// Получаем размеры исходного изображения
	bounds := img.Bounds()
	width, height := bounds.Dx(), bounds.Dy()

	mirroredImg := image.NewRGBA(bounds)

	// Проходим по каждому ряду изображения
	for y := 0; y < height; y++ {
		for x := 0; x < width/2; x++ {
			leftColor := img.At(x, y)
			rightColor := img.At(width-x-1, y)

			mirroredImg.Set(x, y, rightColor)
			mirroredImg.Set(width-x-1, y, leftColor)
		}
	}

	return mirroredImg
}

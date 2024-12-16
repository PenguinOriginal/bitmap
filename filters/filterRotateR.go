package filters

import (
	"image"
)

func ApplyRotateFilterR(img *image.RGBA) *image.RGBA {
	// Получаем размеры исходного изображения
	bounds := img.Bounds()
	width, height := bounds.Dx(), bounds.Dy()

	rotatedImg := image.NewRGBA(image.Rect(0, 0, height, width))

	// Поворачиваем изображение
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			pixelColor := img.At(x, y)

			rotatedImg.Set(height-1-y, x, pixelColor)
		}
	}

	return rotatedImg
}

package filters

import (
	"image"
	"image/color"
)

func ApplyGrayscaleFilter(img *image.RGBA) *image.RGBA {
	bounds := img.Bounds()
	newImage := image.NewRGBA(bounds)

	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			// Получаем компоненты цвета (r, g, b) в диапазоне от 0 до 65535
			r, g, b, a := img.At(x, y).RGBA()

			// Преобразуем значения в диапазон [0, 255]
			r = r >> 8
			g = g >> 8
			b = b >> 8
			a = a >> 8

			// Вычисляем серый цвет как усредненное значение
			gray := uint8((r + g + b) / 3)

			// Устанавливаем серый оттенок для каждого пикселя
			newImage.Set(x, y, color.RGBA{
				R: gray,
				G: gray,
				B: gray,
				A: uint8(a),
			})
		}
	}

	return newImage // Возвращаем новое изображение с серыми оттенками
}

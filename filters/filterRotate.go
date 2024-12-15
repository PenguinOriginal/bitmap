package filters

import (
	"image"
	"os"

	. "bitmap/rwBMP"
)

// ApplyRotateFilter поворачивает BMP изображение на 90 градусов по часовой стрелке
//  read and write only individual logic work!
func ApplyRotateFilter(inputPath string) *image.RGBA {
	// Читаем исходное изображение
	img, err := ReadBMP(inputPath)
	if err != nil {
		os.Exit(1)
	}

	// Получаем размеры исходного изображения
	bounds := img.Bounds()
	width, height := bounds.Dx(), bounds.Dy()

	// Создаем новое изображение с повернутыми размерами
	rotatedImg := image.NewRGBA(image.Rect(0, 0, height, width))

	// Поворачиваем изображение
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			// Получаем цвет пикселя из исходного изображения
			pixelColor := img.At(x, y)

			// Помещаем пиксель в новую позицию после поворота
			rotatedImg.Set(height-1-y, x, pixelColor)
		}
	}

	return rotatedImg
}

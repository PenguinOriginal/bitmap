package filters

import (
	"fmt"
	"image"

	. "bitmap/rwBMP"
)

// ApplyRotateFilter поворачивает BMP изображение на 90 градусов по часовой стрелке
//  read and write only individual logic work!
func ApplyRotateFilter(inputPath, outputPath string) error {
	// Читаем исходное изображение
	img, err := ReadBMP(inputPath)
	if err != nil {
		return fmt.Errorf("не удалось прочитать изображение: %w", err)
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

	// Сохраняем повернутое изображение
	err = WriteBMP(outputPath, rotatedImg)
	if err != nil {
		return fmt.Errorf("не удалось сохранить изображение: %w", err)
	}

	return nil
}

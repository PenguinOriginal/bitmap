package main

import (
	"fmt"
	"image"

	. "bitmap/rwvBMP" // Замените на реальный путь к пакету rwBMP
)

// RotateBMP90Degrees поворачивает BMP изображение на 90 градусов по часовой стрелке
func RotateBMP90Degrees(inputPath, outputPath string) error {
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

// Пример использования функции
func main() {
	inputPath := "sample.bmp"
	outputPath := "rotated.bmp"

	err := RotateBMP90Degrees(inputPath, outputPath)
	if err != nil {
		fmt.Println("Ошибка при повороте изображения:", err)
		return
	}

	fmt.Println("Изображение успешно повернуто и сохранено в", outputPath)
}

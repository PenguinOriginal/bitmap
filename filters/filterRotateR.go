package filters

import (
	"fmt"
	"image"
)

// func ApplyRotateFilterR(img *image.RGBA) *image.RGBA {
// 	// Получаем размеры исходного изображения
// 	bounds := img.Bounds()
// 	width, height := bounds.Dx(), bounds.Dy()

// 	rotatedImg := image.NewRGBA(image.Rect(0, 0, height, width))

// 	// Поворачиваем изображение
// 	for y := 0; y < height; y++ {
// 		for x := 0; x < width; x++ {
// 			pixelColor := img.At(x, y)

// 			rotatedImg.Set(height-1-y, x, pixelColor)
// 		}
// 	}

// 	return rotatedImg
// }

func ApplyRotate(img *image.RGBA, rotate int) *image.RGBA {
	// Get the original image dimensions
	bounds := img.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	var rotatedImg *image.RGBA
	fmt.Println(rotate)
	// Determine rotation direction and create rotated image
	switch {
	case rotate < 0:

		// Rotate left (counter-clockwise)
		rotatedImg = image.NewRGBA(image.Rect(0, 0, height, width))
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				pixelColor := img.At(x, y)

				rotatedImg.Set(y, width-1-x, pixelColor)
			}
		}
	case rotate > 0:

		// Rotate right (clockwise)
		rotatedImg = image.NewRGBA(image.Rect(0, 0, height, width))
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				pixelColor := img.At(x, y)
				rotatedImg.Set(height-1-y, x, pixelColor)
			}
		}
	default:
		// No rotation

		return img
	}

	return rotatedImg
}

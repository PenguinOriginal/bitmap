package filters

import (
	"image"
	"image/color"
)

func ApplyBlurFilter(img *image.RGBA) *image.RGBA {
	bounds := img.Bounds()

	kernelSize := 9
	offset := kernelSize / 2

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			var r, g, b, a uint32
			var count uint32

			for ky := -offset; ky <= offset; ky++ {
				for kx := -offset; kx <= offset; kx++ {
					nx, ny := x+kx, y+ky
					if nx >= bounds.Min.X && nx < bounds.Max.X && ny >= bounds.Min.Y && ny < bounds.Max.Y {
						cr, cg, cb, ca := img.At(nx, ny).RGBA()
						r += cr
						g += cg
						b += cb
						a += ca
						count++
					}
				}
			}

			// Усреднение значений
			if count > 0 {
				r /= count
				g /= count
				b /= count
				a /= count
			}

			// Запись усредненного значения в новое изображение
			img.Set(x, y, color.RGBA{
				R: uint8(r >> 8), // Преобразуем в 8-битные значения
				G: uint8(g >> 8),
				B: uint8(b >> 8),
				A: uint8(a >> 8),
			})
		}
	}

	return img
}

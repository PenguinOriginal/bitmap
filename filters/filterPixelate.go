package filters

import (
	"image"
	"image/color"
	"log"
)

func ApplyPixelateFilter(img *image.RGBA) *image.RGBA {
	blockSize := 20 // если равно 1 - это один пиксель, а 10 +/- это большой размер блока состоящий из пикселей. 10 default value
	bounds := img.Bounds()

	if blockSize < 1 {
		log.Fatal("The block cannot be less than 1")
	}

	for y := bounds.Min.Y; y < bounds.Max.Y; y += blockSize {
		for x := bounds.Min.X; x < bounds.Max.X; x += blockSize {
			var r, g, b, a uint32
			var count uint32
			for bx := x; bx < x+blockSize && bx < bounds.Max.X; bx++ {
				for by := y; by < y+blockSize && by < bounds.Max.Y; by++ {
					cr, cg, cb, ca := img.At(bx, by).RGBA()
					r += cr
					g += cg
					b += cb
					a += ca
					count++
				}
			}

			r /= count
			g /= count
			b /= count
			a /= count

			for bx := x; bx < x+blockSize && bx < bounds.Max.X; bx++ {
				for by := y; by < y+blockSize && by < bounds.Max.Y; by++ {
					img.Set(bx, by, color.RGBA{
						R: uint8(r >> 8),
						G: uint8(g >> 8),
						B: uint8(b >> 8),
						A: uint8(a >> 8),
					})
				}
			}
		}
	}

	return img
}

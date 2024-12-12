package filters

import (
	"fmt"
	"image"
	"image/color"
)

// ApplyPixelateFilter applies a pixelation effect with a block size of 20.
func ApplyPixelateFilter(img image.Image) image.Image {
	blockSize := 1
	bounds := img.Bounds()
	newImage := image.NewRGBA(bounds)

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
					newImage.Set(bx, by, color.RGBA{
						R: uint8(r >> 8),
						G: uint8(g >> 8),
						B: uint8(b >> 8),
						A: uint8(a >> 8),
					})
				}
			}
		}
	}
	fmt.Println("123")
	return img
}

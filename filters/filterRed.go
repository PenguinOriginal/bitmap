package filters

import (
	"image"
	"image/color"
)

func ApplyRedFilter(img *image.RGBA) *image.RGBA {
	bounds := img.Bounds()
	for y := 0; y < bounds.Dy(); y++ {
		for x := 0; x < bounds.Dx(); x++ {
			c := img.At(x, y)
			r, _, _, a := c.RGBA()

			img.Set(x, y, color.RGBA{
				R: uint8(r >> 8), // Красный канал = 0
				G: 0,             // Зеленый канал = 0
				B: 0,             // Синий канал = значение синего
				A: uint8(a >> 8), // Альфа канал остается прежним
			})
		}
	}
	return img
}

// // ApplyRedFilter retains only the red channel
// func ApplyRedFilter(img image.Image) image.Image {
// 	bounds := img.Bounds()
// 	width, height := bounds.Max.X, bounds.Max.Y

// 	// Create a new RGBA image to store the result
// 	newImg := image.NewRGBA(image.Rect(0, 0, width, height))

// 	// Loop through every pixel
// 	for y := 0; y < height; y++ {
// 		for x := 0; x < width; x++ {
// 			// Get the color of the pixel
// 			originalColor := img.At(x, y)

// 			// Convert to RGBA
// 			r, _, _, a := originalColor.RGBA()

// 			// Retain only the red channel
// 			newImg.Set(x, y, color.RGBA{
// 				R: uint8(r >> 8), // Red channel
// 				G: 0,             // No green channel
// 				B: 0,             // No blue channel
// 				A: uint8(a >> 8), // Alpha channel
// 			})
// 		}
// 	}

// 	return img
// }

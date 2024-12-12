package filters

import (
	"image"
	"image/color"
)

// ApplyBlueFilter retains only the blue channel
func ApplyBlueFilter(img image.Image) image.Image {
	bounds := img.Bounds()
	width, height := bounds.Max.X, bounds.Max.Y

	// Create a new RGBA image to store the result
	newImg := image.NewRGBA(image.Rect(0, 0, width, height))

	// Loop through every pixel
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			// Get the color of the pixel
			originalColor := img.At(x, y)

			// Convert to RGBA
			_, _, B, A := originalColor.RGBA()

			// Retain only the blue channel
			newImg.Set(x, y, color.RGBA{
				R: 0,             // No red channel
				G: 0,             // No green channel
				B: uint8(B >> 8), // Blue channel
				A: uint8(A >> 8), // Alpha channel
			})
		}
	}

	return img
}

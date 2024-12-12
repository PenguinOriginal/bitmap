package filters

import (
	"image"
	"image/color"
)

// ApplyGreenFilter retains only the green channel
func ApplyGreenFilter(img image.Image) image.Image {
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
			_, g, _, a := originalColor.RGBA()

			// Retain only the green channel
			newImg.Set(x, y, color.RGBA{
				R: 0,             // No red channel
				G: uint8(g >> 8), // Green channel
				B: 0,             // No blue channel
				A: uint8(a >> 8), // Alpha channel
			})
		}
	}

	return img
}

package commands

import (
	. "bitmap/filters"
	. "bitmap/rwBMP"
	"fmt"
	"image"
	"os"
)

func HandleApply() {
	if len(os.Args) < 4 {
		fmt.Fprintf(os.Stderr, "Usage: %s apply <filter> <filename> <output_filename>\n", os.Args[0])
		os.Exit(1)
	}

	filter := os.Args[2] // Здесь берется конкретный фильтр, например "--filter=blue"
	inputFile := os.Args[3]
	outputFile := os.Args[4]

	img, err := ReadBMP(inputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}

	img1, ok := img.(*image.RGBA)
	if !ok {
		fmt.Fprintln(os.Stderr, "Error: image is not in RGBA format")
		os.Exit(1)
	}

	img1 = applyFilter(img1, filter)
	if img1 == nil {
		fmt.Fprintf(os.Stderr, "Error applying filter: %s\n", filter)
		os.Exit(1)
	}

	if err := WriteBMP(outputFile, img1); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing file: %v\n", err)
		os.Exit(1)
	}
}

func applyFilter(img *image.RGBA, filter string) *image.RGBA {
	switch filter {
	case "--filter=blue":
		ApplyBlueFilter(img)
	case "--filter=grayscale":
		ApplyGrayscaleFilter(img)
	case "--filter=negative":
		ApplyNegativeFilter(img)
	case "--filter=red":
		ApplyRedFilter(img)
	case "--filter=green":
		ApplyGreenFilter(img)
	case "--filter=pixelate":
		ApplyPixelateFilter(img)
	case "--filter=blur":
		ApplyBlurFilter(img)
	default:
		fmt.Fprintf(os.Stderr, "Invalid filter: %s\n", filter)
		os.Exit(1)
	}
	return img
}

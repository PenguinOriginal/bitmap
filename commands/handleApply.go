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

	filters := os.Args[2]
	inputFile := os.Args[3]
	outputFile := os.Args[4]

	img, err := ReadBMP(inputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}

	for _, filter := range filters {
		img = applyFilter(img, filter)
		if img == nil {
			fmt.Fprintf(os.Stderr, "Error applying filter: %s\n", filter)
			os.Exit(1)
		}
	}

	if err := WriteBMP(outputFile, img); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing file: %v\n", err)
		os.Exit(1)
	}
}

func applyFilter(img image.Image, filter string) image.Image {
	switch filter {
	case "--filter=blue":
		return ApplyBlueFilter(img)
	case "--filter=grayscale":
		return ApplyGrayscaleFilter(img)
	case "--filter=negative":
		return ApplyNegativeFilter(img)
	case "--filter=red":
		return ApplyRedFilter(img)
	case "--filter=green":
		return ApplyGreenFilter(img)
	case "--filter=blur":
		return ApplyBlurFilter(img)
	case "--filter=pixelate":
		return ApplyPixelateFilter(img)
	default:
		fmt.Fprintln(os.Stderr, "Invalid filter: %s\n", filter)
		os.Exit(1)
	}
}

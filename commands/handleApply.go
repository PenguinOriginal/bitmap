package commands

import (
	. "bitmap/filters"
	. "bitmap/rwBMP"
	"flag"
	"fmt"
	"image"
	"os"
)

func HandleApply() {
	if len(os.Args) < 4 {
		fmt.Fprintf(os.Stderr, "Usage: %s apply <filter> <filename> <output_filename>\n", os.Args[0])
		os.Exit(1)
	}

	flagFiltr := flag.String("filter", "", "для отброжение фальтра")
	flag.CommandLine.Parse(os.Args[2:])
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

	img1 = applyFilter(img1, *flagFiltr)
	if img1 == nil {
		fmt.Fprintf(os.Stderr, "Error applying filter: %s\n", *flagFiltr)
		os.Exit(1)
	}

	if err := WriteBMP(outputFile, img1); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing file: %v\n", err)
		os.Exit(1)
	}
}

func applyFilter(img *image.RGBA, flagFiltr string) *image.RGBA {
	switch flagFiltr {
	case "blue":
		ApplyBlueFilter(img)
	case "grayscale":
		ApplyGrayscaleFilter(img)
	case "negative":
		ApplyNegativeFilter(img)
	case "red":
		ApplyRedFilter(img)
	case "green":
		ApplyGreenFilter(img)
	case "pixelate":
		ApplyPixelateFilter(img)
	case "blur":
		ApplyBlurFilter(img)
	default:
		fmt.Fprintf(os.Stderr, "Invalid filter: %s\n", flagFiltr)
		os.Exit(1)
	}
	return img
}

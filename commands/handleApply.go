package commands

import (
	. "bitmap/filters"
	. "bitmap/rwBMP"
	"flag"
	"fmt"
	"image"
	"os"
	"strings"
)

func HandleApply() {
	if len(os.Args) < 4 {
		fmt.Fprintf(os.Stderr, "Usage: %s apply <filter> <filename> <output_filename>\n", os.Args[0])
		os.Exit(1)
	}

	flagFiltrs := flag.String("filter", "", "список фильтров через запятую (например, blue,grayscale)")
	flag.CommandLine.Parse(os.Args[2:])
	args := os.Args
	var inputFile, outputFile string

	for i := range args[2:] {
		if strings.HasSuffix(args[i], ".bmp") {
			inputFile = args[i]
			outputFile = args[i+1]
			break
		}

		if *flagFiltrs == "" {
			fmt.Fprintln(os.Stderr, "Error: No filter specified")
			os.Exit(1)
		}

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

		filters := splitFilters(*flagFiltrs)

		for _, filter := range filters {
			img1 = applyFilter(img1, filter)
			if img1 == nil {
				fmt.Fprintf(os.Stderr, "Error applying filter: %s\n", filter)
				os.Exit(1)
			}
		}

		if err := WriteBMP(outputFile, img1); err != nil {
			fmt.Fprintf(os.Stderr, "Error writing file: %v\n", err)
			os.Exit(1)
		}
	}
}

func splitFilters(filtersStr string) []string {
	return strings.Split(filtersStr, ",")
}

func applyFilter(img *image.RGBA, filter string) *image.RGBA {
	switch filter {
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
		fmt.Fprintf(os.Stderr, "Invalid filter: %s\n", filter)
		os.Exit(1)
	}
	return img
}

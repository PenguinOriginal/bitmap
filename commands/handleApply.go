package commands

import (
	. "bitmap/filters"
	. "bitmap/rwBMP"
	"fmt"
	"image"
	"os"
	"strings"
)

func HandleApply() {
	if len(os.Args) < 4 {
		fmt.Fprintf(os.Stderr, "Usage: apply <filter> <filename> <output_filename>\n")
		os.Exit(1)
	}
	var hasRotate bool

	args := os.Args
	var filterList []string
	var inputFile, outputFile string

	for i := 2; i < len(args); i++ {
		if strings.HasPrefix(args[i], "--filter=") {
			result := strings.ReplaceAll(args[i], "--filter=", "")
			filterList = append(filterList, result)
		}
		if strings.HasPrefix(args[i], "--rotate=") {
			hasRotate = true
			result := strings.ReplaceAll(args[i], "--rotate=", "")
			filterList = append(filterList, result)
		}

		if strings.HasSuffix(args[i], ".bmp") {
			inputFile = args[i]
			if i+1 < len(args) {
				outputFile = args[i+1]
			} else {
				fmt.Fprintf(os.Stderr, "Error: No output file provided\n")
				os.Exit(1)
			}
			break
		}
	}

	img, err := ReadBMP(inputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}

	if inputFile == "" || outputFile == "" {
		fmt.Fprintf(os.Stderr, "Error: No .bmp file provided\n")
		os.Exit(1)
	}

	for i := range filterList {
		img1, ok := img.(*image.RGBA)
		if !ok {
			fmt.Fprintln(os.Stderr, "Error: image is not in RGBA format")
			os.Exit(1)
		}

		if hasRotate {
			img1 = ApplyRotateFilter(inputFile)
		} else {
			img1 = applyFilter(img1, filterList[i])
		}

		if img1 == nil {
			fmt.Fprintf(os.Stderr, "Error applying filter: %s\n", filterList[i])
			os.Exit(1)
		}

		if err := WriteBMP(outputFile, img1); err != nil {
			fmt.Fprintf(os.Stderr, "Error writing file: %v\n", err)
			os.Exit(1)
		}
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
	case "right":

	default:
		fmt.Fprintf(os.Stderr, "Invalid filter: %s\n", flagFiltr)
		os.Exit(1)
	}
	return img
}

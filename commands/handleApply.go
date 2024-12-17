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
	args := os.Args
	if len(args) < 4 {
		fmt.Fprintf(os.Stderr, "Usage: apply <filter> <filename> <output_filename>\n")
		os.Exit(1)
	}

	var filterList []string
	var rotateRCount, rotateLCount int
	var inputFile, outputFile string
	var hasMirrorH bool
	var hasMirrorV bool

	for i := 2; i < len(args); i++ {
		switch {
		case strings.HasPrefix(args[i], "--filter="):
			result := strings.ReplaceAll(args[i], "--filter=", "")
			filterList = append(filterList, result)

		case strings.HasPrefix(args[i], "--rotate=right"):
			rotateRCount++

		case strings.HasPrefix(args[i], "--rotate=left"):
			rotateLCount++

		case strings.HasPrefix(args[i], "--mirror="):
			res := strings.ReplaceAll(args[i], "--mirror=", "")
			if res == "horizontal" || res == "hor" || res == "h" || res == "horizontally" {
				hasMirrorH = true
			}

			if res == "vertical" || res == "ver" || res == "v" || res == "vertically" {
				hasMirrorV = true
			}

		case strings.HasSuffix(args[i], ".bmp"):
			if inputFile == "" {
				inputFile = args[i]

				if i+1 < len(args) && strings.HasSuffix(args[i+1], ".bmp") {
					outputFile = args[i+1]
				} else {
					fmt.Fprintf(os.Stderr, "Error: No output file provided\n")
					os.Exit(1)
				}
			}
		default:
			fmt.Fprintf(os.Stderr, "Invalid argument: %s\n", args[i])
			os.Exit(1)
		}

	}

	ifOutputFileIsEmpty := strings.ReplaceAll(outputFile, ".bmp", "")
	ifInputFileIsEmopty := strings.ReplaceAll(inputFile, ".bmp", "")

	if ifInputFileIsEmopty == "" || ifOutputFileIsEmpty == "" {
		fmt.Fprintf(os.Stderr, "Error: No .bmp file provided or incorrect name\n")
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

	if hasMirrorH && hasMirrorV {
		fmt.Fprintf(os.Stderr, "Error: Cannot apply both horizontal and vertical mirroring simultaneously\n")
		os.Exit(1)
	}

	if hasMirrorH {
		img1 = ApplyMirrorH(img1)
	}

	if hasMirrorV {
		img1 = ApplyMirrorV(img1)
	}

	for i := 0; i < rotateRCount; i++ {
		img1 = ApplyRotateFilterR(img1)
	}

	for i := 0; i < rotateLCount; i++ {
		img1 = ApplyRotateFilterL(img1)
	}

	for _, filter := range filterList {
		img1 = applyFilter(img1, filter)
	}

	if err := WriteBMP(outputFile, img1); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing file: %v\n", err)
		os.Exit(1)
	}
}

func applyFilter(img *image.RGBA, flagFilter string) *image.RGBA {
	switch flagFilter {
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
		fmt.Fprintf(os.Stderr, "Invalid filter: %s\n", flagFilter)
		os.Exit(1)
	}
	return img
}

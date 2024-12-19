package commands

import (
	"image"
	"log"
	"os"
	"strconv"
	"strings"

	. "bitmap/filters"
	. "bitmap/rwBMP"
)

var (
	rotate                int = 0
	inputFile, outputFile string
	hasMirrorH            bool
	hasMirrorV            bool
	parts                 []string
	partsPartsov          [][]string
	filterList            []string
)

func HandleApply() {
	args := os.Args
	// if len(args) < 4 {
	// 	log.Fatal("Usage: apply <filter> <filename> <output_filename>\n")
	// }
	ProccessArgs(args)

	ifOutputFileIsEmpty := strings.ReplaceAll(outputFile, ".bmp", "")
	ifInputFileIsEmpty := strings.ReplaceAll(inputFile, ".bmp", "")

	if ifInputFileIsEmpty == "" || ifOutputFileIsEmpty == "" {
		log.Fatal("Error: No .bmp file provided or incorrect name\n")
	}

	img, err := ReadBMP(inputFile)
	if err != nil {
		log.Fatal("Error reading file: %v\n", err)
	}

	img1, ok := img.(*image.RGBA)
	if !ok {
		log.Fatal("Error: image is not in RGBA format")
	}

	for _, parts := range partsPartsov {
		x, y, width, height := parseCropValue(parts, img1)
		img1 = ApplyCropFilter(x, y, width, height, img1)
	}

	if hasMirrorH {
		img1 = ApplyMirrorH(img1)
	}

	if hasMirrorV {
		img1 = ApplyMirrorV(img1)
	}

	if rotate < 0 {
		counter := -rotate
		for i := 0; i < counter; i++ {
			img1 = ApplyRotate(img1, rotate)
		}
	}
	if rotate > 0 {
		for i := 0; i < rotate; i++ {
			img1 = ApplyRotate(img1, rotate)
		}
	}

	for _, filter := range filterList {
		img1 = applyFilter(img1, filter)
	}

	if err := WriteBMP(outputFile, img1); err != nil {
		log.Fatalf("Error writing file: %v\n", err)
	}
}

func parseCropValue(parts []string, img *image.RGBA) (int, int, int, int) {
	var x, y, width, height int
	if len(parts) == 2 {
		x, _ = strconv.Atoi(parts[0])
		y, _ = strconv.Atoi(parts[1])
		width = img.Bounds().Dx() - x
		height = img.Bounds().Dy() - y
		if width < 0 || height < 0 {
			log.Fatalf("Error: Invalid crop value: %s\n", parts[0])
		}
	} else if len(parts) == 4 {
		x, _ = strconv.Atoi(parts[0])
		y, _ = strconv.Atoi(parts[1])
		width, _ = strconv.Atoi(parts[2])
		height, _ = strconv.Atoi(parts[3])
		if x+width > img.Bounds().Dx() || y+height > img.Bounds().Dy() || width < 0 || height < 0 {
			log.Fatalf("Error: Invalid crop value: %s\n", parts[0])
		}
	}

	return x, y, width, height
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
		log.Fatalf("Invalid filter: %s\n", flagFilter)
	}
	return img
}

func ProccessArgs(args []string) {
	for i := 2; i < len(args); i++ {
		switch {
		case strings.HasPrefix(args[i], "--filter="):
			result := strings.ReplaceAll(args[i], "--filter=", "")
			filterList = append(filterList, result)

		case strings.HasPrefix(args[i], "--rotate="):
			result := strings.ReplaceAll(args[i], "--rotate=", "")
			resultForInt, err := strconv.Atoi(result)

			if err != nil && result == "right" {
				rotate++
			} else if err != nil && result == "left" {
				rotate--
			} else if resultForInt == 90 || resultForInt == 180 || resultForInt == 270 || resultForInt == -90 || resultForInt == -180 || resultForInt == -270 {
				rotate += resultForInt / 90
			} else {
				log.Fatalf("Error: Invalid rotate value: %s\n", result)
			}

		case strings.HasPrefix(args[i], "--crop"):
			res := strings.ReplaceAll(args[i], "--crop=", "")
			parts = strings.Split(res, "-")

			partsPartsov = append(partsPartsov, parts)

			if len(parts) != 2 && len(parts) != 4 {
				log.Fatalf("Error: Invalid crop value: %s\n", res)
			}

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
					log.Fatal("Error: No output file provided\n")
				}
			}
		default:
			log.Fatalf("Invalid argument: %s\n", args[i])
		}
	}
}

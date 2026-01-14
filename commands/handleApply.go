package commands

import (
	"image"
	"log"
	"strconv"
	"strings"

	"bitmap/utils"

	. "bitmap/filters"
	. "bitmap/rwvBMP"
)

func HandleApply(args []string) {
	rotate, inputFile, outputFile, hasMirrorH, hasMirrorV, partsPartsov, filterList := utils.ProccessArgs(args)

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

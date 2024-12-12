package commands

import (
	. "bitmap/commands"
	"fmt"
	"os"
)

func HandleApply() {
	args := os.Args[2:]
	for i := 0; i < len(args); i++ {
		filter := args[i]
		switch filter {
		case "--filter=blue":
			ApplyBlueFilter()
		case "--filter=red":
			ApplyRedFilter()
		case "--filter=Green":
			ApplyGreenFilter()
		case "--filter=blur":
			ApplyBlurFilter()
		case "--filter=grayscale":
			ApplyGrayscaleFilter()
		case "--filter=negative":
			ApplyNegativeFilter()
		case "--filter=pixelate":
			ApplyPixelateFilter()
		default:
			fmt.Fprintf(os.Stderr, "Invalid filter: %s\n", filter)
			os.Exit(1)
		}
	}
}

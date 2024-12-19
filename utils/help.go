package utils

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func Help(args []string) {
	var message string
	var containHelp int = 0
	var apply, header bool

	for _, r := range args {
		if strings.HasSuffix(r, "--help") || strings.HasSuffix(r, "--h") {
			containHelp++
		}
		if strings.HasSuffix(r, "header") {
			header = true
		}
		if strings.HasSuffix(r, "apply") {
			apply = true
		}
	}
	if header && apply {
		log.Fatal("Too much command arguments!")
	}

	if len(args) < 2 {
		message = `
Usage:
bitmap <command> [arguments]

The commands are:
header    Prints bitmap file header information.
apply     Applies processing to the image and saves it to the file.

Examples:
$ ./bitmap header --help
Usage:
bitmap header <source_file>

Description:
Prints bitmap file header information.

$ ./bitmap apply --help
Usage:
bitmap apply [options] <source_file> <output_file>

Description:
Applies various effects on the image.

The options are:
-h, --help                           Prints program usage information.
--mirror=[suboptions]                Mirrors the image either horizontally or vertically.
	Suboptions:
	horizontal, h, horizontally, hor   Mirrors horizontally.
	vertical, v, vertically, ver       Mirrors vertically.
--filter=[suboptions]                Applies various filters.
	Suboptions:
	blue, red, green                   Retains only blue, red, or green color.
	grayscale                          Converts the image to grayscale.
	negative                           Applies a negative filter.
	pixelate                           Applies a pixelation effect.
	blur                               Applies a blur effect.
--rotate=[suboptions]                Rotates the image by a specific angle.
	Suboptions:
	left, right, 90, 180, 270, -90, -180, -270
--crop=OffsetX-OffsetY-Width-Height  Trims the image according to specified parameters.
										Width and Height are optional parameters.
	  `
	}
	if containHelp > 0 {
		switch args[1] {
		case "header":
			message = `
Usage:
bitmap header <source_file>
		  
Description:
	Prints bitmap file header information
	`
		case "apply":
			message = `
The options are:
	-h, --help                           Prints program usage information.
	--mirror=[suboptions]                Mirrors the image either horizontally or vertically.

	Suboptions:
	horizontal, h, horizontally, hor   Mirrors horizontally.
	vertical, v, vertically, ver       Mirrors vertically.
	--filter=[suboptions]                Applies various filters.

	Suboptions:
	blue, red, green                   Retains only blue, red, or green color.
	grayscale                          Converts the image to grayscale.
	negative                           Applies a negative filter.
	pixelate                           Applies a pixelation effect.
	blur                               Applies a blur effect.
	--rotate=[suboptions]                Rotates the image by a specific angle.

	Suboptions:
	left, right, 90, 180, 270, -90, -180, -270
	--crop=OffsetX-OffsetY-Width-Height  Trims the image according to specified parameters.

	Width and Height are optional parameters.
		`
		default:
			message = `
Usage:
  bitmap <command> [arguments]

The commands are:
  header    Prints bitmap file header information.
  apply     Applies processing to the image and saves it to the file.

Examples:
  $ ./bitmap header --help
Usage:
  bitmap header <source_file>

Description:
  Prints bitmap file header information.

  $ ./bitmap apply --help
Usage:
  bitmap apply [options] <source_file> <output_file>

Description:
  Applies various effects on the image.

The options are:
  -h, --help                           Prints program usage information.
  --mirror=[suboptions]                Mirrors the image either horizontally or vertically.
    Suboptions:
      horizontal, h, horizontally, hor   Mirrors horizontally.
      vertical, v, vertically, ver       Mirrors vertically.
  --filter=[suboptions]                Applies various filters.
    Suboptions:
      blue, red, green                   Retains only blue, red, or green color.
      grayscale                          Converts the image to grayscale.
      negative                           Applies a negative filter.
      pixelate                           Applies a pixelation effect.
      blur                               Applies a blur effect.
  --rotate=[suboptions]                Rotates the image by a specific angle.
    Suboptions:
      left, right, 90, 180, 270, -90, -180, -270
  --crop=OffsetX-OffsetY-Width-Height  Trims the image according to specified parameters.
                                       Width and Height are optional parameters.
`

		}
	}
	if message != `` {
		fmt.Fprintln(os.Stderr, message)
		os.Exit(0)
	}
}

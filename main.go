package main

import (
	. "bitmap/commands"
	. "bitmap/utils"
	"fmt"
	"os"
	"strings"
)

func main() {
	defer HandlePanic()
	if len(os.Args) < 2 && os.Args[0] == "./bitmap" {
		Help()
	}
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "Usage: %s command <filename>\n", os.Args[0])
		os.Exit(1)
	}

	args := os.Args
	var filename string
	for i := 2; i < len(args); i++ {
		if strings.HasSuffix(args[i], ".bmp") {
			filename = args[i]
			break
		}
	}

	if filename == "" {
		fmt.Fprintf(os.Stderr, "Error: No .bmp file provided\n")
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "header":
		if err := Header(filename); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case "apply":
		HandleApply()
		fmt.Println("Work done!")
	default:
		fmt.Fprintf(os.Stderr, "Invalid command:%s\n", command)
		os.Exit(1)
	}
}

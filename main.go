package main

import (
	. "bitmap/commands"
	. "bitmap/utils"
	"fmt"
	"os"
)

func main() {
	defer HandlePanic()

	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "Usage: %s command <filename>\n", os.Args[0])
		os.Exit(1)
	}

	command := os.Args[1]
	filename := os.Args[2]

	switch command {
	case "header":
		if err := Header(filename); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case "apply":
		HandleApply()
	default:
		fmt.Fprintf(os.Stderr, "Invalid command: %s\n", command)
		os.Exit(1)
	}
}

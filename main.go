package main

import (
	. "bitmap/logics"
	. "bitmap/commands"
	"fmt"
	"os"
)

func main() {
	defer HandlePanic()

	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "Usage: %s header <filename>\n", os.Args[0])
		os.Exit(1)
	}

	command := os.Args[1]
	filename := os.Args[2]

	switch command {
	case "header":
		if stdinInputs, err := ReadFromStdin(); err == nil && len(stdinInputs) > 0 {
			filename = stdinInputs[0]
		}

		if err := Header(filename); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case "apply":
		//code
	default:
		fmt.Fprintf(os.Stderr, "Invalid command: %s\n", command)
		os.Exit(1)
	}
}

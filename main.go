package main

import (
	. "bitmap/commands"
	. "bitmap/utils"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	defer HandlePanic()

	flag.Parse()
	args := os.Args
	if len(args) < 2 && args[0] == "./bitmap" {
	}
	if len(args) < 3 {
		log.Fatal("Usage: %s command <filename>\n", os.Args[0])
		os.Exit(1)
	}

	var filename string
	for i := 2; i < len(args); i++ {
		if strings.HasSuffix(args[i], ".bmp") {
			filename = args[i]
			break
		}
	}
	if filename == "" {
		log.Fatal("Error: No .bmp file provided\n")
	}

	command := os.Args[1]

	switch command {
	case "header":
		if err := Header(filename); err != nil {
			log.Fatal("Error: %v\n", err)
		}
	case "apply":
		HandleApply()
		fmt.Println("Work done!")
	default:
		log.Fatal("Invalid command:%s\n", command)
	}
}

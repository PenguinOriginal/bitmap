package main

import (
	"bitmap/commands"
	"bitmap/utils"
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	args := os.Args

	utils.Help(args)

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
		if err := commands.Header(filename); err != nil {
			log.Fatal("Error: %v\n", err)
		}
	case "apply":
		commands.HandleApply(args)
		fmt.Println("Work done!")
	default:
		log.Fatal("Invalid command:%s\n", command)
	}
}

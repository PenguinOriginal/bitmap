package main

import (
	"bitmap/commands"
	"bitmap/logics"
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
	if err := logics.ValidateBMPFile(filename); err != nil {
		log.Fatal(err)
	}

	_, _, pixelSize := commands.Header(filename)
	is24 := utils.CheckTrue(filename)
	fmt.Println(is24)
	if pixelSize != 24 || !is24 {
		fmt.Fprintln(os.Stderr, "Incorrect pixelsize")
		os.Exit(1)
	}
	command := os.Args[1]

	switch command {
	case "header":
		if err, headerRes, _ := commands.Header(filename); err != nil {
			log.Fatal("Error: %v\n", err)
		} else {
			fmt.Println(headerRes)
		}

	case "apply":
		commands.HandleApply(args)
		fmt.Println("Work done!")
	default:
		log.Fatal("Invalid command:%s\n", command)
	}
}

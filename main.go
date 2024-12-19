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

	file, err := os.Open(filename)
	if err != nil {
		fmt.Errorf("error opening file: %v", err)
		os.Exit(1)
	}
	defer file.Close()
	utils.CheckTrue(file)
	_, _, pixelSize := commands.Header(file)

	if pixelSize != 24 {
		fmt.Fprintln(os.Stderr, "Incorrect pixelsize")
		os.Exit(1)
	}
	command := os.Args[1]

	switch command {
	case "header":
		if err, headerRes, _ := commands.Header(file); err != nil {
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

package utils

import (
	"log"
	"strconv"
	"strings"
)

func ProccessArgs(args []string) (int, string, string, bool, bool, [][]string, []string) {
	var (
		rotate       int = 0
		inputFile    string
		outputFile   string
		hasMirrorH   bool
		hasMirrorV   bool
		parts        []string
		partsPartsov [][]string
		filterList   []string
	)


	for i := 2; i < len(args); i++ {
		switch {
		case strings.HasPrefix(args[i], "--filter="):
			result := strings.ReplaceAll(args[i], "--filter=", "")
			filterList = append(filterList, result)

		case strings.HasPrefix(args[i], "--rotate="):
			result := strings.ReplaceAll(args[i], "--rotate=", "")
			resultForInt, err := strconv.Atoi(result)
			if err != nil && result == "right" {
				rotate++
			} else if err != nil && result == "left" {
				rotate--
			} else if resultForInt == 90 || resultForInt == 180 || resultForInt == 270 || resultForInt == -90 || resultForInt == -180 || resultForInt == -270 {
				rotate += resultForInt / 90
			} else {
				log.Fatalf("Error: Invalid rotate value: %s\n", result)
			}

		case strings.HasPrefix(args[i], "--crop"):
			res := strings.ReplaceAll(args[i], "--crop=", "")
			parts = strings.Split(res, "-")

			partsPartsov = append(partsPartsov, parts)

			if len(parts) != 2 && len(parts) != 4 {
				log.Fatalf("Error: Invalid crop value: %s\n", res)
			}

		case strings.HasPrefix(args[i], "--mirror="):
			res := strings.ReplaceAll(args[i], "--mirror=", "")
			if res == "horizontal" || res == "hor" || res == "h" || res == "horizontally" {
				hasMirrorH = true
			}

			if res == "vertical" || res == "ver" || res == "v" || res == "vertically" {
				hasMirrorV = true
			}

		case strings.HasSuffix(args[i], ".bmp"):
			if inputFile == "" {
				inputFile = args[i]

				if i+1 < len(args) && strings.HasSuffix(args[i+1], ".bmp") {
					outputFile = args[i+1]
				} else {
					log.Fatal("Error: No output file provided\n")
				}
			}
		default:
			log.Fatalf("Invalid argument: %s\n", args[i])
		}
	}

	return rotate, inputFile, outputFile, hasMirrorH, hasMirrorV, partsPartsov, filterList
}

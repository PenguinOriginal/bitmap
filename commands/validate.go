package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func validateBMPFile(filePath string) error {
	if ext := strings.ToLower(filepath.Ext(filePath)); ext != ".bmp" {
		fmt.Fprintf(os.Stderr, "%s is not a bitmap file\n", filePath)
		os.Exit(1)
	}

	file, err := os.Open(filePath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error opening file: %v", err)
		os.Exit(1)
	}
	defer file.Close()

	// Buffer to read file type
	headerBuffer := make([]byte, 2)

	// Read first 2 bytes
	_, err = file.Read(headerBuffer)
	if err != nil {
		return fmt.Errorf("error reading file: %v", err)
	}

	// Check BMP signature
	fileType := string(headerBuffer)
	if fileType != "BM" {
		fmt.Fprintln(os.Stderr, "is not a bitmap file", filePath)
		os.Exit(1)
	}

	return nil
}

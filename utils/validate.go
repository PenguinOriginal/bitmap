package logics

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func ValidateBMPFile(filePath string) error {
	if strings.ToLower(filepath.Ext(filePath)) != ".bmp" {
		return fmt.Errorf("%s is not a bitmap file", filePath)
	}

	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("error opening file: %v", err)
	}
	defer file.Close()

	header := make([]byte, 14)
	if _, err := file.Read(header); err != nil {
		return fmt.Errorf("error reading BMP header: %v", err)
	}
	if string(header[:2]) != "BM" {
		return fmt.Errorf("%s is not a valid BMP file", filePath)
	}

	fileSize := binary.LittleEndian.Uint32(header[2:6])
	dataOffset := binary.LittleEndian.Uint32(header[10:14])

	// Проверяем наличие данных пикселей
	if dataOffset >= fileSize || fileSize <= 54 {
		fmt.Fprintln(os.Stderr, "no pixel data in the file")
		os.Exit(1)
	}

	return nil
}

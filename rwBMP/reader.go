package rwBMP

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"
	. "bitmap/commands"
)

func readBMP(filename string) (image.Image, error) {
	err := ValidateBMPFile(filename)
	if err!= nil {
        return nil, err
    }

	file, err := os.Open(filename)
	if err!= nil {
        fmt.FPrintf(Os.stder"не удалось открыть файл: %w", err)
    }
	defer file.Close()

	var header [54]byte
	_, err = file.Read(header[:])
	if err!= nil {
        return nil, fmt.Errorf("не удалось прочитать заголовок BMP: %w", err)
    }

}

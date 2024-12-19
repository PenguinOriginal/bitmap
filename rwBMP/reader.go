package rwBMP

import (
	"bitmap/logics"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"os"
)

func ReadBMP(filename string) (image.Image, error) {
	err := logics.ValidateBMPFile(filename)
	if err != nil {
		return nil, err
	}

	file, err := os.Open(filename)
	if err != nil {
		fmt.Fprintln(os.Stderr, "не удалось открыть файл: %w", err)
		os.Exit(1)
	}
	defer file.Close()

	var header [54]byte
	_, err = file.Read(header[:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "не удалось прочитать заголовок BMP: %w", err)
		os.Exit(1)
	}

	dataOffset := binary.LittleEndian.Uint32(header[10:14])
	width := int(binary.LittleEndian.Uint32(header[18:22]))
	height := int(binary.LittleEndian.Uint32(header[22:26]))
	if height < 0 {
		height = -height
	}

	file.Seek(int64(dataOffset), 0)

	// rowSize in pixels (must be a multiple of 4)
	rowSize := (width*3 + 3) &^ 3
	pixelData := make([]byte, rowSize*height)
	_, err = file.Read(pixelData)
	if err != nil {
		fmt.Fprintln(os.Stderr, ("failed to read pixel data: incorrect inputFile"))
		os.Exit(1)
	}

	img := image.NewRGBA(image.Rect(0, 0, width, height))

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			i := (y*rowSize + x*3)
			if i+2 >= len(pixelData) {
				fmt.Fprintln(os.Stderr, ("pixel index is outside the data boundary"))
				os.Exit(1)
			}
			b := pixelData[i]
			g := pixelData[i+1]
			r := pixelData[i+2]
			img.Set(x, height-y-1, color.RGBA{R: r, G: g, B: b, A: 255})
		}
	}
	return img, nil
}

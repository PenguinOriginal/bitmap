package rwvBMP

import (
	"encoding/binary"
	"fmt"
	"image"
	"os"
)

func WriteBMP(filename string, img image.Image) error {
	if filename == "" {
		fmt.Fprintf(os.Stderr, "Error: No .bmp file provided\n")
		os.Exit(1)
	}

	outFile, err := os.Create(filename)
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to create file: %w", err)
		os.Exit(1)
	}
	defer outFile.Close()

	width := img.Bounds().Dx()
	height := img.Bounds().Dy()
	rowSize := (width*3 + 3) &^ 3
	dataOffset := 54
	fileSize := 54 + rowSize*height

	header := make([]byte, 54)
	copy(header[:2], []byte("BM"))
	binary.LittleEndian.PutUint32(header[2:], uint32(fileSize))
	binary.LittleEndian.PutUint32(header[10:], uint32(dataOffset))
	binary.LittleEndian.PutUint32(header[14:], 40) // DIB Header size
	binary.LittleEndian.PutUint32(header[18:], uint32(width))
	binary.LittleEndian.PutUint32(header[22:], uint32(height))
	binary.LittleEndian.PutUint16(header[26:], 1)                      // number of planes
	binary.LittleEndian.PutUint16(header[28:], 24)                     // number of bytes
	binary.LittleEndian.PutUint32(header[34:], uint32(rowSize*height)) // pixel data size

	_, err = outFile.Write(header)
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to write header: %w", err)
		os.Exit(1)
	}

	pixelData := make([]byte, rowSize*height)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			r, g, b, _ := img.At(x, height-y-1).RGBA()
			pixelData[y*rowSize+x*3] = byte(b >> 8)
			pixelData[y*rowSize+x*3+1] = byte(g >> 8)
			pixelData[y*rowSize+x*3+2] = byte(r >> 8)
		}
	}

	_, err = outFile.Write(pixelData)
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to write pixel data: %w", err)
		os.Exit(1)
	}

	return nil
}

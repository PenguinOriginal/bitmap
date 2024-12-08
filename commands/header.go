package commands

import (
	"encoding/binary"
	"fmt"
	"os"
)

func Header(filePath string) error {
	if err := validateBMPFile(filePath); err != nil {
		return err
	}

	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("error opening file: %v", err)
	}
	defer file.Close()

	// Buffer to read headers
	headerBuffer := make([]byte, 54)

	// Read first 54 bytes
	_, err = file.Read(headerBuffer)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error reading file")
		os.Exit(1)
	}

	fileType := string(headerBuffer[0:2])
	fileSizeInBytes := binary.LittleEndian.Uint32(headerBuffer[2:6])
	headerSize := uint32(14)

	dibHeaderSize := binary.LittleEndian.Uint32(headerBuffer[14:18])
	widthInPixels := int32(binary.LittleEndian.Uint32(headerBuffer[18:22]))
	heightInPixels := int32(binary.LittleEndian.Uint32(headerBuffer[22:26]))
	pixelSizeInBits := binary.LittleEndian.Uint16(headerBuffer[28:30])
	imageSizeInBytes := binary.LittleEndian.Uint32(headerBuffer[34:38])

	fmt.Println("+---------------------------+")
	fmt.Println("|     Bitmap File Header    |")
	fmt.Println("+---------------------------+\n")
	fmt.Println("BMP Header:")
	fmt.Printf("- FileType %s\n", fileType)
	fmt.Printf("- FileSizeInBytes %d\n", fileSizeInBytes)
	fmt.Printf("- HeaderSize %d\n", headerSize)
	fmt.Println("DIB Header:")
	fmt.Printf("- DibHeaderSize %d\n", dibHeaderSize)
	fmt.Printf("- WidthInPixels %d\n", widthInPixels)
	fmt.Printf("- HeightInPixels %d\n", heightInPixels)
	fmt.Printf("- PixelSizeInBits %d\n", pixelSizeInBits)
	fmt.Printf("- ImageSizeInBytes %d\n", imageSizeInBytes)

	return nil
}

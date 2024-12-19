package commands

import (
	"encoding/binary"
	"fmt"
	"os"
)

func Header(file *os.File) (error, string, uint16) {
	headerBuffer := make([]byte, 54)

	// Read first 54 bytes
	_, err := file.Read(headerBuffer)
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

	headerString := fmt.Sprintf(`+---------------------------+
|     Bitmap File Header    |
+---------------------------+

BMP Header:
- FileType %s
- FileSizeInBytes %d
- HeaderSize %d
DIB Header:
- DibHeaderSize %d
- WidthInPixels %d
- HeightInPixels %d
- PixelSizeInBits %d
- ImageSizeInBytes %d
`,
		fileType,
		fileSizeInBytes,
		headerSize,
		dibHeaderSize,
		widthInPixels,
		heightInPixels,
		pixelSizeInBits,
		imageSizeInBytes,
	)

	return nil, headerString, pixelSizeInBits
}

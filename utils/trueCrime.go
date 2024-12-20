package utils

import (
	"encoding/binary"
	"fmt"
	"log"
	"os"
)

func CheckTrue(filename string) bool {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Errorf("error opening file: %v", err)
		os.Exit(1)
	}
	defer file.Close()

	// Read bit depth from header (offset 28, 2 bytes)
	var bitDepth uint16
	_, err = file.Seek(28, 0)
	if err != nil {
		log.Fatal("Error seeking to bit depth:", err)
	}

	err = binary.Read(file, binary.LittleEndian, &bitDepth)
	if err != nil {
		log.Fatal("Error reading bit depth:", err)
	}

	switch bitDepth {
	case 16:
		fmt.Println("File is 16-bit BMP")
		return false
	case 24:
		fmt.Println("File is 24-bit BMP")
		return true
	case 32:
		fmt.Println("File is 32-bit BMP")
		return false
	default:
		fmt.Printf("Unexpected bit depth: %d\n", bitDepth)
		return false
	}
}

func is16Bit(data []byte) bool {
	for i := 0; i < len(data)-2; i += 2 {
		pixel := uint16(data[i]) | uint16(data[i+1])<<8

		r := (pixel >> 11) & 0x1F
		g := (pixel >> 5) & 0x3F
		b := pixel & 0x1F
		if r > 31 || g > 63 || b > 31 {
			return false
		}
	}
	return true
}

func is24Bit(data []byte) bool {
	for i := 0; i < len(data)-3; i += 3 {
		if data[i] == data[i+3] && data[i+1] == data[i+4] && data[i+2] == data[i+5] {
			continue
		}
		return false
	}
	return true
}

func is32Bit(data []byte) bool {
	for i := 0; i < len(data)-4; i += 4 {
		if data[i] == data[i+4] && data[i+1] == data[i+5] && data[i+2] == data[i+6] {
			continue
		}
		return false
	}
	return true
}

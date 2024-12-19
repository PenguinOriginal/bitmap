package utils

import (
	"fmt"
	"log"
	"os"
)

func CheckTrue(filename string) bool {
	flag := true
	file, err := os.Open(filename)
	if err != nil {
		fmt.Errorf("error opening file: %v", err)
		os.Exit(1)
	}
	// utils.CheckTrue(file)
	defer file.Close()

	const headerSize = 54
	_, err = file.Seek(headerSize, 0)
	if err != nil {
		log.Fatal("Ошибка пропуска заголовка:", err)
	}
	buffer := make([]byte, 16)
	_, err = file.Read(buffer)
	if err != nil {
		log.Fatal("Ошибка чтения данных:", err)
	}

	if is16Bit(buffer) {
		fmt.Println("Файл 16-битный BMP")
		flag = false
	} else if is24Bit(buffer) {
		fmt.Println("Файл 24-битный BMP")
	} else if is32Bit(buffer) {
		fmt.Println("Файл 32-битный BMP")
		flag = false
	} else {
		fmt.Println("Не удалось определить битность")
	}
	return flag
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

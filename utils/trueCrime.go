package utils

import (
	"fmt"
	"os"
)

func CheckTrue(file *os.File) {
	const headerSize = 54
	_, err := file.Seek(headerSize, 0)
	if err != nil {
		fmt.Println("Ошибка пропуска заголовка:", err)
		return
	}
	buffer := make([]byte, 16) // Считаем данные для 8 пикселей (16-битные = 2 байта на пиксель)
	_, err = file.Read(buffer)
	if err != nil {
		fmt.Println("Ошибка чтения данных:", err)
		return
	}

	if is16Bit(buffer) {
		fmt.Println("Файл 16-битный BMP")
	} else if is24Bit(buffer) {
		fmt.Println("Файл 24-битный BMP")
	} else if is32Bit(buffer) {
		fmt.Println("Файл 32-битный BMP")
	} else {
		fmt.Println("Не удалось определить битность")
	}
}

func is16Bit(data []byte) bool {
	// Проверяем, что каждые 2 байта (16 бит) формируют RGB565
	for i := 0; i < len(data)-2; i += 2 {
		// Извлекаем 16-битное значение
		pixel := uint16(data[i]) | uint16(data[i+1])<<8

		// Разбиваем на R (5 бит), G (6 бит), B (5 бит)
		r := (pixel >> 11) & 0x1F
		g := (pixel >> 5) & 0x3F
		b := pixel & 0x1F

		// Проверяем, что значения находятся в допустимых пределах
		if r > 31 || g > 63 || b > 31 {
			return false
		}
	}
	return true
}

func is24Bit(data []byte) bool {
	// Проверяем, что каждые 3 байта соответствуют RGB
	for i := 0; i < len(data)-3; i += 3 {
		if data[i] == data[i+3] && data[i+1] == data[i+4] && data[i+2] == data[i+5] {
			continue
		}
		return false
	}
	return true
}

func is32Bit(data []byte) bool {
	// Проверяем, что каждые 4 байта соответствуют RGBA
	for i := 0; i < len(data)-4; i += 4 {
		if data[i] == data[i+4] && data[i+1] == data[i+5] && data[i+2] == data[i+6] {
			continue
		}
		return false
	}
	return true
}

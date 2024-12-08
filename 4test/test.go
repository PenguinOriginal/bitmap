package main

import (
	"fmt"
	"image"
	"image/color"
	"os"
)

// Функция для чтения BMP файла
func readBMP(filename string) (image.Image, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("не удалось открыть файл: %w", err)
	}
	defer file.Close()

	// Читаем заголовок BMP
	var header [54]byte
	_, err = file.Read(header[:])
	if err != nil {
		return nil, fmt.Errorf("не удалось прочитать заголовок BMP: %w", err)
	}

	// Проверка сигнатуры BMP
	if header[0] != 'B' || header[1] != 'M' {
		return nil, fmt.Errorf("неверный формат BMP")
	}

	// Извлекаем информацию о размере изображения и позиции данных пикселей
	width := int(header[18]) | int(header[19])<<8 | int(header[20])<<16 | int(header[21])<<24
	height := int(header[22]) | int(header[23])<<8 | int(header[24])<<16 | int(header[25])<<24
	dataOffset := int(header[10]) | int(header[11])<<8 | int(header[12])<<16 | int(header[13])<<24

	// Читаем пиксели
	file.Seek(int64(dataOffset), 0)

	// Размер строки в пикселях (должен быть кратен 4, поэтому делаем выравнивание)
	rowSize := (width*3 + 3) &^ 3
	pixelData := make([]byte, rowSize*height)
	_, err = file.Read(pixelData)
	if err != nil {
		return nil, fmt.Errorf("не удалось прочитать данные пикселей: %w", err)
	}

	// Создаем изображение
	img := image.NewRGBA(image.Rect(0, 0, width, height))

	// Заполняем изображение пикселями
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			i := (y*rowSize + x*3)
			// BMP хранит пиксели в формате BGR
			b := pixelData[i]
			g := pixelData[i+1]
			r := pixelData[i+2]
			// Записываем пиксель в изображение
			img.Set(x, height-y-1, color.RGBA{R: r, G: g, B: b, A: 255})
		}
	}

	return img, nil
}

// Функция для записи изображения в BMP
func writeBMP(filename string, img image.Image) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("не удалось создать файл: %w", err)
	}
	defer file.Close()

	// Получаем размер изображения
	width := img.Bounds().Dx()
	height := img.Bounds().Dy()

	// Создаем заголовок BMP
	var header [54]byte
	copy(header[:2], []byte{'B', 'M'})
	// Размер файла (заголовок + данные пикселей)
	fileSize := 54 + (width*3+3)&^3*height
	header[2] = byte(fileSize)
	header[3] = byte(fileSize >> 8)
	header[4] = byte(fileSize >> 16)
	header[5] = byte(fileSize >> 24)

	// Смещение для данных пикселей
	header[10] = 54
	// Размер информации о изображении
	header[14] = 40
	header[18] = byte(width)
	header[19] = byte(width >> 8)
	header[20] = byte(width >> 16)
	header[21] = byte(width >> 24)
	header[22] = byte(height)
	header[23] = byte(height >> 8)
	header[24] = byte(height >> 16)
	header[25] = byte(height >> 24)
	header[26] = 1  // Плоскость
	header[28] = 24 // Цвета на пиксель

	// Записываем заголовок в файл
	_, err = file.Write(header[:])
	if err != nil {
		return fmt.Errorf("не удалось записать заголовок BMP: %w", err)
	}

	// Записываем пиксели
	rowSize := (width*3 + 3) &^ 3
	for y := height - 1; y >= 0; y-- {
		for x := 0; x < width; x++ {
			// Получаем цвет пикселя
			r, g, b, _ := img.At(x, y).RGBA()
			// BMP использует формат BGR
			_, err := file.Write([]byte{byte(b), byte(g), byte(r)})
			if err != nil {
				return fmt.Errorf("не удалось записать пиксели: %w", err)
			}
		}
		// Дополняем строку до размера кратного 4
		padding := rowSize - width*3
		for i := 0; i < padding; i++ {
			_, err := file.Write([]byte{0})
			if err != nil {
				return fmt.Errorf("не удалось записать данные для выравнивания: %w", err)
			}
		}
	}

	return nil
}

func main() {
	img, err := readBMP("sample.bmp")
	if err != nil {
		fmt.Println("Ошибка чтения BMP файла:", err)
		return
	}

	bounds := img.Bounds()
	for y := 0; y < bounds.Dy(); y++ {
		for x := 0; x < bounds.Dx(); x++ {
			c := img.At(x, y)
			r, g, b, a := c.RGBA()
			// Инвертируем цвета
			img.(*image.RGBA).Set(x, y, color.RGBA{
				R: uint8(255 - r>>8),
				G: uint8(255 - g>>8),
				B: uint8(255 - b>>8),
				A: uint8(a >> 8),
			})
		}
	}

	err = writeBMP("output.bmp", img)
	if err != nil {
		fmt.Println("Ошибка записи BMP файла:", err)
		return
	}

	fmt.Println("Изображение успешно изменено и сохранено!")
}

package processor

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"golang.org/x/image/bmp"
	"golang.org/x/image/tiff"
	"golang.org/x/image/webp"
)

// FlipDirection определяет направление отражения
type FlipDirection int

const (
	FlipHorizontal FlipDirection = iota // Горизонтальное отражение (слева-направо)
	FlipVertical                        // Вертикальное отражение (сверху-вниз)
	FlipBoth                            // Оба направления
)

// ImageProcessor обрабатывает изображения
type ImageProcessor struct {
	workers int
}

// NewImageProcessor создает новый процессор
func NewImageProcessor() *ImageProcessor {
	workers := runtime.NumCPU()
	if workers < 2 {
		workers = 2
	}
	return &ImageProcessor{
		workers: workers,
	}
}

// LoadImage загружает изображение из файла
func (p *ImageProcessor) LoadImage(path string) (image.Image, string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, "", fmt.Errorf("не удалось открыть файл: %w", err)
	}
	defer file.Close()

	// Читаем весь файл в память для определения формата
	data, err := io.ReadAll(file)
	if err != nil {
		return nil, "", fmt.Errorf("не удалось прочитать файл: %w", err)
	}

	reader := bytes.NewReader(data)

	// Определяем формат
	format := p.detectFormat(path, data)

	// Декодируем в зависимости от формата
	var img image.Image

	switch format {
	case "jpeg", "jpg":
		img, err = jpeg.Decode(reader)
	case "png":
		img, err = png.Decode(reader)
	case "gif":
		img, err = gif.Decode(reader)
	case "bmp":
		img, err = bmp.Decode(reader)
	case "webp":
		img, err = webp.Decode(reader)
	case "tiff", "tif":
		img, err = tiff.Decode(reader)
	default:
		// Пробуем универсальный декодер
		reader.Seek(0, 0)
		img, format, err = image.Decode(reader)
	}

	if err != nil {
		return nil, "", fmt.Errorf("не удалось декодировать изображение: %w", err)
	}

	return img, format, nil
}

// detectFormat определяет формат изображения
func (p *ImageProcessor) detectFormat(path string, data []byte) string {
	// Сначала проверяем по сигнатуре файла (magic bytes)
	if len(data) >= 8 {
		// PNG
		if data[0] == 0x89 && data[1] == 0x50 && data[2] == 0x4E && data[3] == 0x47 {
			return "png"
		}
		// JPEG
		if data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF {
			return "jpeg"
		}
		// GIF
		if data[0] == 0x47 && data[1] == 0x49 && data[2] == 0x46 {
			return "gif"
		}
		// BMP
		if data[0] == 0x42 && data[1] == 0x4D {
			return "bmp"
		}
		// WebP
		if len(data) >= 12 && data[0] == 0x52 && data[1] == 0x49 &&
			data[2] == 0x46 && data[3] == 0x46 &&
			data[8] == 0x57 && data[9] == 0x45 &&
			data[10] == 0x42 && data[11] == 0x50 {
			return "webp"
		}
		// TIFF (little endian)
		if data[0] == 0x49 && data[1] == 0x49 && data[2] == 0x2A && data[3] == 0x00 {
			return "tiff"
		}
		// TIFF (big endian)
		if data[0] == 0x4D && data[1] == 0x4D && data[2] == 0x00 && data[3] == 0x2A {
			return "tiff"
		}
	}

	// Если не определили по сигнатуре, используем расширение
	ext := strings.ToLower(filepath.Ext(path))
	if ext != "" {
		return ext[1:] // убираем точку
	}

	return "unknown"
}

// FlipImage отражает изображение в указанном направлении
func (p *ImageProcessor) FlipImage(img image.Image, direction FlipDirection) image.Image {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	// Создаем новое изображение RGBA для лучшего качества
	flipped := image.NewRGBA(image.Rect(0, 0, width, height))

	// Используем параллельную обработку для больших изображений
	if width*height > 100000 { // Если больше 100k пикселей
		p.flipParallel(img, flipped, direction)
	} else {
		p.flipSequential(img, flipped, direction)
	}

	return flipped
}

// flipSequential - последовательное отражение
func (p *ImageProcessor) flipSequential(src image.Image, dst *image.RGBA, direction FlipDirection) {
	bounds := src.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			srcX, srcY := p.calculateSourceCoords(x, y, width, height, direction)
			dst.Set(x, y, src.At(bounds.Min.X+srcX, bounds.Min.Y+srcY))
		}
	}
}

// flipParallel - параллельное отражение для больших изображений
func (p *ImageProcessor) flipParallel(src image.Image, dst *image.RGBA, direction FlipDirection) {
	bounds := src.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	var wg sync.WaitGroup
	rowsPerWorker := height / p.workers
	if rowsPerWorker < 1 {
		rowsPerWorker = 1
	}

	for w := 0; w < p.workers; w++ {
		startY := w * rowsPerWorker
		endY := startY + rowsPerWorker
		if w == p.workers-1 {
			endY = height
		}

		wg.Add(1)
		go func(startY, endY int) {
			defer wg.Done()
			for y := startY; y < endY; y++ {
				for x := 0; x < width; x++ {
					srcX, srcY := p.calculateSourceCoords(x, y, width, height, direction)
					dst.Set(x, y, src.At(bounds.Min.X+srcX, bounds.Min.Y+srcY))
				}
			}
		}(startY, endY)
	}

	wg.Wait()
}

// calculateSourceCoords вычисляет координаты исходного пикселя
func (p *ImageProcessor) calculateSourceCoords(x, y, width, height int, direction FlipDirection) (int, int) {
	switch direction {
	case FlipHorizontal:
		return width - 1 - x, y
	case FlipVertical:
		return x, height - 1 - y
	case FlipBoth:
		return width - 1 - x, height - 1 - y
	default:
		return x, y
	}
}

// SaveImage сохраняет изображение в файл
func (p *ImageProcessor) SaveImage(img image.Image, path string, quality int) error {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("не удалось создать файл: %w", err)
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(path))

	switch ext {
	case ".jpg", ".jpeg":
		opts := &jpeg.Options{Quality: quality}
		return jpeg.Encode(file, img, opts)
	case ".png":
		encoder := png.Encoder{CompressionLevel: png.BestCompression}
		return encoder.Encode(file, img)
	case ".gif":
		return gif.Encode(file, img, nil)
	case ".bmp":
		return bmp.Encode(file, img)
	case ".tiff", ".tif":
		return tiff.Encode(file, img, nil)
	default:
		// По умолчанию сохраняем как PNG
		return png.Encode(file, img)
	}
}

// GetImageInfo возвращает информацию об изображении
func (p *ImageProcessor) GetImageInfo(img image.Image) ImageInfo {
	bounds := img.Bounds()
	return ImageInfo{
		Width:  bounds.Dx(),
		Height: bounds.Dy(),
		Format: p.getColorModelName(img.ColorModel()),
	}
}

// ImageInfo содержит информацию об изображении
type ImageInfo struct {
	Width  int
	Height int
	Format string
}

func (p *ImageProcessor) getColorModelName(model color.Model) string {
	switch model {
	case color.RGBAModel:
		return "RGBA"
	case color.RGBA64Model:
		return "RGBA64"
	case color.NRGBAModel:
		return "NRGBA"
	case color.NRGBA64Model:
		return "NRGBA64"
	case color.AlphaModel:
		return "Alpha"
	case color.Alpha16Model:
		return "Alpha16"
	case color.GrayModel:
		return "Gray"
	case color.Gray16Model:
		return "Gray16"
	case color.CMYKModel:
		return "CMYK"
	case color.YCbCrModel:
		return "YCbCr"
	default:
		return "Unknown"
	}
}

// CreatePreview создает превью изображения заданного размера
func (p *ImageProcessor) CreatePreview(img image.Image, maxWidth, maxHeight int) image.Image {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	// Вычисляем коэффициент масштабирования
	scaleX := float64(maxWidth) / float64(width)
	scaleY := float64(maxHeight) / float64(height)
	scale := scaleX
	if scaleY < scale {
		scale = scaleY
	}

	// Если изображение меньше максимального размера, не масштабируем
	if scale >= 1.0 {
		return img
	}

	newWidth := int(float64(width) * scale)
	newHeight := int(float64(height) * scale)

	// Создаем уменьшенное изображение с билинейной интерполяцией
	preview := image.NewRGBA(image.Rect(0, 0, newWidth, newHeight))

	for y := 0; y < newHeight; y++ {
		for x := 0; x < newWidth; x++ {
			srcX := float64(x) / scale
			srcY := float64(y) / scale

			// Билинейная интерполяция для лучшего качества
			c := p.bilinearInterpolation(img, srcX, srcY)
			preview.Set(x, y, c)
		}
	}

	return preview
}

// bilinearInterpolation выполняет билинейную интерполяцию
func (p *ImageProcessor) bilinearInterpolation(img image.Image, x, y float64) color.Color {
	bounds := img.Bounds()

	x0 := int(x)
	y0 := int(y)
	x1 := x0 + 1
	y1 := y0 + 1

	// Ограничиваем координаты
	if x0 < bounds.Min.X {
		x0 = bounds.Min.X
	}
	if y0 < bounds.Min.Y {
		y0 = bounds.Min.Y
	}
	if x1 >= bounds.Max.X {
		x1 = bounds.Max.X - 1
	}
	if y1 >= bounds.Max.Y {
		y1 = bounds.Max.Y - 1
	}

	// Получаем цвета четырех соседних пикселей
	c00 := img.At(x0, y0)
	c10 := img.At(x1, y0)
	c01 := img.At(x0, y1)
	c11 := img.At(x1, y1)

	// Вычисляем веса
	xFrac := x - float64(x0)
	yFrac := y - float64(y0)

	// Интерполируем
	r00, g00, b00, a00 := c00.RGBA()
	r10, g10, b10, a10 := c10.RGBA()
	r01, g01, b01, a01 := c01.RGBA()
	r11, g11, b11, a11 := c11.RGBA()

	r := p.interpolate(r00, r10, r01, r11, xFrac, yFrac)
	g := p.interpolate(g00, g10, g01, g11, xFrac, yFrac)
	b := p.interpolate(b00, b10, b01, b11, xFrac, yFrac)
	a := p.interpolate(a00, a10, a01, a11, xFrac, yFrac)

	return color.RGBA64{
		R: uint16(r),
		G: uint16(g),
		B: uint16(b),
		A: uint16(a),
	}
}

func (p *ImageProcessor) interpolate(v00, v10, v01, v11 uint32, xFrac, yFrac float64) float64 {
	top := float64(v00)*(1-xFrac) + float64(v10)*xFrac
	bottom := float64(v01)*(1-xFrac) + float64(v11)*xFrac
	return top*(1-yFrac) + bottom*yFrac
}

// ConvertToRGBA конвертирует изображение в RGBA формат
func (p *ImageProcessor) ConvertToRGBA(img image.Image) *image.RGBA {
	if rgba, ok := img.(*image.RGBA); ok {
		return rgba
	}

	bounds := img.Bounds()
	rgba := image.NewRGBA(bounds)
	draw.Draw(rgba, bounds, img, bounds.Min, draw.Src)
	return rgba
}

// GetSupportedFormats возвращает список поддерживаемых форматов
func (p *ImageProcessor) GetSupportedFormats() []string {
	return []string{
		".jpg", ".jpeg", ".png", ".gif", ".bmp", ".webp", ".tiff", ".tif",
	}
}

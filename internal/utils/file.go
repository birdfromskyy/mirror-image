package utils

import (
	"os"
	"path/filepath"
	"strings"
)

// FileUtils содержит утилиты для работы с файлами
type FileUtils struct{}

// NewFileUtils создает новый экземпляр FileUtils
func NewFileUtils() *FileUtils {
	return &FileUtils{}
}

// FileExists проверяет существование файла
func (f *FileUtils) FileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// IsImageFile проверяет, является ли файл изображением
func (f *FileUtils) IsImageFile(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	imageExtensions := map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".gif":  true,
		".bmp":  true,
		".webp": true,
		".tiff": true,
		".tif":  true,
	}
	return imageExtensions[ext]
}

// GetOutputPath генерирует путь для сохранения
func (f *FileUtils) GetOutputPath(inputPath, suffix string) string {
	dir := filepath.Dir(inputPath)
	ext := filepath.Ext(inputPath)
	name := strings.TrimSuffix(filepath.Base(inputPath), ext)

	return filepath.Join(dir, name+suffix+ext)
}

// EnsureDir создает директорию если она не существует
func (f *FileUtils) EnsureDir(path string) error {
	return os.MkdirAll(path, 0755)
}

// GetFileSize возвращает размер файла в байтах
func (f *FileUtils) GetFileSize(path string) (int64, error) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}

// FormatFileSize форматирует размер файла в читаемый вид
func (f *FileUtils) FormatFileSize(size int64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
	)

	switch {
	case size >= GB:
		return formatFloat(float64(size)/float64(GB)) + " GB"
	case size >= MB:
		return formatFloat(float64(size)/float64(MB)) + " MB"
	case size >= KB:
		return formatFloat(float64(size)/float64(KB)) + " KB"
	default:
		return formatInt(size) + " B"
	}
}

func formatFloat(f float64) string {
	return strings.TrimRight(strings.TrimRight(
		strings.Replace(
			string([]byte{
				byte('0' + int(f)%10),
				'.',
				byte('0' + int(f*10)%10),
				byte('0' + int(f*100)%10),
			}), ".", ",", 1), "0"), ",")
}

func formatInt(i int64) string {
	if i < 10 {
		return string([]byte{byte('0' + i)})
	}
	return formatInt(i/10) + string([]byte{byte('0' + i%10)})
}

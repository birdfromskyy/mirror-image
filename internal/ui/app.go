package ui

import (
	"fmt"
	"image"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"mirror-image/internal/processor"
)

// Application - главное приложение
type Application struct {
	fyneApp    fyne.App
	mainWindow fyne.Window
	processor  *processor.ImageProcessor

	// Текущие данные
	originalImage image.Image
	flippedImage  image.Image
	currentPath   string
	currentFormat string

	// UI компоненты
	originalPreview *ImagePreview
	flippedPreview  *ImagePreview
	infoCard        *InfoCard
	statusBar       *StatusBar
	flipDirection   processor.FlipDirection
	qualitySlider   *widget.Slider
	qualityLabel    *widget.Label

	// Кнопки
	loadBtn  *widget.Button
	saveBtn  *widget.Button
	flipBtn  *widget.Button
	resetBtn *widget.Button
}

// NewApplication создает новое приложение
func NewApplication() *Application {
	a := &Application{
		processor:     processor.NewImageProcessor(),
		flipDirection: processor.FlipHorizontal,
	}

	a.fyneApp = app.NewWithID("com.mirrorimage.app")
	a.fyneApp.Settings().SetTheme(&CustomTheme{})

	a.mainWindow = a.fyneApp.NewWindow("Mirror Image - Отражение изображений")
	a.mainWindow.Resize(fyne.NewSize(1200, 750))
	a.mainWindow.CenterOnScreen()

	a.setupUI()

	return a
}

// Run запускает приложение
func (a *Application) Run() {
	a.mainWindow.ShowAndRun()
}

// setupUI настраивает интерфейс
func (a *Application) setupUI() {
	// Создаем превью
	previewSize := fyne.NewSize(450, 400)
	a.originalPreview = NewImagePreview("📷 Оригинал", previewSize)
	a.flippedPreview = NewImagePreview("🔄 Результат", previewSize)

	// Карточка информации
	a.infoCard = NewInfoCard("📊 Информация")

	// Статус бар
	a.statusBar = NewStatusBar()

	// Кнопки управления
	a.loadBtn = widget.NewButtonWithIcon("Загрузить изображение", theme.FolderOpenIcon(), a.onLoad)
	a.loadBtn.Importance = widget.HighImportance

	a.saveBtn = widget.NewButtonWithIcon("Сохранить результат", theme.DocumentSaveIcon(), a.onSave)
	a.saveBtn.Importance = widget.HighImportance
	a.saveBtn.Disable()

	a.flipBtn = widget.NewButtonWithIcon("Отразить", theme.ViewRefreshIcon(), a.onFlip)
	a.flipBtn.Importance = widget.SuccessImportance
	a.flipBtn.Disable()

	a.resetBtn = widget.NewButtonWithIcon("Сбросить", theme.ContentClearIcon(), a.onReset)
	a.resetBtn.Disable()

	// Выбор направления отражения
	directionSelect := widget.NewSelect(
		[]string{"↔️ Горизонтально (лево-право)", "↕️ Вертикально (верх-низ)", "↔️↕️ Оба направления"},
		func(selected string) {
			switch selected {
			case "↔️ Горизонтально (лево-право)":
				a.flipDirection = processor.FlipHorizontal
			case "↕️ Вертикально (верх-низ)":
				a.flipDirection = processor.FlipVertical
			case "↔️↕️ Оба направления":
				a.flipDirection = processor.FlipBoth
			}
			// Автоматически применяем если есть изображение
			if a.originalImage != nil {
				a.onFlip()
			}
		},
	)
	directionSelect.SetSelected("↔️ Горизонтально (лево-право)")

	// Слайдер качества для JPEG
	a.qualityLabel = widget.NewLabel("Качество JPEG: 95%")
	a.qualitySlider = widget.NewSlider(1, 100)
	a.qualitySlider.Value = 95
	a.qualitySlider.OnChanged = func(value float64) {
		a.qualityLabel.SetText(fmt.Sprintf("Качество JPEG: %.0f%%", value))
	}

	// Панель настроек
	settingsCard := widget.NewCard("⚙️ Настройки", "",
		container.NewVBox(
			widget.NewLabel("Направление отражения:"),
			directionSelect,
			widget.NewSeparator(),
			a.qualityLabel,
			a.qualitySlider,
		),
	)

	// Панель кнопок
	buttonsPanel := container.NewVBox(
		a.loadBtn,
		widget.NewSeparator(),
		a.flipBtn,
		a.resetBtn,
		widget.NewSeparator(),
		a.saveBtn,
	)

	// Боковая панель
	sidePanel := container.NewVBox(
		buttonsPanel,
		widget.NewSeparator(),
		settingsCard,
		layout.NewSpacer(),
		a.infoCard,
	)

	sidePanelScroll := container.NewVScroll(sidePanel)
	sidePanelScroll.SetMinSize(fyne.NewSize(280, 0))

	// Панель превью
	previewsPanel := container.NewGridWithColumns(2,
		container.NewPadded(a.originalPreview),
		container.NewPadded(a.flippedPreview),
	)

	// Главный контент
	mainContent := container.NewBorder(
		a.createToolbar(),
		a.statusBar,
		nil,
		sidePanelScroll,
		container.NewPadded(previewsPanel),
	)

	a.mainWindow.SetContent(mainContent)
}

// createToolbar создает панель инструментов
func (a *Application) createToolbar() fyne.CanvasObject {
	toolbar := widget.NewToolbar(
		widget.NewToolbarAction(theme.FolderOpenIcon(), a.onLoad),
		widget.NewToolbarAction(theme.DocumentSaveIcon(), a.onSave),
		widget.NewToolbarSeparator(),
		widget.NewToolbarAction(theme.ViewRefreshIcon(), a.onFlip),
		widget.NewToolbarAction(theme.ContentClearIcon(), a.onReset),
		widget.NewToolbarSpacer(),
		widget.NewToolbarAction(theme.InfoIcon(), a.onAbout),
		widget.NewToolbarAction(theme.HelpIcon(), a.onHelp),
	)

	return toolbar
}

// onLoad обрабатывает загрузку изображения
func (a *Application) onLoad() {
	fd := dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
		if err != nil {
			a.showError("Ошибка открытия файла", err)
			return
		}
		if reader == nil {
			return
		}
		defer reader.Close()

		path := reader.URI().Path()
		a.loadImage(path)
	}, a.mainWindow)

	// Настраиваем фильтр файлов
	fd.SetFilter(storage.NewExtensionFileFilter(a.processor.GetSupportedFormats()))
	fd.Resize(fyne.NewSize(800, 600))
	fd.Show()
}

// loadImage загружает изображение
func (a *Application) loadImage(path string) {
	a.statusBar.ShowProgress()
	a.statusBar.SetStatus("Загрузка изображения...")

	go func() {
		img, format, err := a.processor.LoadImage(path)
		if err != nil {
			a.fyneApp.SendNotification(&fyne.Notification{
				Title:   "Ошибка",
				Content: err.Error(),
			})
			a.statusBar.HideProgress()
			a.statusBar.SetStatus("Ошибка загрузки")
			return
		}

		a.originalImage = img
		a.flippedImage = nil
		a.currentPath = path
		a.currentFormat = format

		// Обновляем UI в главном потоке
		a.updateUIAfterLoad()
	}()
}

// updateUIAfterLoad обновляет UI после загрузки
func (a *Application) updateUIAfterLoad() {
	// Создаем превью
	preview := a.processor.CreatePreview(a.originalImage, 450, 380)
	a.originalPreview.SetImage(preview)
	a.flippedPreview.SetImage(nil)

	// Обновляем информацию
	info := a.processor.GetImageInfo(a.originalImage)
	a.infoCard.Clear()
	a.infoCard.SetInfo("Размер", fmt.Sprintf("%d × %d", info.Width, info.Height))
	a.infoCard.SetInfo("Формат", strings.ToUpper(a.currentFormat))
	a.infoCard.SetInfo("Цветовая модель", info.Format)
	a.infoCard.SetInfo("Файл", filepath.Base(a.currentPath))

	// Активируем кнопки
	a.flipBtn.Enable()
	a.resetBtn.Enable()
	a.saveBtn.Disable()

	a.statusBar.HideProgress()
	a.statusBar.SetStatus(fmt.Sprintf("Загружено: %s", filepath.Base(a.currentPath)))

	// Автоматически применяем отражение
	a.onFlip()
}

// onFlip отражает изображение
func (a *Application) onFlip() {
	if a.originalImage == nil {
		return
	}

	a.statusBar.ShowProgress()
	a.statusBar.SetStatus("Отражение изображения...")

	go func() {
		a.flippedImage = a.processor.FlipImage(a.originalImage, a.flipDirection)

		// Обновляем превью
		preview := a.processor.CreatePreview(a.flippedImage, 450, 380)
		a.flippedPreview.SetImage(preview)

		a.saveBtn.Enable()
		a.statusBar.HideProgress()

		dirName := ""
		switch a.flipDirection {
		case processor.FlipHorizontal:
			dirName = "горизонтально"
		case processor.FlipVertical:
			dirName = "вертикально"
		case processor.FlipBoth:
			dirName = "в обоих направлениях"
		}
		a.statusBar.SetStatus(fmt.Sprintf("Изображение отражено %s", dirName))
	}()
}

// onSave сохраняет результат
func (a *Application) onSave() {
	if a.flippedImage == nil {
		return
	}

	fd := dialog.NewFileSave(func(writer fyne.URIWriteCloser, err error) {
		if err != nil {
			a.showError("Ошибка сохранения", err)
			return
		}
		if writer == nil {
			return
		}
		defer writer.Close()

		path := writer.URI().Path()

		// Добавляем расширение если его нет
		if filepath.Ext(path) == "" {
			path += ".png"
		}

		a.saveImage(path)
	}, a.mainWindow)

	// Генерируем имя по умолчанию
	baseName := strings.TrimSuffix(filepath.Base(a.currentPath), filepath.Ext(a.currentPath))
	defaultName := baseName + "_mirrored" + filepath.Ext(a.currentPath)

	fd.SetFileName(defaultName)
	fd.SetFilter(storage.NewExtensionFileFilter(a.processor.GetSupportedFormats()))
	fd.Resize(fyne.NewSize(800, 600))
	fd.Show()
}

// saveImage сохраняет изображение
func (a *Application) saveImage(path string) {
	a.statusBar.ShowProgress()
	a.statusBar.SetStatus("Сохранение изображения...")

	go func() {
		quality := int(a.qualitySlider.Value)
		err := a.processor.SaveImage(a.flippedImage, path, quality)

		a.statusBar.HideProgress()

		if err != nil {
			a.showError("Ошибка сохранения", err)
			return
		}

		a.statusBar.SetStatus(fmt.Sprintf("Сохранено: %s", filepath.Base(path)))

		a.fyneApp.SendNotification(&fyne.Notification{
			Title:   "Успешно",
			Content: "Изображение сохранено",
		})
	}()
}

// onReset сбрасывает изображение
func (a *Application) onReset() {
	a.originalImage = nil
	a.flippedImage = nil
	a.currentPath = ""
	a.currentFormat = ""

	a.originalPreview.SetImage(nil)
	a.flippedPreview.SetImage(nil)
	a.infoCard.Clear()

	a.flipBtn.Disable()
	a.saveBtn.Disable()
	a.resetBtn.Disable()

	a.statusBar.SetStatus("Готов к работе")
}

// onAbout показывает информацию о приложении
func (a *Application) onAbout() {
	dialog.ShowInformation("О программе",
		"Mirror Image v1.0\n\n"+
			"Приложение для зеркального отражения изображений.\n"+
			"Превращает зеркальные фотографии в нормальные.\n\n"+
			"Поддерживаемые форматы:\n"+
			"• JPEG/JPG\n"+
			"• PNG\n"+
			"• GIF\n"+
			"• BMP\n"+
			"• WebP\n"+
			"• TIFF\n\n"+
			"© 2025",
		a.mainWindow)
}

// onHelp показывает справку
func (a *Application) onHelp() {
	dialog.ShowInformation("Справка",
		"Как использовать:\n\n"+
			"1. Нажмите «Загрузить изображение» или используйте\n"+
			"   панель инструментов\n\n"+
			"2. Выберите направление отражения:\n"+
			"   • Горизонтально - зеркалит слева направо\n"+
			"   • Вертикально - зеркалит сверху вниз\n"+
			"   • Оба - комбинирует оба направления\n\n"+
			"3. Нажмите «Отразить» для применения\n\n"+
			"4. Нажмите «Сохранить результат» для сохранения\n\n"+
			"Совет: Для JPEG можно настроить качество сжатия\n"+
			"с помощью слайдера.",
		a.mainWindow)
}

// showError показывает ошибку
func (a *Application) showError(title string, err error) {
	dialog.ShowError(fmt.Errorf("%s: %v", title, err), a.mainWindow)
	a.statusBar.SetStatus("Ошибка: " + err.Error())
}

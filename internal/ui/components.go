package ui

import (
	"image"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// ImagePreview - виджет для предпросмотра изображения
type ImagePreview struct {
	widget.BaseWidget
	image     *canvas.Image
	container *fyne.Container
	label     *widget.Label
	minSize   fyne.Size
}

// NewImagePreview создает новый виджет предпросмотра
func NewImagePreview(title string, minSize fyne.Size) *ImagePreview {
	ip := &ImagePreview{
		minSize: minSize,
	}

	ip.label = widget.NewLabel(title)
	ip.label.Alignment = fyne.TextAlignCenter
	ip.label.TextStyle = fyne.TextStyle{Bold: true}

	ip.image = canvas.NewImageFromImage(nil)
	ip.image.FillMode = canvas.ImageFillContain
	ip.image.SetMinSize(minSize)

	ip.container = container.NewBorder(
		ip.label, nil, nil, nil,
		ip.image,
	)

	ip.ExtendBaseWidget(ip)
	return ip
}

// SetImage устанавливает изображение для предпросмотра
func (ip *ImagePreview) SetImage(img image.Image) {
	if img == nil {
		ip.image.Image = nil
		ip.image.Refresh()
		return
	}
	ip.image.Image = img
	ip.image.Refresh()
}

// CreateRenderer создает рендерер для виджета
func (ip *ImagePreview) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(ip.container)
}

// MinSize возвращает минимальный размер виджета
func (ip *ImagePreview) MinSize() fyne.Size {
	return ip.minSize
}

// InfoCard - карточка с информацией
type InfoCard struct {
	widget.BaseWidget
	container *fyne.Container
	items     map[string]*widget.Label
}

// NewInfoCard создает новую карточку информации
func NewInfoCard(title string) *InfoCard {
	ic := &InfoCard{
		items: make(map[string]*widget.Label),
	}

	titleLabel := widget.NewLabel(title)
	titleLabel.TextStyle = fyne.TextStyle{Bold: true}

	ic.container = container.NewVBox(titleLabel)
	ic.ExtendBaseWidget(ic)
	return ic
}

// SetInfo устанавливает информацию
func (ic *InfoCard) SetInfo(key, value string) {
	if label, exists := ic.items[key]; exists {
		label.SetText(key + ": " + value)
	} else {
		label := widget.NewLabel(key + ": " + value)
		ic.items[key] = label
		ic.container.Add(label)
	}
}

// Clear очищает всю информацию
func (ic *InfoCard) Clear() {
	for key, label := range ic.items {
		ic.container.Remove(label)
		delete(ic.items, key)
	}
}

// CreateRenderer создает рендерер для виджета
func (ic *InfoCard) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(ic.container)
}

// StatusBar - статус бар приложения
type StatusBar struct {
	widget.BaseWidget
	container   *fyne.Container
	statusLabel *widget.Label
	progressBar *widget.ProgressBarInfinite
}

// NewStatusBar создает новый статус бар
func NewStatusBar() *StatusBar {
	sb := &StatusBar{}

	sb.statusLabel = widget.NewLabel("Готов к работе")
	sb.progressBar = widget.NewProgressBarInfinite()
	sb.progressBar.Hide()

	sb.container = container.NewBorder(
		nil, nil, nil, sb.progressBar,
		sb.statusLabel,
	)

	sb.ExtendBaseWidget(sb)
	return sb
}

// SetStatus устанавливает статус
func (sb *StatusBar) SetStatus(status string) {
	sb.statusLabel.SetText(status)
}

// ShowProgress показывает индикатор прогресса
func (sb *StatusBar) ShowProgress() {
	sb.progressBar.Show()
	sb.progressBar.Start()
}

// HideProgress скрывает индикатор прогресса
func (sb *StatusBar) HideProgress() {
	sb.progressBar.Stop()
	sb.progressBar.Hide()
}

// CreateRenderer создает рендерер для виджета
func (sb *StatusBar) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(sb.container)
}

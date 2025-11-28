package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// CustomTheme - кастомная тема приложения
type CustomTheme struct{}

var _ fyne.Theme = (*CustomTheme)(nil)

func (t *CustomTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNamePrimary:
		return color.RGBA{R: 79, G: 172, B: 254, A: 255} // Приятный голубой
	case theme.ColorNameButton:
		return color.RGBA{R: 79, G: 172, B: 254, A: 255}
	case theme.ColorNameBackground:
		if variant == theme.VariantDark {
			return color.RGBA{R: 30, G: 30, B: 35, A: 255}
		}
		return color.RGBA{R: 248, G: 249, B: 250, A: 255}
	case theme.ColorNameInputBackground:
		if variant == theme.VariantDark {
			return color.RGBA{R: 45, G: 45, B: 50, A: 255}
		}
		return color.RGBA{R: 255, G: 255, B: 255, A: 255}
	case theme.ColorNameSuccess:
		return color.RGBA{R: 40, G: 199, B: 111, A: 255}
	case theme.ColorNameError:
		return color.RGBA{R: 234, G: 84, B: 85, A: 255}
	case theme.ColorNameWarning:
		return color.RGBA{R: 255, G: 159, B: 67, A: 255}
	}
	return theme.DefaultTheme().Color(name, variant)
}

func (t *CustomTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (t *CustomTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (t *CustomTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNamePadding:
		return 8
	case theme.SizeNameInnerPadding:
		return 12
	case theme.SizeNameScrollBar:
		return 12
	case theme.SizeNameText:
		return 14
	case theme.SizeNameHeadingText:
		return 24
	case theme.SizeNameSubHeadingText:
		return 18
	}
	return theme.DefaultTheme().Size(name)
}

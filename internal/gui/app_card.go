package gui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// Automatic and manual clients share geometry, not registration semantics.
func appCard(title, mode string, rows ...fyne.CanvasObject) fyne.CanvasObject {
	heading := canvas.NewText(title, ink)
	heading.TextSize = 15
	heading.TextStyle.Bold = true
	caption := canvas.NewText(mode, neutralTone)
	caption.TextSize = 11
	header := container.NewBorder(nil, nil, heading, caption)
	return panel(container.NewVBox(header, container.NewVBox(rows...)), 8)
}
func appSetupRow(label, action fyne.CanvasObject) fyne.CanvasObject {
	return container.NewGridWithColumns(2, label, action)
}
func manualSetupAction(label string, icon fyne.Resource, tapped func()) *indicatorAction {
	indicator := newIndicatorWithLeading(label, blueTone, widget.NewIcon(icon))
	indicator.label.Truncation = fyne.TextTruncateEllipsis
	return newIndicatorAction(indicator, tapped)
}

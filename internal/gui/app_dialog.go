package gui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

// All application dialogs keep actions in one fixed footer, outside the content.
func newAppDialog(title string, content fyne.CanvasObject, w fyne.Window, actions ...fyne.CanvasObject) *dialog.CustomDialog {
	var popup *dialog.CustomDialog
	close := widget.NewButton(systemGuidance().text("Close", "Закрити"), func() { popup.Hide() })
	footer := container.NewBorder(nil, nil, container.NewHBox(actions...), close)
	popup = dialog.NewCustomWithoutButtons(title, container.NewBorder(nil, footer, nil, nil, content), w)
	return popup
}

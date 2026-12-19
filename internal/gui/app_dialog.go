package gui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// All application dialogs keep actions in one fixed footer, outside the content.
func newAppDialog(title string, content fyne.CanvasObject, w fyne.Window, actions ...fyne.CanvasObject) *dialog.CustomDialog {
	var popup *dialog.CustomDialog
	close := widget.NewButton(systemGuidance().text("Close", "Закрити"), func() { popup.Hide() })
	footer := actionBar(1, append(actions, close)...)
	popup = dialog.NewCustomWithoutButtons(title, container.NewBorder(nil, footer, nil, nil, content), w)
	return popup
}

// Each group shares the widest translated label. Keep primary actions at
// the right edge without stretching buttons across a large window.
func actionBar(right int, actions ...fyne.CanvasObject) *fyne.Container {
	size := fyne.NewSize(140, 0)
	for _, action := range actions {
		if action.Visible() {
			size = size.Max(action.MinSize())
		}
	}
	bar := container.NewHBox()
	for i, action := range actions {
		if i == len(actions)-right {
			bar.Add(layout.NewSpacer())
		}
		if action.Visible() {
			bar.Add(container.NewGridWrap(size, action))
		}
	}
	return bar
}

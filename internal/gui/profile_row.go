package gui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"image/color"
)

// A quiet secondary status keeps the sidebar readable with many profiles.
type profileRow struct {
	widget.BaseWidget
	title  *widget.Label
	status *canvas.Text
	dot    *canvas.Circle
}

func newProfileRow() *profileRow {
	r := &profileRow{title: widget.NewLabelWithStyle("Connection", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), status: canvas.NewText("Disabled", neutralTone), dot: canvas.NewCircle(neutralTone)}
	r.title.Truncation = fyne.TextTruncateEllipsis
	r.status.TextSize = 12
	r.ExtendBaseWidget(r)
	return r
}
func (r *profileRow) set(name, state string, tone color.NRGBA) {
	r.title.SetText(name)
	r.status.Text = state
	r.status.Refresh()
	r.dot.FillColor = tone
	r.dot.Refresh()
}
func (r *profileRow) CreateRenderer() fyne.WidgetRenderer {
	dot := container.NewCenter(container.NewGridWrap(fyne.NewSize(6, 6), r.dot))
	status := pad(container.NewBorder(nil, nil, dot, nil, r.status), 8)
	return widget.NewSimpleRenderer(container.NewVBox(r.title, status))
}

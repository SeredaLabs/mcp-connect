package gui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
)

// The action bar stays outside this layout. Only the space left below the
// profile and app cards is available for a second line in the status panel.
type feedbackLayout struct {
	body, background, lamp, heading, summary, details fyne.CanvasObject
}

func newFeedbackArea(body, lamp, heading, summary, details fyne.CanvasObject) *fyne.Container {
	bg := canvas.NewRectangle(color.White)
	bg.CornerRadius = 12
	bg.StrokeColor = color.NRGBA{229, 234, 243, 255}
	bg.StrokeWidth = 1
	l := &feedbackLayout{body, bg, lamp, heading, summary, details}
	return container.New(l, body, bg, lamp, heading, summary, details)
}

const (
	feedbackMargin float32 = 8
	feedbackGap    float32 = 4
	feedbackInset  float32 = 6
)

func (l *feedbackLayout) rowHeight() float32 {
	return max(l.lamp.MinSize().Height, l.details.MinSize().Height, l.summary.MinSize().Height)
}

func (l *feedbackLayout) MinSize(_ []fyne.CanvasObject) fyne.Size {
	width := l.lamp.MinSize().Width + l.details.MinSize().Width + 2*(feedbackMargin+feedbackInset+feedbackGap) + l.summary.MinSize().Width
	body := l.body.MinSize()
	return fyne.NewSize(max(width, body.Width), body.Height+feedbackGap+2*feedbackInset+l.rowHeight())
}

func (l *feedbackLayout) Layout(_ []fyne.CanvasObject, size fyne.Size) {
	row := l.rowHeight()
	inset := feedbackInset
	height := row + 2*inset
	const largeInset float32 = 10
	const lineGap float32 = 10
	second := l.summary.MinSize().Height
	expandedHeight := 2*largeInset + max(row, l.heading.MinSize().Height) + lineGap + second
	room := size.Height - l.body.MinSize().Height - feedbackGap
	wide := room >= expandedHeight
	if wide {
		inset = largeInset
		height = expandedHeight
		row = max(row, l.heading.MinSize().Height)
	}
	if wide != l.heading.Visible() {
		if wide {
			l.heading.Show()
		} else {
			l.heading.Hide()
		}
	}
	place := func(o fyne.CanvasObject, x, y, w, h float32) {
		o.Move(fyne.NewPos(x, y))
		o.Resize(fyne.NewSize(max(0, w), max(0, h)))
	}
	top := size.Height - height
	place(l.body, 0, 0, size.Width, top-feedbackGap)
	place(l.background, feedbackMargin, top, size.Width-2*feedbackMargin, height)
	left, right := feedbackMargin+inset, size.Width-feedbackMargin-inset
	y := top + inset
	lamp, details := l.lamp.MinSize(), l.details.MinSize()
	place(l.lamp, left, y, lamp.Width, row)
	place(l.details, right-details.Width, y, details.Width, row)
	x := left + lamp.Width + inset
	width := right - details.Width - inset - x
	if wide {
		place(l.heading, x, y+(row-l.heading.MinSize().Height)/2, width, l.heading.MinSize().Height)
		place(l.summary, left+feedbackGap, y+row+lineGap, right-left-2*feedbackGap, second)
	} else {
		place(l.summary, x, y+(row-second)/2, width, second)
	}
}

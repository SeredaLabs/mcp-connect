package gui

import (
	"bytes"
	"encoding/json"
	"image/color"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// The preview changes presentation only. Copy actions retain the original JSON.
func jsonPreviewSegments(raw string) []widget.RichTextSegment {
	var pretty bytes.Buffer
	text := raw
	if json.Indent(&pretty, []byte(strings.TrimSpace(raw)), "", "  ") == nil {
		text = pretty.String()
	}
	plain := func(value string, tone fyne.ThemeColorName) *widget.TextSegment {
		return &widget.TextSegment{Text: value, Style: widget.RichTextStyle{Inline: true, ColorName: tone, TextStyle: fyne.TextStyle{Monospace: true}}}
	}
	if !json.Valid([]byte(text)) {
		return []widget.RichTextSegment{plain(text, theme.ColorNameForeground)}
	}
	var segments []widget.RichTextSegment
	for pos := 0; pos < len(text); {
		start := pos
		tone := theme.ColorNameForeground
		switch text[pos] {
		case '"':
			pos++
			for pos < len(text) {
				if text[pos] == '\\' {
					pos += 2
					continue
				}
				if text[pos] == '"' {
					pos++
					break
				}
				pos++
			}
			tone = theme.ColorNameSuccess
			next := pos
			for next < len(text) && strings.ContainsRune(" \t\r\n", rune(text[next])) {
				next++
			}
			if next < len(text) && text[next] == ':' {
				tone = theme.ColorNamePrimary
			}
		case 't', 'f', 'n':
			for pos < len(text) && text[pos] >= 'a' && text[pos] <= 'z' {
				pos++
			}
			tone = theme.ColorNameHyperlink
		default:
			if text[pos] == '-' || (text[pos] >= '0' && text[pos] <= '9') {
				for pos < len(text) && strings.ContainsRune("-+0123456789.eE", rune(text[pos])) {
					pos++
				}
				tone = theme.ColorNameWarning
			} else {
				pos++
				for pos < len(text) && strings.ContainsRune(" \t\r\n{}[],:", rune(text[pos])) {
					pos++
				}
			}
		}
		segments = append(segments, plain(text[start:pos], tone))
	}
	return segments
}

// jsonCodeView is a read-only code surface. The gutter follows vertical scroll,
// while long values scroll horizontally without changing their visual lines.
type jsonCodeView struct {
	content        *fyne.Container
	code, numbers  *widget.RichText
	scroll, gutter *container.Scroll
}

func newJSONCodeView(base fyne.Theme) *jsonCodeView {
	v := &jsonCodeView{code: widget.NewRichText(), numbers: widget.NewRichText()}
	v.code.Wrapping = fyne.TextWrapOff
	v.numbers.Wrapping = fyne.TextWrapOff
	v.scroll = container.NewScroll(container.NewThemeOverride(v.code, &jsonCodeTheme{Theme: base}))
	v.gutter = container.NewVScroll(v.numbers)
	v.scroll.OnScrolled = func(p fyne.Position) { v.gutter.ScrollToOffset(fyne.NewPos(0, p.Y)) }
	v.gutter.OnScrolled = func(p fyne.Position) { v.scroll.ScrollToOffset(fyne.NewPos(v.scroll.Offset.X, p.Y)) }
	gutter := container.NewThemeOverride(v.gutter, &jsonGutterTheme{Theme: base})
	label := canvas.NewText("JSON", neutralTone)
	label.TextSize = 11
	label.TextStyle.Bold = true
	mode := canvas.NewText(tr("FORMATTED · READ ONLY"), neutralTone)
	mode.TextSize = 11
	toolbar := pad(container.NewBorder(nil, nil, label, mode), 8)
	editor := container.NewBorder(nil, nil, gutter, nil, v.scroll)
	v.content = container.NewBorder(container.NewVBox(toolbar, widget.NewSeparator()), nil, nil, nil, editor)
	return v
}
func (v *jsonCodeView) setText(raw string) {
	v.code.Segments = jsonPreviewSegments(raw)
	v.code.Refresh()
	var text strings.Builder
	for _, segment := range v.code.Segments {
		text.WriteString(segment.Textual())
	}
	count := strings.Count(text.String(), "\n") + 1
	lines := make([]string, count)
	for i := range lines {
		lines[i] = strconv.Itoa(i + 1)
	}
	v.numbers.Segments = []widget.RichTextSegment{&widget.TextSegment{Text: strings.Join(lines, "\n"), Style: widget.RichTextStyle{Inline: true, Alignment: fyne.TextAlignTrailing, ColorName: theme.ColorNamePlaceHolder, TextStyle: fyne.TextStyle{Monospace: true}}}}
	v.numbers.Refresh()
	v.scroll.ScrollToOffset(fyne.NewPos(0, 0))
	v.gutter.ScrollToOffset(fyne.NewPos(0, 0))
}

type jsonCodeTheme struct{ fyne.Theme }

func (t *jsonCodeTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNamePrimary:
		return color.NRGBA{R: 130, G: 55, B: 78, A: 255}
	case theme.ColorNameSuccess:
		return color.NRGBA{R: 37, G: 108, B: 77, A: 255}
	case theme.ColorNameWarning:
		return color.NRGBA{R: 150, G: 92, B: 25, A: 255}
	case theme.ColorNameHyperlink:
		return color.NRGBA{R: 111, G: 70, B: 158, A: 255}
	}
	return t.Theme.Color(name, variant)
}

type jsonGutterTheme struct{ fyne.Theme }

func (t *jsonGutterTheme) Size(name fyne.ThemeSizeName) float32 {
	if name == theme.SizeNameScrollBar || name == theme.SizeNameScrollBarSmall {
		return 0
	}
	return t.Theme.Size(name)
}

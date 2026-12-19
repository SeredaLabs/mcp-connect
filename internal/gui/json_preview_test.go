package gui

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func TestJSONPreviewPreservesValues(t *testing.T) {
	raw := `{"a\\\"b":"literal: true, null","nested":[true,false,null,-2.5e+4,9007199254740993],"path":"C:\\Apps\\MCP Connect\\mcp-connect.exe"}`
	segments := jsonPreviewSegments(raw)
	var text strings.Builder
	colors := map[string]string{}
	for _, segment := range segments {
		text.WriteString(segment.Textual())
		if token, ok := segment.(*widget.TextSegment); ok {
			colors[token.Text] = string(token.Style.ColorName)
		}
	}
	decode := func(value string) any {
		d := json.NewDecoder(strings.NewReader(value))
		d.UseNumber()
		var v any
		if err := d.Decode(&v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	if !reflect.DeepEqual(decode(raw), decode(text.String())) {
		t.Fatal("preview changed JSON values")
	}
	if !strings.Contains(text.String(), "\n  ") {
		t.Fatal("preview missing indentation")
	}
	if colors[`"literal: true, null"`] != string(theme.ColorNameSuccess) || colors["9007199254740993"] != string(theme.ColorNameWarning) {
		t.Fatal("invalid string or number tokenization", colors)
	}
	invalid := "{not JSON"
	out := jsonPreviewSegments(invalid)
	if len(out) != 1 || out[0].Textual() != invalid {
		t.Fatal("invalid JSON fallback changed text")
	}
}

func TestJSONCodeViewScrollAndLineNumbers(t *testing.T) {
	a := test.NewApp()
	a.Settings().SetTheme(&connectTheme{})
	t.Cleanup(a.Quit)
	w := a.NewWindow("JSON preview")
	t.Cleanup(w.Close)
	v := newJSONCodeView(a.Settings().Theme())
	w.SetContent(v.content)
	w.Resize(fyne.NewSize(400, 180))
	w.Show()
	raw := `{"items":[` + strings.Repeat(`"value",`, 29) + `"end"],"path":"` + strings.Repeat("folder/", 100) + `"}`
	v.setText(raw)
	v.content.Refresh()
	if v.code.Wrapping != fyne.TextWrapOff {
		t.Fatal("JSON values must not be visually split")
	}
	v.scroll.ScrollToOffset(fyne.NewPos(100, 0))
	v.scroll.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.Delta{DY: -40}})
	if v.gutter.Offset.Y != v.scroll.Offset.Y {
		t.Fatal("line numbers did not follow vertical scroll", v.gutter.Offset, v.scroll.Offset)
	}
	if v.gutter.Offset.X != 0 {
		t.Fatal("line numbers moved horizontally")
	}
	var formatted strings.Builder
	for _, s := range v.code.Segments {
		formatted.WriteString(s.Textual())
	}
	wantLines := strings.Count(formatted.String(), "\n") + 1
	numbers := v.numbers.Segments[0].Textual()
	if len(strings.Split(numbers, "\n")) != wantLines {
		t.Fatal("line numbers do not match formatted JSON")
	}
}

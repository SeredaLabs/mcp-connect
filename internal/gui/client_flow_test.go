package gui

import (
	"context"
	"errors"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/SeredaLabs/mcp-connect/internal/core"
	"github.com/SeredaLabs/mcp-connect/internal/updater"
)

type flowDriver struct {
	fyne.Driver
	done chan struct{}
}

func (d *flowDriver) DoFromGoroutine(f func(), _ bool) { f(); d.done <- struct{}{} }

type flowApp struct {
	fyne.App
	driver *flowDriver
}

func (a *flowApp) Driver() fyne.Driver { return a.driver }

func walkFlow(o fyne.CanvasObject, visit func(fyne.CanvasObject)) {
	visit(o)
	switch v := o.(type) {
	case *fyne.Container:
		for _, child := range v.Objects {
			walkFlow(child, visit)
		}
	case *container.AppTabs:
		for _, item := range v.Items {
			walkFlow(item.Content, visit)
		}
	case *widget.Accordion:
		for _, item := range v.Items {
			walkFlow(item.Detail, visit)
		}
	case *container.ThemeOverride:
		walkFlow(v.Content, visit)
	case *container.Scroll:
		walkFlow(v.Content, visit)
	case *widget.PopUp:
		walkFlow(v.Content, visit)
	case *hintButton:
		visit(&v.Button)
	case *hintCheck:
		visit(&v.Check)

	}
}

type editVault struct{ core.Vault }

func (editVault) Get(string) (core.Credentials, error) {
	return core.Credentials{Login: "fixture", Password: "test-only", Endpoint: "https://offline.example.invalid/mcp"}, nil
}

func TestOfflineApplyRetryAndUnsavedChanges(t *testing.T) {
	base := test.NewApp()
	a := &flowApp{App: base, driver: &flowDriver{Driver: base.Driver(), done: make(chan struct{}, 10)}}
	fyne.SetCurrentApp(a)
	t.Cleanup(func() { fyne.SetCurrentApp(base) })
	dir := t.TempDir()
	s := &core.Store{Dir: dir} // nil vault: any unexpected credential access panics
	c := core.Connection{ID: core.NewID(), Name: "Demo workspace", URL: "https://offline.example.invalid/mcp", Codex: true, Enabled: true}
	if err := s.Write([]core.Connection{c}); err != nil {
		t.Fatal(err)
	}
	if err := updater.SetCheckOnLaunch(dir, false); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(dir, "adapter")
	path := filepath.Join(dir, "codex.toml")
	if err := core.AtomicWrite(path, []byte("[mcp_servers."+c.ID+"]\ncommand = "+strconv.Quote(exe)+"\nargs = [\"serve\",\""+c.ID+"\"]\n")); err != nil {
		t.Fatal(err)
	}
	i := &core.Integrator{Home: dir, Executable: exe, Find: func(string) string { return "fixture" }}
	codexAdapter := core.NewCodexAdapter(i, path)
	i.Clients, _ = core.NewClientRegistry(
		core.ClientBinding{Adapter: codexAdapter, Name: "Codex", Selected: func(c core.Connection) bool { return c.Codex }},
		core.ClientBinding{Adapter: core.NewChatGPTAdapter(i, path), Name: "ChatGPT Desktop", Selected: func(c core.Connection) bool { return c.ChatGPT }},
		core.ClientBinding{Adapter: core.NewClaudeAdapter(i, filepath.Join(dir, "claude.json")), Name: "Claude Code", Selected: func(c core.Connection) bool { return c.Claude }},
		core.ClientBinding{Adapter: core.NewClaudeDesktopAdapter(i, filepath.Join(dir, "desktop.json")), Name: "Claude Desktop", Selected: func(c core.Connection) bool { return c.ClaudeDesktop }},
	)
	failRemoval := true
	i.Run = func(context.Context, string, ...string) error {
		if failRemoval {
			return errors.New("fixture unavailable")
		}
		return core.AtomicWrite(path, []byte(""))
	}
	w := newWindow(a, s, i)
	t.Cleanup(func() { w.SetCloseIntercept(nil); w.Close() })
	w.Resize(fyne.NewSize(1020, 800))
	w.Show()
	var codex, enabled *widget.Check
	var save *widget.Button
	var retry *indicatorAction
	walkFlow(w.Content(), func(o fyne.CanvasObject) {
		if v, ok := o.(*widget.Check); ok && v.Text == tr("Enabled") {
			enabled = v
		}
		if v, ok := o.(*widget.Check); ok && v.Text == "ChatGPT & Codex" {
			codex = v
		}
		if v, ok := o.(*widget.Button); ok && v.Text == tr("Save & Apply") {
			save = v
		}
	})
	if codex == nil || enabled == nil || save == nil {
		t.Fatal("missing primary controls")
	}
	enabled.SetChecked(false)
	codex.SetChecked(false)
	stored, _ := s.Find(c.ID)
	if !stored.Codex || !stored.Enabled {
		t.Fatal("checkbox mutated persisted state before Apply")
	}
	test.Tap(save)
	select {
	case <-a.driver.done:
	case <-time.After(5 * time.Second):
		t.Fatal("offline Apply did not finish")
	}
	stored, _ = s.Find(c.ID)
	if stored.Enabled || stored.Codex {
		t.Fatal("explicitly disabled profile still enabled", stored)
	}
	walkFlow(w.Content(), func(o fyne.CanvasObject) {
		if v, ok := o.(*indicatorAction); ok && v.indicator.label.Text == tr("Failed · Retry") && v.Visible() {
			retry = v
		}
	})
	if retry == nil {
		t.Fatal("failed cleanup has no Retry")
	}
	w.Resize(fyne.NewSize(960, 740))
	assertCompactFits(t, w)
	captureFlow(t, w, "cleanup-retry")
	w.Resize(fyne.NewSize(1020, 800))

	failRemoval = false
	test.Tap(retry)
	select {
	case <-a.driver.done:
	case <-time.After(5 * time.Second):
		t.Fatal("Retry did not finish")
	}
	if retry.Visible() {
		t.Fatal("successful Retry still visible")
	}
	if _, exists, err := i.Read("codex", c.ID); err != nil || exists {
		t.Fatal("Retry did not clean up registration", err)
	}
	var desktop *widget.Check
	walkFlow(w.Content(), func(o fyne.CanvasObject) {
		if v, ok := o.(*widget.Check); ok && v.Text == "Claude Desktop" {
			desktop = v
		}
	})
	if desktop == nil {
		t.Fatal("missing desktop control")
	}
	enabled.SetChecked(true)
	desktop.SetChecked(true)
	test.Tap(save)
	select {
	case <-a.driver.done:
	case <-time.After(5 * time.Second):
		t.Fatal("offline client addition did not finish")
	}
	stored, _ = s.Find(c.ID)
	if !stored.Enabled || !stored.ClaudeDesktop {
		t.Fatal("offline reconnect not saved", stored)
	}
	if _, exists, err := i.Read("claude-desktop", c.ID); err != nil || !exists {
		t.Fatal("offline client addition failed", err)
	}
	captureFlow(t, w, "applied")

	var tabs *container.AppTabs
	walkFlow(w.Content(), func(o fyne.CanvasObject) {
		if v, ok := o.(*container.AppTabs); ok {
			tabs = v
		}
	})
	if tabs != nil {
		t.Fatal("compact overview must not have tabs")
	}
	desktop.SetChecked(false)
	test.Tap(save)
	select {
	case <-a.driver.done:
	case <-time.After(5 * time.Second):
		t.Fatal("universal-only save did not finish")
	}
	stored, _ = s.Find(c.ID)
	if !stored.Enabled || stored.ClaudeDesktop || stored.Codex {
		t.Fatal("profile activation depends on client selection", stored)
	}
	if _, exists, err := i.Read("claude-desktop", c.ID); err != nil || exists {
		t.Fatal("universal mode left automatic registration", err)
	}
	var launch, vscode *indicatorAction
	walkFlow(w.Content(), func(o fyne.CanvasObject) {
		if v, ok := o.(*indicatorAction); ok {
			if v.indicator.label.Text == tr("Connect…") {
				launch = v
			}
			if v.indicator.label.Text == tr("Get config") {
				vscode = v
			}
		}
	})
	if launch == nil || vscode == nil || launch.Disabled() || vscode.Disabled() {
		t.Fatal("saved universal profile missing setup actions")
	}
	captureFlow(t, w, "compact-overview")
	w.Resize(fyne.NewSize(960, 740))
	captureFlow(t, w, "compact-minimum")
	assertFeedbackLayout(t, w, true)
	assertCompactFits(t, w)
	var authControls int
	walkFlow(w.Content(), func(o fyne.CanvasObject) {
		if _, ok := o.(*authSelector); ok {
			if o.Visible() {
				t.Fatal("saved profile exposes authorization")
			}
			authControls++
		}
	})
	if authControls != 1 || len(w.Canvas().Overlays().List()) != 0 {
		t.Fatal("saved profile should keep authorization collapsed inline")
	}
	captureFlow(t, w, "compact-single-screen")

	w.Resize(fyne.NewSize(1020, 800))
	codex.SetChecked(true)
	if !launch.Disabled() || !vscode.Disabled() {
		t.Fatal("unsaved changes allow export")
	}
	w.Resize(fyne.NewSize(960, 740))
	w.Content().Refresh()
	assertCompactFits(t, w)
	w.Resize(fyne.NewSize(1020, 800))
	codex.SetChecked(false)
	if launch.Disabled() || vscode.Disabled() {
		t.Fatal("reverted choices did not restore export")
	}
	enabled.SetChecked(false)
	if !launch.Disabled() {
		t.Fatal("pending profile disable allows export")
	}
	enabled.SetChecked(true)

	// Explain the actual unsaved combination, without installing either mode.
	codex.SetChecked(true)
	var chatgpt *widget.Check
	var explain *widget.Button
	walkFlow(w.Content(), func(o fyne.CanvasObject) {
		if v, ok := o.(*widget.Check); ok && v.Text == "ChatGPT Plugin" {
			chatgpt = v
		}
		if v, ok := o.(*widget.Button); ok && v.Text == tr("How to connect") {
			explain = v
		}
	})
	if chatgpt == nil || explain == nil {
		t.Fatal("missing contextual help")
	}
	chatgpt.SetChecked(true)
	if codex.Checked {
		t.Fatal("direct entry and plugin both selected")
	}
	codex.SetChecked(true)
	if chatgpt.Checked {
		t.Fatal("plugin still selected after choosing direct setup")
	}
	chatgpt.SetChecked(true)
	captureFlow(t, w, "selected-modes")
	var pending *indicatorAction
	walkFlow(w.Content(), func(obj fyne.CanvasObject) {
		if action, ok := obj.(*indicatorAction); ok && action.Visible() && action.indicator.label.Text == systemGuidance().activityText("Pending") {
			pending = action
		}
	})
	if pending == nil || pending.hint.text == nil || !strings.Contains(pending.hint.text(), tr("Save & Apply")) {
		t.Fatal("pending option missing apply instructions")
	}
	test.Tap(pending)
	if len(w.Canvas().Overlays().List()) != 0 {
		t.Fatal("pending setup should use inline guidance")
	}
	var hovered *hintCheck
	walkFlow(w.Content(), func(o fyne.CanvasObject) {
		if v, ok := o.(*hintCheck); ok && v.Text == "ChatGPT Plugin" {
			hovered = v
		}
	})
	if hovered == nil {
		t.Fatal("missing hover target")
	}
	hovered.hint.show(hovered)
	if hovered.hint.popup == nil || len(w.Canvas().Overlays().List()) != 0 {
		t.Fatal("hover hint missing or intercepting input")
	}
	captureFlow(t, w, "hover-hint")
	position := a.Driver().AbsolutePositionForObject(hovered)
	test.TapCanvas(w.Canvas(), position.Add(fyne.NewPos(10, hovered.Size().Height/2)))
	if hovered.Checked {
		t.Fatal("click did not toggle while hint was visible")
	}
	hovered.SetChecked(true)
	hovered.MouseOut()
	if hovered.hint.popup != nil {
		t.Fatal("hover hint remained after mouse exit")
	}
	if !hovered.Checked {
		t.Fatal("hover changed client selection")
	}
	// Edit reveals the saved form only on demand. Cancel must clear the
	// visible values and leave the previously selected apps unchanged.
	var edit *widget.Button
	var selector *authSelector
	var secret *widget.Entry
	walkFlow(w.Content(), func(o fyne.CanvasObject) {
		switch b := o.(type) {
		case *widget.Button:
			if b.Text == tr("Edit credentials") {
				edit = b
			}
		case *authSelector:
			selector = b
		case *widget.Entry:
			if b.Password {
				secret = b
			}
		}
	})
	if edit == nil || selector == nil || selector.Visible() || secret == nil {
		t.Fatal("unexpected saved profile layout")
	}
	s.Vault = editVault{}
	test.Tap(edit)
	select {
	case <-a.driver.done:
	case <-time.After(5 * time.Second):
		t.Fatal("edit timeout")
	}
	w.Resize(fyne.NewSize(960, 740))
	captureFlow(t, w, "compact-edit")
	assertFeedbackLayout(t, w, false)
	w.Resize(fyne.NewSize(1020, 850))
	assertFeedbackLayout(t, w, true)
	w.Resize(fyne.NewSize(960, 740))
	assertFeedbackLayout(t, w, false)
	if !selector.Visible() || secret.Text != "test-only" || edit.Text != tr("Cancel edit") {
		t.Fatal("edit did not restore credentials")
	}
	test.Tap(edit)
	assertFeedbackLayout(t, w, true)
	if selector.Visible() || secret.Text != "" || edit.Text != tr("Edit credentials") || !chatgpt.Checked {
		t.Fatal("cancel did not reset credential fields")
	}
	s.Vault = nil
	// Changing a saved endpoint must allow entering new credentials without a vault read.
	var endpoint *widget.Entry
	walkFlow(w.Content(), func(o fyne.CanvasObject) {
		if v, ok := o.(*widget.Entry); ok && v.Text == c.URL {
			endpoint = v
		}
	})
	if endpoint == nil {
		t.Fatal("missing endpoint")
	}
	endpoint.SetText("https://new.example.invalid/mcp")
	// All authentication forms must fit the supported laptop window size.
	var auth *authSelector
	walkFlow(w.Content(), func(o fyne.CanvasObject) {
		if v, ok := o.(*authSelector); ok {
			auth = v
		}
	})
	if auth == nil || !auth.Visible() {
		t.Fatal("missing authorization selector")
	}
	w.Resize(fyne.NewSize(960, 740))
	for _, method := range []string{"Bearer token", "API key", "Login & password"} {
		auth.SetSelected(method)
		assertCompactFits(t, w)
	}
	test.Tap(explain)
	if len(w.Canvas().Overlays().List()) == 0 {
		t.Fatal("selection explanation did not open")
	}
	captureFlow(t, w, "selection-explained")

}

func captureFlow(t *testing.T, w fyne.Window, name string) {
	t.Helper()
	root := os.Getenv("MCP_CONNECT_UI_CAPTURE")
	if root == "" {
		return
	}
	path := filepath.Join(root, name+".png")
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	// A test driver has no native window resize loop; explicitly refresh layout.
	w.Content().Refresh()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(f, w.Canvas().Capture())
	f.Close()
	if err != nil {
		t.Fatal(err)
	}
}

// The main Border must meet its minimum size: otherwise Fyne can hide content
// even without a scroll bar. Check real layout geometry, not only screenshots.
func assertCompactFits(t *testing.T, w fyne.Window) {
	t.Helper()
	w.Content().Refresh()
	found := false
	walkFlow(w.Content(), func(o fyne.CanvasObject) {
		if box, ok := o.(*fyne.Container); ok {
			if _, ok := box.Layout.(*shellLayout); ok {
				found = true
				right := box.Objects[1]
				if right.MinSize().Height > right.Size().Height+1 || right.MinSize().Width > right.Size().Width+1 {
					if child, ok := right.(*fyne.Container); ok {
						for _, part := range child.Objects {
							t.Logf("main child %T min %v size %v", part, part.MinSize(), part.Size())
						}
					}
					t.Errorf("overview minimum %v exceeds allocated %v", right.MinSize(), right.Size())
				}
				walkFlow(right, func(child fyne.CanvasObject) {
					if b, ok := child.(*widget.Button); ok && (b.Text == tr("Save & Apply") || b.Text == tr("Test Server") || b.Text == tr("Disconnect") || b.Text == tr("Delete")) {
						p := fyne.CurrentApp().Driver().AbsolutePositionForObject(b)
						if p.Y < 0 || p.Y+b.Size().Height > w.Canvas().Size().Height+1 {
							t.Errorf("%s outside visible canvas: %v %v", b.Text, p, b.Size())
						}
					}
					if scroll, ok := child.(*container.Scroll); ok && scroll.Visible() {
						t.Error("main overview unexpectedly contains a scroll area")
					}
				})
			}
		}
	})
	if !found {
		t.Fatal("missing application shell")
	}
}

func TestExistingOpenAISelectionsSurviveOpening(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	dir := t.TempDir()
	s := &core.Store{Dir: dir}
	c := core.Connection{ID: core.NewID(), Name: "Existing profile", URL: "https://example.invalid/mcp", Enabled: true, Codex: true, ChatGPT: true}
	if err := s.Write([]core.Connection{c}); err != nil {
		t.Fatal(err)
	}
	if err := updater.SetCheckOnLaunch(dir, false); err != nil {
		t.Fatal(err)
	}
	i := &core.Integrator{Home: dir, Executable: filepath.Join(dir, "adapter"), Find: func(string) string { return "fixture" }}
	path := filepath.Join(dir, "config.toml")
	i.Clients, _ = core.NewClientRegistry(
		core.ClientBinding{Adapter: core.NewCodexAdapter(i, path), Name: "Direct", Selected: func(c core.Connection) bool { return c.Codex }},
		core.ClientBinding{Adapter: core.NewChatGPTAdapter(i, path), Name: "Plugin", Selected: func(c core.Connection) bool { return c.ChatGPT }},
		core.ClientBinding{Adapter: core.NewClaudeAdapter(i, filepath.Join(dir, "cli.json")), Name: "CLI", Selected: func(c core.Connection) bool { return c.Claude }},
		core.ClientBinding{Adapter: core.NewClaudeDesktopAdapter(i, filepath.Join(dir, "desktop.json")), Name: "Desktop", Selected: func(c core.Connection) bool { return c.ClaudeDesktop }},
	)
	w := newWindow(a, s, i)
	defer func() { w.SetCloseIntercept(nil); w.Close() }()
	w.Resize(fyne.NewSize(960, 740))
	w.Show()
	boxes := map[string]*hintCheck{}
	walkFlow(w.Content(), func(o fyne.CanvasObject) {
		if b, ok := o.(*hintCheck); ok {
			boxes[b.Text] = b
		}
	})
	if len(boxes) != 4 || !boxes["ChatGPT & Codex"].Checked || !boxes["ChatGPT Plugin"].Checked {
		t.Fatal("legacy OpenAI choices were changed")
	}
	assertCompactFits(t, w)
	boxes["ChatGPT Plugin"].SetChecked(false)
	boxes["Claude Desktop"].SetChecked(true)
	i.Find = func(key string) string {
		if key == "claude" {
			return ""
		}
		return "fixture"
	}
	boxes["Claude Code CLI"].SetChecked(true)
	missing := false
	walkFlow(w.Content(), func(o fyne.CanvasObject) {
		if b, ok := o.(*indicatorAction); ok && b.indicator.label.Text == systemGuidance().activityText("App not found") && b.Visible() {
			missing = strings.Contains(b.hint.text(), "Claude Code")
		}
	})
	if !missing {
		t.Fatal("missing Claude CLI has no guidance")
	}
	captureFlow(t, w, "missing-cli")
	stored, err := s.Find(c.ID)
	if err != nil || !stored.Codex || !stored.ChatGPT || stored.Claude || stored.ClaudeDesktop {
		t.Fatal("unsaved edits changed profile", err)
	}
}

func assertFeedbackLayout(t *testing.T, w fyne.Window, expanded bool) {
	t.Helper()
	assertCompactFits(t, w)
	var panel *feedbackLayout
	walkFlow(w.Content(), func(obj fyne.CanvasObject) {
		if c, ok := obj.(*fyne.Container); ok {
			if l, ok := c.Layout.(*feedbackLayout); ok {
				panel = l
			}
		}
	})
	if panel == nil {
		t.Fatal("feedback missing")
	}
	if panel.heading.Visible() != expanded {
		t.Fatalf("expected expanded=%v at %v, panel=%v, body=%v", expanded, w.Canvas().Size(), panel.background.Size(), panel.body.MinSize())
	}
	bottom := panel.background.Position().Y + panel.background.Size().Height
	if panel.summary.Position().Y+panel.summary.Size().Height > bottom || panel.body.MinSize().Height > panel.background.Position().Y {
		t.Fatal("status overlaps the content or action bar")
	}
	if expanded && panel.summary.Position().Y < panel.heading.Position().Y+panel.heading.Size().Height {
		t.Fatal("title overlaps summary")
	}
	if !expanded && panel.summary.Position().X+panel.summary.Size().Width > panel.details.Position().X {
		t.Fatal("summary overlaps Details")
	}
}

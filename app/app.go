package app

import (
	"cogentcore.org/core/core"
	"cogentcore.org/core/events"
	"cogentcore.org/core/styles"
)

// App holds top-level application state and references.
type App struct {
	Body    *core.Body
	Splits  *core.Splits
	Sidebar *Sidebar
	Stage   *Stage
	Status  *core.Text

	// RootPath is the directory opened at launch.
	RootPath string
}

// New creates the full StageView application UI.
func New(rootPath string) *App {
	a := &App{RootPath: rootPath}

	a.Body = core.NewBody("StageView")
	a.Body.Styler(func(s *styles.Style) {
		s.Direction = styles.Column
		s.Grow.Set(1, 1)
	})

	// Main split: sidebar (20%) + stage (80%).
	a.Splits = core.NewSplits(a.Body).SetSplits(0.2, 0.8)

	// Left: sidebar with file tree.
	a.Sidebar = NewSidebar(a.Splits, rootPath)

	// Right: stage with parametric grid of panes.
	a.Stage = NewStage(a.Splits, 1, 2) // default: 1 row, 2 columns

	// Wire sidebar selection to open in focused pane.
	a.Sidebar.OnFileSelect(func(path string, isDir bool) {
		pane := a.Stage.FocusedPane()
		if pane == nil && len(a.Stage.Panes) > 0 {
			pane = a.Stage.Panes[0]
		}
		if pane == nil {
			return
		}
		if isDir {
			pane.OpenDir(path)
		} else {
			pane.OpenFile(path)
		}
	})

	// Status bar at the bottom.
	a.Status = core.NewText(a.Body)
	a.Status.SetText("StageView — " + rootPath)
	a.Status.Styler(func(s *styles.Style) {
		s.Grow.Set(1, 0)
	})

	// Keyboard shortcuts for grid layout changes.
	a.Body.OnKeyChord(func(e events.Event) {
		kc := e.KeyChord()
		switch kc {
		case "Control+=":
			a.Stage.AddColumn()
			a.Status.SetText("Grid: " + a.Stage.GridInfo())
			a.Status.Update()
		case "Control+-":
			a.Stage.RemoveColumn()
			a.Status.SetText("Grid: " + a.Stage.GridInfo())
			a.Status.Update()
		case "Control+Shift+=":
			a.Stage.AddRow()
			a.Status.SetText("Grid: " + a.Stage.GridInfo())
			a.Status.Update()
		case "Control+Shift+-":
			a.Stage.RemoveRow()
			a.Status.SetText("Grid: " + a.Stage.GridInfo())
			a.Status.Update()
		}
	})

	return a
}

// Run starts the main application window.
func (a *App) Run() {
	a.Body.RunMainWindow()
}

package app

import (
	"path/filepath"

	"cogentcore.org/core/core"
	"cogentcore.org/core/events"
	"cogentcore.org/core/filetree"
	"cogentcore.org/core/styles"
	"cogentcore.org/core/styles/units"
	"cogentcore.org/core/text/rich"
	"cogentcore.org/core/text/textcore"
	"cogentcore.org/core/tree"
)

// PaneMode controls what a Pane displays.
type PaneMode int

const (
	PaneDirList     PaneMode = iota // directory listing via filetree
	PaneFilePreview                 // file content preview via editor
)

// Pane is a single cell in the Stage grid. It can display a directory
// listing or a file preview.
type Pane struct {
	core.Frame

	Index int
	Path  string
	Mode  PaneMode

	fileTree *filetree.Tree
	editor   *textcore.Editor
	header   *core.Text
}

func (pn *Pane) Init() {
	pn.Frame.Init()
	pn.Styler(func(s *styles.Style) {
		s.Direction = styles.Column
		s.Grow.Set(1, 1)
		s.Overflow.Set(styles.OverflowAuto)
		s.Border.Width.Set(units.Dp(1))
		s.Border.Radius.Zero()
		s.Padding.Set(units.Dp(4))
	})
}

// OpenDir sets this pane to display the given directory.
func (pn *Pane) OpenDir(path string) {
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	pn.Path = abs
	pn.Mode = PaneDirList
	pn.rebuildDirView()
}

// OpenFile sets this pane to display the given file.
func (pn *Pane) OpenFile(path string) {
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	pn.Path = abs
	pn.Mode = PaneFilePreview
	pn.rebuildFileView()
}

func (pn *Pane) rebuildDirView() {
	pn.DeleteChildren()
	pn.fileTree = nil
	pn.editor = nil

	// Header showing current path.
	pn.header = core.NewText(pn)
	pn.header.SetText(filepath.Base(pn.Path))
	pn.header.Styler(func(s *styles.Style) {
		s.Font.Weight = rich.Bold
		s.Padding.Set(units.Dp(2))
	})

	// File tree.
	fr := core.NewFrame(pn)
	fr.Styler(func(s *styles.Style) {
		s.Direction = styles.Column
		s.Grow.Set(1, 1)
		s.Overflow.Set(styles.OverflowAuto)
	})
	pn.fileTree = filetree.NewTree(fr)
	pn.fileTree.OpenPath(pn.Path)

	// Wire double-click on files to open preview.
	pn.fileTree.OnSelect(func(e events.Event) {
		sn := pn.fileTree.SelectedNodes
		if len(sn) == 0 {
			return
		}
		if fn, ok := sn[0].(*filetree.Node); ok {
			if !fn.IsDir() {
				pn.OpenFile(string(fn.Filepath))
			}
		}
	})

	pn.Update()
}

func (pn *Pane) rebuildFileView() {
	pn.DeleteChildren()
	pn.fileTree = nil
	pn.editor = nil

	// Header with filename + back button.
	hdr := core.NewFrame(pn)
	hdr.Styler(func(s *styles.Style) {
		s.Direction = styles.Row
		s.Grow.Set(1, 0)
	})

	backBtn := core.NewButton(hdr)
	backBtn.SetText("Back")
	backBtn.OnClick(func(e events.Event) {
		dir := filepath.Dir(pn.Path)
		pn.OpenDir(dir)
	})

	pn.header = core.NewText(hdr)
	pn.header.SetText(filepath.Base(pn.Path))
	pn.header.Styler(func(s *styles.Style) {
		s.Font.Weight = rich.Bold
		s.Padding.Set(units.Dp(2))
	})

	// Editor.
	pn.editor = textcore.NewEditor(pn)
	pn.editor.Styler(func(s *styles.Style) {
		s.Grow.Set(1, 1)
	})
	pn.editor.Lines.Open(pn.Path)

	pn.Update()
}

// NewPane creates a Pane as a child of parent.
func NewPane(parent tree.Node) *Pane {
	return tree.New[Pane](parent)
}

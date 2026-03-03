package app

import (
	"cogentcore.org/core/core"
	"cogentcore.org/core/events"
	"cogentcore.org/core/filetree"
	"cogentcore.org/core/styles"
	"cogentcore.org/core/tree"
)

// Sidebar provides a file tree for navigating the root directory.
// Selecting a file or directory sends it to the active pane.
type Sidebar struct {
	core.Frame

	RootPath string
	fileTree *filetree.Tree

	onSelect func(path string, isDir bool)
}

// NewSidebar creates a Sidebar as a child of parent rooted at the given path.
func NewSidebar(parent tree.Node, rootPath string) *Sidebar {
	sb := tree.New[Sidebar](parent)
	sb.RootPath = rootPath
	return sb
}

func (sb *Sidebar) Init() {
	sb.Frame.Init()
	sb.Styler(func(s *styles.Style) {
		s.Direction = styles.Column
		s.Grow.Set(1, 1)
		s.Overflow.Set(styles.OverflowAuto)
	})
	sb.Maker(func(p *tree.Plan) {
		tree.AddAt(p, "file-tree", func(w *filetree.Tree) {
			sb.fileTree = w
			if sb.RootPath != "" {
				w.OpenPath(sb.RootPath)
			}
			w.OnSelect(func(e events.Event) {
				sn := w.SelectedNodes
				if len(sn) == 0 {
					return
				}
				if fn, ok := sn[0].(*filetree.Node); ok {
					if sb.onSelect != nil {
						sb.onSelect(string(fn.Filepath), fn.IsDir())
					}
				}
			})
		})
	})
}

// OnFileSelect registers a callback for when a file or directory is selected.
func (sb *Sidebar) OnFileSelect(fn func(path string, isDir bool)) {
	sb.onSelect = fn
}

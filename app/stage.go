package app

import (
	"fmt"
	"strconv"

	"cogentcore.org/core/core"
	"cogentcore.org/core/events"
	"cogentcore.org/core/styles"
	"cogentcore.org/core/tree"
)

// Stage is the parametric grid layout that holds Pane widgets.
// It uses CSS Grid (via Cogent Core's styles.Grid) with configurable
// rows and columns. Panes fill the grid left-to-right, top-to-bottom.
type Stage struct {
	core.Frame

	Rows  int
	Cols  int
	Panes []*Pane

	focusedIdx int // index of currently focused pane
}

// NewStage creates a Stage as a child of parent with the given grid dimensions.
func NewStage(parent tree.Node, rows, cols int) *Stage {
	s := tree.New[Stage](parent)
	s.Rows = rows
	s.Cols = cols
	return s
}

func (s *Stage) Init() {
	s.Frame.Init()
	s.Styler(func(st *styles.Style) {
		st.Display = styles.Grid
		st.Columns = s.Cols
		st.Grow.Set(1, 1)
	})
	s.Maker(func(p *tree.Plan) {
		total := s.Rows * s.Cols
		s.Panes = make([]*Pane, 0, total)
		for i := range total {
			idx := i // capture for closures
			name := fmt.Sprintf("pane-%d", idx)
			tree.AddAt(p, name, func(w *Pane) {
				w.Index = idx
				w.OnFocus(func(e events.Event) {
					s.focusedIdx = idx
				})
				s.Panes = append(s.Panes, w)
			})
		}
	})
}

// FocusedPane returns the currently focused pane, or nil.
func (s *Stage) FocusedPane() *Pane {
	if s.focusedIdx >= 0 && s.focusedIdx < len(s.Panes) {
		return s.Panes[s.focusedIdx]
	}
	return nil
}

// SetGrid changes the grid dimensions and rebuilds panes.
func (s *Stage) SetGrid(rows, cols int) {
	if rows < 1 {
		rows = 1
	}
	if cols < 1 {
		cols = 1
	}
	s.Rows = rows
	s.Cols = cols
	s.Update()
}

// AddColumn adds one column to the grid.
func (s *Stage) AddColumn() {
	s.SetGrid(s.Rows, s.Cols+1)
}

// RemoveColumn removes one column (minimum 1).
func (s *Stage) RemoveColumn() {
	s.SetGrid(s.Rows, s.Cols-1)
}

// AddRow adds one row to the grid.
func (s *Stage) AddRow() {
	s.SetGrid(s.Rows+1, s.Cols)
}

// RemoveRow removes one row (minimum 1).
func (s *Stage) RemoveRow() {
	s.SetGrid(s.Rows-1, s.Cols)
}

// GridInfo returns a human-readable string of the current grid dimensions.
func (s *Stage) GridInfo() string {
	return strconv.Itoa(s.Rows) + "x" + strconv.Itoa(s.Cols)
}

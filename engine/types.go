package engine

import (
	"io/fs"
	"time"
)

// FileEntry represents a single file or directory in the scanned tree.
type FileEntry struct {
	Name    string
	Path    string // absolute path
	Size    int64
	Mode    fs.FileMode
	ModTime time.Time
	IsDir   bool
}

// DirEntry represents a directory and its immediate children.
type DirEntry struct {
	FileEntry
	Children []FileEntry
}

// ScanResult holds the complete scan of a root path.
type ScanResult struct {
	Root     string
	Tree     DirEntry
	NumFiles int
	NumDirs  int
}

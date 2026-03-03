package engine

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ScanDir reads a directory and returns its immediate children sorted
// with directories first, then files, both alphabetical.
func ScanDir(path string) (DirEntry, error) {
	info, err := os.Stat(path)
	if err != nil {
		return DirEntry{}, err
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return DirEntry{}, err
	}

	dir := DirEntry{
		FileEntry: FileEntry{
			Name:    info.Name(),
			Path:    abs,
			Size:    info.Size(),
			Mode:    info.Mode(),
			ModTime: info.ModTime(),
			IsDir:   true,
		},
	}

	entries, err := os.ReadDir(abs)
	if err != nil {
		return dir, err
	}

	for _, e := range entries {
		// Skip hidden files/dirs.
		if strings.HasPrefix(e.Name(), ".") {
			continue
		}
		fi, err := e.Info()
		if err != nil {
			continue
		}
		dir.Children = append(dir.Children, FileEntry{
			Name:    fi.Name(),
			Path:    filepath.Join(abs, fi.Name()),
			Size:    fi.Size(),
			Mode:    fi.Mode(),
			ModTime: fi.ModTime(),
			IsDir:   fi.IsDir(),
		})
	}

	// Sort: dirs first, then alphabetical.
	sort.Slice(dir.Children, func(i, j int) bool {
		if dir.Children[i].IsDir != dir.Children[j].IsDir {
			return dir.Children[i].IsDir
		}
		return strings.ToLower(dir.Children[i].Name) < strings.ToLower(dir.Children[j].Name)
	})

	return dir, nil
}

// ScanTree recursively scans a directory up to maxDepth levels.
// Returns a ScanResult with file/dir counts.
func ScanTree(path string, maxDepth int) (ScanResult, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return ScanResult{}, err
	}

	result := ScanResult{Root: abs}
	result.Tree, err = scanRecursive(abs, 0, maxDepth, &result)
	if err != nil {
		return result, err
	}
	return result, nil
}

func scanRecursive(path string, depth, maxDepth int, result *ScanResult) (DirEntry, error) {
	dir, err := ScanDir(path)
	if err != nil {
		return dir, err
	}
	result.NumDirs++

	if depth >= maxDepth {
		return dir, nil
	}

	for _, child := range dir.Children {
		if child.IsDir {
			// We don't embed sub-DirEntries into the flat Children list;
			// the filetree widget handles recursive display.
			result.NumDirs++
		} else {
			result.NumFiles++
		}
	}

	return dir, nil
}

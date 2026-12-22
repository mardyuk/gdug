package fsys

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

type Node struct {
	Name     string
	Size     int64
	IsDir    bool
	Parent   *Node
	Children []*Node
}

func Scan(path string, sizer Sizer) (*Node, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	root := newNode(path, info, sizer.Size(path, info), nil)
	if root.IsDir {
		if err := scanDir(root, path, sizer); err != nil {
			return nil, err
		}
	}
	return root, nil
}

func (n *Node) Path() string {
	if n.Parent == nil {
		return n.Name
	}
	return filepath.Join(n.Parent.Path(), n.Name)
}

func scanDir(dir *Node, path string, sizer Sizer) error {
	entries, err := os.ReadDir(path)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}
		childPath := filepath.Join(path, entry.Name())
		child := newNode(entry.Name(), info, sizer.Size(childPath, info), dir)
		if child.IsDir {
			_ = scanDir(child, childPath, sizer)
		}
		dir.Size += child.Size
		dir.Children = append(dir.Children, child)
	}
	sort.Slice(dir.Children, func(i, j int) bool {
		a, b := dir.Children[i], dir.Children[j]
		if a.Size != b.Size {
			return a.Size > b.Size
		}
		return a.Name < b.Name
	})
	return nil
}

func newNode(name string, info fs.FileInfo, size int64, parent *Node) *Node {
	return &Node{
		Name:   name,
		Size:   size,
		IsDir:  info.IsDir(),
		Parent: parent,
	}
}

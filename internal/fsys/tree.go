package fsys

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"sync"
)

type Node struct {
	Name     string
	Size     int64
	IsDir    bool
	Parent   *Node
	Children []*Node
}

type scanner struct {
	sizer   Sizer
	slots   chan struct{}
	virtual map[string]bool
}

func Scan(path string, sizer Sizer) (*Node, error) {
	realPath, err := filepath.EvalSymlinks(path)
	if err != nil {
		return nil, err
	}
	s := scanner{
		sizer:   sizer,
		slots:   make(chan struct{}, 2*runtime.NumCPU()),
		virtual: virtualMounts(),
	}
	return s.scan(realPath)
}

func (s scanner) scan(path string) (*Node, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	root := newNode(path, info, s.sizer.Size(path, info), nil)
	if root.IsDir {
		if err := s.scanDir(root, path); err != nil {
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

func (s scanner) scanDir(dir *Node, path string) error {
	entries, err := os.ReadDir(path)
	if err != nil {
		return err
	}
	var wg sync.WaitGroup
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}
		childPath := filepath.Join(path, entry.Name())
		child := newNode(entry.Name(), info, s.sizer.Size(childPath, info), dir)
		dir.Children = append(dir.Children, child)
		if !child.IsDir || s.virtual[childPath] {
			continue
		}
		select {
		case s.slots <- struct{}{}:
			wg.Go(func() {
				defer func() { <-s.slots }()
				_ = s.scanDir(child, childPath)
			})
		default:
			_ = s.scanDir(child, childPath)
		}
	}
	wg.Wait()

	for _, child := range dir.Children {
		dir.Size += child.Size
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

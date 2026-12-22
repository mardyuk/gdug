package fsys

import (
	"io/fs"
	"sync"
	"syscall"
)

type Sizer interface {
	Size(path string, info fs.FileInfo) int64
}

type DiskBlocks struct {
	next Sizer
}

func NewDiskBlocks(next Sizer) DiskBlocks {
	return DiskBlocks{next: next}
}

func (d DiskBlocks) Size(path string, info fs.FileInfo) int64 {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return d.next.Size(path, info)
	}
	return stat.Blocks * 512
}

type FileLength struct{}

func (FileLength) Size(_ string, info fs.FileInfo) int64 {
	return info.Size()
}

type inode struct {
	device uint64
	number uint64
}

type HardlinkOnce struct {
	inner Sizer
	mu    sync.Mutex
	seen  map[inode]bool
}

func NewHardlinkOnce(inner Sizer) *HardlinkOnce {
	return &HardlinkOnce{inner: inner, seen: make(map[inode]bool)}
}

func (h *HardlinkOnce) Size(path string, info fs.FileInfo) int64 {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || info.IsDir() || stat.Nlink < 2 {
		return h.inner.Size(path, info)
	}
	id := inode{device: stat.Dev, number: stat.Ino}
	if !h.markSeen(id) {
		return 0
	}
	return h.inner.Size(path, info)
}

func (h *HardlinkOnce) markSeen(id inode) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.seen[id] {
		return false
	}
	h.seen[id] = true
	return true
}

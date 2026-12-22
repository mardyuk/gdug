package fsys

import (
	"io/fs"
	"os"
	"slices"
	"sync"
	"syscall"
	"unsafe"
)

const (
	blockSize = 4096

	fiemapRequest = 0xC020660B
	fiemapBatch   = 128

	extentLast   = 0x1
	extentShared = 0x2000
)

type extent struct {
	logical  uint64
	physical uint64
	length   uint64
	_        [2]uint64
	flags    uint32
	_        [3]uint32
}

type fiemap struct {
	start    uint64
	length   uint64
	flags    uint32
	mapped   uint32
	capacity uint32
	_        uint32
	extents  [fiemapBatch]extent
}

func (e extent) has(flag uint32) bool {
	return e.flags&flag != 0
}

func readExtents(path string) ([]extent, error) {
	file, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var extents []extent
	var start uint64
	for {
		request := fiemap{start: start, length: ^uint64(0) - start, capacity: fiemapBatch}
		_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, file.Fd(), fiemapRequest, uintptr(unsafe.Pointer(&request)))
		if errno != 0 {
			return nil, errno
		}
		if request.mapped == 0 {
			return extents, nil
		}
		extents = append(extents, request.extents[:request.mapped]...)
		last := extents[len(extents)-1]
		if last.has(extentLast) {
			return extents, nil
		}
		start = last.logical + last.length
	}
}

type SharedExtents struct {
	next    Sizer
	mu      sync.Mutex
	counted map[uint64]uint64
}

func NewSharedExtents(next Sizer) *SharedExtents {
	return &SharedExtents{next: next, counted: make(map[uint64]uint64)}
}

func (s *SharedExtents) Size(path string, info fs.FileInfo) int64 {
	if !info.Mode().IsRegular() || info.Size() == 0 {
		return s.next.Size(path, info)
	}
	extents, err := readExtents(path)
	isShared := func(e extent) bool { return e.has(extentShared) }
	if err != nil || !slices.ContainsFunc(extents, isShared) {
		return s.next.Size(path, info)
	}

	var size uint64
	for _, e := range extents {
		if e.has(extentShared) {
			size += s.countNew(e)
		} else {
			size += e.length
		}
	}
	return int64(size)
}

func (s *SharedExtents) countNew(e extent) uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()

	var added uint64
	first := e.physical / blockSize
	for block := first; block < first+e.length/blockSize; block++ {
		word, bit := block/64, uint64(1)<<(block%64)
		if s.counted[word]&bit == 0 {
			s.counted[word] |= bit
			added += blockSize
		}
	}
	return added
}

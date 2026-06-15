package main

const INIT_BYTES = 1 * 1024 * 1024 // 1mb

type MemBlock struct {
	// Where it starts in the byte slice
	Offset int
	// how big this block is
	Size int
	// is this block available
	Free bool
	// Next block in the list
	Next *MemBlock
	// Previous block in the list
	Prev *MemBlock
}

type SAllocator struct {
	arena []byte
	head  *MemBlock
}

func InitAllocator(number_of_bytes uint32) *SAllocator {
	sa := &SAllocator{
		arena: make([]byte, number_of_bytes),
		head: &MemBlock{
			Offset: 0,
			Size:   0,
			Free:   true,
			Next:   nil,
			Prev:   nil,
		},
	}
	sa.buildFreeList()
	return sa
}

func (s *SAllocator) buildFreeList() {

}

func (s *SAllocator) Alloc() {

}

func (s *SAllocator) DeAlloc() {

}

func (s *SAllocator) TearDown() {

}

func main() {
}

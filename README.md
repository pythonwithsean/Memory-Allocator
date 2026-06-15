# SAllocator

A simple free-list memory allocator in Go.

Uses a fixed byte arena and a doubly-linked list of `MemBlock` nodes. Supports variable-size allocations (first-fit), splitting, coalescing, and full teardown.

## Usage

```go
package main

import "fmt"

func main() {
    // Init
    sa := InitAllocator(1024)

    // Alloc
    offset, err := sa.Alloc(100)
    if err != nil {
        // not enough space or zero-size
    }
    fmt.Printf("allocated at offset %d\n", offset)

    // Dealloc
    err = sa.DeAlloc(uint(offset))
    if err != nil {
        // offset not found
    }

    // Reset
    sa.TearDown()
}
```

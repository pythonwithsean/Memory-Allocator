# Memory Allocator Learning Notes

## 1. Fixed-size blocks (SLAB / pool allocator)

What the quote describes:

split into 16/32/64 byte chunks

That is:

a memory pool (slab allocator)

- very simple
- fast
- good for learning
- not a general allocator

## 2. Free-list + splitting allocator (what you're actually building)

What you originally wanted:

one big memory region
-> split dynamically based on request size

This is:

a real free-list allocator

- variable sizes
- splits blocks
- merges blocks
- used in real systems concepts

## Summary

Building a free list allocator, splitting allocator to allow for variable size allocations. The fixed one is good for memory pools.

## 3. Go testing

- `t.Errorf` marks test as failed but continues execution
- `t.Fatal` marks test as failed and immediately stops (calls `runtime.Goexit()`)

## 4. Deallocation strategy

1. Walk free list, find node matching the offset
2. Set `Free = true`
3. Check next block (address + size) — if free, merge into current
4. Check prev block — if free, merge current into it
5. Merge by address adjacency, not list order

## 6. Zeroing contract (memory contents on free / alloc)

- **Not the allocator's job** to zero memory on `free` or `alloc`
- After `free`: user must not touch the memory — if they do, it's a use-after-free bug
- After `alloc`: returned bytes have **unspecified content** — caller must write before reading
- Reading uninitialized memory is the caller's bug
- This matches the `malloc` standard contract
- Zeroing on free would be O(n) overhead and defeats the purpose of a fast allocator
- If zeroed memory is needed, the caller does it explicitly or uses `calloc`

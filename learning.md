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

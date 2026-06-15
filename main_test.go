package main

import (
	"testing"
)

func TestInitAllocator(t *testing.T) {
	sp := InitAllocator(1024)
	if sp.head == nil {
		t.Fatal("head should not be nil")
	}
	if sp.head.Free != true {
		t.Errorf("expected head.Free to be true, got %v", sp.head.Free)
	}
	if sp.head.Size != 1024 {
		t.Errorf("expected head.Size to be 1024, got %v", sp.head.Size)
	}
	if sp.head.Offset != 0 {
		t.Errorf("expected head.Offset to be 0, got %v", sp.head.Offset)
	}
	if sp.head.Next != nil {
		t.Errorf("expected head.Next to be nil, got %v", sp.head.Next)
	}
}

func TestAllocExactFit(t *testing.T) {
	sp := InitAllocator(100)
	offset, err := sp.Alloc(100)
	if err != nil {
		t.Fatalf("Alloc(100) returned error: %v", err)
	}
	if offset != 0 {
		t.Errorf("expected offset 0, got %v", offset)
	}
	if sp.head.Free != false {
		t.Errorf("expected head.Free to be false after alloc, got %v", sp.head.Free)
	}
	if sp.head.Size != 100 {
		t.Errorf("expected head.Size to be 100, got %v", sp.head.Size)
	}
	if sp.head.Next != nil {
		t.Errorf("expected no split, head.Next should be nil, got %v", sp.head.Next)
	}
}

func TestAllocSplit(t *testing.T) {
	sp := InitAllocator(1024)
	offset, err := sp.Alloc(24)
	if err != nil {
		t.Fatalf("Alloc(24) returned error: %v", err)
	}
	if offset != 0 {
		t.Errorf("expected offset 0, got %v", offset)
	}

	first := sp.head
	if first.Free != false {
		t.Errorf("expected first block Free=false, got %v", first.Free)
	}
	if first.Size != 24 {
		t.Errorf("expected first block Size=24, got %v", first.Size)
	}

	second := first.Next
	if second == nil {
		t.Fatal("expected a second block after split, got nil")
	}
	if second.Free != true {
		t.Errorf("expected second block Free=true, got %v", second.Free)
	}
	if second.Size != 1000 {
		t.Errorf("expected second block Size=1000, got %v", second.Size)
	}
	if second.Offset != 24 {
		t.Errorf("expected second block Offset=24, got %v", second.Offset)
	}
	if second.Prev != first {
		t.Errorf("expected second.Prev to point to first block")
	}
}

func TestAllocTooLarge(t *testing.T) {
	sp := InitAllocator(100)
	_, err := sp.Alloc(200)
	if err == nil {
		t.Error("expected error for oversized alloc, got nil")
	}
}

func TestAllocZeroSize(t *testing.T) {
	sp := InitAllocator(100)
	_, err := sp.Alloc(0)
	if err == nil {
		t.Error("expected error for zero-size alloc, got nil")
	}
}

func TestDeAllocSimpleFree(t *testing.T) {
	sp := InitAllocator(100)
	offset, err := sp.Alloc(100)
	if err != nil {
		t.Fatalf("Alloc(100) failed: %v", err)
	}
	if offset != 0 {
		t.Fatalf("expected offset 0, got %d", offset)
	}

	err = sp.DeAlloc(0)
	if err != nil {
		t.Fatalf("DeAlloc(0) failed: %v", err)
	}
	if sp.head.Free != true {
		t.Errorf("expected head.Free to be true after dealloc, got %v", sp.head.Free)
	}
	if sp.head.Size != 100 {
		t.Errorf("expected head.Size to be 100, got %v", sp.head.Size)
	}
	if sp.head.Next != nil {
		t.Errorf("expected head.Next to be nil, got %v", sp.head.Next)
	}
}

func TestDeAllocMergeNext(t *testing.T) {
	sp := InitAllocator(200)
	offset, err := sp.Alloc(80)
	if err != nil {
		t.Fatalf("Alloc(80) failed: %v", err)
	}
	if offset != 0 {
		t.Fatalf("expected offset 0, got %d", offset)
	}

	// List: A(used,0,80) <-> B(free,80,120)
	err = sp.DeAlloc(0)
	if err != nil {
		t.Fatalf("DeAlloc(0) failed: %v", err)
	}

	// Should merge A and B into one free block
	if sp.head.Free != true {
		t.Errorf("expected head.Free to be true, got %v", sp.head.Free)
	}
	if sp.head.Size != 200 {
		t.Errorf("expected head.Size to be 200, got %v", sp.head.Size)
	}
	if sp.head.Next != nil {
		t.Errorf("expected head.Next to be nil after merge, got %v", sp.head.Next)
	}
}

func TestDeAllocMergePrev(t *testing.T) {
	sp := InitAllocator(200)

	_, err := sp.Alloc(30)
	if err != nil {
		t.Fatalf("Alloc(30) failed: %v", err)
	}
	// Dealloc to reset
	sp.DeAlloc(0)

	// Alloc 30 → A(used,0,30), B(free,30,170)
	_, err = sp.Alloc(30)
	if err != nil {
		t.Fatalf("Alloc(30) failed: %v", err)
	}

	// Alloc 40 → A(used,0,30), C(used,30,40), D(free,70,130)
	_, err = sp.Alloc(40)
	if err != nil {
		t.Fatalf("Alloc(40) failed: %v", err)
	}

	// Free A → A(free,0,30), prev nil, next C used → no merge
	err = sp.DeAlloc(0)
	if err != nil {
		t.Fatalf("DeAlloc(0) failed: %v", err)
	}
	if sp.head.Free != true {
		t.Errorf("expected head.Free to be true, got %v", sp.head.Free)
	}
	if sp.head.Size != 30 {
		t.Errorf("expected head.Size to be 30, got %v", sp.head.Size)
	}

	// Use D so C's next is used (no forward merge)
	// List: A(free,0,30) <-> C(used,30,40) <-> D(free,70,130)
	_, err = sp.Alloc(130)
	if err != nil {
		t.Fatalf("Alloc(130) failed: %v", err)
	}
	// List: A(free,0,30) <-> C(used,30,40) <-> D(used,70,130)

	// Free C → prev A is free → backward merge
	err = sp.DeAlloc(30)
	if err != nil {
		t.Fatalf("DeAlloc(30) failed: %v", err)
	}

	if sp.head.Free != true {
		t.Errorf("expected head.Free to be true, got %v", sp.head.Free)
	}
	if sp.head.Size != 70 {
		t.Errorf("expected head.Size to be 70, got %v", sp.head.Size)
	}
	if sp.head.Offset != 0 {
		t.Errorf("expected head.Offset to be 0, got %v", sp.head.Offset)
	}
	if sp.head.Next == nil {
		t.Fatal("expected head.Next to point to D, got nil")
	}
	if sp.head.Next.Offset != 70 {
		t.Errorf("expected D.Offset to be 70, got %v", sp.head.Next.Offset)
	}
	if sp.head.Next.Free != false {
		t.Errorf("expected D.Free to be false, got %v", sp.head.Next.Free)
	}
	if sp.head.Next.Size != 130 {
		t.Errorf("expected D.Size to be 130, got %v", sp.head.Next.Size)
	}
}

func TestDeAllocMergeBoth(t *testing.T) {
	sp := InitAllocator(200)

	_, err := sp.Alloc(50)
	if err != nil {
		t.Fatalf("Alloc(50) failed: %v", err)
	}
	sp.DeAlloc(0)

	_, err = sp.Alloc(30)
	if err != nil {
		t.Fatalf("Alloc(30) failed: %v", err)
	}
	_, err = sp.Alloc(50)
	if err != nil {
		t.Fatalf("Alloc(50) failed: %v", err)
	}

	// List: A(used,0,30) <-> C(used,30,50) <-> D(free,80,120)
	// Free A → A(free,0,30), no merge (C is used)
	sp.DeAlloc(0)

	// Free C → prev A free (backward), next D free (forward) → merge all three
	err = sp.DeAlloc(30)
	if err != nil {
		t.Fatalf("DeAlloc(30) failed: %v", err)
	}

	if sp.head.Free != true {
		t.Errorf("expected head.Free to be true, got %v", sp.head.Free)
	}
	if sp.head.Size != 200 {
		t.Errorf("expected head.Size to be 200, got %v", sp.head.Size)
	}
	if sp.head.Next != nil {
		t.Errorf("expected head.Next to be nil, got %v", sp.head.Next)
	}
}

func TestDeAllocNotFound(t *testing.T) {
	sp := InitAllocator(100)
	err := sp.DeAlloc(999)
	if err == nil {
		t.Error("expected error for unknown offset, got nil")
	}
}

func TestDeAllocChainMerge(t *testing.T) {
	sp := InitAllocator(300)

	_, err := sp.Alloc(50)
	if err != nil {
		t.Fatalf("Alloc(50) failed: %v", err)
	}
	sp.DeAlloc(0)

	_, err = sp.Alloc(20)
	if err != nil {
		t.Fatalf("Alloc(20) failed: %v", err)
	}
	_, err = sp.Alloc(30)
	if err != nil {
		t.Fatalf("Alloc(30) failed: %v", err)
	}
	_, err = sp.Alloc(40)
	if err != nil {
		t.Fatalf("Alloc(40) failed: %v", err)
	}

	// List: A(used,0,20) <-> B(used,20,30) <-> C(used,50,40) <-> D(free,90,210)

	// Free B → no merge (A used, C used)
	err = sp.DeAlloc(20)
	if err != nil {
		t.Fatalf("DeAlloc(20) failed: %v", err)
	}

	// Free C → next D free (forward merge), prev B free (backward merge)
	err = sp.DeAlloc(50)
	if err != nil {
		t.Fatalf("DeAlloc(50) failed: %v", err)
	}

	// Now we have A(used,0,20) <-> merged(free,20,250)
	if sp.head.Next == nil {
		t.Fatal("expected a free block after A")
	}
	merged := sp.head.Next
	if merged.Free != true {
		t.Errorf("expected merged block to be free, got %v", merged.Free)
	}
	if merged.Size != 280 {
		t.Errorf("expected merged block size to be 280 (30+40+210), got %v", merged.Size)
	}
}

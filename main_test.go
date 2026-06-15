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

package main

import "testing"

func TestGenerateRandomElements_SizeZero(t *testing.T) {
	got := generateRandomElements(0)
	if got == nil {
		t.Fatalf("expected non-nil slice for size=0, got nil")
	}
	if len(got) != 0 {
		t.Fatalf("expected len=0, got %d", len(got))
	}
}

func TestGenerateRandomElements_SizeNegative(t *testing.T) {
	got := generateRandomElements(-10)
	if got == nil {
		t.Fatalf("expected non-nil slice for negative size, got nil")
	}
	if len(got) != 0 {
		t.Fatalf("expected len=0, got %d", len(got))
	}
}

func TestGenerateRandomElements_SizeN(t *testing.T) {
	n := 1000
	got := generateRandomElements(n)
	if got == nil {
		t.Fatalf("expected non-nil slice, got nil")
	}
	if len(got) != n {
		t.Fatalf("expected len=%d, got %d", n, len(got))
	}

	for i, v := range got {
		if v <= 0 {
			t.Fatalf("expected positive numbers, got got[%d]=%d", i, v)
		}
	}
}

func TestMaximum_Empty(t *testing.T) {
	if got := maximum(nil); got != 0 {
		t.Fatalf("expected 0 for nil slice, got %d", got)
	}
	if got := maximum([]int{}); got != 0 {
		t.Fatalf("expected 0 for empty slice, got %d", got)
	}
}

func TestMaximum_OneElement(t *testing.T) {
	if got := maximum([]int{7}); got != 7 {
		t.Fatalf("expected 7, got %d", got)
	}
}

func TestMaximum_ManyElements(t *testing.T) {
	data := []int{1, 10, 3, 7, 10, 2}
	if got := maximum(data); got != 10 {
		t.Fatalf("expected 10, got %d", got)
	}
}

func TestMaximum_AllEqual(t *testing.T) {
	data := []int{5, 5, 5, 5}
	if got := maximum(data); got != 5 {
		t.Fatalf("expected 5, got %d", got)
	}
}

func TestMaxChunks_Empty(t *testing.T) {
	if got := maxChunks(nil); got != 0 {
		t.Fatalf("expected 0 for nil slice, got %d", got)
	}
	if got := maxChunks([]int{}); got != 0 {
		t.Fatalf("expected 0 for empty slice, got %d", got)
	}
}

func TestMaxChunks_EqualsMaximum(t *testing.T) {
	data := []int{3, 1, 9, 2, 8, 7, 6, 5, 4}
	want := maximum(data)
	got := maxChunks(data)
	if got != want {
		t.Fatalf("maxChunks=%d, want=%d", got, want)
	}
}

func TestMaxChunks_SmallSlice(t *testing.T) {

	data := []int{2, 99, 3}
	want := 99
	got := maxChunks(data)
	if got != want {
		t.Fatalf("maxChunks=%d, want=%d", got, want)
	}
}

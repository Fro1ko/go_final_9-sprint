package main

// Пишите тесты в этом файле
import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	t.Run("valid size", func(t *testing.T) {
		size := 10
		elements := generateRandomElements(size)
		if len(elements) != size {
			t.Errorf("Expected size %d, got %d", size, len(elements))
		}
	})

	t.Run("zero or negative size", func(t *testing.T) {
		for _, size := range []int{0, -1} {
			if got := generateRandomElements(size); got != nil {
				t.Errorf("generateRandomElements(%d) = %v, want nil", size, got)
			}
		}
	})

	t.Run("size 1", func(t *testing.T) {
		elements := generateRandomElements(1)
		if len(elements) != 1 {
			t.Errorf("Expected size 1, got %d", len(elements))
		}
	})
}

func TestMaximum(t *testing.T) {
	t.Run("empty slice", func(t *testing.T) {
		if got := maximum([]int{}); got != 0 {
			t.Errorf("maximum([]int{}) = %d, want 0", got)
		}
	})

	t.Run("single element", func(t *testing.T) {
		if got := maximum([]int{5}); got != 5 {
			t.Errorf("maximum([]int{5}) = %d, want 5", got)
		}
	})

	t.Run("multiple elements", func(t *testing.T) {
		data := []int{1, 3, 2, 5, 4}
		if got := maximum(data); got != 5 {
			t.Errorf("maximum(%v) = %d, want 5", data, got)
		}
	})
}
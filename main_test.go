package main

// Пишите тесты в этом файле
import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name     string
		size     int
		expected bool
	} {
		{"valid size", 10, false},
		{"zero size", 0, true},
		{"negative size", -1, true},
		{"size 1", 1, false},
	}

	for _, v := range tests {
		t.Run(v.name, func(t *testing.T) {
			elements := generateRandomElements(v.size)

			if v.expected {
				assert.Nil(t, elements, "should return nil for non-positive size")
				return
			}
			assert.Len(t, elements, v.size, "slice length should match requested size")
		})
	}

}

func TestMaximum(t *testing.T) {

	tests := []struct {
		name     string
		data     []int
		expected int
	} {
		{"empty slice", []int{}, 0},
		{"single element", []int{5}, 5},
		{"multiple elements", []int{1,3,2,5,4}, 5},
	}

	for _, v := range tests {
		t.Run(v.name, func(t *testing.T) {
			got := maximum(v.data)
			assert.Equal(t, v.expected, got, "maximum(%v)", v.data)
		})
	}
}
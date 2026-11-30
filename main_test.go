package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name    string
		size    int
		wantLen int
	}{
		{name: "zero size", size: 0, wantLen: 0},
		{name: "negative size", size: -5, wantLen: 0},
		{name: "single element", size: 1, wantLen: 1},
		{name: "many elements", size: 1000, wantLen: 1000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)

			if got == nil {
				t.Fatalf("generateRandomElements(%d) returned nil, want non-nil slice", tt.size)
			}
			if len(got) != tt.wantLen {
				t.Fatalf("len(generateRandomElements(%d)) = %d, want %d", tt.size, len(got), tt.wantLen)
			}
			for i, value := range got {
				if value <= 0 {
					t.Fatalf("element %d = %d, want positive", i, value)
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{name: "nil slice", data: nil, want: 0},
		{name: "empty slice", data: []int{}, want: 0},
		{name: "single element", data: []int{42}, want: 42},
		{name: "all equal", data: []int{7, 7, 7, 7}, want: 7},
		{name: "max at start", data: []int{9, 1, 2, 3}, want: 9},
		{name: "max in middle", data: []int{1, 2, 9, 3}, want: 9},
		{name: "max at end", data: []int{1, 2, 3, 9}, want: 9},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maximum(tt.data); got != tt.want {
				t.Errorf("maximum(%v) = %d, want %d", tt.data, got, tt.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{name: "nil slice", data: nil, want: 0},
		{name: "empty slice", data: []int{}, want: 0},
		{name: "single element", data: []int{42}, want: 42},
		{name: "fewer elements than chunks", data: []int{3, 8, 1}, want: 8},
		{name: "exactly CHUNKS elements", data: []int{1, 2, 3, 4, 5, 6, 7, 8}, want: 8},
		// 11 elements: the remainder goes to the last chunk, max is in the remainder.
		{name: "max in remainder", data: []int{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 99}, want: 99},
		{name: "max in first chunk", data: []int{99, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1}, want: 99},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maxChunks(tt.data); got != tt.want {
				t.Errorf("maxChunks(%v) = %d, want %d", tt.data, got, tt.want)
			}
		})
	}
}

func TestMaxChunksMatchesMaximum(t *testing.T) {
	for _, size := range []int{1, 7, 8, 9, 15, 16, 17, 1000, 1003} {
		data := generateRandomElements(size)
		if got, want := maxChunks(data), maximum(data); got != want {
			t.Errorf("size %d: maxChunks = %d, maximum = %d", size, got, want)
		}
	}
}

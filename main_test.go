package main

import (
	"testing"
)

func TestGenerateRandomElements_NonPositiveSize(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		size int
	}{
		{"zero", 0},
		{"negative", -5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := generateRandomElements(tt.size)
			if len(got) != 0 {
				t.Fatalf("expected empty slice, got len=%d", len(got))
			}
		})
	}
}

func TestGenerateRandomElements_PositiveSize(t *testing.T) {
	t.Parallel()

	const n = 10_000
	got := generateRandomElements(n)
	if len(got) != n {
		t.Fatalf("len: want %d, got %d", n, len(got))
	}
	for i, v := range got {
		if v <= 0 {
			t.Fatalf("index %d: expected positive int, got %d", i, v)
		}
	}
}

func TestMaximum(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		data []int
		want int
	}{
		{"empty", nil, 0},
		{"empty_slice", []int{}, 0},
		{"single", []int{42}, 42},
		{"multiple", []int{1, 5, 3, 9, 2}, 9},
		{"all_equal", []int{7, 7, 7}, 7},
		{"max_first", []int{100, 1, 2}, 100},
		{"max_last", []int{1, 2, 100}, 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := maximum(tt.data); got != tt.want {
				t.Fatalf("maximum(%v) = %d, want %d", tt.data, got, tt.want)
			}
		})
	}
}

func TestMaxChunks_matchesMaximum(t *testing.T) {
	t.Parallel()

	cases := [][]int{
		nil,
		{},
		{42},
		{1, 2, 3, 4, 5},
		{9, 1, 1, 1, 1, 1, 1, 1, 1},
		make([]int, 100),
	}

	for i, data := range cases {
		if len(data) == 100 {
			for j := range data {
				data[j] = j * 7
			}
			data[73] = 1_000_000
		}
		want := maximum(data)
		got := maxChunks(data)
		if got != want {
			t.Fatalf("case %d: maxChunks = %d, maximum = %d", i, got, want)
		}
	}
}

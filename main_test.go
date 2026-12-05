package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
	}{
		{
			name: "empty slice",
			size: 0,
		},
		{
			name: "negative size",
			size: -5,
		},
		{
			name: "one element",
			size: 1,
		},
		{
			name: "multiple elements",
			size: 100,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			data := generateRandomElements(test.size)

			expectedLength := test.size
			if expectedLength < 0 {
				expectedLength = 0
			}

			if len(data) != expectedLength {
				t.Errorf(
					"expected length %d, got %d",
					expectedLength,
					len(data),
				)
			}

			for i, value := range data {
				if value <= 0 {
					t.Errorf(
						"element at index %d must be positive, got %d",
						i,
						value,
					)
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
		{
			name: "empty slice",
			data: []int{},
			want: 0,
		},
		{
			name: "nil slice",
			data: nil,
			want: 0,
		},
		{
			name: "one element",
			data: []int{42},
			want: 42,
		},
		{
			name: "multiple elements",
			data: []int{4, 12, 7, 3, 15, 2},
			want: 15,
		},
		{
			name: "negative elements",
			data: []int{-5, -12, -1, -8},
			want: -1,
		},
		{
			name: "duplicate maximum",
			data: []int{10, 25, 25, 7},
			want: 25,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := maximum(test.data)

			if got != test.want {
				t.Errorf("expected %d, got %d", test.want, got)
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
		{
			name: "empty slice",
			data: []int{},
			want: 0,
		},
		{
			name: "one element",
			data: []int{42},
			want: 42,
		},
		{
			name: "less than eight elements",
			data: []int{4, 12, 7, 3, 15},
			want: 15,
		},
		{
			name: "exactly eight elements",
			data: []int{1, 2, 3, 4, 5, 6, 7, 8},
			want: 8,
		},
		{
			name: "remainder after division",
			data: []int{1, 2, 3, 4, 5, 6, 7, 8, 100},
			want: 100,
		},
		{
			name: "negative elements",
			data: []int{-5, -12, -1, -8},
			want: -1,
		},
		{
			name: "maximum at the end",
			data: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 100},
			want: 100,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := maxChunks(test.data)

			if got != test.want {
				t.Errorf("expected %d, got %d", test.want, got)
			}
		})
	}
}

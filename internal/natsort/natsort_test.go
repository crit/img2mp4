package natsort

import (
	"sort"
	"testing"
)

func TestLess(t *testing.T) {
	tests := []struct {
		in  []string
		out []string
	}{
		{
			in:  []string{"img2.jpg", "img10.jpg", "img1.jpg"},
			out: []string{"img1.jpg", "img2.jpg", "img10.jpg"},
		},
		{
			in:  []string{"2.png", "02.png", "0002.png"},
			out: []string{"0002.png", "02.png", "2.png"},
		},
		{
			in:  []string{"A9.png", "a10.png"},
			out: []string{"A9.png", "a10.png"},
		},
	}

	for _, tt := range tests {
		input := make([]string, len(tt.in))
		copy(input, tt.in)
		sort.Slice(input, func(i, j int) bool {
			return Less(input[i], input[j])
		})

		for i := range input {
			if input[i] != tt.out[i] {
				t.Errorf("expected %v, got %v", tt.out, input)
				break
			}
		}
	}
}

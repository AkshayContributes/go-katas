package countwords

import (
	"slices"
	"testing"
)

func TestCountWordsInString(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want int
	}{
		{"formatted string", "quick brown fox jumps over me", 6},
		{"ill formatted string", "     quick   brown    fox ", 3},
		{"only whitespace", "           ", 0},
		{"only newline", "\n", 0},
		{"empty string", "", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CountWordsInString(tt.in)
			if got != tt.want {
				t.Errorf("CountWordsInString(%v) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestCountWordFrequency(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []WordCount
	}{
		{"simple string", "      quick quick brown brown brown fox jumps jumps jumps", []WordCount{{word: "brown", count: 3}, {word: "jumps", count: 3}, {word: "quick", count: 2}, {word: "fox", count: 1}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CountWordFrequency(tt.in)
			if !slices.Equal(got, tt.want) {
				t.Errorf("CountWordFrequency(%v): %v, want: %v", tt.in, got, tt.want)
			}
		})
	}
}

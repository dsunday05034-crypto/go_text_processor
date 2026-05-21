package main

import "testing"

func TestHexTodec(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"uppercase hex", "1E", "30"},
		{"lowercase hex", "ff", "255"},
		{"invalid hex pass-through", "g1", "g1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := hexTodec(tt.in); got != tt.want {
				t.Errorf("hexTodec(%q) = %q; want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestBinTodec(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"simple binary", "10", "2"},
		{"complex binary", "1010", "10"},
		{"invalid binary pass-through", "102", "102"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := binTodec(tt.in); got != tt.want {
				t.Errorf("binTodec(%q) = %q; want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestCapitalize(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"normal lowercase", "hello", "Hello"},
		{"chaotic casing", "hELLo", "Hello"},
		{"empty edge", "", ""},
		{"single letter", "a", "A"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := capitalize(tt.in); got != tt.want {
				t.Errorf("capitalize(%q) = %q; want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestApplyCommand(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"capitalize macro", "hello (cap)", "Hello"},
		{"uppercase macro", "hello (up)", "HELLO"},
		{"lowercase macro", "HELLO (low)", "hello"},
		{"hex token", "1E (hex)", "30"},
		{"bin token", "10 (bin)", "2"},
		{"multi-word lookback capping", "hello world (cap, 2)", "Hello World"},
		{"multi-word lookback upper", "go language (up, 2)", "GO LANGUAGE"},
		{"lookback exceeding slice bound", "test (up, 5)", "TEST"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := applyCommand(tt.in); got != tt.want {
				t.Errorf("applyCommand(%q) = %q; want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestCleanText(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"punctuation standard spacing", "Hello , world !", "Hello, world!"},
		{"ellipses spacing preservation", "Wait ... what ?", "Wait... what?"},
		{"tight packing formatting check", "Hello,world", "Hello, world"},
		{"quote content stripping spacing", "she said ' hello world '", "she said 'hello world'"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := cleanText(tt.in); got != tt.want {
				t.Errorf("cleanText(%q) = %q; want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestFixArticle(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"standard vowel structural shift", "a apple", "an apple"},
		{"silent h lexical evaluation", "a hour", "an hour"},
		{"standard invariant sound", "a house", "a house"},
		{"capitalized word shifting", "A elephant", "An elephant"},
		{"vowel with trailing punctuation", "a apple,", "an apple,"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := fixArticle(tt.in); got != tt.want {
				t.Errorf("fixArticle(%q) = %q; want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestProcessLines(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			"mixed macro computations",
			"Simply add 1E (hex) and 10 (bin)",
			"Simply add 30 and 2",
		},
		{
			"article parsing mixed with case macro adjustments",
			"a apple (cap)",
			"an Apple",
		},
		{
			"structural typography space fixing",
			"Hello , world !",
			"Hello, world!",
		},
		{
			"lookback scaling macro sequence running",
			"a apple (cap, 2)",
			"An Apple",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := processLines(tt.in); got != tt.want {
				t.Errorf("processLines(%q) = %q; want %q", tt.in, got, tt.want)
			}
		})
	}
}

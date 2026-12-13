package units

import "testing"

func TestParseSize(t *testing.T) {
	tests := map[string]int64{
		"0":       0,
		"512":     512,
		"4k":      4 * 1024,
		"4 KiB":   4 * 1024,
		"1.5 MiB": 3 * 512 * 1024,
		"2g":      2 * 1024 * 1024 * 1024,
		"1024b":   1024,
	}
	for input, want := range tests {
		got, err := ParseSize(input)
		if err != nil {
			t.Fatalf("ParseSize(%q): %v", input, err)
		}
		if got != want {
			t.Fatalf("ParseSize(%q) = %d, want %d", input, got, want)
		}
	}

	for _, input := range []string{"", "nope", "-1", "1.2.3k"} {
		if _, err := ParseSize(input); err == nil {
			t.Fatalf("ParseSize(%q) was accepted", input)
		}
	}
}

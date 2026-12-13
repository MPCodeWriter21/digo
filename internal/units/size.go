// Package units converts human-readable sizes to bytes.
package units

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// ParseSize converts a human size such as 4k, 1.5 MiB, or 4096 into bytes.
// Binary suffixes use powers of 1024.
func ParseSize(value string) (int64, error) {
	text := strings.ToLower(strings.TrimSpace(value))
	text = strings.ReplaceAll(text, " ", "")
	if text == "" {
		return 0, errors.New(`enter a size, for example "4 MiB"`)
	}

	units := []struct {
		suffix string
		factor float64
	}{
		{"kib", 1024},
		{"mib", 1024 * 1024},
		{"gib", 1024 * 1024 * 1024},
		{"tib", 1024 * 1024 * 1024 * 1024},
		{"kb", 1024},
		{"mb", 1024 * 1024},
		{"gb", 1024 * 1024 * 1024},
		{"tb", 1024 * 1024 * 1024 * 1024},
		{"k", 1024},
		{"m", 1024 * 1024},
		{"g", 1024 * 1024 * 1024},
		{"t", 1024 * 1024 * 1024 * 1024},
		{"b", 1},
	}

	factor := 1.0
	for _, unit := range units {
		if strings.HasSuffix(text, unit.suffix) {
			factor = unit.factor
			text = strings.TrimSuffix(text, unit.suffix)
			break
		}
	}

	number, err := strconv.ParseFloat(text, 64)
	if err != nil || math.IsNaN(number) || math.IsInf(number, 0) || number < 0 {
		return 0, fmt.Errorf("invalid size %q; use bytes or a suffix such as k, MiB, or GB", value)
	}
	bytes := number * factor
	if bytes > float64(math.MaxInt64) {
		return 0, fmt.Errorf("size %q is too large", value)
	}
	return int64(math.Round(bytes)), nil
}

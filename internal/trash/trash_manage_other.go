//go:build !linux && !darwin && !windows

package trash

import "fmt"

func trashEntries() ([]Entry, []error) {
	return nil, []error{fmt.Errorf("list trash: %w", ErrUnsupported)}
}

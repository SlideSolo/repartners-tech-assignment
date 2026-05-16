package packs

import (
	"errors"
	"fmt"
)

const (
	MaxPackSize       = 1_000_000
	MaxPackSizesCount = 100
)

type PackSize int

var (
	ErrPackSizeNotPositive = errors.New("invalid pack size")
	ErrEmptyPackSizes      = errors.New("empty pack sizes")
	ErrDuplicatePackSize   = errors.New("duplicate pack")
	ErrPackSizeTooLarge    = errors.New("pack size too large")
	ErrTooManyPackSizes    = errors.New("too many pack sizes")
)

func NewPackSize(v int) (PackSize, error) {
	if v <= 0 {
		return 0, fmt.Errorf("%w: got %d", ErrPackSizeNotPositive, v)
	}
	if v > MaxPackSize {
		return 0, fmt.Errorf("%w: got %d, max is %d", ErrPackSizeTooLarge, v, MaxPackSize)
	}
	return PackSize(v), nil
}

func ValidatePackSizes(sizes []PackSize) error {
	if len(sizes) == 0 {
		return ErrEmptyPackSizes
	}

	if len(sizes) > MaxPackSizesCount {
		return fmt.Errorf("%w: got %d, max is %d", ErrTooManyPackSizes, len(sizes), MaxPackSizesCount)
	}

	seen := make(map[PackSize]struct{}, len(sizes))
	for _, s := range sizes {
		if s <= 0 {
			return fmt.Errorf("%w: got %d", ErrPackSizeNotPositive, s)
		}
		if int(s) > MaxPackSize {
			return fmt.Errorf("%w: got %d, max is %d", ErrPackSizeTooLarge, s, MaxPackSize)
		}
		if _, ok := seen[s]; ok {
			return fmt.Errorf("%w: %d appears more than once", ErrDuplicatePackSize, s)
		}
		seen[s] = struct{}{}
	}
	return nil
}

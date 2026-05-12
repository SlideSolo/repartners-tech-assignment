package packs

import (
	"errors"
	"fmt"
)

type PackSize int

var (
	ErrPackSizeNotPositive = errors.New("invalid pack size")
	ErrEmptyPackSizes      = errors.New("empty pack sizes")
	ErrDuplicatePackSize   = errors.New("duplicate pack")
)

func NewPackSize(v int) (PackSize, error) {
	if v <= 0 {
		return 0, fmt.Errorf("%w: got %d", ErrPackSizeNotPositive, v)
	}
	return PackSize(v), nil
}

func ValidatePackSizes(sizes []PackSize) error {
	if len(sizes) == 0 {
		return ErrEmptyPackSizes
	}
	seen := make(map[PackSize]struct{}, len(sizes))
	for _, s := range sizes {
		if s <= 0 {
			return fmt.Errorf("%w: got %d", ErrPackSizeNotPositive, s)
		}
		if _, ok := seen[s]; ok {
			return fmt.Errorf("%w: %d appears more than once", ErrDuplicatePackSize, s)
		}
		seen[s] = struct{}{}
	}
	return nil
}

// Package memory provides an in memory implementation of the
// PackSizeRepository from the domain/packs package
package memory

import (
	"slices"
	"sync"

	"github.com/SlideSolo/repartners-tech-assignment/backend/internal/domain/packs"
)

type PackSizeRepository struct {
	mu    sync.RWMutex
	sizes []packs.PackSize
}

func NewPackSizeRepository(initial []packs.PackSize) (*PackSizeRepository, error) {
	if err := packs.ValidatePackSizes(initial); err != nil {
		return nil, err
	}

	return &PackSizeRepository{
		sizes: slices.Clone(initial),
	}, nil
}

func (r *PackSizeRepository) Get() []packs.PackSize {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return slices.Clone(r.sizes)
}

func (r *PackSizeRepository) Replace(sizes []packs.PackSize) error {
	if err := packs.ValidatePackSizes(sizes); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	r.sizes = slices.Clone(sizes)
	return nil
}

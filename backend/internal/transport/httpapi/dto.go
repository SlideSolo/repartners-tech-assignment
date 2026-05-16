// Package httpapi exposes the pack calculator over HTTP: handlers,
// router, middleware, and JSON DTOs
package httpapi

import (
	"sort"

	"github.com/SlideSolo/repartners-tech-assignment/backend/internal/domain/packs"
)

type packSizesDTO struct {
	Sizes []int `json:"sizes"`
}

func toPackSizesDTO(sizes []packs.PackSize) packSizesDTO {
	out := make([]int, len(sizes))
	for i, s := range sizes {
		out[i] = int(s)
	}
	sort.Ints(out)
	return packSizesDTO{Sizes: out}
}

func (d packSizesDTO) toDomain() []packs.PackSize {
	out := make([]packs.PackSize, len(d.Sizes))
	for i, s := range d.Sizes {
		out[i] = packs.PackSize(s)
	}
	return out
}

type calculateRequestDTO struct {
	Order int `json:"order"`
}

type packCountDTO struct {
	Size  int `json:"size"`
	Count int `json:"count"`
}

type calculateResponseDTO struct {
	Packs      []packCountDTO `json:"packs"`
	TotalItems int            `json:"totalItems"`
	TotalPacks int            `json:"totalPacks"`
}

func toCalculateResponseDTO(r packs.Result) calculateResponseDTO {
	out := make([]packCountDTO, 0, len(r.Packs))
	for _, p := range r.Packs {
		out = append(out, packCountDTO{Size: int(p.Size), Count: p.Count})
	}
	return calculateResponseDTO{
		Packs:      out,
		TotalItems: r.TotalItems,
		TotalPacks: r.TotalPacks,
	}
}

type errorDTO struct {
	Error string `json:"error"`
}

// Package packs contains the pack calculator domain: pack size value
// object, the DP based calculator, and the repository contract
package packs

import (
	"errors"
	"fmt"
	"slices"
)

var (
	ErrOrderNegative = errors.New("order cannot be negative")
	ErrOrderTooLarge = errors.New("order too large")
)

const MaxOrder = 1_000_000

type PackCount struct {
	Size  PackSize
	Count int
}

type Result struct {
	Packs []PackCount

	TotalItems int
	TotalPacks int
}

func Calculate(order int, sizes []PackSize) (Result, error) {
	if order < 0 {
		return Result{}, fmt.Errorf("%w: got %d", ErrOrderNegative, order)
	}

	if order > MaxOrder {
		return Result{}, fmt.Errorf("%w: got %d, max is %d", ErrOrderTooLarge, order, MaxOrder)
	}

	if err := ValidatePackSizes(sizes); err != nil {
		return Result{}, err
	}

	if order == 0 {
		return Result{}, nil
	}

	maxSize := int(slices.Max(sizes))

	const unreachable = -1

	horizon := order + maxSize

	packCount := make([]int, horizon+1) // min packs to achieve count

	parent := make([]int, horizon+1) // last added pack
	for i := range packCount {
		packCount[i] = unreachable
		parent[i] = unreachable
	}
	packCount[0] = 0

	for t := 1; t <= horizon; t++ {
		for _, s := range sizes {
			prev := t - int(s)

			if prev < 0 || packCount[prev] == unreachable {
				continue
			}
			candidate := packCount[prev] + 1
			if packCount[t] == unreachable || candidate < packCount[t] {
				packCount[t] = candidate

				parent[t] = int(s)
			}
		}
	}

	chosenT := unreachable
	for t := order; t <= horizon; t++ {
		if packCount[t] != unreachable {
			chosenT = t
			break
		}
	}

	if chosenT == unreachable {
		return Result{}, fmt.Errorf("no valid pack combination for order %d", order)
	}

	counts := make(map[PackSize]int)
	for t := chosenT; t > 0; t -= parent[t] {
		counts[PackSize(parent[t])]++
	}

	packs := make([]PackCount, 0, len(counts))

	for size, count := range counts {
		packs = append(packs, PackCount{Size: size, Count: count})
	}

	slices.SortFunc(packs, func(a, b PackCount) int {
		return int(b.Size) - int(a.Size)
	})

	return Result{
		Packs:      packs,
		TotalItems: chosenT,
		TotalPacks: packCount[chosenT],
	}, nil
}

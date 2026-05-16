package packs

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCalculate(t *testing.T) {
	defaultSizes := []PackSize{250, 500, 1000, 2000, 5000}

	tests := []struct {
		name      string
		order     int
		sizes     []PackSize
		wantPacks map[PackSize]int
		wantItems int
		wantTotal int
	}{
		{
			name:      "order 1 (1x250)",
			order:     1,
			sizes:     defaultSizes,
			wantPacks: map[PackSize]int{250: 1},
			wantItems: 250,
			wantTotal: 1,
		},
		{
			name:      "order 250 (1x250)",
			order:     250,
			sizes:     defaultSizes,
			wantPacks: map[PackSize]int{250: 1},
			wantItems: 250,
			wantTotal: 1,
		},
		{
			name:      "order 251  (1x500)",
			order:     251,
			sizes:     defaultSizes,
			wantPacks: map[PackSize]int{500: 1},
			wantItems: 500,
			wantTotal: 1,
		},
		{
			name:      "order 501 (1x500 + 1x250)",
			order:     501,
			sizes:     defaultSizes,
			wantPacks: map[PackSize]int{500: 1, 250: 1},
			wantItems: 750,
			wantTotal: 2,
		},
		{
			name:      "order 12001 (2x5000 + 1x2000 + 1x250)",
			order:     12001,
			sizes:     defaultSizes,
			wantPacks: map[PackSize]int{5000: 2, 2000: 1, 250: 1},
			wantItems: 12250,
			wantTotal: 4,
		},
		{
			name:      "order 1749 (1x1000 + 1x500 + 1x250)",
			order:     1749,
			sizes:     defaultSizes,
			wantPacks: map[PackSize]int{1000: 1, 500: 1, 250: 1},
			wantItems: 1750,
			wantTotal: 3,
		},
		{
			name:      "order 0 -> empty",
			order:     0,
			sizes:     defaultSizes,
			wantPacks: map[PackSize]int{},
			wantItems: 0,
			wantTotal: 0,
		},
		{
			name:      "order equals max pack",
			order:     5000,
			sizes:     defaultSizes,
			wantPacks: map[PackSize]int{5000: 1},
			wantItems: 5000,
			wantTotal: 1,
		},
		{
			name:      "order much larger than max pack",
			order:     27500,
			sizes:     defaultSizes,
			wantPacks: map[PackSize]int{5000: 5, 2000: 1, 500: 1},
			wantItems: 27500,
			wantTotal: 7,
		},
		{
			name:      "sizes [23,31,53], order 263 (0 overshoot, 9 packs)",
			order:     263,
			sizes:     []PackSize{23, 31, 53},
			wantPacks: map[PackSize]int{31: 7, 23: 2},
			wantItems: 263,
			wantTotal: 9,
		},
		{
			name:      "sizes [23,31,53], order 50 (overshoot 3, 1 pack)",
			order:     50,
			sizes:     []PackSize{23, 31, 53},
			wantPacks: map[PackSize]int{53: 1},
			wantItems: 53,
			wantTotal: 1,
		},
		{
			name:      "single pack size 7, order 1",
			order:     1,
			sizes:     []PackSize{7},
			wantPacks: map[PackSize]int{7: 1},
			wantItems: 7,
			wantTotal: 1,
		},
		{
			name:      "single pack size 7, order 22",
			order:     22,
			sizes:     []PackSize{7},
			wantPacks: map[PackSize]int{7: 4},
			wantItems: 28,
			wantTotal: 4,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Calculate(tc.order, tc.sizes)
			require.NoError(t, err)

			assert.Equal(t, tc.wantItems, got.TotalItems, "TotalItems")
			assert.Equal(t, tc.wantTotal, got.TotalPacks, "TotalPacks")

			gotPacks := make(map[PackSize]int, len(got.Packs))
			for _, p := range got.Packs {
				gotPacks[p.Size] = p.Count
			}
			assert.Equal(t, tc.wantPacks, gotPacks, "Packs")
		})
	}
}

func TestCalculate_Errors(t *testing.T) {
	t.Run("negative order", func(t *testing.T) {
		_, err := Calculate(-1, []PackSize{250})
		assert.ErrorIs(t, err, ErrOrderNegative)
	})

	t.Run("empty sizes", func(t *testing.T) {
		_, err := Calculate(100, []PackSize{})
		assert.ErrorIs(t, err, ErrEmptyPackSizes)
	})

	t.Run("duplicate sizes", func(t *testing.T) {
		_, err := Calculate(100, []PackSize{250, 250})
		assert.ErrorIs(t, err, ErrDuplicatePackSize)
	})

	t.Run("non-positive size", func(t *testing.T) {
		_, err := Calculate(100, []PackSize{250, 0})
		assert.ErrorIs(t, err, ErrPackSizeNotPositive)
	})

	t.Run("order too large", func(t *testing.T) {
		_, err := Calculate(MaxOrder+1, []PackSize{250})
		assert.ErrorIs(t, err, ErrOrderTooLarge)
	})

	t.Run("pack size too large", func(t *testing.T) {
		_, err := Calculate(100, []PackSize{MaxPackSize + 1})
		assert.ErrorIs(t, err, ErrPackSizeTooLarge)
	})

	t.Run("too many pack sizes", func(t *testing.T) {
		sizes := make([]PackSize, MaxPackSizesCount+1)
		for i := range sizes {
			sizes[i] = PackSize(i + 1) // делаем уникальными
		}
		_, err := Calculate(100, sizes)
		assert.ErrorIs(t, err, ErrTooManyPackSizes)
	})
}

func TestNewPackSize(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		s, err := NewPackSize(250)
		require.NoError(t, err)
		assert.Equal(t, PackSize(250), s)
	})

	t.Run("zero rejected", func(t *testing.T) {
		_, err := NewPackSize(0)
		assert.ErrorIs(t, err, ErrPackSizeNotPositive)
	})

	t.Run("negative rejected", func(t *testing.T) {
		_, err := NewPackSize(-5)
		assert.ErrorIs(t, err, ErrPackSizeNotPositive)
	})

	t.Run("too large rejected", func(t *testing.T) {
		_, err := NewPackSize(MaxPackSize + 1)
		assert.ErrorIs(t, err, ErrPackSizeTooLarge)
	})

	t.Run("max allowed", func(t *testing.T) {
		s, err := NewPackSize(MaxPackSize)
		require.NoError(t, err)
		assert.Equal(t, PackSize(MaxPackSize), s)
	})
}

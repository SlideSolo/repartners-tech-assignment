package memory

import (
	"sync"
	"testing"

	"github.com/SlideSolo/repartners-tech-assignment/backend/internal/domain/packs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewPackSizeRepository(t *testing.T) {
	t.Run("valid initial set", func(t *testing.T) {
		repo, err := NewPackSizeRepository([]packs.PackSize{250, 500, 1000})
		require.NoError(t, err)
		assert.Equal(t, []packs.PackSize{250, 500, 1000}, repo.Get())
	})

	t.Run("empty initial set being rejected", func(t *testing.T) {
		_, err := NewPackSizeRepository([]packs.PackSize{})
		assert.ErrorIs(t, err, packs.ErrEmptyPackSizes)
	})

	t.Run("duplicates rejected", func(t *testing.T) {
		_, err := NewPackSizeRepository([]packs.PackSize{250, 250})
		assert.ErrorIs(t, err, packs.ErrDuplicatePackSize)
	})
}

func TestPackSizeRepository_Replace(t *testing.T) {
	repo, err := NewPackSizeRepository([]packs.PackSize{250, 500})
	require.NoError(t, err)

	t.Run("replaces with new valid set", func(t *testing.T) {
		err = repo.Replace([]packs.PackSize{100, 200, 300})
		require.NoError(t, err)
		assert.Equal(t, []packs.PackSize{100, 200, 300}, repo.Get())
	})

	t.Run("rejects invalid input without mutating state", func(t *testing.T) {
		before := repo.Get()
		err = repo.Replace([]packs.PackSize{0, -5})
		assert.Error(t, err)
		assert.Equal(t, before, repo.Get(), "state must remain unchanged on invalid input")
	})
}

func TestPackSizeRepository_GetReturnsCopy(t *testing.T) {
	repo, err := NewPackSizeRepository([]packs.PackSize{250, 500})
	require.NoError(t, err)

	got := repo.Get()
	got[0] = 9999

	fresh := repo.Get()
	assert.Equal(t, []packs.PackSize{250, 500}, fresh, "external mutations must not leak into repo state")
}

func TestPackSizeRepository_ConcurrentAccess(t *testing.T) {
	repo, err := NewPackSizeRepository([]packs.PackSize{250, 500, 1000})
	require.NoError(t, err)

	var wg sync.WaitGroup
	const readers, writers = 50, 5

	wg.Add(readers + writers)

	for range readers {
		go func() {
			defer wg.Done()
			_ = repo.Get()
		}()
	}

	for i := range writers {
		go func(seed int) {
			defer wg.Done()
			_ = repo.Replace([]packs.PackSize{
				packs.PackSize(100 + seed*10),
				packs.PackSize(200 + seed*10),
			})
		}(i)
	}

	wg.Wait()
}

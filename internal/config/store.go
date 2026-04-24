package config

import (
	"sync"

	"github.com/aleksandarbrajkovic/order-pack-calculator/internal/packcalc"
)

type PackStore struct {
	mu        sync.RWMutex
	packSizes []int
}

func NewPackStore(initialPackSizes []int) (*PackStore, error) {
	normalizedPackSizes, err := packcalc.NormalizePackSizes(initialPackSizes)
	if err != nil {
		return nil, err
	}

	return &PackStore{
		packSizes: normalizedPackSizes,
	}, nil
}

func (s *PackStore) Get() []int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	packSizes := make([]int, len(s.packSizes))
	copy(packSizes, s.packSizes)

	return packSizes
}

func (s *PackStore) Set(packSizes []int) error {
	normalizedPackSizes, err := packcalc.NormalizePackSizes(packSizes)
	if err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.packSizes = normalizedPackSizes
	return nil
}

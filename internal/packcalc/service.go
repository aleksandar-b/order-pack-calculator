package packcalc

import (
	"errors"
	"fmt"
	"sort"
)

var (
	ErrInvalidAmount     = errors.New("amount must be greater than zero")
	ErrNoPackSizes       = errors.New("at least one pack size is required")
	ErrInvalidPackSize   = errors.New("pack sizes must be greater than zero")
	ErrDuplicatePackSize = errors.New("pack sizes must be unique")
)

type PackCount struct {
	Size     int `json:"size"`
	Quantity int `json:"quantity"`
}

type Solution struct {
	RequestedItems int         `json:"requested_items"`
	TotalItems     int         `json:"total_items"`
	Overfill       int         `json:"overfill"`
	TotalPacks     int         `json:"total_packs"`
	Breakdown      []PackCount `json:"breakdown"`
}

type Calculator struct{}

func NewCalculator() *Calculator {
	return &Calculator{}
}

// NormalizePackSizes validates, de-duplicates, and sorts pack sizes in ascending order.
func NormalizePackSizes(sizes []int) ([]int, error) {
	if len(sizes) == 0 {
		return nil, ErrNoPackSizes
	}

	normalized := make([]int, len(sizes))
	copy(normalized, sizes)
	sort.Ints(normalized)

	for index, size := range normalized {
		if size <= 0 {
			return nil, ErrInvalidPackSize
		}
		if index > 0 && size == normalized[index-1] {
			return nil, ErrDuplicatePackSize
		}
	}

	return normalized, nil
}

// Calculate finds the combination that fulfills the request with the least total items,
// then breaks ties by choosing the fewest packs.
func (c *Calculator) Calculate(amount int, packSizes []int) (Solution, error) {
	if amount <= 0 {
		return Solution{}, ErrInvalidAmount
	}

	normalizedSizes, err := NormalizePackSizes(packSizes)
	if err != nil {
		return Solution{}, err
	}

	maxPackSize := normalizedSizes[len(normalizedSizes)-1]
	upperBound := amount + maxPackSize

	bestPackCount := make([]int, upperBound+1)
	reachable := make([]bool, upperBound+1)
	previousTotal := make([]int, upperBound+1)
	previousPack := make([]int, upperBound+1)

	for total := range previousTotal {
		previousTotal[total] = -1
		previousPack[total] = -1
	}

	reachable[0] = true

	for total := 1; total <= upperBound; total++ {
		bestCountForTotal := 0

		// Iterating from largest to smallest pack size gives deterministic output for tied paths.
		for index := len(normalizedSizes) - 1; index >= 0; index-- {
			size := normalizedSizes[index]
			if total < size || !reachable[total-size] {
				continue
			}

			candidatePackCount := bestPackCount[total-size] + 1
			if !reachable[total] || candidatePackCount < bestCountForTotal {
				reachable[total] = true
				bestCountForTotal = candidatePackCount
				bestPackCount[total] = candidatePackCount
				previousTotal[total] = total - size
				previousPack[total] = size
			}
		}
	}

	bestTotal := -1
	for total := amount; total <= upperBound; total++ {
		if reachable[total] {
			bestTotal = total
			break
		}
	}

	if bestTotal == -1 {
		return Solution{}, fmt.Errorf("could not calculate a valid pack combination for amount %d", amount)
	}

	counts := make(map[int]int, len(normalizedSizes))
	for total := bestTotal; total > 0; total = previousTotal[total] {
		size := previousPack[total]
		if size <= 0 {
			return Solution{}, fmt.Errorf("failed to reconstruct pack combination for amount %d", amount)
		}
		counts[size]++
	}

	breakdown := make([]PackCount, 0, len(counts))
	for index := len(normalizedSizes) - 1; index >= 0; index-- {
		size := normalizedSizes[index]
		quantity := counts[size]
		if quantity == 0 {
			continue
		}
		breakdown = append(breakdown, PackCount{
			Size:     size,
			Quantity: quantity,
		})
	}

	return Solution{
		RequestedItems: amount,
		TotalItems:     bestTotal,
		Overfill:       bestTotal - amount,
		TotalPacks:     bestPackCount[bestTotal],
		Breakdown:      breakdown,
	}, nil
}

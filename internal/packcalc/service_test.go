package packcalc_test

import (
	"testing"

	"github.com/aleksandarbrajkovic/order-pack-calculator/internal/packcalc"
)

func TestCalculatePrefersLeastItemsBeforePackCount(t *testing.T) {
	t.Parallel()

	calculator := packcalc.NewCalculator()

	result, err := calculator.Calculate(501, []int{250, 500, 1000, 2000, 5000})
	if err != nil {
		t.Fatalf("Calculate returned error: %v", err)
	}

	if result.TotalItems != 750 {
		t.Fatalf("expected 750 total items, got %d", result.TotalItems)
	}

	if result.TotalPacks != 2 {
		t.Fatalf("expected 2 total packs, got %d", result.TotalPacks)
	}

	expected := map[int]int{
		500: 1,
		250: 1,
	}

	assertBreakdown(t, result.Breakdown, expected)
}

func TestCalculateMatchesAssessmentExamples(t *testing.T) {
	t.Parallel()

	calculator := packcalc.NewCalculator()
	defaultPackSizes := []int{250, 500, 1000, 2000, 5000}

	testCases := []struct {
		name       string
		amount     int
		totalItems int
		totalPacks int
		breakdown  map[int]int
	}{
		{
			name:       "one item ships smallest complete pack",
			amount:     1,
			totalItems: 250,
			totalPacks: 1,
			breakdown:  map[int]int{250: 1},
		},
		{
			name:       "exact pack size",
			amount:     250,
			totalItems: 250,
			totalPacks: 1,
			breakdown:  map[int]int{250: 1},
		},
		{
			name:       "prefer one 500 pack over two 250 packs",
			amount:     251,
			totalItems: 500,
			totalPacks: 1,
			breakdown:  map[int]int{500: 1},
		},
		{
			name:       "prefer 750 items over one 1000 pack",
			amount:     501,
			totalItems: 750,
			totalPacks: 2,
			breakdown:  map[int]int{500: 1, 250: 1},
		},
		{
			name:       "large example from brief",
			amount:     12001,
			totalItems: 12250,
			totalPacks: 4,
			breakdown:  map[int]int{5000: 2, 2000: 1, 250: 1},
		},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			result, err := calculator.Calculate(testCase.amount, defaultPackSizes)
			if err != nil {
				t.Fatalf("Calculate returned error: %v", err)
			}

			if result.TotalItems != testCase.totalItems {
				t.Fatalf("expected %d total items, got %d", testCase.totalItems, result.TotalItems)
			}

			if result.TotalPacks != testCase.totalPacks {
				t.Fatalf("expected %d total packs, got %d", testCase.totalPacks, result.TotalPacks)
			}

			assertBreakdown(t, result.Breakdown, testCase.breakdown)
		})
	}
}

func TestCalculateHandlesLargeExactEdgeCase(t *testing.T) {
	t.Parallel()

	calculator := packcalc.NewCalculator()

	result, err := calculator.Calculate(500000, []int{23, 31, 53})
	if err != nil {
		t.Fatalf("Calculate returned error: %v", err)
	}

	if result.TotalItems != 500000 {
		t.Fatalf("expected exact total 500000, got %d", result.TotalItems)
	}

	if result.TotalPacks != 9438 {
		t.Fatalf("expected 9438 packs, got %d", result.TotalPacks)
	}

	expected := map[int]int{
		53: 9429,
		31: 7,
		23: 2,
	}

	assertBreakdown(t, result.Breakdown, expected)
}

func TestCalculateRejectsInvalidInput(t *testing.T) {
	t.Parallel()

	calculator := packcalc.NewCalculator()

	testCases := []struct {
		name      string
		amount    int
		packSizes []int
	}{
		{
			name:      "non-positive amount",
			amount:    0,
			packSizes: []int{250, 500},
		},
		{
			name:      "empty pack sizes",
			amount:    1,
			packSizes: nil,
		},
		{
			name:      "duplicate pack sizes",
			amount:    1,
			packSizes: []int{250, 250},
		},
		{
			name:      "negative pack size",
			amount:    1,
			packSizes: []int{250, -1},
		},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if _, err := calculator.Calculate(testCase.amount, testCase.packSizes); err == nil {
				t.Fatalf("expected error for %#v", testCase)
			}
		})
	}
}

func TestNormalizePackSizesSortsAscending(t *testing.T) {
	t.Parallel()

	normalized, err := packcalc.NormalizePackSizes([]int{2000, 250, 5000, 500, 1000})
	if err != nil {
		t.Fatalf("NormalizePackSizes returned error: %v", err)
	}

	expected := []int{250, 500, 1000, 2000, 5000}
	for index, size := range expected {
		if normalized[index] != size {
			t.Fatalf("expected normalized[%d] to be %d, got %d", index, size, normalized[index])
		}
	}
}

func assertBreakdown(t *testing.T, breakdown []packcalc.PackCount, expected map[int]int) {
	t.Helper()

	if len(breakdown) != len(expected) {
		t.Fatalf("expected %d breakdown rows, got %d", len(expected), len(breakdown))
	}

	actual := make(map[int]int, len(breakdown))
	for _, item := range breakdown {
		actual[item.Size] = item.Quantity
	}

	for size, quantity := range expected {
		if actual[size] != quantity {
			t.Fatalf("expected pack size %d to have quantity %d, got %d", size, quantity, actual[size])
		}
	}
}

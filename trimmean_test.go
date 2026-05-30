package trimmean

import (
	"math"
	"testing"
)

func TestTrimmedMeanFloat64Symmetric(t *testing.T) {
	tests := []struct {
		name       string
		data       []float64
		trimProp   float64
		expected   float64
		shouldFail bool
	}{
		{
			name:     "No trimming",
			data:     []float64{1, 2, 3, 4, 5},
			trimProp: 0.0,
			expected: 3.0,
		},
		{
			name:     "Trim 20% symmetric (1 from each end of 5 elements)",
			data:     []float64{1, 2, 3, 4, 5},
			trimProp: 0.2,
			expected: 3.0, // Remaining: [2, 3, 4]
		},
		{
			name:     "Trim 40% symmetric (2 from each end of 5 elements)",
			data:     []float64{1, 2, 3, 4, 5},
			trimProp: 0.4,
			expected: 3.0, // Remaining: [3]
		},
		{
			name:     "Trim 10% symmetric on larger dataset",
			data:     []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
			trimProp: 0.1,
			expected: 5.5, // Trim 1 from each end: [2, 3, 4, 5, 6, 7, 8, 9]
		},
		{
			name:     "Unsorted data",
			data:     []float64{5, 1, 3, 2, 4},
			trimProp: 0.2,
			expected: 3.0, // Sorted: [1, 2, 3, 4, 5], trim 1 from each: [2, 3, 4]
		},
		{
			name:       "Empty slice",
			data:       []float64{},
			trimProp:   0.0,
			shouldFail: true,
		},
		{
			name:       "Trim proportion too high",
			data:       []float64{1, 2, 3},
			trimProp:   1.0,
			shouldFail: true,
		},
		{
			name:       "Trim proportion negative",
			data:       []float64{1, 2, 3},
			trimProp:   -0.1,
			shouldFail: true,
		},
		{
			name:     "Single element",
			data:     []float64{42},
			trimProp: 0.0,
			expected: 42.0,
		},
		{
			name:     "Floating point data",
			data:     []float64{1.5, 2.5, 3.5, 4.5, 5.5},
			trimProp: 0.2,
			expected: 3.5,
		},
		{
			name:     "Negative values",
			data:     []float64{-5, -2, 0, 2, 5},
			trimProp: 0.2,
			expected: 0.0,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, err := TrimmedMeanFloat64(test.data, test.trimProp)

			if test.shouldFail {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if !almostEqual(result, test.expected) {
				t.Errorf("Expected %f, got %f", test.expected, result)
			}
		})
	}
}

func TestTrimmedMeanFloat64Asymmetric(t *testing.T) {
	tests := []struct {
		name       string
		data       []float64
		trimLow    float64
		trimHigh   float64
		expected   float64
		shouldFail bool
	}{
		{
			name:     "Trim 20% from low, 0% from high",
			data:     []float64{1, 2, 3, 4, 5},
			trimLow:  0.2,
			trimHigh: 0.0,
			expected: 3.5, // Remaining: [2, 3, 4, 5]
		},
		{
			name:     "Trim 0% from low, 20% from high",
			data:     []float64{1, 2, 3, 4, 5},
			trimLow:  0.0,
			trimHigh: 0.2,
			expected: 2.5, // Remaining: [1, 2, 3, 4]
		},
		{
			name:     "Trim 20% from low, 20% from high",
			data:     []float64{1, 2, 3, 4, 5},
			trimLow:  0.2,
			trimHigh: 0.2,
			expected: 3.0, // Remaining: [2, 3, 4]
		},
		{
			name:     "Asymmetric trim on 10 elements",
			data:     []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
			trimLow:  0.1,
			trimHigh: 0.2,
			expected: 5.0, // Trim 1 from low, 2 from high: [2, 3, 4, 5, 6, 7, 8], mean = 35/7 = 5
		},
		{
			name:       "Sum of proportions >= 1",
			data:       []float64{1, 2, 3},
			trimLow:    0.5,
			trimHigh:   0.5,
			shouldFail: true,
		},
		{
			name:       "Negative low trim",
			data:       []float64{1, 2, 3},
			trimLow:    -0.1,
			trimHigh:   0.1,
			shouldFail: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, err := TrimmedMeanFloat64(test.data, test.trimLow, test.trimHigh)

			if test.shouldFail {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if !almostEqual(result, test.expected) {
				t.Errorf("Expected %f, got %f", test.expected, result)
			}
		})
	}
}

func TestTrimmedMeanInt(t *testing.T) {
	tests := []struct {
		name       string
		data       []int
		trimProp   float64
		expected   float64
		shouldFail bool
	}{
		{
			name:     "Int slice with no trimming",
			data:     []int{1, 2, 3, 4, 5},
			trimProp: 0.0,
			expected: 3.0,
		},
		{
			name:     "Int slice with 20% symmetric trimming",
			data:     []int{1, 2, 3, 4, 5},
			trimProp: 0.2,
			expected: 3.0,
		},
		{
			name:       "Empty int slice",
			data:       []int{},
			trimProp:   0.0,
			shouldFail: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, err := TrimmedMeanInt(test.data, test.trimProp)

			if test.shouldFail {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if !almostEqual(result, test.expected) {
				t.Errorf("Expected %f, got %f", test.expected, result)
			}
		})
	}
}

func TestTrimmedMeanMixed(t *testing.T) {
	tests := []struct {
		name       string
		data       interface{}
		trimProp   float64
		expected   float64
		shouldFail bool
	}{
		{
			name:     "[]float64 type",
			data:     []float64{1, 2, 3, 4, 5},
			trimProp: 0.2,
			expected: 3.0,
		},
		{
			name:     "[]int type",
			data:     []int{1, 2, 3, 4, 5},
			trimProp: 0.2,
			expected: 3.0,
		},
		{
			name:     "[]float32 type",
			data:     []float32{1, 2, 3, 4, 5},
			trimProp: 0.2,
			expected: 3.0,
		},
		{
			name:     "[]int32 type",
			data:     []int32{1, 2, 3, 4, 5},
			trimProp: 0.2,
			expected: 3.0,
		},
		{
			name:     "[]int64 type",
			data:     []int64{1, 2, 3, 4, 5},
			trimProp: 0.2,
			expected: 3.0,
		},
		{
			name:       "Unsupported type",
			data:       "not a slice",
			trimProp:   0.2,
			shouldFail: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, err := TrimmedMeanMixed(test.data, test.trimProp)

			if test.shouldFail {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if !almostEqual(result, test.expected) {
				t.Errorf("Expected %f, got %f", test.expected, result)
			}
		})
	}
}

func TestEdgeCases(t *testing.T) {
	tests := []struct {
		name       string
		data       []float64
		trimProps  []float64
		expected   float64
		shouldFail bool
	}{
		{
			name:      "Two elements, 25% trim each side",
			data:      []float64{1, 2},
			trimProps: []float64{0.25, 0.25},
			expected:  1.5,
		},
		{
			name:       "Three trimming proportions",
			data:       []float64{1, 2, 3},
			trimProps:  []float64{0.1, 0.2, 0.3},
			shouldFail: true,
		},
		{
			name:       "No trimming proportions provided",
			data:       []float64{1, 2, 3},
			trimProps:  []float64{},
			shouldFail: true,
		},
		{
			name:     "Large dataset with 5% trim",
			data:     make([]float64, 100), // 100 zeros
			trimProps: []float64{0.05},
			expected: 0.0,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, err := TrimmedMeanFloat64(test.data, test.trimProps...)

			if test.shouldFail {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if !almostEqual(result, test.expected) {
				t.Errorf("Expected %f, got %f", test.expected, result)
			}
		})
	}
}

// Helper function for floating-point comparison
func almostEqual(a, b float64) bool {
	epsilon := 1e-9
	return math.Abs(a-b) < epsilon
}

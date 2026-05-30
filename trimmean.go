package trimmean

import (
	"errors"
	"math"
	"sort"
)

// TrimmedMeanFloat64 computes the trimmed mean of a slice of float64 values.
// If one trimProp argument is provided, it computes a symmetric trimmed mean,
// where the same proportion is trimmed from both ends.
// If two trimProp arguments are provided, it computes an asymmetric trimmed mean,
// where the first argument is the proportion trimmed from the lower end,
// and the second argument is the proportion trimmed from the upper end.
//
// trimProp values should be between 0 and 1 (exclusive of 1).
// 0 means no trimming, 1 means trim everything (invalid).
//
// Example:
//   TrimmedMeanFloat64([]float64{1, 2, 3, 4, 5}, 0.2) // symmetric: trim 20% from each end
//   TrimmedMeanFloat64([]float64{1, 2, 3, 4, 5}, 0.1, 0.2) // asymmetric: trim 10% from low, 20% from high
func TrimmedMeanFloat64(data []float64, trimProp ...float64) (float64, error) {
	if len(data) == 0 {
		return 0, errors.New("slice is empty")
	}

	if len(trimProp) == 0 {
		return 0, errors.New("at least one trimming proportion must be provided")
	}

	if len(trimProp) > 2 {
		return 0, errors.New("at most two trimming proportions can be provided")
	}

	var trimLow, trimHigh float64

	if len(trimProp) == 1 {
		// Symmetric trimming
		if trimProp[0] < 0 || trimProp[0] >= 1 {
			return 0, errors.New("trimming proportion must be between 0 (inclusive) and 1 (exclusive)")
		}
		trimLow = trimProp[0]
		trimHigh = trimProp[0]
	} else {
		// Asymmetric trimming
		if trimProp[0] < 0 || trimProp[0] >= 1 {
			return 0, errors.New("lower trimming proportion must be between 0 (inclusive) and 1 (exclusive)")
		}
		if trimProp[1] < 0 || trimProp[1] >= 1 {
			return 0, errors.New("upper trimming proportion must be between 0 (inclusive) and 1 (exclusive)")
		}
		trimLow = trimProp[0]
		trimHigh = trimProp[1]
	}

	// If total trimming is >= 1, error
	if trimLow+trimHigh >= 1 {
		return 0, errors.New("sum of trimming proportions must be less than 1")
	}

	// Sort the data
	sorted := make([]float64, len(data))
	copy(sorted, data)
	sort.Float64s(sorted)

	// Calculate number of elements to trim from each end
	n := len(sorted)
	trimLowCount := int(math.Floor(float64(n) * trimLow))
	trimHighCount := int(math.Floor(float64(n) * trimHigh))

	// Extract the trimmed data
	trimmedData := sorted[trimLowCount : n-trimHighCount]

	// Calculate the mean
	sum := 0.0
	for _, v := range trimmedData {
		sum += v
	}

	return sum / float64(len(trimmedData)), nil
}

// TrimmedMeanInt converts a slice of integers to float64 and computes the trimmed mean.
// See TrimmedMeanFloat64 for details on trimming proportions.
func TrimmedMeanInt(data []int, trimProp ...float64) (float64, error) {
	if len(data) == 0 {
		return 0, errors.New("slice is empty")
	}

	// Convert int slice to float64 slice
	floatData := make([]float64, len(data))
	for i, v := range data {
		floatData[i] = float64(v)
	}

	return TrimmedMeanFloat64(floatData, trimProp...)
}

// TrimmedMeanMixed accepts a slice of any numeric type by converting to float64.
// This is a convenience function that works with interface{} slices.
func TrimmedMeanMixed(data interface{}, trimProp ...float64) (float64, error) {
	var floatData []float64

	switch v := data.(type) {
	case []float64:
		floatData = v
	case []int:
		floatData = make([]float64, len(v))
		for i, val := range v {
			floatData[i] = float64(val)
		}
	case []int32:
		floatData = make([]float64, len(v))
		for i, val := range v {
			floatData[i] = float64(val)
		}
	case []int64:
		floatData = make([]float64, len(v))
		for i, val := range v {
			floatData[i] = float64(val)
		}
	case []float32:
		floatData = make([]float64, len(v))
		for i, val := range v {
			floatData[i] = float64(val)
		}
	default:
		return 0, errors.New("unsupported data type")
	}

	return TrimmedMeanFloat64(floatData, trimProp...)
}

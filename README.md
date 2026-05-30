# Trimmed Mean Package

A Go package that provides functions to compute trimmed means of numeric slices. The package supports both symmetric and asymmetric trimming, allowing flexible control over the proportion of data removed from the lower and upper ends of sorted observations.

## Overview

A trimmed mean is a measure of central tendency computed by removing a specified proportion of extreme values (outliers) from both ends of a sorted dataset and then calculating the mean of the remaining values. This is useful for robust statistical analysis as it reduces the impact of extreme values.

## Features

- **Symmetric Trimming**: Remove equal proportions from both ends of the distribution
- **Asymmetric Trimming**: Remove different proportions from the lower and upper ends
- **Multiple Input Types**: Support for `[]float64`, `[]int`, `[]int32`, `[]int64`, and `[]float32`
- **Error Handling**: Comprehensive validation with descriptive error messages
- **Efficient Implementation**: Uses Go's built-in sorting and arithmetic

## Installation

The package is located in the `trimmean` directory. To use it:

```go
import "trimmean"
```

## API Reference

### TrimmedMeanFloat64

```go
func TrimmedMeanFloat64(data []float64, trimProp ...float64) (float64, error)
```

Computes the trimmed mean of a slice of `float64` values.

**Parameters:**
- `data`: A slice of `float64` values
- `trimProp`: One or two float64 values between 0 (inclusive) and 1 (exclusive)
  - **Single argument (Symmetric)**: The same proportion is trimmed from both ends
  - **Two arguments (Asymmetric)**: First argument is the proportion trimmed from the lower end, second is from the upper end

**Returns:**
- The trimmed mean as a `float64`
- An error if validation fails

**Examples:**

Symmetric trimming (20% from each end):
```go
mean, err := trimmean.TrimmedMeanFloat64([]float64{1, 2, 3, 4, 5}, 0.2)
// Result: 3.0 (calculated from [2, 3, 4])
```

Asymmetric trimming (10% from low, 20% from high):
```go
mean, err := trimmean.TrimmedMeanFloat64([]float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, 0.1, 0.2)
// Trims 1 element from low and 2 from high
// Result: 5.33... (calculated from [2, 3, 4, 5, 6, 7, 8])
```

### TrimmedMeanInt

```go
func TrimmedMeanInt(data []int, trimProp ...float64) (float64, error)
```

Converts an `[]int` slice to `[]float64` and computes the trimmed mean. All parameters and behavior are identical to `TrimmedMeanFloat64`.

**Example:**

```go
mean, err := trimmean.TrimmedMeanInt([]int{1, 2, 3, 4, 5}, 0.2)
```

### TrimmedMeanMixed

```go
func TrimmedMeanMixed(data interface{}, trimProp ...float64) (float64, error)
```

A convenience function that accepts `interface{}` and converts common numeric slice types to `float64` before computing the trimmed mean. Supports:
- `[]float64`
- `[]int`
- `[]int32`
- `[]int64`
- `[]float32`

**Example:**

```go
floatSlice := []float64{1, 2, 3, 4, 5}
mean, _ := trimmean.TrimmedMeanMixed(floatSlice, 0.2)

intSlice := []int{1, 2, 3, 4, 5}
mean, _ := trimmean.TrimmedMeanMixed(intSlice, 0.2)
```

## Usage Examples

### Example 1: Simple Symmetric Trimming

```go
package main

import (
	"fmt"
	"trimmean"
)

func main() {
	data := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	
	// Calculate 10% trimmed mean (remove 10% from each end)
	mean, err := trimmean.TrimmedMeanFloat64(data, 0.1)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	
	fmt.Printf("10%% Trimmed Mean: %.2f\n", mean)
	// Output: 10% Trimmed Mean: 5.50
}
```

### Example 2: Asymmetric Trimming

```go
package main

import (
	"fmt"
	"trimmean"
)

func main() {
	// Data with potential outliers on both ends
	data := []float64{1, 2, 3, 4, 5, 6, 7, 8, 100}
	
	// Remove more from high end than low end
	mean, err := trimmean.TrimmedMeanFloat64(data, 0.1, 0.2)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	
	fmt.Printf("Asymmetric Trimmed Mean: %.2f\n", mean)
}
```

### Example 3: Working with Integer Data

```go
package main

import (
	"fmt"
	"trimmean"
)

func main() {
	scores := []int{45, 50, 55, 60, 65, 70, 75, 80, 85, 90}
	
	// Calculate 20% trimmed mean
	mean, err := trimmean.TrimmedMeanInt(scores, 0.2)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	
	fmt.Printf("20%% Trimmed Mean of Scores: %.2f\n", mean)
}
```

## Error Handling

The package validates all inputs and provides descriptive error messages:

- **Empty slice**: "slice is empty"
- **No trimming proportions**: "at least one trimming proportion must be provided"
- **Too many proportions**: "at most two trimming proportions can be provided"
- **Invalid proportion values**: "trimming proportion must be between 0 (inclusive) and 1 (exclusive)"
- **Sum of proportions**: "sum of trimming proportions must be less than 1"
- **Invalid data type** (for `TrimmedMeanMixed`): "unsupported data type"


## Testing

The package includes comprehensive unit tests covering:

- Symmetric trimming with various proportions
- Asymmetric trimming
- Different numeric types (int, float32, float64, int32, int64)
- Edge cases (empty slices, single elements, large datasets)
- Error conditions
- Floating-point precision

Run tests with:

```bash
go test
```

Run tests with verbose output:

```bash
go test -v
```

Run tests with coverage:

```bash
go test -cover
```

## Building the Package

To build the package:

```bash
go build
```

This will create an executable (if there's a main function) or simply compile the package.

## Package Structure

```
trimmean/
├── go.mod              # Module definition
├── trimmean.go         # Main package implementation
├── trimmean_test.go    # Unit tests
└── README.md           # This file
```

## GenAI Tools

This project was developed with GitHub Copilot and Claude, which assisted in implementing the trimmed mean statistical functions and designing comprehensive unit tests. AI tools accelerated development from requirements through fully tested, production-ready implementations.

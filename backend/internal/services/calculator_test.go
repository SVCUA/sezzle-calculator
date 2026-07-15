package services

import (
	"math"
	"testing"
)

func TestCalculateSuccess(t *testing.T) {

	service := NewCalculatorService()

	tests := []struct {
		name      string
		operation string
		a         float64
		b         float64
		expected  float64
	}{
		{
			name:      "Addition",
			operation: "add",
			a:         10,
			b:         5,
			expected:  15,
		},
		{
			name:      "Subtraction",
			operation: "subtract",
			a:         10,
			b:         5,
			expected:  5,
		},
		{
			name:      "Multiplication",
			operation: "multiply",
			a:         10,
			b:         5,
			expected:  50,
		},
		{
			name:      "Division",
			operation: "divide",
			a:         10,
			b:         5,
			expected:  2,
		},
		{
			name:      "Power",
			operation: "power",
			a:         2,
			b:         3,
			expected:  8,
		},
		{
			name:      "Square Root",
			operation: "sqrt",
			a:         25,
			b:         0,
			expected:  5,
		},
	}

	for _, test := range tests {

		result, err := service.Calculate(
			test.operation,
			test.a,
			test.b,
		)

		if err != nil {
			t.Errorf(
				"%s: expected no error, got %v",
				test.name,
				err,
			)
			continue
		}

		if math.Abs(result-test.expected) > 0.0001 {
			t.Errorf(
				"%s: expected %v, got %v",
				test.name,
				test.expected,
				result,
			)
		}
	}
}

func TestCalculateErrors(t *testing.T) {

	service := NewCalculatorService()

	tests := []struct {
		name      string
		operation string
		a         float64
		b         float64
	}{
		{
			name:      "Division by Zero",
			operation: "divide",
			a:         10,
			b:         0,
		},
		{
			name:      "Negative Square Root",
			operation: "sqrt",
			a:         -25,
			b:         0,
		},
		{
			name:      "Invalid Operation",
			operation: "banana",
			a:         10,
			b:         5,
		},
	}

	for _, test := range tests {

		_, err := service.Calculate(
			test.operation,
			test.a,
			test.b,
		)

		if err == nil {
			t.Errorf(
				"%s: expected error but got nil",
				test.name,
			)
		}
	}
}

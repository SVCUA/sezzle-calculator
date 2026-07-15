package services

import (
	"testing"
)

func TestAddition(t *testing.T) {

	service := NewCalculatorService()

	result, err := service.Calculate(
		"add",
		10,
		5,
	)

	if err != nil {
		t.Fatalf(
			"expected no error, got %v",
			err,
		)
	}

	if result != 15 {
		t.Fatalf(
			"expected 15, got %v",
			result,
		)
	}
}

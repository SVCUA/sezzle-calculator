package services

import (
	"errors"
	"math"
)

type CalculatorService struct{}

func NewCalculatorService() *CalculatorService {
	return &CalculatorService{}
}

func (s *CalculatorService) Calculate(
	operation string,
	a float64,
	b float64,
) (float64, error) {

	switch operation {

	case "add":
		return a + b, nil

	case "subtract":
		return a - b, nil

	case "multiply":
		return a * b, nil

	case "power":
		return math.Pow(a, b), nil

	case "sqrt":
		if a < 0 {
			return 0, errors.New("cannot calculate square root of a negative number")
		}
		return math.Sqrt(a), nil

	case "divide":

		if b == 0 {
			return 0, errors.New("division by zero")
		}

		return a / b, nil

	default:
		return 0, errors.New("invalid operation")
	}
}

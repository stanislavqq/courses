package solver

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type PowerSolver struct {
	alg string
}

func NewPowerSolver(alg string) *PowerSolver {
	switch alg {
	case "iter":
		fmt.Println("\nRun Iteration:")
	case "fast":
		fmt.Println("\nRun Fast:")
	case "bin":
		fmt.Println("\nRun Binary:")
	}
	return &PowerSolver{alg: alg}
}

func (s *PowerSolver) Run(list []string) string {
	var a float64
	a, _ = strconv.ParseFloat(list[0], 64)
	b, _ := strconv.Atoi(list[1])

	var res float64
	switch s.alg {
	case "iter":
		res = s.Power(a, b)
	case "fast":
		res = s.FastPower(a, b)
	case "bin":
		res = s.BinPower(a, b)
	default:
		err := errors.New("Unsupported algorithm: " + s.alg)
		panic(err)
	}

	return toPrettyFloat(res)
}

func (s *PowerSolver) GetTestDir() string {
	return "3.Power"
}

// O(N)
func (s *PowerSolver) Power(number float64, pow int) float64 {
	res := number
	if pow == 0 {
		return 1.0
	}

	for i := 0; i < pow-1; i++ {
		res *= number
	}

	return res
}

func (s *PowerSolver) FastPower(number float64, pow int) float64 {
	if pow == 0 {
		return 1.0
	}

	r := s.FastPower(number, pow/2)

	if pow%2 > 0 {
		return number * r * r
	} else {
		return r * r
	}
}

func (s *PowerSolver) BinPower(number float64, pow int) float64 {
	if pow == 0 {
		return 1.0
	}
	var mask = 0x80000000
	for (pow & mask) == 0 {
		mask >>= 1
	}
	p := 1.0

	for mask > 0 {
		if (pow & mask) == 0 {
			p = p * p
		} else {
			p = p * p * number
		}

		mask = mask >> 1
	}

	return p
}

func toPrettyFloat(number float64) string {
	strRes := strconv.FormatFloat(number, 'g', 12, 64)
	if !strings.Contains(strRes, ".") {
		strRes += ".0"
	}

	return strRes
}

package solver

import (
	"fmt"
	"strconv"
	"strings"
)

type PowerSolver struct {
	alg string
}

func (s *PowerSolver) Run(list []string) string {
	a, err := strconv.ParseFloat(list[0], 64)
	if err != nil {
		fmt.Println(err)
	}
	b, _ := strconv.Atoi(list[1])

	res := s.Power(a, b)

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
		res = res * number
	}

	return res
}

func toPrettyFloat(number float64) string {
	strRes := strconv.FormatFloat(number, 'g', 12, 64)
	if !strings.Contains(strRes, ".") {
		strRes += ".0"
	}

	return strRes
}

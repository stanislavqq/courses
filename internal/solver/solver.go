package solver

import (
	"fmt"
	"strconv"
	"strings"
)

type Solver interface {
	Run(list []string) string
	GetTestDir() string
}

type FirstSolver struct {
}

func (s *FirstSolver) Run(list []string) string {
	a, err := strconv.ParseFloat(list[0], 64)
	if err != nil {
		fmt.Println(err)
	}
	b, _ := strconv.Atoi(list[1])

	res := Power(a, b)

	return toPrettyFloat(res)
}

func (s *FirstSolver) GetTestDir() string {
	return "3.Power"
}

// O(N)
func Power(number float64, pow int) float64 {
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

//2.71828046910
//
//2.71692393224
//2.71814592682
//2.71826823719
//2.7182804691
//2.71828169413
//2.71828179835
//2.71828205201
//2.71828205323

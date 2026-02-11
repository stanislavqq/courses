package solver

import (
	"math"
	"strconv"
)

type ProstoSolver struct {
	alg string
}

func NewProstoSolver(alg string) *ProstoSolver {
	return &ProstoSolver{alg}
}

func (s *ProstoSolver) Run(list []string) string {
	n, _ := strconv.Atoi(list[0])

	var res int
	switch s.alg {
	case "iter":
		res = s.iterFind(n)
	case "erato":
		res = s.eratoFind(n)
	}

	return strconv.Itoa(res)
}

func (s *ProstoSolver) GetTestDir() string {
	return "5.Primes"
}

func (s *ProstoSolver) eratoFind(n int) int {
	notPrime := make([]bool, n+1)

	cnt := 0
	for i := 2; i <= n; i++ {
		if notPrime[i] == false {
			cnt++
			for j := i * i; j <= n; j += i {
				notPrime[j] = true
			}
		}
	}

	return cnt
}

func (s *ProstoSolver) iterFind(n int) int {
	counter := 0
	for i := 2; i <= n; i++ {
		if isPrime(i) {
			counter++
		}
	}

	return counter
}

func isPrime(n int) bool {
	if n == 2 {
		return true
	}
	if n%2 == 0 {
		return false
	}
	sqrt := math.Sqrt(float64(n))
	for i := 3; i <= int(sqrt); i += 2 {
		if n%i == 0 {
			return false
		}
	}
	return true
}

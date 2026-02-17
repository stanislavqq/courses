package solver

import (
	"fmt"
	"strconv"

	"github.com/holiman/uint256"
)

type FibonachiSolver struct {
	alg string
}

func NewFibonachiSolver(alg string) *FibonachiSolver {
	switch alg {
	case "iter":
		fmt.Println("\nRun Iterative:")
	case "recur":
		fmt.Println("\nRun Recursive:")
	}

	return &FibonachiSolver{alg}
}

func (f *FibonachiSolver) Run(list []string) string {
	n, _ := strconv.Atoi(list[0])

	var res *uint256.Int

	switch f.alg {
	case "iter":
		res = f.IterFibo(n)
	case "recur":
		return f.RecurFibo(n).String()
	}

	return res.String()
}

func (f *FibonachiSolver) GetTestDir() string {
	return "4.Fibo"
}

// итеративный O(N) алгоритм поиска чисел Фибоначчи.
func (f *FibonachiSolver) IterFibo(n int) *uint256.Int {
	if n == 0 {
		return &uint256.Int{0}
	}
	if n == 1 || n == 2 {
		return &uint256.Int{1}
	}

	f1, f2 := &uint256.Int{1}, &uint256.Int{1}

	for i := 2; i < n; i++ {
		bigint := &uint256.Int{0}
		f3 := bigint.Add(f1, f2)
		f1 = f2
		f2 = f3
	}
	return f2
}

// рекурсивный O(2^N) алгоритм поиска чисел Фибоначчи.
func (f *FibonachiSolver) RecurFibo(n int) *uint256.Int {
	if n == 0 {
		return &uint256.Int{0}
	}
	if n == 1 || n == 2 {
		return &uint256.Int{1}
	}

	b := uint256.Int{0}
	return b.Add(f.RecurFibo(n-1), f.RecurFibo(n-2))

	//return big.NewInt(0).Add(f.RecurFibo(n-1), f.RecurFibo(n-2))
}

//9223372036854775807
//3736710778780434371
//354224848179261915075
//// 1 2 3 4 5 6 7  8  9 10 11 12 13 14 15 16 17 18 19 20
//// 1 1 2 3 5 8 13 21 34 55
//1129834378225399760317063637745866372944837190489040881513577643245534731167933137524219777458247745488503329541529737982917618975273928543637913029320511080393607160947067632276156828424897006419736620682555596286851200164878524757142799029763435331462543
//10^255

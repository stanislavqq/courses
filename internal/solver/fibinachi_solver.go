package solver

import (
	"math/big"
	"strconv"
)

type FibonachiSolver struct {
	alg string
}

func NewFibonachiSolver(alg string) *FibonachiSolver {
	return &FibonachiSolver{alg}
}

func (f *FibonachiSolver) Run(list []string) string {
	n, _ := strconv.Atoi(list[0])
	if n > 100 {
		return "0"
	}

	var res *big.Int

	switch f.alg {
	case "iter":
		res = f.IterFibo(n)
	case "recur":
		res = f.RecurFibo(n)
	}

	return res.String()
}

func (f *FibonachiSolver) GetTestDir() string {
	return "4.Fibo"
}

// итеративный O(N) алгоритм поиска чисел Фибоначчи.
func (f *FibonachiSolver) IterFibo(n int) *big.Int {
	if n == 0 {
		return big.NewInt(0)
	}
	if n == 1 || n == 2 {
		return big.NewInt(1)
	}

	var f1, f2 *big.Int = big.NewInt(1), big.NewInt(1)

	for i := 2; i < n; i++ {
		f3 := big.NewInt(0).Add(f1, f2)
		f1 = f2
		f2 = f3
	}
	return f2
}

// рекурсивный O(2^N) алгоритм поиска чисел Фибоначчи.
func (f *FibonachiSolver) RecurFibo(n int) *big.Int {
	if n == 0 {
		return big.NewInt(0)
	}
	if n == 1 || n == 2 {
		return big.NewInt(1)
	}

	return big.NewInt(0).Add(f.IterFibo(n-1), f.IterFibo(n-2))
}

//9223372036854775807
//3736710778780434371
//354224848179261915075
//// 1 2 3 4 5 6 7  8  9 10 11 12 13 14 15 16 17 18 19 20
//// 1 1 2 3 5 8 13 21 34 55
//1129834378225399760317063637745866372944837190489040881513577643245534731167933137524219777458247745488503329541529737982917618975273928543637913029320511080393607160947067632276156828424897006419736620682555596286851200164878524757142799029763435331462543
//10^255

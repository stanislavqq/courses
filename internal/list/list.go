package list

import (
	"container/list"
	"fmt"
	"strconv"
	"time"
)

type List[T any] interface {
	Put(v int)
	GetCap() int
	GetName() string
	GetRealloc() int
}

func run() {
	fmt.Println("Start")

	//+1 байт. Реализовать итеративный O(N) алгоритм возведения числа в степень.
	//+1 байт. Реализовать рекурсивный O(2^N) и итеративный O(N) алгоритмы поиска чисел Фибоначчи.
	//+1 байт. Реализовать алгоритм поиска количества простых чисел через перебор делителей, O(N^2).

	//test.New(&solver.PowerSolver{}).Run()

	//test.New(solver.NewFibonachiSolver("iter")).Run()
	//test.New(solver.NewFibonachiSolver("recur")).Run()

	//solver.NewProstoSolver().Run([]string{"10"})
	//test.New(solver.NewProstoSolver("iter")).Run()
	//test.New(solver.NewProstoSolver("erato")).Run()
	lists := make([]list.List[int], 3)

	for N := 100; N <= 1000000; N *= 10 {
		fmt.Println("N = " + strconv.Itoa(N))
		lists[0] = list.NewVectorList[int]()
		lists[1] = list.NewRangeList[int]()
		lists[2] = list.NewFactorList[int]()

		for i := 0; i < 3; i++ {
			watch := time.Now()
			putValues(lists[i], N)
			ellapsed := time.Now().Sub(watch)

			fmt.Printf("%s: %d %d мс\n", lists[i].GetName(), lists[i].GetRealloc(), ellapsed.Milliseconds())
		}
	}
}

func putValues(list list.List[int], n int) {
	for i := 0; i < n; i++ {
		list.Put(i)
	}
}

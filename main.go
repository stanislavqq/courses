package main

import (
	"fmt"

	"otus.1.2/internal/solver"
	"otus.1.2/internal/test"
)

//TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>

// ~6ч
func main() {
	fmt.Println("Start")

	//+1 байт. Реализовать итеративный O(N) алгоритм возведения числа в степень.
	//+1 байт. Реализовать рекурсивный O(2^N) и итеративный O(N) алгоритмы поиска чисел Фибоначчи.
	//+1 байт. Реализовать алгоритм поиска количества простых чисел через перебор делителей, O(N^2).

	//test.New(&solver.PowerSolver{}).Run()

	//test.New(solver.NewFibonachiSolver("iter")).Run()
	//test.New(solver.NewFibonachiSolver("recur")).Run()

	//solver.NewProstoSolver().Run([]string{"10"})
	//test.New(solver.NewProstoSolver("iter")).Run()
	test.New(solver.NewProstoSolver("erato")).Run()
}

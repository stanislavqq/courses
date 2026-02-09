package main

import (
	"fmt"

	"otus.1.2/internal/solver"
	"otus.1.2/internal/test"
)

//TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>

func main() {
	fmt.Println("Start")
	firstSolver := solver.FirstSolver{}
	testSolver := test.New(&firstSolver)
	testSolver.Run()
}

func Power(number int, pow int) int {
	res := number
	for i := 1; i < pow; i++ {
		res *= number
	}

	return number
}

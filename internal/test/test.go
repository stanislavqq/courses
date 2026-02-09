package test

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"otus.1.2/internal/solver"
)

type Test struct {
	solver solver.Solver
}

func New(solver solver.Solver) *Test {
	fmt.Println("Solver new")
	return &Test{solver: solver}
}

func (t *Test) Run() {
	fmt.Println("Solver run test")

	var iter int = 0
	for iter < 50 {
		fileIn := "./Tests/" + t.solver.GetTestDir() + "/test." + strconv.Itoa(iter) + ".in"
		fileOut := "./Tests/" + t.solver.GetTestDir() + "/test." + strconv.Itoa(iter) + ".out"

		fileTestIn, errIn := os.OpenFile(fileIn, os.O_RDONLY, os.ModePerm)
		if errIn != nil && errors.Is(errIn, os.ErrNotExist) {
			fmt.Println("EOF")
			return
		}
		defer fileTestIn.Close()

		fileTestOut, errOut := os.OpenFile(fileOut, os.O_RDONLY, os.ModePerm)
		if errOut != nil && errors.Is(errOut, os.ErrNotExist) {
			fmt.Println("EOF")
			return
		}
		defer fileTestOut.Close()

		input := t.readAllLines(fileTestIn)
		output := t.readAllLines(fileTestOut)

		watch := time.Now()
		x := t.solver.Run(input)

		elapsedMs := time.Now().Sub(watch)

		fmt.Printf("(~%d.%d sec.) - ", elapsedMs.Milliseconds()/1000, elapsedMs.Milliseconds()%1000)

		if x == output[0] {
			fmt.Printf("Тест %s OK: %s\n", strconv.Itoa(iter), x)
		} else {
			fmt.Printf("Тест %s ошибка: %s ожидалось: %s\n", strconv.Itoa(iter), x, output[0])
		}
		iter++
	}
}

func (t *Test) openFileTest(path string) {

}

func (t *Test) readAllLines(file *os.File) []string {
	data := make([]byte, 256)
	result := make([]string, 0)

	n, err := file.Read(data)
	if err == io.EOF {
		return result
	}

	splited := strings.Split(strings.Trim(string(data[:n]), "\n"), "\n")

	for _, v := range splited {
		result = append(result, strings.Trim(v, "\r"))
	}

	return result
}

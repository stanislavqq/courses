package solver

type Solver interface {
	Run(list []string) string
	GetTestDir() string
}

package list

type FactorList[T any] struct {
	items   []T
	count   int
	realloc int
}

func NewFactorList[T any]() *FactorList[T] {
	return &FactorList[T]{count: 1}
}

func (l *FactorList[T]) Put(value T) {
	if l.count < len(l.items) {
		l.items[l.count-1] = value
		l.count++
	} else {
		l.realloc++
		nList := make([]T, l.count*2)
		copy(nList, l.items)
		nList[l.count] = value
		l.count++
		l.items = nList
	}

}

func (l *FactorList[T]) GetCap() int {
	return cap(l.items)
}

func (l *FactorList[T]) GetName() string {
	return "FactorList"
}

func (l *FactorList[T]) GetRealloc() int {
	return l.realloc
}

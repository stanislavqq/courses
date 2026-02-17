package list

type RangeList[T any] struct {
	items   []T
	count   int
	realloc int
}

func NewRangeList[T any]() *RangeList[T] {
	return &RangeList[T]{count: 1}
}

func (l *RangeList[T]) Put(value T) {
	if l.count < len(l.items) {
		l.items[l.count-1] = value
		l.count++
	} else {
		l.realloc++
		nList := make([]T, l.count+100)
		copy(nList, l.items)
		nList[l.count] = value
		l.count++
		l.items = nList
	}

}

func (l *RangeList[T]) GetCap() int {
	return cap(l.items)
}

func (l *RangeList[T]) GetName() string {
	return "RangeList"
}

func (l *RangeList[T]) GetRealloc() int {
	return l.realloc
}

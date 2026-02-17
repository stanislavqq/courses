package list

type VectorList[T any] struct {
	items   []T
	count   int
	realloc int
}

func NewVectorList[T any]() *VectorList[T] {
	return &VectorList[T]{count: 1}
}

func (l *VectorList[T]) Put(value T) {
	if l.count < len(l.items) {
		l.items[l.count-1] = value
		l.count++
	} else {
		l.realloc++
		nList := make([]T, l.count+1)
		copy(nList, l.items)
		nList[l.count] = value
		l.count++
		l.items = nList
	}

}

func (l *VectorList[T]) GetCap() int {
	return cap(l.items)
}

func (l *VectorList[T]) GetName() string {
	return "VectorList"
}

func (l *VectorList[T]) GetRealloc() int {
	return l.realloc
}

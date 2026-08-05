package main

import "fmt"

type List[T any] struct {
	next *List[T]
	val  T
}

func (l *List[T]) printVal() {
	for n := l; n != nil; n = n.next {
		fmt.Println(n.val)
	}
}

func main() {
	third := &List[int]{nil, 3}
	second := &List[int]{third, 2}
	first := &List[int]{second, 1}

	first.printVal()
}
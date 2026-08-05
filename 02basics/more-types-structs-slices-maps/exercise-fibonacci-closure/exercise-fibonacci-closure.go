package main

import "fmt"

func fibonacci() func() int {
	n_0, n_1 := 0, 1
	return func() int {
		result := n_0
		n_0 = n_1
		n_1 += result
		return result
	}
}

func main() {
	f := fibonacci()
	for range 11 {
		fmt.Println(f())
	}
}

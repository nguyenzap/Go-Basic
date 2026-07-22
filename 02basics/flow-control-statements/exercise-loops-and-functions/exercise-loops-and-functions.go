package main

import (
	"fmt"
	"math"
)

func Sqrt(x float64) float64 {
	z := 1.0
	for i := 0; i < 100; i++ {
		var correction float64 = (z*z - x) / (2 * z)
		if math.Abs(correction) < 0.0000000000001 {
			break
		}
		z -= correction
	}
	return z
}

func main() {
	fmt.Println(Sqrt(25))
}

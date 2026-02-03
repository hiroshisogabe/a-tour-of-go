package main

import (
	"fmt"
)

func Sqrt(x float64) float64 {
	z := float64(1)

	for i, lastZ := 0, 0.0; lastZ != z && i < 10; i++ {
		lastZ = z
		z -= (z*z - x) / (2 * z)

		// Print the iteration number, current z value, and last z value
		// fmt.Println(i, "> ", "z =", z, "[", lastZ, "]")
	}

	return z
}

func main() {
	fmt.Println(Sqrt(10))
}

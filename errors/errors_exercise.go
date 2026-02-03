package main

import (
	"fmt"
)

type ErrNegativeSqrt float64

func (e ErrNegativeSqrt) Error() string {
	// Why do we need to convert e > fmt.Sprint(float64(e)) ???
	// return fmt.Sprintf("cannot Sqrt negative number: %v", e)
	return fmt.Sprintf("cannot Sqrt negative number: %v", fmt.Sprint(float64(e)))
}

/*
 * Copied from earlier exercise "loop_and_functions" with the following changes:
 * - added the "error" in the func return type and value
 * - added the "if" condition to return the error
 * - commented the fmt.Println
 */
func Sqrt(x float64) (float64, error) {
	if x < 0 {
		return 0, ErrNegativeSqrt(x)
	}

	z := float64(1)

	// fmt.Println("initial z =", z)

	for i, lastZ := 0, 0.0; lastZ != z && i < 10; i++ {
		lastZ = z
		z -= (z*z - x) / (2 * z)

		// fmt.Println(i, "> ", "z =", z, "[", lastZ, "]")
	}

	return z, nil
}

// Template provided

// func Sqrt(x float64) (float64, error) {
// 	return 0, nil
// }

func main() {
	fmt.Println(Sqrt(2))
	fmt.Println(Sqrt(-2))
}

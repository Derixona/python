package main

import "fmt"

func day3() {

	comp1 := complex(2, 3)
	comp2 := 4 + 5i
	comp3 := comp1 + comp2

	fmt.Println(comp3) // regular number can't perform normal maths with imaginary numbers.
	re := real(comp3)
	img := imag(comp3)
	fmt.Println(re, img)
}

package main

import "fmt"

func loOp() {

	sum := 0
	// simple loop in Go
	for i := 0; i < 10; i++ {
		sum += i

		fmt.Printf("i is : %d and sum is %d\n", i, sum)
	}
	fmt.Println("sum:", sum)
}


//Difference in a square

package main

import "fmt"

//Find the total value of n by multiplying n by n + 1 / 2.
func SquareOfSum(n int) int {
	sum_n := n * (n + 1) /2
	multiply := sum_n * sum_n
	return multiply
}

//SumOfSquares finds the next number (n+1) doubles it and multiply the (n, n+1, n + n + 1) to get the final value.
func SumOfSquares(n int) int {
	next_n := n + 1
	double_n := n + n + 1
	multiple := n * next_n * double_n
	return multiple / 6
}

//Difference finds the difference of n be subtracting (SquareOfSum - SumOfSquares ) 
func Difference(SquareOfSum, SumOfSquares int) int {
    return  SquareOfSum - SumOfSquares
	panic("Please implement the Difference function")
}


func main() {
	n := 5
	sum := SquareOfSum(n)
	multiply:=SumOfSquares(n)
	difference:= Difference(sum, multiply)
	fmt.Println(difference)

}
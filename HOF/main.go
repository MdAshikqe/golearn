package main

import "fmt"

func calculate(x int, y int, operation func(a int, b int) int) int {
	return operation(x, y)
}

func multiplyBy(factor int) func(int) int {
	return func(x int) int {
		return x * factor
	}
}

func main() {
	// add := func(a int, b int) int {
	// 	return a + b
	// }
	// fmt.Println(calculate(2, 101, add))

	double := multiplyBy(2)
	triple := multiplyBy(3)

	fmt.Println(double(10))
	fmt.Println(triple(30))
}

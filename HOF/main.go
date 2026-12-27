package main

import "fmt"

func calculate(x int, y int, operation func(a int, b int) int) int {
	return operation(x, y)
}

func main() {
	add := func(a int, b int) int {
		return a + b
	}
	fmt.Println(calculate(2, 101, add))
}

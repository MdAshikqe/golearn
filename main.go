package main

import "fmt"

func main() {
	// Your code here
	sugar := 4
	coffeMade := func() {
		coffe := "capasino"
		sugar := 6
		fmt.Printf("making %s with %d sopn of sugar \n", coffe, sugar)
		fmt.Println("Value of inside sugar", sugar)
	}
	coffeMade()

	fmt.Println("Value of outer sugar", sugar)
}

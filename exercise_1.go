package main

import "fmt"

func main() {
	// To print all numbers we use for loop to print i value 1 to 20
	for i := 1; i <= 20; i++ {
		if i%2 == 0 {
			fmt.Printf("%d is EVEN\n", i) // we use if else statemnet to check even or odd condition
		} else {
			fmt.Printf("%d is ODD\n", i)
		}
	}
}

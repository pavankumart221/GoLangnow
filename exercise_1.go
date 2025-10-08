package main

import "fmt"

func main() {
	// To print all numbers we use for loop to print i value 1 to 20
	for i := 1; i <= 20; i++ {
		// we use if else statemnet to check even or odd condition
		if i%2 == 0 {
			fmt.Printf("%d is Even\n", i)
		} else {
			fmt.Printf("%d is Odd\n", i)
		}
	}
}

package main

import "fmt"

func main() {
	slicenum := []int{10, 23, 45, 12, 34, 56, 78}
	total := 0
	max := slicenum[0]
	min := slicenum[0]
	fmt.Println(slicenum)

	for _, value := range slicenum {

		total = total + value

		if value > max {
			max = value

		}
		if value < min {
			min = value
		}

	}
	fmt.Printf("the sum of all elements in slice %d\n", total)
	fmt.Printf("maximum value %d\n", max)
	fmt.Printf("minumum value %d\n", min)
}

package main

import "fmt"

func main() {
	numbers := []int{12, 34, 56, 78, 90, 11}

	var search_num int
	fmt.Scan(&search_num)
	found := false
	for i, value := range numbers {
		if value == search_num {
			fmt.Printf("Number found at index %d\n", i)
			found = true
			break
		}

	}
	if !found {
		fmt.Print("Number not found")
	}
}

//time complexity of input if found at index 1 is = O(1)
// is found at last index = O(n)
// the algoritham check the code by moving from one by one because its a small data with no extra data structures

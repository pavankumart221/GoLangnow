package main

import "fmt"

// Function to calculate the average of all elements in array
func findAverage(arr [10]int) float64 {
	sum := 0
	for _, value := range arr {
		sum += value
	}
	return float64(sum) / float64(len(arr))
}

// Function to count how many numbers are greater than the average
func countGreaterThanAverage(arr [10]int, avg float64) int {
	count := 0
	for _, value := range arr {
		if float64(value) > avg {
			count++
		}
	}
	return count
}

func main() {
	var Numarray [10]int

	fmt.Println("Enter 10 integers:")

	for i := 0; i < 10; i++ {
		fmt.Printf("Enter number %d: ", i+1)
		fmt.Scan(&Numarray[i])
	}

	avg := findAverage(Numarray)

	count := countGreaterThanAverage(Numarray, avg)

	fmt.Printf("\nAverage of numbers: %.2f\n", avg)
	fmt.Printf("Numbers greater than average: %d\n", count)
}

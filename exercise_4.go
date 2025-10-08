package main

import "fmt"

func main() {
	// Create a slice of strings
	fruits := []string{"apple", "banana", "orange", "grapes", "mango"}

	fmt.Println("Original slice:", fruits)

	// Append a new fruit "kiwi"
	fruits = append(fruits, "kiwi")
	fmt.Println("After appending kiwi:", fruits)

	// Remove "orange" using a for loop
	var updatedFruits []string
	for _, fruit := range fruits {
		if fruit != "orange" {
			updatedFruits = append(updatedFruits, fruit)
		}
	}

	// Print the final slice
	fmt.Println("After removing orange:", updatedFruits)
}

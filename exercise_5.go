package main

import "fmt"

func main() {
	students := map[string]int{"A": 85, "B": 78, "C": 92, "D": 60}

	for Studentname, score := range students {
		fmt.Printf("Student %s: %d\n", Studentname, score)
	}
	highestName := ""
	highestScore := 0
	for name, score := range students {
		if score > highestScore {
			highestScore = score
			highestName = name
		}
	}
	fmt.Printf("\nHighest Score: %d by Student %s\n", highestScore, highestName)
	students["E"] = 88
	fmt.Println("\nAdded new student E with score 88")
	_, ok := students["C"]
	if ok {
		fmt.Println("\nStudent C exists")
	} else {
		fmt.Println("\nStudent C does not exist in the map")
	}
	fmt.Println(students)
}

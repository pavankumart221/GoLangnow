package main

import "fmt"

func main() {
	productname := []string{"Laptop", "Mouse", "Keyboard", "Monitor"}
	stock := make(map[string]int)

	// init stock for each product
	for _, item := range productname {
		stock[item] = 0
	}

	for {
		fmt.Println("\nPlease select an option")
		fmt.Println("1 - ADD STOCK")
		fmt.Println("2 - REDUCE STOCK")
		fmt.Println("3 - View inventory")
		fmt.Println("4 - Exit")
		choice := 0
		fmt.Print("Enter choice: ")
		fmt.Scan(&choice)

		switch choice {
		case 1:
			name := ""
			count := 0
			fmt.Print("Enter product name: ")
			fmt.Scan(&name)
			fmt.Print("Enter stock count to add: ")
			fmt.Scan(&count)

			if _, ok := stock[name]; ok {
				stock[name] += count
				fmt.Printf("%d of %s added to inventory. Total stock: %d\n", count, name, stock[name])
			} else {
				fmt.Println("INVALID PRODUCT NAME")
			}

		case 2:
			name := ""
			count := 0
			fmt.Print("Enter product name: ")
			fmt.Scan(&name)
			fmt.Print("Enter stock count to reduce: ")
			fmt.Scan(&count)

			if _, ok := stock[name]; ok {
				if stock[name] >= count {
					stock[name] -= count
					fmt.Printf("%d of %s reduced. Remaining stock: %d\n", count, name, stock[name])
				} else {
					fmt.Println("Not enough stock to reduce that amount.")
				}
			} else {
				fmt.Println("INVALID PRODUCT NAME")
			}

		case 3:
			fmt.Println("\nAll products and stock count:")
			for _, product := range productname {
				fmt.Printf("%s - %d\n", product, stock[product])
			}

		case 4:
			fmt.Println("Exiting Inventory")
			return

		default:
			fmt.Println("Invalid choice")
		}
	}
}

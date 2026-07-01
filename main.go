package main

import "fmt"

func add(a, b float64) float64 {
	return a + b
}
func subtract(a, b float64) float64 {
	return a - b
}
func multiply(a, b float64) float64 {
	return a * b
}
func divide(a, b float64) float64 {
	return a / b
}

func main() {
	for {
		var num1, num2 float64
		fmt.Println("\n=======CALCULATOR!=======")
		fmt.Println("Choose an operation!")
		fmt.Println("1. Addition")
		fmt.Println("2. Subtraction")
		fmt.Println("3. Multiplication")
		fmt.Println("4. Division")
		fmt.Println("5. Exit")

		var choice int
		fmt.Print("Enter your choice: ")
		fmt.Scan(&choice)

		if choice == 5 {
			fmt.Println("Exiting the calculator. Goodbye!")
			break
		}

		if choice < 1 || choice > 5 {
			fmt.Println("Invalid choice.")
			continue
		}

		fmt.Print("Enter first number: ")
		fmt.Scan(&num1)
		fmt.Print("Enter second number: ")
		fmt.Scan(&num2)

		switch choice {
		case 1:
			fmt.Printf("Result: %g\n", add(num1, num2))
		case 2:
			fmt.Printf("Result: %g\n", subtract(num1, num2))
		case 3:
			fmt.Printf("Result: %g\n", multiply(num1, num2))
		case 4:
			if num2 != 0 {
				fmt.Printf("Result: %g\n", divide(num1, num2))
			} else {
				fmt.Println("Error: Division by zero is not allowed.")
			}

		}
	}
}

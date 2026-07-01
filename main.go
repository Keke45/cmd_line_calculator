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
	var num1, num2 float64
	fmt.Println("CALCULATOR!")
	fmt.Println("Choose an operation!")
	fmt.Println("1. Addition")
	fmt.Println("2. Subtraction")
	fmt.Println("3. Multiplication")
	fmt.Println("4. Division")

	var choice int
	fmt.Print("Enter your choice (1-4): ")
	fmt.Scan(&choice)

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
	default:
		fmt.Println("Invalid choice. Please enter a number between 1 and 4.")
	}
}

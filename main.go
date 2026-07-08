package main

import (
	"errors"
	"fmt"
)

func showMenu() {
	fmt.Println("\n=======CALCULATOR!=======")
	fmt.Println("Choose an operation!")
	fmt.Println("1. Addition")
	fmt.Println("2. Subtraction")
	fmt.Println("3. Multiplication")
	fmt.Println("4. Division")
	fmt.Println("5. Exit")
}

func getChoice() (int, error) {
	var choice int
	fmt.Print("Enter your choice: ")
	_, err := fmt.Scan(&choice)
	if err != nil {
		return 0, errors.New("Invalid input")
	}
	return choice, nil
}

func getNumbers() (float64, float64, error) {
	var num1, num2 float64
	fmt.Print("Enter first number: ")
	_, err := fmt.Scan(&num1)
	if err != nil {
		return 0, 0, errors.New("Invalid input for first number")
	}
	fmt.Print("Enter second number: ")
	_, err = fmt.Scan(&num2)
	if err != nil {
		return 0, 0, errors.New("Invalid input for second number")
	}
	return num1, num2, nil
}

func add(a, b float64) float64 {
	return a + b
}
func subtract(a, b float64) float64 {
	return a - b
}
func multiply(a, b float64) float64 {
	return a * b
}
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("Cannot divide by zero")
	}
	return a / b, nil
}

func main() {
	for {
		showMenu()
		choice, err := getChoice()
		if err != nil {
			fmt.Println(err)
			continue
		}

		if choice == 5 {
			fmt.Println("Exiting the calculator. Goodbye!")
			break
		}

		if choice < 1 || choice > 5 {
			fmt.Println("Invalid choice.")
			continue
		}

		num1, num2, err := getNumbers()
		if err != nil {
			fmt.Println(err)
			continue
		}

		switch choice {
		case 1:
			fmt.Printf("Result: %g\n", add(num1, num2))
		case 2:
			fmt.Printf("Result: %g\n", subtract(num1, num2))
		case 3:
			fmt.Printf("Result: %g\n", multiply(num1, num2))
		case 4:
			result, err := divide(num1, num2)
			if err != nil {
				fmt.Println(err)
				continue
			}
			fmt.Printf("Result: %g\n", result)

		}
	}
}

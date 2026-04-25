package main

import (
	"fmt"
)

func calculate_profit()  {
	var salary, expenses, tax_rate float64

	fmt.Print("Enter your salary: ")
	fmt.Scanln(&salary)

	fmt.Print("Enter your expenses: ")
	fmt.Scanln(&expenses)

	fmt.Print("Enter your tax rate (as a percentage): ")
	fmt.Scanln(&tax_rate)

	profit := salary - expenses - (salary * tax_rate / 100)
	fmt.Printf("Your profit is: %.2f\n", profit)
}
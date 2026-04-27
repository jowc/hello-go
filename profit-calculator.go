package main

import (
	"fmt"
)

func calculate_profit()  {
	calculate_profit_from_user_input()
}

func collect_salary() float64 {
	var salary float64
	fmt.Println("Enter your salary: ")
	fmt.Scanln(&salary)
	return salary
}

func collect_expenses() float64 {
	var expenses float64
	fmt.Println("Enter your expenses: ")
	fmt.Scanln(&expenses)
	return expenses
}

func collect_tax_rate() float64 {
	var tax_rate float64
	fmt.Println("Enter your tax rate (as a percentage): ")
	fmt.Scanln(&tax_rate)
	return tax_rate
}

func calculate_profit_from_user_input() {
	salary := collect_salary()
	expenses := collect_expenses()
	tax_rate := collect_tax_rate()
	profit := salary - expenses - (salary * tax_rate / 100)
	fmt.Printf("Your profit is: %.2f\n", profit)
}
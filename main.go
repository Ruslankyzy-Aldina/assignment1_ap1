package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/Ruslankyzy-Aldina/assignment1/bank"
	"github.com/Ruslankyzy-Aldina/assignment1/company"
	"github.com/Ruslankyzy-Aldina/assignment1/library"
	"github.com/Ruslankyzy-Aldina/assignment1/shapes"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("=== Assignment 1 ===")
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Exit")
		fmt.Print("> ")

		switch readLine(reader) {
		case "1":
			library.RunMenu(os.Stdin, os.Stdout)
		case "2":
			shapes.PrintShapes(os.Stdout, shapes.ExampleShapes())
		case "3":
			runCompanyDemo()
		case "4":
			bank.RunMenu(os.Stdin, os.Stdout)
		case "0":
			return
		default:
			fmt.Println("Error: unknown menu option")
		}
	}
}

func runCompanyDemo() {
	companyData := company.NewCompany()
	_ = companyData.AddEmployee(1, company.FullTimeEmployee{
		ID:            1,
		Name:          "Alice",
		MonthlySalary: 3000,
	})
	_ = companyData.AddEmployee(2, company.PartTimeEmployee{
		ID:          2,
		Name:        "Bob",
		HourlyRate:  20,
		HoursWorked: 80,
	})
	companyData.ListEmployees()
}

func readLine(reader *bufio.Reader) string {
	line, err := reader.ReadString('\n')
	if err != nil {
		return strings.TrimSpace(line)
	}
	return strings.TrimSpace(line)
}

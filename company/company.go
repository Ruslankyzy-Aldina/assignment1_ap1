package company

import (
	"fmt"
	"io"
	"os"
	"sort"
)

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Full-time employee %d: %s, monthly salary: %.2f", e.ID, e.Name, e.MonthlySalary)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Part-time employee %d: %s, hourly rate: %.2f, hours worked: %.2f",
		e.ID, e.Name, e.HourlyRate, e.HoursWorked)
}

type Company struct {
	Employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{Employees: make(map[uint64]Employee)}
}

func (c *Company) AddEmployee(id uint64, employee Employee) error {
	if _, exists := c.Employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}

	c.Employees[id] = employee
	return nil
}

func (c *Company) ListEmployees() {
	c.ListEmployeesTo(nil)
}

func (c *Company) ListEmployeesTo(out io.Writer) {
	if out == nil {
		out = os.Stdout
	}

	ids := make([]uint64, 0, len(c.Employees))
	for id := range c.Employees {
		ids = append(ids, id)
	}

	sort.Slice(ids, func(i, j int) bool {
		return ids[i] < ids[j]
	})

	for _, id := range ids {
		fmt.Fprintln(out, c.Employees[id].GetDetails())
	}
}

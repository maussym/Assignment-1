package company

import "fmt"

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	Name          string
	MonthlySalary int
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("%s | full-time | %d KZT/month", e.Name, e.MonthlySalary)
}

type PartTimeEmployee struct {
	Name       string
	HourlyRate int
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("%s | part-time | %d KZT/hour", e.Name, e.HourlyRate)
}

type Company struct {
	employees map[uint64]Employee
}

func (c *Company) AddEmployee(id uint64, employee Employee) {
	if c.employees == nil {
		c.employees = make(map[uint64]Employee)
	}
	c.employees[id] = employee
}

func (c *Company) ListEmployees() {
	for id, employee := range c.employees {
		fmt.Printf("%d | %s\n", id, employee.GetDetails())
	}
}

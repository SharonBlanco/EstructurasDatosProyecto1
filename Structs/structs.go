package Structs

// DoubleLinkedList struct
type Node struct {
	Element any
	Prev    *Node
	Next    *Node
}

// Employee struct
type Employee struct {
	Name          string
	Age           byte
	Turn          string
	Experience    byte
	Headship      string
	Job           Job
	SalaryPerHour float64
	Salary        Salary
}

// Boss struct
type Boss struct {
	Name       string
	Field      string
	Experience byte
}

// Job struct
type Job struct {
	Typeof string
	Field  string
	Boss   *Node
}

// Salary struct
type Salary struct {
	ListSalary *Node
}

// SalaryPerMonth struct
type SalaryPerMonth struct {
	month                string
	normalWorkedHours    int
	extraWorkedHours     byte
	fixedDaysHoursWorked byte
	daysWorked           byte
	fixedDaysWorked      byte
}

// Suply struct
type Suply struct {
	Name   string
	amount int
}

// Product struct
type Product struct {
	Name              string
	FabricationNumber int
	State             byte
}

package Functions

import (
	"IProyectoEstructurasDeDatos/Structs"
	"fmt"
)

/*
Inserts employees by two criteria,
Takes in the employee information
*/

func InsertInOrder(f func(*Structs.Node, *Structs.Node) bool, List **Structs.Node, name string, age byte,
	turn string, experience byte, headship string, typeof string, field string, boss *Structs.Node,
	salaryPerHour float64) {
	var curr *Structs.Node
	curr = *List
	//Job instance creation
	newJob := Structs.Job{
		Typeof: typeof,
		Field:  field,
		Boss:   boss,
	}
	//Employee instance creation
	newEmployee := Structs.Employee{
		Name:          name,
		Age:           age,
		Turn:          turn,
		Experience:    experience,
		Headship:      headship,
		Job:           newJob,
		SalaryPerHour: salaryPerHour,
		Salary: Structs.Salary{
			ListSalary: nil,
		},
	}
	//Node creation
	newNode := &Structs.Node{
		Element: newEmployee,
		Prev:    nil,
		Next:    nil,
	}
	//Case if the list is empty
	if curr == nil || f(newNode, curr) {
		newNode.Next = *List
		if curr != nil {
			(*List).Prev = newNode
		}
		*List = newNode
		return
	}
	//Case if the list is not empty
	for curr.Next != nil && f(curr.Next, newNode) {
		curr = curr.Next
	}
	newNode.Next = curr.Next
	if curr.Next != nil {
		curr.Next.Prev = newNode
	}
	curr.Next = newNode
	newNode.Prev = curr
}

/*
Compares employees names,
Takes in two variables of type *Node,
Returns a boolean
*/
func AddFirst(list **Structs.Node, data any) {
	nn := Structs.Node{data, nil, nil}

	if *list == nil {
		*list = &nn
	} else {
		nn.Next = *list
		(*list).Prev = &nn
		*list = &nn
	}
}

/*
Compares employees names,
Takes in two variables of type *Node,
Returns a boolean
*/
func ByName(A, B *Structs.Node) bool {
	if A.Element.(Structs.Employee).Name < B.Element.(Structs.Employee).Name {
		return true
	}
	return false
}

/*
Compares employees ages,
Takes in two variables of type *Node,
Returns a boolean
*/
func ByAge(a, b *Structs.Node) bool {
	if a.Element.(Structs.Employee).Name < b.Element.(Structs.Employee).Name {
		return true
	}
	return false
}

/*
Looks for an individual in a list by name,
Takes in the person's name,
Returns the node
*/
func SearchByName(List *Structs.Node, name string) *Structs.Node {
	temp := List
	//Identify the type of the node
	switch temp.Element.(type) {
	//If it is Boss
	case Structs.Boss:
		for temp != nil {
			if temp.Element.(Structs.Boss).Name == name {
				return temp
			}
			temp = temp.Next
		}
		return nil
	//If it is Employee
	case Structs.Employee:
		for temp != nil {
			if temp.Element.(Structs.Employee).Name == name {
				return temp
			}
			temp = temp.Next
		}
		return nil
	//If it is Suply
	case Structs.Suply:
		for temp != nil {
			if temp.Element.(Structs.Suply).Name == name {
				return temp
			}
			temp = temp.Next
		}
		return nil
	//If it is Product
	case Structs.Product:
		for temp != nil {
			if temp.Element.(Structs.Product).Name == name {
				return temp
			}
			temp = temp.Next
		}
		return nil
	default:
		return nil
	}
}

/*
Remove a node from a list of nodes,
Takes in the node and the list
*/
func Remove(list **Structs.Node, node *Structs.Node) {
	var temp = node

	if temp != nil {
		if (*temp).Prev == nil {
			if (*temp).Next == nil {
				list = nil
			} else {
				(*temp).Next.Prev = nil
				*list = (*temp).Next
			}
		} else {
			if (*temp).Next == nil {
				(*temp).Prev.Next = nil
			} else {
				(*temp).Prev.Next = (*temp).Next
				(*temp).Next.Prev = (*temp).Prev
			}
		}
	} else {
		fmt.Println("Cannot delete from empty list!!!")
	}
}

/*
Prints the nodes in a list,
Takes in a list,
*/

func PrintList(Nodo *Structs.Node) {
	curr := Nodo
	if curr == nil {
		return
	}
	switch curr.Element.(type) {
	case Structs.Employee:
		//In case it is an Employee Structure
		for curr != nil {
			fmt.Print("Name: ", curr.Element.(Structs.Employee).Name)
			fmt.Print("\nAge: ", curr.Element.(Structs.Employee).Age)
			fmt.Print("\nTurn: ", curr.Element.(Structs.Employee).Turn)
			fmt.Print("\nExperience: ", curr.Element.(Structs.Employee).Experience)
			fmt.Print("\nHeadShip: ", curr.Element.(Structs.Employee).Headship)
			fmt.Print("\nJob type: ", curr.Element.(Structs.Employee).Job.Typeof)
			fmt.Print("\nJob Field: ", curr.Element.(Structs.Employee).Job.Field)
			if curr.Element.(Structs.Employee).Job.Boss != nil {
				fmt.Print("\nBoss: ", curr.Element.(Structs.Employee).Job.Boss.Element.(Structs.Boss).Name, "\n")
			}
			curr = curr.Next
			fmt.Println("-----------------------")
		}
	case Structs.Boss:
		//In case it is a Boss Structure
		for curr != nil {
			fmt.Print("Name: ", curr.Element.(Structs.Boss).Name, "\n:Field: ",
				curr.Element.(Structs.Boss).Field, "\nExperience: ",
				curr.Element.(Structs.Boss).Experience, "\n")
			curr = curr.Next
			fmt.Println("-----------------------")
		}
	case Structs.Suply:
		//In case it is a Suply Structure
		for curr != nil {
			fmt.Print("Name: ", curr.Element.(Structs.Boss).Name, "\n:Field: ",
				curr.Element.(Structs.Boss).Field, "\nExperience: ",
				curr.Element.(Structs.Boss).Experience, "\n")
			curr = curr.Next
			fmt.Println("-----------------------")
		}
	case Structs.Product:
		//In case it is a Product Structure
		for curr != nil {
			fmt.Print("Name: ", curr.Element.(Structs.Product).Name, "\n:Fabrication number: ",
				curr.Element.(Structs.Product).FabricationNumber, "\nState: ",
				curr.Element.(Structs.Product).State, "\n")
			curr = curr.Next
			fmt.Println("-----------------------")
		}
	}
}

/*
Allows to edit the employees information,
Takes in the employees list and the employee's name,
*/
func EditEmployeesInformation(ListEmployees *Structs.Node, name string, feature string) {
	temp := ListEmployees
	for temp != nil {
		if temp.Element.(Structs.Employee).Name == name {
			break
		}
		temp = temp.Next
	}
	employee := temp.Element.(Structs.Employee)
	if feature == "name" {
		//If the feature to change is the name
		var name string
		fmt.Println("Input the new name")
		fmt.Scan(&name)
		employee.Name = name
		temp.Element = employee
	} else if feature == "age" {
		//If the feature to change is the age
		var age byte
		fmt.Println("Input the new age")
		fmt.Scan(&age)
		employee.Age = age
		temp.Element = employee
	} else if feature == "turn" {
		//If the feature to change is the turn
		var turn string
		fmt.Println("Input the new turn")
		fmt.Scan(&turn)
		employee.Turn = turn
		temp.Element = employee
	} else if feature == "experience" {
		//If the feature to change is the experience
		var experience byte
		fmt.Println("Input the new experience")
		fmt.Scan(&experience)
		employee.Experience = experience
		temp.Element = employee
	} else if feature == "headship" {
		//If the feature to change is the headship
		var headship string
		fmt.Println("Input the new headship")
		fmt.Scan(&headship)
		employee.Headship = headship
		temp.Element = employee
	} else if feature == "job" {
		//If the feature to change is the job
		var typeOfJob string
		fmt.Println("Input the new type of job")
		fmt.Scan(&typeOfJob)
		employee.Job.Typeof = typeOfJob
		var field string
		fmt.Println("Input the new field")
		fmt.Scan(&field)
		employee.Job.Field = field
		//var bossName string
		//fmt.Println("Input the boss name")
		//fmt.Scan(&bossName)
		//employee.Job.Boss = SearchByName(ListBosses, bossName)
		//temp.Element = employee
	} else if feature == "salaryPerHour" {
		//If the feature to change is the salary per hour
		var salaryPerHour float64
		fmt.Println("Input the new headship")
		fmt.Scan(&salaryPerHour)
		employee.SalaryPerHour = salaryPerHour
		temp.Element = employee
	} else {
		fmt.Println("This feature doesn't exist")
	}
}

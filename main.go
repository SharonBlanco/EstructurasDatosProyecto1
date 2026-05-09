package main

import (
	"IProyectoEstructurasDeDatos/Functions"
	"IProyectoEstructurasDeDatos/Structs"
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Lists needed
var ListEmployees *Structs.Node
var ListBosses *Structs.Node
var ListProducts *Structs.Node
var ListSuplies *Structs.Node

func main() {
	//Add data
	Functions.AddFirst(&ListBosses, Structs.Boss{"Ania", "Produccion", 39})
	Functions.InsertInOrder(Functions.ByName, &ListEmployees, "Sharon", 19,
		"ududu", 14, "License", "Production", "Production", Functions.SearchByName(ListBosses, "Ania"), 23.5)
	//Functions.AddFirst(&ListBosses, Structs.Boss{"Ania", "Produccion", 39})
loop:
	for {
		//Cycle to perform the program
		fmt.Println("Menu\n", "1. For adding a new employee\n", "0. To end the program\n")
		var option byte
		_, err := fmt.Scanln(&option)
		//Check if there is not an error
		if err != nil {
			fmt.Println("Invalid age. Please enter a number.")
			continue
		}
		switch option {
		//If option equals to 1
		case 1:
			for {
				var option2 byte
				userInput := bufio.NewReader(os.Stdin)
				//Add option second menu
				fmt.Println("1. For adding it by name\n", "2. For adding it by age\n")
				_, err := fmt.Scanln(&option2)
				//Check if there is not an error
				if err != nil || option2 < 0 {
					fmt.Println("Invalid input. Please enter a number.")
					userInput.ReadString('\n')
					continue
				}
				for {
					fmt.Println("Enter the respective information")
					//Enter the name
					fmt.Print("Name: ")
					name, _ := userInput.ReadString('\n')
					name = strings.TrimSpace(name)
					//Enter the age
					var age byte
					fmt.Print("Age: ")
					_, err = fmt.Scan(&age)
					//Check if there is not an error
					if err != nil || age <= 0 {
						fmt.Println("Invalid age. Please enter a number.")
						userInput.ReadString('\n')
						continue
					}
					//Enter the turn
					var turn string
					fmt.Print("Turn: ")
					_, err = fmt.Scan(&turn)
					//Enter the experience
					var experience byte
					fmt.Print("Experience: ")
					_, err = fmt.Scan(&experience)
					//Check if there is not an error
					if err != nil || experience <= 0 {
						fmt.Println("Invalid experience. Please enter a number.")
						userInput.ReadString('\n')
						continue
					}
					//Enter the headship
					var headship string
					fmt.Print("Headship: ")
					_, err = fmt.Scan(&headship)
					//Enter the type of job
					var typeof string
					fmt.Print("Type of job: ")
					_, err = fmt.Scan(&typeof)
					//Enter the field
					var field string
					fmt.Print("Field: ")
					_, err = fmt.Scan(&headship)
					//Enter the boss' name
					var bossName string
					fmt.Print("Boss name: ")
					userInput.ReadString('\n')
					bossName, _ = userInput.ReadString('\n')
					bossName = strings.TrimRight(bossName, "\r\n")
					//Enter the salary per hour
					var salaryPerHour float64
					fmt.Print("Salary per hour: ")
					_, err = fmt.Scan(&salaryPerHour)
					//Check if there is not an error
					if err != nil || salaryPerHour <= 0 {
						fmt.Println("Invalid salary. Please enter a number.")
						userInput.ReadString('\n')
						continue
					}
					//Check the option of insertion
					if option2 == 1 {
						Functions.InsertInOrder(Functions.ByName, &ListEmployees, name, age, turn, experience, headship,
							typeof, field, Functions.SearchByName(ListBosses, bossName), salaryPerHour)
					} else if option2 == 2 {
						Functions.InsertInOrder(Functions.ByAge, &ListEmployees, name, age, turn,
							experience, headship, typeof, field, Functions.SearchByName(ListBosses, bossName), salaryPerHour)
					}
					break
				}
				break
			}
		//If option equals to 0
		case 0:
			fmt.Println("Program ended")
			break loop
		}
	}
	Functions.PrintList(ListEmployees)
	//Functions.PrintList(ListBosses)
}

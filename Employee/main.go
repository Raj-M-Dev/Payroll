package main

import (
	"fmt"
	"net/http"
	model "paySlip/model"

	"github.com/gin-gonic/gin"
)

type EmployeIN interface {
	addEmployee() error
	//	getEmployee() error
	//	editEmployee() error
	//	deleteEmployee() error
}

// this is hander to receive the requests
func hander() {
	server := gin.Default()
	//server.GET("/employees", getEmployes)
	//service to get employees
	server.GET("/test", getTest)
	server.GET("/get_employee", getEmployes)
	server.GET("/post_employee", postEmployee)
	server.Run(":8080")
}
func main() {
	emp := model.Employee{}
	emp.Name = "Suresh"
	emp.Age = 34
	emp.Gender = "Male"
	emp.Role = model.Role{Id: "002", Name: "HR"}
	hander()

	err := addEmployee(&emp)
	if err != nil {
		fmt.Println("Error adding employee:", err)
	}
}
func addEmployee(e *model.Employee) error {

	employees := []model.Employee{}
	e.Name = "Mahesh"
	e.Age = 30
	e.Gender = "Male"
	e.Role = model.Role{Id: "001", Name: "Manager"}
	employees = append(employees, *e)
	fmt.Println(employees)

	return nil
}

func getEmployes(c *gin.Context) {
	employees := []model.Employee{}
	emp := model.Employee{}
	emp.Name = "Suresh"
	emp.Age = 34
	emp.Gender = "Male"
	emp.Role = model.Role{Id: "002", Name: "HR"}
	employees = append(employees, emp)
	emp.Name = "Gowtham"
	emp.Age = 32
	emp.Gender = "Male"
	emp.Role = model.Role{Id: "005", Name: "Admin"}

	employees = append(employees, emp)
	c.JSON(http.StatusOK, employees)

}

func getTest(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Hello World",
	})
}
func getEmployee(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"Name":        "Ravi",
		"Designation": "Manager",
		"Department":  "IT",
		"Salary":      "25000",
	})
}

func postEmployee(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"Name":        "Ravi",
		"Designation": "Manager",
		"Department":  "IT",
		"Salary":      "25000",
	})
}

func deleteEmployee(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"Name":        "Ravi",
		"Designation": "Manager",
		"Department":  "IT",
		"Salary":      "25000",
	})
}

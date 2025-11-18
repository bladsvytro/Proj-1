// package main
// go mod init <project name>
package main

import "fmt"

type Grader interface {
	GetGrade() int
}
type SchoolStudent struct {
	Name  string
	Grade int
}
type CollegeStudent struct {
	Name string
	GPA  int
}

func (s SchoolStudent) GetGrade() int {
	return s.Grade
}

func (c CollegeStudent) GetGrade() int {
	return c.GPA
}

func main() {
	schoolStudent := SchoolStudent{Name: "Иван", Grade: 5}
	collegeStudent := CollegeStudent{Name: "Петр", GPA: 4}

	fmt.Println(schoolStudent.GetGrade())  // Должно вывести: 5
	fmt.Println(collegeStudent.GetGrade()) // Должно вывести: 4
}

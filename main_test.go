package main

import (
	"testing"
)

func TestSchoolStudentGetGrade(t *testing.T) {
	for test := 0; test < 10; test++ {
		student := SchoolStudent{Name: "Тест", Grade: test}
		if student.GetGrade() != test {
			t.Errorf("ожидалось: %d, получено: %d", test, student.GetGrade())
		} else {
			t.Log("Schooltestresult: true")
		}
	}

}

func TestCollegeStudentGetGrade(t *testing.T) {
	for test := 0; test < 10; test++ {
		student := CollegeStudent{Name: "Тест", GPA: test}
		if student.GetGrade() != test {
			t.Errorf("ожидалось: %d, получено: %d", test, student.GetGrade())
		} else {
			t.Log("Collagetestresult: true")
		}
	}

}

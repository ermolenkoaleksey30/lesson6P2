package main

import (
	"fmt"
)

type Printable interface {
	Print()
}

type Employee struct {
	Name     string
	Age      int
	Position string
	Salary   float64
}

type Stats struct {
	SredSalary float64
	SredAge    float64
	count      int
}

func (e Employee) Print() {
	fmt.Println(e)
}

func PrintInfo(p Printable) {
	p.Print()
}

func (e Employee) Info() {
	fmt.Println(e)
}

func AddEmployee(slice *[]Employee, e Employee) {
	*slice = append(*slice, e)
}

func UpdateSlice(slice []Employee, mapEmployee map[string]float64) {
	for _, v := range slice {
		mapEmployee[v.Position] = v.Salary
	}
}

func main() {
	var sliceEmpl []Employee

	Alex := Employee{Name: "Alex", Age: 17, Position: "Worker", Salary: 750}
	Bob := Employee{Name: "Bob", Age: 65, Position: "GenMeneger", Salary: 1500}
	Bob1 := Employee{Name: "Bob1", Age: 23, Position: "Worker", Salary: 800}
	Bob2 := Employee{Name: "Bob2", Age: 55, Position: "Worker", Salary: 650}

	MapEmployee := map[string]float64{}

	Alex.Info()

	AddEmployee(&sliceEmpl, Alex)
	AddEmployee(&sliceEmpl, Bob)
	AddEmployee(&sliceEmpl, Bob1)
	AddEmployee(&sliceEmpl, Bob2)

	UpdateSlice(sliceEmpl, MapEmployee)
	fmt.Println(MapEmployee)

	fmt.Println(sliceEmpl)

	PrintInfo(Alex)
	PrintInfo(Bob)

	fmt.Println(FindWork(sliceEmpl, "Alex"))
	fmt.Println(SredAgeWorkers(sliceEmpl))

	for _, v := range sliceEmpl {
		fmt.Print(v)
	}

	statsworker := make(map[string]Stats)
	for _, v := range sliceEmpl {
		s := statsworker[v.Position]

		s.SredSalary += v.Salary
		s.SredAge += float64(v.Age)
		s.count++

		statsworker[v.Position] = s
	}

	for pos, v := range statsworker {
		fmt.Printf("Должность: %s | Срдняя ЗП: %.2f | Средний Возраст: %.1f\n", pos, v.SredSalary/float64(v.count), float64(v.SredSalary)/float64(v.count))
	}

}

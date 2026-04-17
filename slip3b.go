package main
import "fmt"

type Employee struct {
	Eno int 
	Ename string
	Salary float64
}

func main(){
	var n int
	fmt.Print("Enter number of Employees : ");
	fmt.Scan(&n)

	emps := make([]Employee , n)

	for i := 0; i < n; i++{
		fmt.Printf("Enter eno, ename, salary: ")
		fmt.Scan(&emps[i].Eno, &emps[i].Ename, &emps[i].Salary)
	}

	max := emps[0]

	for i := 1; i < len(emps); i++ {
	if emps[i].Salary > max.Salary {
		max = emps[i]
	}
}

	fmt.Printf("Max Salary: Eno=%d Name=%s Salary=%.2f\n",
 max.Eno, max.Ename, max.Salary)

}
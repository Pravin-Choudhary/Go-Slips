package main
import "fmt"

type Employee struct {
	eno int 
	ename string
	salary float64
}

func main(){
	var n int

	fmt.Print("Enter total no. of employee records want to store : ")
	fmt.Scan(&n)

	emps := make([]Employee,n)

	for i := 0; i < n; i++ {
		fmt.Printf("\n\n Enter %d Employee data.\n\n", i + 1)

		fmt.Print("Employee no : ");
		fmt.Scan(&emps[i].eno)

		fmt.Print("Employee name : ");
		fmt.Scan(&emps[i].ename)

		fmt.Print("Employee salary : ");
		fmt.Scan(&emps[i].salary)
		
	}

	min := emps[1]

	for i:= 0; i < len(emps); i++ {
		if emps[i].salary < min.salary{
			min = emps[i]
		}
	}

	fmt.Printf("Min Salary: Eno=%d Name=%s Salary=%.2f\n",min.eno, min.ename, min.salary)

}
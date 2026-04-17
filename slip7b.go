package main
import "fmt"

type Student struct{
	RollNo int
	Name string
	Marks float64
}

func (s *Student) show() {
	fmt.Printf("Roll: %d | Name: %s | Marks: %.2f\n",s.RollNo,s.Name,s.Marks)
}

func main() {
	var n int 
	fmt.Print("Enter number of students: ")
	fmt.Scan(&n)

	students := make([]Student,n)
	for i := 0; i < n; i++ {
		fmt.Printf("Enter rollno, name, marks: ")
		fmt.Scan(&students[i].RollNo, &students[i].Name, &students[i].Marks)
 	}

	for i := range students {
		students[i].show()
	}

}
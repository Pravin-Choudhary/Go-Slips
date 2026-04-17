package main
import "fmt"
func main() {
	var a,b float64
	var ch int 

	fmt.Print("Enter two numbers: ")
	fmt.Scan(&a, &b)

	fmt.Println("1.Add \n 2.Sub \n 3.Mul \n 4.Div")
	fmt.Print("\n Enter Choice: ")
	fmt.Scan(&ch)

	switch ch {
	case 1:
		fmt.Printf("Addition = %.2f\n", a+b)
	case 2:
		fmt.Printf("Subtraction = %.2f\n", a-b)
	case 3: 
		fmt.Printf("Multiplication = %.2f\n", a*b)
	case 4:
		if b == 0 {
				fmt.Println("Division by zero!")
		} else {
			fmt.Printf("Division = %.2f\n", a/b)
		}
	default : 
			fmt.Println("Invalid choice")
		}
}
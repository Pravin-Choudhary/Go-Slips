package main
import "fmt"
func main(){
	var n int
	fmt.Print("Enter number of terms : ")
	fmt.Scan(&n)

	a, b := 0 , 1
	fmt.Print("Fibonacci: ")

	for i := 0; i < n; i++ {
		fmt.Print(a, " ")
		temp := a
		a = b
		b = temp + b
	}

	fmt.Println()
}
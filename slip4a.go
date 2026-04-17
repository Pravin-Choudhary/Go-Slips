package main
import "fmt"

func digitSum(n int) int {
	if n == 0 {
		return 0
	}

	return n % 10 + digitSum(n/10)
}

func main() {
	var n int 
	fmt.Print("Enter a number: ")
	fmt.Scan(&n)
	fmt.Printf("Sum of digits of %d = %d\n",n ,digitSum(n))
}
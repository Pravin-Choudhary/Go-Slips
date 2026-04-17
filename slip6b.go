package main
import "fmt"

func copyArr(src []int)[] int {
	dst := make([]int , len(src))
	copy(dst , src)
	return dst
}

func main(){
	var n int 
	fmt.Print("Enter number of elements: ")
	fmt.Scan(&n)

	arr := make([]int , n)
	fmt.Println("Enter elements:")
	for i := 0; i < n; i++ {
		fmt.Scan(&arr[i])
	}

	copied := copyArr(arr)
	fmt.Println("Original:", arr)
 	fmt.Println("Copied :", copied)
}
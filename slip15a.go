package main
import "fmt"

func minMax(arr []int) (int, int) {
	min , max := arr[0],arr[0]

	for i:=0 ; i < len(arr); i++{
		if arr[i] > max{
			max = arr[i]
		}
		if arr[i] < min{
			min = arr[i]
		}
	}

	return min , max
}

func main(){
	var n int
	fmt.Print("Enter number of elements: ")
	fmt.Scan(&n)
	arr := make([]int, n)

	fmt.Println("Enter elements:")
	for i:= 0; i < n; i++{
		fmt.Scan(&arr[i])
	}

 min, max := minMax(arr)
 fmt.Printf("Minimum = %d\nMaximum = %d\n", min, max)

}
package main
import "fmt"
func main() {
	ch := make(chan int , 5)

	ch <- 10
	ch <- 20
	ch <- 30

	fmt.Println("Capacity : ", cap(ch))
	fmt.Println("Length : ", len(ch))

	v1 := <-ch
	v2 := <-ch

	fmt.Println("Read : ",v1,v2)
	fmt.Println("New Len : ", len(ch))
}
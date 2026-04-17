package main
import "fmt"

func swap(a, b *int){
	temp := *a
	*a = *b
	*b = temp
}

func main(){
	x , y := 10 , 20
	fmt.Printf("Before : x = %d y = %d \n",x ,y )
	swap(&x,&y)
	fmt.Printf("Before : x = %d y = %d",x ,y )
}
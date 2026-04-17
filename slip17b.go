package main
import (
	"fmt"
	"os"
	"bufio"

)

func main() {
	file , err := os.OpenFile("data.txt",os.O_APPEND | os.O_CREATE | os.O_WRONLY , 0644)

	if err != nil {
		fmt.Println("Error:", err)
 		return
	}

	defer file.Close()
	
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter text to append: ")
 	text, _ := reader.ReadString('\n')

	file.WriteString(text + "\n")
	fmt.Println("Appended successfully!")

}
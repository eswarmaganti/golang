package main
import "fmt"

func main () {

	var a, b int = 10, 20

	if a > b {
		fmt.Println(a, "is large number")
	} else {
		fmt.Println(b, "is large number")
	} 

	if a%2 == 0 && b%2 == 0 {
		fmt.Println("Both a and b are even numbers")
	} else if a%2 != 0 && b%2 != 0 {
			fmt.Println("Both a and b are odd numbers")
	} else{
		fmt.Println("One of a and b is even")
	}
}

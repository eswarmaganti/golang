// for is Go's only looping construct

package main

import "fmt"

func main() {

	// A simple for loop 
	fmt.Println("A simple for loop")
	var i int = 0
	for i <= 3 {
		fmt.Println(i)
		i += 1
	}

	// using the c style for
	fmt.Println("Using C-style for loop")
	for j := 0; j <=3; j++ {
		fmt.Println(j, " ")
	}


	// using the range 
	fmt.Println("For loop using range")
	for k := range 5 {
		fmt.Println(k, " ")
	}

	// using break and continue
	fmt.Println("For using break and continue statements")
	for l := range 10 {
		if l == 3 {
			continue
		}
		if l == 7 {
			break
		}
		fmt.Println(l)
	}
}

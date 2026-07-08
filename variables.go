// In Go, variables are explicitly declared and used by the compiler to e.g. check type-correctness of function calls

// var keyword declares one or more variables
// You can declare multiple variables at once
// Go will inter the type of initialized variables
// variables declared without corresponding initialization are zero-valued, e.g, the zero-value for int variable is 0
// The syntax := is shorthand for declaring and initializing a variable, which is equivalent to "var a int = 10"

package main

import "fmt"

func main() {
	var name = "Eswar Krishna Maganti"
	fmt.Println("Welcome", name, "!!")

	var a, b int = 10, 20
	fmt.Println(a, b)

	var c = true
	fmt.Println(c)

	// default values
	var d int
	fmt.Println(d)

	e := "apple"
	fmt.Println(e)
}

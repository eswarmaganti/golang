// Go supports constants of characters, string, boolean, and numeric

// const keyword is used to declare a constant
// A const statement can also appear inside a function body

// Constant expressions perform arithmetic with arbitrary precision
// A numeric constant has no type until it's given one, such as by an explicit conversion
// A number can be given a type by using it in a context that required one, such as a variable assignment or function call. For example math.Sin expect a float64



package main

import (
	"fmt"
	"math"
)

const name string = "golang"

func main() {
	fmt.Println(name)

	const n = 500000000

	const d = 3e20 / n

	fmt.Println(d)
	fmt.Println(int64(d))

	fmt.Println(math.Sin(n))
}


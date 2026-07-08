package main

import "fmt"

func main() {
	n := 7

	switch n % 2 {
	case 0:
		fmt.Println(n, "is even number")
	case 1:
		fmt.Println(n, "is odd number")
	default:
		fmt.Println("The default case")
	}

	// switch with out an expression is an alternative way to express if/else logic
	sides := 3
	fmt.Println("Sides of a polygon is ", sides)
	switch {
	case sides == 1:
		fmt.Println("It's a straight line")
	case sides == 2:
		fmt.Println("It's a digon")
	case sides == 3:
		fmt.Println("It's a triangle")
	case sides == 4:
		fmt.Println("It's a quadrilateral")
	case sides == 5:
		fmt.Println("It's a Pentagon")
	case sides > 5 && sides <= 10:
		fmt.Print("It may be one of Hexagon/Heptagon/Octagon/Nonagon/Decagon")
	default:
		fmt.Println("It's a polygon")
	}
}

package main 

import "fmt"

// constants are immutable values which are known at compile time and do not change for the life of the program
// it can be assigned in global scope as well as local scope
const xui = "Hello i am a constant in global scope"

func main(){
  const pi float64 = 3.14
	const greeting string = "Hello, Go Constants!"
	// cannot assign pi=3.15 because it is constant value once assigned cannot changed the value unlike var
	fmt.Println(pi, greeting)
	fmt.Println(xui)

	// grouping using const keyword
	const(
		a = 10
		b = "Hello bhidu"
		c = 30
	)
	fmt.Println("Grouped Constants:", a, b, c)
}
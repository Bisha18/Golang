package main

import "fmt"

func add(x int, y int) int {
	return x + y
}

func getLangs() (string, string, string) {
	return "Go", "Python", "JavaScript"
}

//calling function under functions

func processIt(fn func(a int) int){
	fn(1);
}

func main() {
	// result := add(3, 5)
	// println("The sum is:", result)

	// fmt.Println(getLangs())

	fn := func(a int) int{
		fmt.Println("Processing:", a)
		return a * 2
	}
	processIt(fn)
}
package main

import (
	"fmt"
)

func main(){
  // i := 5

	// switch{
	// case i==1:
	// 	fmt.Println("i is one")
	// case i==2:
	// 	fmt.Println("i is two")
	// default:
	// 	fmt.Println("i is neither one nor two it is :", i)
	// }


	// switch time.Now().Weekday(){
	// case time.Saturday, time.Sunday:
	// 	fmt.Println("It's the weekend!")
	// default: 
	// 	fmt.Println("It's a weekday")
	// }


	// type switch
	whoAmI := func(i interface{}){
		switch t := i.(type){
		case bool:
			fmt.Println("I am a boolean")
		case int:
			fmt.Println("I am an integer")
		default:
			fmt.Printf("I don't know type %T\n", t)
		}
	}
	whoAmI(true)
	whoAmI(1)
	whoAmI("hello")
}
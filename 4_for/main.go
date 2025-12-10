package main

import "fmt"


func main(){
	// i := 1
	// for i<=10{
	// 	fmt.Println("Value of i is:", i)
	// 	i++
	// }

	// infinite loop
	// for {
	// 	fmt.Println("This is infinite loop")
	// }

	for i:=1;i<=10;i++{
		if i==8 {
			continue
		}
		fmt.Println("Value of i in second loop is:", 4*i)
	}
}
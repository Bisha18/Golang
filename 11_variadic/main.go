package main

import "fmt"

//variadic function
func sum(nums ...int) int{
	total := 0
	for _,x:=range nums{
		total += x;
	}
	return total
}

func main(){
   result := sum(2,3,4,5)
	 fmt.Println("The sum is:", result)
}
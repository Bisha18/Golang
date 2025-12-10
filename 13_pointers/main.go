package main

import "fmt"


// passing by value
// func changeNum(num int) {
// 	num = 20
// 	fmt.Println(num)
// }


//passing by reference using pointers
func changeNum(num *int){
  *num = 5
	fmt.Println(num)
}


func main(){
	num := 10
	changeNum(&num)
	fmt.Println(num)
}
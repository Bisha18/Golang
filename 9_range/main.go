package main

import "fmt"

func main(){
	// num := []int{1,2,2};
	// for index,value := range num{
	// 	fmt.Printf("Index: %d Value: %d\n",index,value)
	// }
   
	// m := map[string]string{
	// 	"name": "Alice",
	// 	"city": "Wonderland",
	// 	"job":  "Adventurer",
	// }
  
	// for index,value := range m{
	// 	fmt.Printf("Key: %s Value: %s\n",index,value)
	// }

	for i,c := range "hello"{
		fmt.Printf("Index: %d Character: %c\n",i,c)
	}

}
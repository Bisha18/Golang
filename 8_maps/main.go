package main

import "fmt"

func main(){
  // creating a map

	// m := make(map[string]int) // map<string,int>m

	// m["a"] = 1
	// m["b"] = 2
	// m["c"] = 3
	// fmt.Println("Map m:", m)

	// delete(m,"a");
	// fmt.Println(m);

	// clearing a map
	// clear(m);
	// fmt.Println(m);

	m := map[string]int{
		"a": 1,
		"b": 2,
		"c": 3,
	}
	_,ok := m["d"]

	if ok {
		fmt.Println("Key exists")
	}else{
		fmt.Println("Key does not exist")
	}
}
package main

import (
	"fmt"
	"slices"
)

func main(){
	// var nums []int
	// fmt.Println("Slice nums:", nums)
	// fmt.Println(len(nums))

	// resizing           
	// var nums = make([]int,0,5);
	// fmt.Println(nums)
	// fmt.Println(cap(nums))                                 

	// nums = append(nums,1)
	// nums = append(nums,2)
	// nums = append(nums,3)
	// fmt.Println("Slice nums after appending:", nums)
	// fmt.Println("Length:", len(nums))
	// fmt.Println("Capacity:", cap(nums))

	// the capacity doubles when exceeded means it follows the architecture of the (2^n - 1)*capacity
  

	// copy function in slices
	// nums = append(nums,1,2,3,4,5)
	// var nums2 = make([]int,len(nums))
	// copy(nums2,nums);
	// fmt.Println(nums2);


	// Slicing a slice
   var nums = []int{1,2,3,4}
	 var slice1 = nums[0:2] //[1,2]
	 fmt.Println("Slice1:", slice1)

	 // bool function to check if two slices are equal
	 var nums1 = []int{1,2,3};
	 var nums2 = []int{1,2,3};
	 fmt.Println(slices.Equal(nums1,nums2));

}
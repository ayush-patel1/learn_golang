package main

import "fmt"

func main(){
     var nums [4]int
     
	 nums[0]=1
	 nums[1]=2
	 nums[2]=3
	 nums[3]=4

	//  fmt.Println(nums[0])
	//  fmt.Println(nums[1])
	//  fmt.Println(nums[2])
	//  fmt.Println(nums[3])
	 //array length
	//  fmt.Println(nums)
	//  fmt.Println(len(nums)) 


	//if no  value is assigned then default value is assigned
	//int ->0  string->"", bool->false
	 var vals [4]bool
	 fmt.Printf("%v\n", vals)
      
}
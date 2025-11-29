package main

import "fmt" //Importing fmt package for formatted I/O

//for -> only construct in go for looping
func main() {
	//while loop not present in go
	i := 1
	for i <= 3 {
		fmt.Println(i)
		i = i + 1
	}

	//infinite loop
	for {
		fmt.Println("infinite loop")
	}

	//classic for loop

	// for i := 0; i < 3; i++ {
	// 	//    break
	// 	//    fmt.Println(i)
	// 	if i == 2 {
	// 		continue
	// 	}
	// }

	//1.22 range -> for loop k sath use krte h
	

}

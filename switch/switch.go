package main

import (
	"fmt"
)

func main() {
	//simple
	// i := 5
	// switch i {
	// case 1:
	// 	fmt.Println(1)
	// case 2:
	// 	fmt.Println(2)
	// case 5:
	// 	fmt.Print(5)
	// default:
	// 	fmt.Println("Not found")
	// }

	// switch time.Now().Weekday(){
	// case time.Saturday,time.Sunday:
	// 	fmt.Println("It's the weekend!")
    // default:
	// 	fmt.Println("It's a workday.")
    // }

	whoami:=func(i interface{}){
		switch v:=i.(type){
		case int:
			fmt.Printf("I'm an integer and my value is %d\n",i)
		case string:
			fmt.Printf("I'm a string and my value is %s\n",i)
		default:
			fmt.Printf("Unknown type\n",v)
		}
	}
	whoami("Ayush")
}


package main

import "fmt"

const age=30
// name:="golang" //we cannot assign using shorthand outside the main function
var name string="golang"

func main(){
	const pi=3.14
	// const name string="golang"
	// const name="golang programming"
	name:="golang programming"
	name="javascript programming"  //reassign kr skte h jb const na ho

	fmt.Println(name)

	const (
		port=5000
		host="localhost"
	)

	fmt.Println(port,host)

}
package main

import "fmt"

func main() {
	//While Loop

	i:= 0

	for i < 10{
		if i % 2 == 0{
			fmt.Println(i)
		}
		i++
	}

	// Infinte While loop

	/*for {
		fmt.Println(69)
	}*/

	// For loop

	for i:= 69; i > 0; i--{
		if i % 3 == 0{
			fmt.Println(i)
		}
	}
}
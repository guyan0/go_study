package main

import "fmt"

func main() {
	fmt.Println("hello", "nihao")
	fmt.Println("hello", "nihao")
	fmt.Printf(" %s hello ,world\n", "顾岩")
	fmt.Printf(" %d ", 3)

	var f = fmt.Sprintf(" %d ", 3)
	fmt.Printf(f)
}

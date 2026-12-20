package main

import "fmt"

func main() {
	var num byte = 'a'
	fmt.Printf("%c %d", num, num)
	var num1 rune = '中'
	fmt.Printf("%c %d", num1, num1)
}

package main

import (
	"fmt"
	"time"
)

func awaitAdd(awaitTime int) func(...int) int {
	time.Sleep(time.Duration(awaitTime) * time.Second)
	return func(numberList ...int) (sum int) {
		for _, i2 := range numberList {
			sum += i2
		}
		return sum
	}
}
func main() {

	t1 := time.Now()
	add := awaitAdd(2)
	//sum := awaitAdd(2)(1, 2, 3, 4, 5)
	sum := add(1, 2, 3, 4, 5)
	t2 := time.Now()
	fmt.Println(t2.Sub(t1))
	fmt.Println(sum)
}

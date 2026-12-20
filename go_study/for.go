package main

import "fmt"

func main() {
	//var sum int
	var name = []string{"feng", "gyan"}
	for i := 0; i < len(name); i++ {
		fmt.Println(i, name[i])
	}

	for index, item := range name {
		fmt.Println(index, item)
	}

	var userMap = map[string]string{"feng": "123", "gyan": "456"}
	for key, value := range userMap {
		fmt.Println(key, value)
	}
}

package main

import "fmt"

func main() {
	var userMap map[int]string = map[int]string{
		1: "Alice",
		2: "Bob",
		4: "",
	}
	fmt.Println(userMap)
	fmt.Println(userMap[1])
	fmt.Printf("%#v\n", userMap[3])
	fmt.Printf("%#v\n", userMap[4])
	//value := userMap[4]
	value, ok := userMap[4]
	fmt.Println(value, ok)
	userMap[1] = "Alicezhidao"
	delete(userMap, 4)
	fmt.Println(userMap)

	var amap = map[string]string{}
	amap["key"] = "value"
	fmt.Println(amap)
}

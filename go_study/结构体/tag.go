package main

import (
	"encoding/json"
	"fmt"
)

type User struct {
	Name string `json:"name"`
	Age  int    `json:"age,omitempty"`
}

func main() {
	u1 := User{Name: "gyan", Age: 18}
	byteData, _ := json.Marshal(u1)
	fmt.Println(string(byteData))
}

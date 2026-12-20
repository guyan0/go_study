package main

import "fmt"

type UserInfo struct {
	Name string `json:"name"`
}

func (this *UserInfo) SetName(name string) {
	this.Name = name
}

func main() {
	user := UserInfo{
		Name: "Tom",
	}
	user.SetName("gyan")
	fmt.Println(user.Name)
}

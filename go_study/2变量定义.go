package main

import (
	"fmt"
	//"go_study/go_study/version"
)

func hello() {
	fmt.Println("你好啊！~")
	fmt.Println(age)
}

var age = 12

//const Version = 3.14

func main() {
	//fmt.Println(version.Version)
	//fmt.Println(version.fengfeng)
	var name string
	name = "丰富"
	fmt.Println(name)

	var name1 = "gyan"
	fmt.Println(name1)

	name2 := "guyan"
	fmt.Println(name2)
	var a1, a2 = 1, 2
	fmt.Println(a1, a2)
	hello()
}

package main

import "fmt"

var db int

func init() {
	fmt.Println("init1")
}
func init() {
	db = 10
	fmt.Println("连接数据库成功")
	fmt.Println("init2")
}
func init() {
	fmt.Println("init3")
}
func main() {
	fmt.Println(db)

}

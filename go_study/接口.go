package main

import "fmt"

type SingTnterface interface {
	Sing()
	GetName() string
}

type Chicken struct {
	Name string
}

type Cat struct {
	Name string
}

func (c Chicken) Sing() {
	fmt.Println(c.Name, "is singing")
}
func (c Cat) Sing() {
	fmt.Println(c.Name, "is singing")
}
func (c Chicken) GetName() string {
	return c.Name
}
func (c Cat) GetName() string {
	return c.Name
}

func sing(c SingTnterface) {
	//ch, ok := c.(Chicken)
	//fmt.Println(ch.Name, ok)
	switch server := c.(type) {
	case Chicken:
		fmt.Println(server)
	case Cat:
		fmt.Println(server)
	}
	c.Sing()
	fmt.Println(c.GetName())
}

type EmptyInterface interface {
}

func Print(val EmptyInterface) {
	fmt.Println(val)
}
func main() {
	ch := Chicken{Name: "cock"}
	sing(ch)
	ca := Cat{Name: "miao"}
	sing(ca)

	Print(ch)
	Print(ca)
}

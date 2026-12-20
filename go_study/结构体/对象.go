package main

import "fmt"

type Class struct {
	ClassName string
	Name      string
}
type Student struct {
	Class
	Name string
}

func (s Student) Study() {
	fmt.Printf("%s is studying\n", s.Name)
}

func (s Student) Info() {
	fmt.Printf("名字 : %s  班级 : %s\n", s.Name, s.Class.ClassName)
}

func (s *Student) setName(name string) {
	s.Name = name
}
func main() {
	c1 := Class{ClassName: "A"}
	s1 := Student{Name: "gyan", Class: c1}
	s1.Study()
	s1.Info()

	s2 := Student{Name: "jiaqi", Class: c1}
	s2.Study()
	s2.Info()

	s2.setName("lisi")

	s2.Info()
}

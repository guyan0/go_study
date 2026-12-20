package main

import (
	"fmt"
	"sync"
	"time"
)

func shopping(name string, wait *sync.WaitGroup) {
	fmt.Printf("%s is shopping\n", name)
	time.Sleep(1 * time.Second)
	fmt.Printf("%s is done shopping\n", name)
	wait.Done()
}
func main() {
	var wait sync.WaitGroup
	startTime := time.Now()
	wait.Add(3)
	go shopping("Alice", &wait)
	go shopping("Bob", &wait)
	go shopping("Charlie", &wait)
	wait.Wait()
	//time.Sleep(2 * time.Second)
	fmt.Println(time.Since(startTime))
}

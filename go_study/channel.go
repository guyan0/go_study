package main

import (
	"fmt"
	"sync"
	"time"
)

var MoneyChan = make(chan int)

func pay(name string, money int, wait *sync.WaitGroup) {
	fmt.Printf("%s is paying\n", name)
	time.Sleep(1 * time.Second)
	fmt.Printf("%s is done paying\n", name)
	MoneyChan <- money
	wait.Done()
}
func main() {
	var wait sync.WaitGroup
	startTime := time.Now()
	wait.Add(3)
	go pay("Alice", 100, &wait)
	go pay("Bob", 200, &wait)
	go pay("Charlie", 300, &wait)

	go func() {

		defer close(MoneyChan)
		wait.Wait()

	}()
	var moneyList []int
	for money := range MoneyChan {
		moneyList = append(moneyList, money)
	}
	//for i := 0; i < 3; i++ {
	//	money, ok := <-MoneyChan
	//	fmt.Println(money, ok)
	//	if !ok {
	//		break
	//	}
	//}
	//wait.Wait()
	//time.Sleep(2 * time.Second)
	fmt.Println(time.Since(startTime))
	fmt.Println(moneyList)
}

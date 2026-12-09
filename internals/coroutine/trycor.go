package coroutine

import (
	"fmt"
	"sync"
	"time"
)

func PrintHelloNTimes(n uint32, wg *sync.WaitGroup) {
	defer wg.Done()
	for range n {
		fmt.Println("hello")
		time.Sleep(time.Millisecond * 30)
	}
}

func PrintWorldNTimes(n uint32, wg *sync.WaitGroup) {
	defer wg.Done()
	for range n {
		fmt.Println("world")
		time.Sleep(time.Millisecond * 20)
	}
}

func MainCoro() {
	var wg sync.WaitGroup
	wg.Add(2)
	go PrintHelloNTimes(10, &wg)
	go PrintWorldNTimes(10, &wg)
	wg.Wait()
}

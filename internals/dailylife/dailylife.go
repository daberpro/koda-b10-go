package dailylife

import (
	"fmt"
	"sync"
	"time"
)

func TakeAShower() {
	fmt.Println("Begin taking a shower")
	time.Sleep(time.Millisecond * 30)
	fmt.Println("End taking a shower")
}

func MorningCoffe() {
	fmt.Println("Begin morning coffe")
	time.Sleep(time.Millisecond * 50)
	fmt.Println("End morning coffe")
}

func Breakfast() {
	fmt.Println("Begin breakfast")
	time.Sleep(time.Millisecond * 50)
	fmt.Println("End breakfast")
}

func TidyUpTheBed() {
	fmt.Println("Begin tidy up the bed")
	time.Sleep(time.Millisecond * 20)
	fmt.Println("End tidy up the bed")
}

func BeginRoutine() {
	var wg sync.WaitGroup
	wg.Go(TidyUpTheBed)
	wg.Go(TakeAShower)
	wg.Go(MorningCoffe)
	wg.Go(Breakfast)
	wg.Wait()
	fmt.Println("Berangkat kerja")
}

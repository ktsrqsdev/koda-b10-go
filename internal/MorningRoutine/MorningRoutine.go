package MorningRoutine

import (
	"fmt"
	"sync"
	"time"
)

func MorningRoutine() {
	fmt.Println("Mulai Daily Morning Routine")
	time.Sleep(time.Millisecond * 200)
	fmt.Println("Selesai Daily Morning Routine")
}

func Showering() {
	time.Sleep(time.Millisecond * 30)
	fmt.Println("Mulai Showering")
	fmt.Println("Selesai Showering")
}

func MakeCoffe() {
	time.Sleep(time.Millisecond * 10)
	fmt.Println("Start Make a Coffe")
	fmt.Println("Stop Make a Coffe")
}

func MakeBreakfast() {
	time.Sleep(time.Millisecond * 15)
	fmt.Println("Start Make a Breakfast")
	fmt.Println("Stop Make a Breakfast")
}

func MakeBed() {
	time.Sleep(time.Millisecond * 20)
	fmt.Println("Start Make the bed")
	fmt.Println("Stop Make the bed")
}

func RunMorningRoutine() {
	var mr sync.WaitGroup

	mr.Go(MorningRoutine)
	mr.Go(Showering)
	mr.Go(MakeCoffe)
	mr.Go(MakeBreakfast)
	mr.Go(MakeBed)
	mr.Wait()
}

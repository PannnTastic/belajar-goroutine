package belajar_goroutine

import (
	"fmt"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestGomaxprocs(t *testing.T) {
	group := sync.WaitGroup{}
	for i := 0; i < 98; i++ {
		group.Add(1)
		go func() {
			time.Sleep(3 * time.Second)
			group.Done()
		}()

	}

	totalCpu := runtime.NumCPU()
	fmt.Println("totalCpu:", totalCpu)

	totalThread := runtime.GOMAXPROCS(-1)
	fmt.Println("totalThread:", totalThread)

	totalGoroutine := runtime.NumGoroutine()
	fmt.Println("totalGoroutine:", totalGoroutine)

	group.Done()
}

func TestChangeThread(t *testing.T) {
	group := sync.WaitGroup{}
	for i := 0; i < 98; i++ {
		group.Add(1)
		go func() {
			time.Sleep(3 * time.Second)
			group.Done()
		}()

	}

	totalCpu := runtime.NumCPU()
	fmt.Println("totalCpu:", totalCpu)

	runtime.GOMAXPROCS(20)
	totalThread := runtime.GOMAXPROCS(-1)
	fmt.Println("totalThread:", totalThread)

	totalGoroutine := runtime.NumGoroutine()
	fmt.Println("totalGoroutine:", totalGoroutine)

	group.Done()
}

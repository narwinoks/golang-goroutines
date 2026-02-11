package golang_gorountines

import (
	"fmt"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestGetGomaxProcs(t *testing.T) {
	group := sync.WaitGroup{}
	group.Add(1)

	for i := 0; i < 100; i++ {
		go func() {
			time.Sleep(3 * time.Second)
			group.Done()
		}()
	}
	totalCPU := runtime.NumCPU()
	fmt.Println("totalCPU:", totalCPU)

	totalThread := runtime.GOMAXPROCS(-1)
	fmt.Println("totalThread:", totalThread)

	totalGoroutines := runtime.NumGoroutine()
	fmt.Println("totalGoroutines:", totalGoroutines)
}

func TestChangeTheadNumber(t *testing.T) {
	group := sync.WaitGroup{}
	group.Add(1)

	for i := 0; i < 100; i++ {
		go func() {
			time.Sleep(3 * time.Second)
			group.Done()
		}()
	}
	totalCPU := runtime.NumCPU()
	fmt.Println("totalCPU:", totalCPU)

	runtime.GOMAXPROCS(20)
	totalThread := runtime.GOMAXPROCS(-1)
	fmt.Println("totalThread:", totalThread)

	totalGoroutines := runtime.NumGoroutine()
	fmt.Println("totalGoroutines:", totalGoroutines)
}

package golang_gorountines

import (
	"fmt"
	"testing"
	"time"
)

// race condition
func TestRaceCondition(t *testing.T) {
	var counter int = 0
	for i := 0; i <= 1000; i++ {
		go func() {
			for j := 0; j <= 100; j++ {
				counter++
			}
		}()
	}
	time.Sleep(5 * time.Second)
	fmt.Println("DONE", counter)
}

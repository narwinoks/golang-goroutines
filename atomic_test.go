package golang_gorountines

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
)

// race condition
func TestAtomic(t *testing.T) {
	var counter int64 = 0
	var group sync.WaitGroup

	for i := 0; i < 1000; i++ {

		group.Add(1)

		go func() {
			for j := 0; j < 100; j++ {
				atomic.AddInt64(&counter, 1)
			}
			group.Done()
		}()
	}

	group.Wait()
	fmt.Println("DONE", counter)
}

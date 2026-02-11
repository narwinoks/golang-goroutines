package golang_gorountines

import (
	"fmt"
	"testing"
	"time"
)

func RunHelloWord() {
	println("hello world")
}
func TestCreateGoroutines(t *testing.T) {
	go RunHelloWord()
	fmt.Println("Ups")

	time.Sleep(1 * time.Second)
}

func DisplayNumber(number int) {
	fmt.Println("display", number)
}
func TestManyGoroutine(t *testing.T) {
	for i := 0; i < 100000; i++ {
		go DisplayNumber(i)
	}
	time.Sleep(15 * time.Second)
}

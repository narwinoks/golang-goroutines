package golang_gorountines

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

// sync muted -> mutual exclusion
func TestMutex(t *testing.T) {
	var counter int = 0
	var mutex sync.Mutex
	for i := 0; i < 1000; i++ {
		go func() {
			for j := 0; j < 100; j++ {
				mutex.Lock()
				counter = counter + 1
				mutex.Unlock()

			}
		}()
	}
	time.Sleep(5 * time.Second)
	fmt.Println("DONE", counter)
}

type BankAccount struct {
	RWMutex sync.RWMutex
	Balance int
}

func (account *BankAccount) AddBalance(amount int) {
	account.RWMutex.Lock()
	account.Balance += amount
	account.RWMutex.Unlock()
}
func (account *BankAccount) GetBalance() int {
	account.RWMutex.RLock()
	balace := account.Balance
	account.RWMutex.RUnlock()
	return balace
}

// RW MUTEX
func TestRWMutex(t *testing.T) {
	account := BankAccount{}
	for i := 0; i < 100; i++ {
		go func() {
			for j := 0; j < 100; j++ {
				account.AddBalance(1)
				fmt.Println(account.GetBalance())
			}
		}()
	}
	time.Sleep(5 * time.Second)
	fmt.Println("TOTAL BALANCE", account.GetBalance())
}

type UserBalance struct {
	sync.Mutex
	Name    string
	Balance int
}

func (user *UserBalance) Lock() {
	user.Mutex.Lock()
}
func (user *UserBalance) Unlock() {
	user.Mutex.Unlock()
}
func (user *UserBalance) Change(amount int) {
	user.Balance = user.Balance + amount
}

func Transfer(user1 *UserBalance, user2 *UserBalance, amount int) {
	user1.Lock()
	fmt.Println("LOCK USER 1", user1.Name)
	user1.Change(-amount)
	time.Sleep(2 * time.Second)

	user2.Lock()
	fmt.Println("LOCK USER 2", user2.Name)
	user2.Change(amount)
	time.Sleep(2 * time.Second)

	user1.Unlock()
	user2.Unlock()
}

func TestDeadLock(t *testing.T) {
	user1 := &UserBalance{
		Name:    "EKO BCA",
		Balance: 1000000,
	}

	user2 := &UserBalance{
		Name:    "BUDI BCA",
		Balance: 1000000,
	}
	go Transfer(user1, user2, 100000)
	go Transfer(user2, user1, 200000)
	time.Sleep(5 * time.Second)
	fmt.Println("USER 1 balance", user1.Balance, "user 2 balance", user2.Balance)
}

//wait group

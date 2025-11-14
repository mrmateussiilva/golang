package main

import (
	"fmt"
	"sync"
)

type People struct {
	Name string
}

func msg(done chan<- bool) {
	fmt.Println("Eu sou uma nova goroutine")
	// Escrevendo no channel
	done <- true
}

func numeros(v chan<- int) {
	for i := 0; i <= 1000; i++ {
		v <- i
	}
	close(v)
}

func numeros2(v chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()

	for i := 0; i <= 10; i++ {
		v <- i
	}
}

func main() {
	// Criando um canal
	// var c chan int
	// var channel chan int
	// channel := make(chan bool)
	// go msg(channel)
	// // Lendo no channel
	// <-channel // ou data := <-channel
	// fmt.Println("Eu sou a goroutine principal")

	c := make(chan int)
	var mu sync.Mutex
	var wg sync.WaitGroup
	n := 4
	wg.Add(n)
	for i := 0; i < n; i++ {
		go numeros2(c, &wg)
	}

	go func() {
		wg.Wait()
		close(c)
	}()
	for v := range c {
		mu.Lock()
		fmt.Println("Valor: ", v)
		mu.Unlock()
	}
	// go numeros(c)

	// for {
	// 	v, ok := <-c
	// 	if ok == false {
	// 		break
	// 	}
	// 	fmt.Println("Valor: ", v)
	// }
	// fmt.Println("cpus:", runtime.GOMAXPROCS(0))
}

package main

import (
	"fmt"
	"strconv"
	"sync"
)

type mails struct {
	mailContent []string
	mux         *sync.Mutex
}

func increment(m *mails, wg *sync.WaitGroup, mail string) {
	defer wg.Done()
	m.mux.Lock()
	m.mailContent = append(m.mailContent, mail)
	fmt.Println(m.mailContent)
	m.mux.Unlock()
}

func main() {
	var wg sync.WaitGroup
	m := mails{
		mailContent: []string{},
		mux:         &sync.Mutex{},
	}

	for i := 0; i < 5; i++ {
		wg.Add(1)
		mail := "Mail from " + strconv.Itoa(i)
		go increment(&m, &wg, mail)
	}

	wg.Wait()
	fmt.Println("Total mails:", m.mailContent)
}

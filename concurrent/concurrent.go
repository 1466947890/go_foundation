package main

import (
	"fmt"
	"sync"
	"time"
)

// 并发模型
func main() {
	start := time.Now()
	urlStrs := []string{
		"https://www.baidu.com",
		"https://wwww.google.com",
		"https://www.lesyun.com",
		"https://wwww.beizhi.online",
		"https://www.baidu.com",
		"https://wwww.google.com",
		"https://www.lesyun.com",
		"https://wwww.beizhi.online",
	}
	for _, url := range urlStrs {
		fetchData(url, nil)
	}

	fmt.Println("task total :", time.Since(start))
	start = time.Now()
	var wg sync.WaitGroup
	for _, url := range urlStrs {
		wg.Add(1)
		go fetchData(url, &wg)
	}
	wg.Wait()
	fmt.Print("task total :", time.Since(start))
}

func fetchData(url string, wg *sync.WaitGroup) {
	delay := 100 * time.Millisecond
	time.Sleep(delay) // millisecond 毫秒
	fmt.Println("fetct data url:", url, "delay:", delay)
	if wg != nil {
		defer wg.Done()
	}
}

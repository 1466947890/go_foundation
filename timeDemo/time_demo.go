package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("start execute task ......")
	<-time.After(2 * time.Second)
	fmt.Println("tow second later .....")
	res, err := queryDataWithTimeout()
	if err != nil {
		panic(err)
	}
	fmt.Println(res)
}

func queryDataWithTimeout() (string, error) {
	c := make(chan string, 1)
	go func() {
		// 模拟耗时操作
		time.Sleep(3 * time.Second)
		c <- "查询结果"
	}()

	select {
	case result := <-c:
		return result, nil
	case <-time.After(5 * time.Second):
		return "", fmt.Errorf("查询超时")
	}
}

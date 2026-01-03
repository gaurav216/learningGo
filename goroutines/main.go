package main

import (
	"fmt"
	"time"
)

func printMessage (msg string){
	for i :=1 ; i<=5;i++ {
		fmt.Println(msg, i);
		time.Sleep(time.Second * 1);
	}
}

func main(){
	go printMessage("Goroutine 1")
	go printMessage("Goroutine 2")

	time.Sleep(time.Second * 3)
	fmt.Println("Main function finished")
}
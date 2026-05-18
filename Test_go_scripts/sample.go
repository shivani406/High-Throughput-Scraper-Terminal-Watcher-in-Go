package main

import (
	"fmt"
	"time"
)

func some_func(num string){
	fmt.Println(num)
}
func main(){
	go some_func("2")   // all of these are running by forking the processes - creating a different go routine
	go some_func("3")
	go some_func("4")

	// order of the printed result might change because all three are independent process

	time.Sleep(time.Second * 2)
	fmt.Println("Hi")
}

// go channels

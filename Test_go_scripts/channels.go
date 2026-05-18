package main

import "fmt"

func main(){

	my_channel := make(chan string )
	go func(){
		my_channel <- "data" // uploads data to the channel
	}() 

	msg := <-my_channel // reads data from my channel
	fmt.Println("data read from the channel ->", msg)
}
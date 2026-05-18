package main

import "fmt"

func main(){


	// define 2 channels 

	my_channel := make(chan string )
	another_channel := make(chan string )

	// define two go routines
	go func(){
		my_channel <- "data_of_my_channel" // uploads data to the channel
	}() 

	
	go func(){
		another_channel <- "data_of_another_channel" // uploads data another_channel
	}() 

	// select will block until it recieves msg from any one of the channels
	// if recieved, execute the code block under it 
	select{
	case msg_from_my_channel := <-my_channel:  
		fmt.Println(msg_from_my_channel)
	
	case msg_from_another_channel := <- another_channel:
		fmt.Println(msg_from_another_channel)
	}
}
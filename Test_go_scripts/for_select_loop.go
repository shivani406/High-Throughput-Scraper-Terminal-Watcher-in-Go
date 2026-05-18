// push each character of a slice into the channel in each iteration

package main

import (
	"fmt"
)
func main(){

	// buffer channel - capacity 3
	char_channel := make(chan string, 3)
	chars := []string{"a","b","c","d","e","f"}

	for _, s := range chars{
		char_channel <- s
	}
	close(char_channel)

	for result := range char_channel{
		fmt.Println(result)
	}
}

// unbuffered channel  - will block that go routine until another go routine will recieve that msg published
// result := <-channel 
// by the first go routine. - sync communication

// in buffer channel - the first go routine can publish any msg and then forget about it, It need not wait for any other go routine to pick up msg from the channel
// buffer is aync

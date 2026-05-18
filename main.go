package main
import (
	"fmt"
	"os"
)

func main(){
	if len(os.Args) < 2{
		fmt.Println("Please provide an URL to scrape")
		fmt.Println("Usage go run main.go <url>")
		os.Exit(1)
	}
	target_url := os.Args[1]
	fmt.Println("Target Url locked - ", target_url)
}


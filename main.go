package main
import (
	"encoding/json"
	"fmt"
	"os"
	"net/http"
	"sync"
)

func fetch_job_board(url string, ch chan <- job_posting )

func main(){
	if len(os.Args) < 2{
		fmt.Println("Please provide an URL to scrape")
		fmt.Println("Usage go run main.go <url>")
		os.Exit(1)
	}
	target_url := os.Args[1]
	fmt.Println("Target Url locked - ", target_url)
}


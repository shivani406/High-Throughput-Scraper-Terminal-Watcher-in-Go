package main

import (
	"fmt" // 
	"encoding/json" // translate struc obj into json
	"net/http"  // to open a raw network socket
	"os"  
	"sync" // keep main function waiting until all go-routines finish there work
)

type job_posting struct{

}
package main

import (
	"fmt"
    "log"
    "net/http"
    // "github.com/gorilla/websocket"
)

func main() {
    fmt.Println("Hello World")

    log.Fatal(http.ListenAndServe(":8080", nil))
}
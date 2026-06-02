package main

import (
	"fmt"
	"net/http"
)
func main() {
	mu := http.NewServeMux()
	server := http.Server{
		Handler: mu,
		Addr: ":8080",
	}
	mu.Handle("/", http.FileServer(http.Dir(".")))
	
	fmt.Println("Server running on port 8080")
	server.ListenAndServe()
}

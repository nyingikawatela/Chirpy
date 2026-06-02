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

	mu.Handle("/", http.FileServer(http.Dir("./pages")))
	mu.Handle("/assets/",http.StripPrefix("/assets/",http.FileServer(http.Dir("./assets")),),)
	fmt.Println("Server running on port 8080")
	server.ListenAndServe()
}

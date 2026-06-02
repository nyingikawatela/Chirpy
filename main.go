package main

import(
	"net/http"
)


func main() {
	mu := http.NewServeMux()
	server := http.Server{
		Handler: mu,
		Addr: ":8080",
	}
	server.ListenAndServe()
}

package main

import(
	"fmt"
	"net/http"
)


func main() {
	mux := http.NewServeMux()

	srv := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	fmt.Println("A iniciar o servidor na porta :8080...")

	err := srv.ListenAndServe()
	if err != nil {
		fmt.Printf("Erro ao iniciar o servidor: %s\n", err)
	}
}

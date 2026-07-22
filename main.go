package main

import (
	"fmt"
	"net/http"
)

func main() {
	repo := NewRepository()
	service := NewService(repo)
	handler := NewHandler(service)

	http.HandleFunc("/price", handler.GetPriceHandler)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprintln(w, "Price Service is running! Use /price?plan=basic&months=3")
	})

	fmt.Println("Server started at http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Server failed: %s\n", err)
	}
}

package main

import (
	"api-golang/handlers"
	"fmt"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/api/barang", handlers.HandleBarang)
	http.HandleFunc("/api/barang/", handlers.HandleBarang)

	port := ":8080"
	fmt.Printf("Server berjalan di http://localhost%s\n", port)

	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal(err)
	}
}

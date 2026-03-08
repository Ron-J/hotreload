package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Server running at %v\n", time.Now())
}

func main() {
	http.HandleFunc("/", handler)

	go func() {
		for {
			log.Println("Server heartbeat...")
			time.Sleep(5 * time.Second)
		}
	}()

	log.Println("Starting server on :8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}
}
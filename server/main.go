package main

import (
	"fmt"
	"log"
	"net/http"
	"sync/atomic"
	"time"
)

func main() {
	var requestCounter atomic.Uint64

	http.HandleFunc("/", func(responseWriter http.ResponseWriter, request *http.Request) {
		time.Sleep(5 * time.Millisecond)

		responseWriter.WriteHeader(http.StatusOK)

		_, writeError := fmt.Fprintln(
			responseWriter,
			"BenchForge test server is running",
		)
		if writeError != nil {
			log.Printf("write response: %v", writeError)
		}
	})

	http.HandleFunc("/failure", func(responseWriter http.ResponseWriter, request *http.Request) {
		time.Sleep(5 * time.Millisecond)

		http.Error(
			responseWriter,
			"Intentional test failure",
			http.StatusInternalServerError,
		)
	})

	http.HandleFunc("/mixed", func(responseWriter http.ResponseWriter, request *http.Request) {
		time.Sleep(5 * time.Millisecond)

		requestNumber := requestCounter.Add(1)

		if requestNumber%2 == 0 {
			responseWriter.WriteHeader(http.StatusOK)

			_, writeError := fmt.Fprintln(
				responseWriter,
				"Successful test response",
			)
			if writeError != nil {
				log.Printf("write response: %v", writeError)
			}

			return
		}

		http.Error(
			responseWriter,
			"Intentional mixed test failure",
			http.StatusInternalServerError,
		)
	})

	http.HandleFunc("/slow", func(responseWriter http.ResponseWriter, request *http.Request) {
		time.Sleep(10 * time.Second)

		responseWriter.WriteHeader(http.StatusOK)

		_, writeError := fmt.Fprintln(
			responseWriter,
			"Slow test response",
		)
		if writeError != nil {
			log.Printf("write response: %v", writeError)
		}
	})

	log.Println("BenchForge test server listening on :8080")

	serverError := http.ListenAndServe(":8080", nil)
	if serverError != nil {
		log.Fatalf("start HTTP server: %v", serverError)
	}
}

package main

import (
	"fmt"
	"net/http"
	"os"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	env := os.Getenv("APP_ENV")

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello Go! Env: %s, Args: %v\n", env, os.Args[1:])
	})

	fmt.Printf("Server running on port %s in %s mode...\n", port, env)
	http.ListenAndServe(":"+port, nil)
}

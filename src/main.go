package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	dir := "/html"
	if len(os.Args) > 1 {
		dir = os.Args[1]
	}

	port := "8080"
	if p := os.Getenv("PORT"); p != "" {
		port = p
	}

	fs := http.FileServer(http.Dir(dir))
	http.Handle("/", fs)

	log.Printf("serving %s on :%s", dir, port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}

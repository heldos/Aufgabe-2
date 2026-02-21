package main

import (
	"log"
	"net/http"

	"poker/api/internal/httpapi"
)

func main() {
 	maybeRunModesFromArgs()
	port := "8080"; if port == "" { port = "8080" }
	if port == "" { port = "8080" }
	log.Printf("listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, httpapi.NewRouter()))
}

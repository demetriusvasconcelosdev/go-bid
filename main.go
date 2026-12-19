package main

import (
	"crypto/rand"
	"go-bid/internal/application"
	"go-bid/internal/memory"
	"go-bid/internal/transport"
	"log"
	"net/http"
	"time"
)

func main() {
	s := application.Service{Repo: memory.New(), ID: rand.Text, Now: time.Now}
	server := http.Server{Addr: "127.0.0.1:8080", Handler: transport.Routes(s), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second}
	log.Fatal(server.ListenAndServe())
}

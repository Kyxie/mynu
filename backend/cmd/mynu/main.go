package main

import (
	"log"
	"net/http"
	"time"

	"github.com/kyxie/mynu"
)

func main() {
	config, err := mynu.ReadConfig()
	if err != nil {
		log.Fatal(err)
	}
	s, err := mynu.Open("/data", "/photos", config)
	if err != nil {
		log.Fatal("Could not open Mynu storage: ", err)
	}
	defer s.Close()
	server := http.Server{
		Addr: ":8080", Handler: s.Handler(), ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 45 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 90 * time.Second,
	}
	log.Print("Mynu listening on :8080")
	log.Fatal(server.ListenAndServe())
}

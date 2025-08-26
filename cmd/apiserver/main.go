package main

import (
	"log"
	"github.com/AygerimDev/go/http-rest-api-go/internal/app/apiserver"
)
func main() {
	s := apiserver.New()
	if err := s.Start(); err != nil{
		log.Fatal(err)
	}
}
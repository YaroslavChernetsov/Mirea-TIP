package main

import (
	"log"
	"os"
)

func main() {
	b, e := os.ReadFile("docs/swagger.yaml")
	if e != nil {
		log.Fatal(e)
	}
	if e = os.MkdirAll("api", 0755); e != nil {
		log.Fatal(e)
	}
	if e = os.WriteFile("api/swagger.yaml", b, 0644); e != nil {
		log.Fatal(e)
	}
}

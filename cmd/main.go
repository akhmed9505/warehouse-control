package main

import (
	"log"

	"github.com/akhmed9505/warehouse-control/cmd/app"
)

// Authentication type: Bearer token. In the authorization header, use: Bearer {token}
func main() {
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

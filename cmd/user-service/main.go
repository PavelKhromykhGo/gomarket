package main

import (
	"fmt"
	"log"

	"github.com/PavelKhromykhGo/gomarket/config"
)

func main() {
	cfg := config.MustLoad()

	log.Printf("starting env=%s port=%d db_host=%s",
		cfg.Env,
		cfg.HTTPPort,
		cfg.Database.Host,
	)

	fmt.Println("user-service started")
}

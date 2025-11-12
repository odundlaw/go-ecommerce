package main

import (
	"log"
	"os"
)

func main() {
	cfg := Config{
		addr: ":8080",
		db:   DBConfig{},
	}

	api := Application{
		config: cfg,
	}

	if err := api.run(api.mount()); err != nil {
		log.Printf("server has failed to start, err: %s", err)
		os.Exit(1)
	}
}

package main

import (
	"log/slog"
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

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	if err := api.run(api.mount()); err != nil {
		slog.Error("server has failed to start", "error", err)
		os.Exit(1)
	}
}

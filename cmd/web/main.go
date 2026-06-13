package main

import (
	"flag"
	"log/slog"
	"net/http"
	"os"
)

type application struct {
	log *slog.Logger
}

func main() {
	addr := flag.String("addr", ":4000", "HTTP network address")
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))

	app := &application{
		log: logger,
	}

	logger.Info("Starting server", "addr", *addr)

	if err := http.ListenAndServe(*addr, app.routes()); err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
}

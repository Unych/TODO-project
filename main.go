package main

import (
	"log"
	"os"

	"github.com/Unych/TODO-project/pkg/db"
	"github.com/Unych/TODO-project/pkg/server"
)

func main() {
	if err := run(); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

func run() error {
	dbFile := os.Getenv("TODO_DBFILE")
	if dbFile == "" {
		dbFile = "scheduler.db"
	}
	if err := db.Init(dbFile); err != nil {
		return err
	}
	defer db.Close()

	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}

	log.Printf("Server listening on http://localhost:%s", port)
	return server.Run(port)
}

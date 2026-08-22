package main

import (
	"example.com/skyroute/internal/catalog"
	"example.com/skyroute/internal/config"
	"example.com/skyroute/internal/planner"
	"example.com/skyroute/internal/service"
	"example.com/skyroute/internal/storage"
	"example.com/skyroute/internal/transport"
	"log"
	"net/http"
)

func main() {
	cfg := config.Load()
	store := storage.NewMemory()
	catalogSvc := catalog.New(store)
	planSvc := planner.New(store)
	app := service.New(catalogSvc, planSvc, store)
	handler := transport.New(app)
	log.Printf("skyroute listening on %s", cfg.Address)
	if err := http.ListenAndServe(cfg.Address, handler); err != nil {
		log.Fatal(err)
	}
}

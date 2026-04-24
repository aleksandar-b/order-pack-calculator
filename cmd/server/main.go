package main

import (
	"log"
	"net/http"
	"time"

	"github.com/aleksandarbrajkovic/order-pack-calculator/internal/config"
	apphttp "github.com/aleksandarbrajkovic/order-pack-calculator/internal/http"
)

func main() {
	appConfig, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	packStore, err := config.NewPackStore(appConfig.PackSizes)
	if err != nil {
		log.Fatalf("initialize pack store: %v", err)
	}

	server, err := apphttp.NewServer(packStore)
	if err != nil {
		log.Fatalf("initialize server: %v", err)
	}

	httpServer := &http.Server{
		Addr:              ":" + appConfig.Port,
		Handler:           server.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("starting order pack calculator on :%s", appConfig.Port)
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server stopped unexpectedly: %v", err)
	}
}

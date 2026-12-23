package main

import (
	"github.com/Pizzaro-org/notification-service/internal/mailer"
	"github.com/Pizzaro-org/notification-service/internal/notifications"
	"github.com/Pizzaro-org/notification-service/internal/server"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	token := os.Getenv("SERVICE_TOKEN")
	if token == "" {
		log.Fatal("SERVICE_TOKEN required")
	}
	sender, err := mailer.FromEnv()
	if err != nil {
		log.Fatal(err)
	}
	api := http.NewServeMux()
	notifications.Register(api, sender)
	probes := http.NewServeMux()
	for _, path := range []string{"GET /health", "GET /ready"} {
		probes.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"status":"ok"}`))
		})
	}
	srv := &http.Server{Addr: ":8080", Handler: server.New(probes, api, token), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	log.Fatal(srv.ListenAndServe())
}

package main

import (
	"log"
	"net/http"
	"os"

	"whatsapp-bot-backend/handlers"
	"whatsapp-bot-backend/whatsapp"
)

// corsMiddleware adds CORS headers to allow frontend requests
func corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next(w, r)
	}
}

func main() {
	// init DB (currently connection only, WhatsApp session storage would use this)
	err := whatsapp.Init() // init whatsapp client and DB inside package
	if err != nil {
		log.Fatalf("failed to init whatsapp client: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/qr", corsMiddleware(handlers.QRHandler))
	mux.HandleFunc("/send-message", corsMiddleware(handlers.SendMessageHandler))
	mux.HandleFunc("/status", corsMiddleware(handlers.StatusHandler))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	srv := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}
	log.Printf("server listening on %s", srv.Addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server exited: %v", err)
	}
}

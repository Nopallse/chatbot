package handlers

import (
	"encoding/json"
	"net/http"

	"whatsapp-bot-backend/whatsapp"
)

// StatusHandler returns the current WhatsApp connection status
func StatusHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	status := whatsapp.GetConnectionStatus()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(status)
}

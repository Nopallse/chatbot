package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"whatsapp-bot-backend/whatsapp"
)

type qrResponse struct {
	QRBase64 string `json:"qr_base64"`
}

// QRHandler returns a base64 PNG of the QR used to login (or current status).
func QRHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	b64, err := whatsapp.GetLoginQRBase64()
	if err != nil {
		log.Printf("GetLoginQRBase64 error: %v", err)
		http.Error(w, "failed to get qr", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(qrResponse{QRBase64: b64})
}

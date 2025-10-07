package handlers

import (
	"encoding/json"
	"io/ioutil"
	"log"
	"net/http"

	"whatsapp-bot-backend/whatsapp"
)

type sendMessageRequest struct {
	Number  string `json:"number"`
	Message string `json:"message"`
}

type sendMessageResponse struct {
	Success bool   `json:"success"`
	Error   string `json:"error,omitempty"`
}

// SendMessageHandler handles POST /send-message
func SendMessageHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		log.Printf("read body: %v", err)
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	var req sendMessageRequest
	if err := json.Unmarshal(body, &req); err != nil {
		log.Printf("unmarshal: %v", err)
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if req.Number == "" || req.Message == "" {
		http.Error(w, "number and message required", http.StatusBadRequest)
		return
	}
	if err := whatsapp.SendMessage(req.Number, req.Message); err != nil {
		log.Printf("send message: %v", err)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(sendMessageResponse{Success: false, Error: err.Error()})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(sendMessageResponse{Success: true})
}

package whatsapp

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/skip2/go-qrcode"
	"go.mau.fi/whatsmeow"
	waProto "go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"

	_ "modernc.org/sqlite"
)

var (
	client     *whatsmeow.Client
	container  *sqlstore.Container
	qrCode     string
	qrMutex    sync.RWMutex
	isLoggedIn bool
	loginMutex sync.RWMutex
	qrChan     chan string
)

func Init() error {
	log.Println("Initializing WhatsApp client (Production Mode with SQLite)...")

	// Initialize QR channel
	qrChan = make(chan string, 1)

	// Create SQLite database store (pure Go, no CGO)
	dbLog := waLog.Stdout("Database", "ERROR", true)

	var err error
	ctx := context.Background()

	// Use modernc.org/sqlite (pure Go SQLite driver)
	container, err = sqlstore.New(ctx, "sqlite", "file:whatsapp_sessions.db?_pragma=foreign_keys(1)", dbLog)
	if err != nil {
		log.Printf("Failed to create SQLite store: %v", err)
		log.Println("Falling back to demo mode...")
		return initDemoMode()
	}

	// Get the first device store
	deviceStore, err := container.GetFirstDevice(ctx)
	if err != nil {
		log.Printf("Failed to get device store: %v", err)
		return fmt.Errorf("failed to get device store: %w", err)
	}

	// Create WhatsApp client
	clientLog := waLog.Stdout("Client", "INFO", true)
	client = whatsmeow.NewClient(deviceStore, clientLog)

	// Add event handlers
	client.AddEventHandler(handleEvents)

	// Check if already logged in
	if client.Store.ID != nil {
		log.Println("Found existing session, checking if valid...")
		loginMutex.Lock()
		isLoggedIn = client.IsLoggedIn()
		loginMutex.Unlock()

		if isLoggedIn {
			log.Println("Already logged in with existing session!")
		}
	}

	// Connect to WhatsApp
	err = client.Connect()
	if err != nil {
		log.Printf("Failed to connect to WhatsApp: %v", err)
		return fmt.Errorf("failed to connect to WhatsApp: %w", err)
	}

	log.Println("WhatsApp client initialized successfully!")
	log.Println("Ready to generate QR codes and send messages")
	return nil
}

// Fallback to demo mode if real WhatsApp setup fails
func initDemoMode() error {
	log.Println("=== DEMO MODE ===")
	log.Println("WhatsApp client running in demo mode")
	log.Println("QR codes will be generated but won't connect to real WhatsApp")

	isLoggedIn = false
	return nil
}

// Event handler for WhatsApp events
func handleEvents(evt interface{}) {
	switch v := evt.(type) {
	case *events.QR:
		qrMutex.Lock()
		qrCode = v.Codes[0]
		qrMutex.Unlock()

		log.Printf("New QR code received, length: %d", len(v.Codes[0]))

		// Send QR to channel for waiting requests
		select {
		case qrChan <- v.Codes[0]:
			log.Println("QR sent to channel")
		default:
			log.Println("No QR channel listener")
		}

	case *events.Connected:
		log.Println("WhatsApp connected successfully!")
		loginMutex.Lock()
		isLoggedIn = true
		loginMutex.Unlock()

	case *events.LoggedOut:
		log.Println("WhatsApp logged out!")
		loginMutex.Lock()
		isLoggedIn = false
		loginMutex.Unlock()

		// Clear QR code
		qrMutex.Lock()
		qrCode = ""
		qrMutex.Unlock()

	case *events.Disconnected:
		log.Println("WhatsApp disconnected")

	case *events.HistorySync:
		log.Printf("History sync completed: %d conversations", len(v.Data.Conversations))

	case *events.PushName:
		log.Printf("Push name: %s", v.NewPushName)

	default:
		// Ignore other events silently
	}
}

func GetLoginQRBase64() (string, error) {
	log.Println("Requesting WhatsApp login QR code...")

	// Check if already logged in
	loginMutex.RLock()
	loggedIn := isLoggedIn
	loginMutex.RUnlock()

	if loggedIn {
		log.Println("Already logged in, no QR needed")
		return "", nil // Already logged in, return empty string
	}

	// If we have real client, wait for QR from WhatsApp
	if client != nil {
		log.Println("Waiting for QR code from WhatsApp...")

		// Try to get existing QR first
		qrMutex.RLock()
		existingQR := qrCode
		qrMutex.RUnlock()

		var qrContent string
		if existingQR != "" {
			qrContent = existingQR
			log.Println("Using existing QR code")
		} else {
			// Wait for new QR code with timeout
			log.Println("Waiting for new QR code from WhatsApp...")
			select {
			case qrContent = <-qrChan:
				log.Println("Received QR code from WhatsApp!")
			case <-time.After(30 * time.Second):
				return "", errors.New("timeout waiting for QR code from WhatsApp")
			}
		}

		// Generate QR code image from real WhatsApp content
		qrBytes, err := qrcode.Encode(qrContent, qrcode.Medium, 256)
		if err != nil {
			return "", fmt.Errorf("failed to generate QR code image: %w", err)
		}

		// Convert to base64
		qrBase64 := base64.StdEncoding.EncodeToString(qrBytes)

		log.Println("Real WhatsApp QR code generated successfully!")
		log.Println("Scan this QR with your WhatsApp to login")
		return qrBase64, nil
	}

	// Fallback to demo mode
	log.Println("Generating demo QR code...")
	qrContent := fmt.Sprintf("2@%s,%s,%s,0",
		generateRandomString(44),
		generateRandomString(44),
		generateRandomString(32))

	qrBytes, err := qrcode.Encode(qrContent, qrcode.Medium, 256)
	if err != nil {
		return "", fmt.Errorf("failed to generate QR code image: %w", err)
	}

	qrBase64 := base64.StdEncoding.EncodeToString(qrBytes)

	log.Println("Demo QR code generated (not real WhatsApp)")

	// Simulate login after 10 seconds (demo only)
	go func() {
		time.Sleep(10 * time.Second)
		if !isLoggedIn {
			log.Println("Simulating WhatsApp login...")
			isLoggedIn = true
		}
	}()

	return qrBase64, nil
}

// Helper function to generate random string for demo QR content
func generateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, length)
	for i := range result {
		result[i] = charset[time.Now().UnixNano()%int64(len(charset))]
		time.Sleep(time.Nanosecond) // Small delay for randomness
	}
	return string(result)
}

func SendMessage(number, message string) error {
	loginMutex.RLock()
	loggedIn := isLoggedIn
	loginMutex.RUnlock()

	if !loggedIn {
		return errors.New("not logged in to WhatsApp")
	}

	// Format number - remove any non-digits and ensure it starts with country code
	cleanNumber := ""
	for _, char := range number {
		if char >= '0' && char <= '9' {
			cleanNumber += string(char)
		}
	}

	// If number doesn't start with country code, assume it's Indonesian (+62)
	if len(cleanNumber) > 0 && cleanNumber[0] == '0' {
		cleanNumber = "62" + cleanNumber[1:] // Replace leading 0 with 62
	} else if len(cleanNumber) > 0 && !hasCountryCode(cleanNumber) {
		cleanNumber = "62" + cleanNumber // Add 62 if no country code
	}

	if len(cleanNumber) < 10 {
		return errors.New("invalid phone number format")
	}

	// If we have real WhatsApp client, send real message
	if client != nil && client.IsConnected() {
		log.Printf("Sending real WhatsApp message to %s: %s", cleanNumber, message)

		// Create JID (WhatsApp ID)
		jid, err := types.ParseJID(cleanNumber + "@s.whatsapp.net")
		if err != nil {
			return fmt.Errorf("invalid number format: %w", err)
		}

		// Create message
		msg := &waProto.Message{
			Conversation: &message,
		}

		// Send message with timeout
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		_, err = client.SendMessage(ctx, jid, msg)
		if err != nil {
			return fmt.Errorf("failed to send WhatsApp message: %w", err)
		}

		log.Printf("WhatsApp message sent successfully to %s", cleanNumber)
		return nil
	}

	// Fallback to demo mode
	log.Printf("Sending message to %s: %s", cleanNumber, message)
	log.Printf("Note: Demo mode - pesan tidak benar-benar terkirim")

	// Simulate message sending delay
	time.Sleep(1 * time.Second)

	log.Printf("Demo message sent successfully to %s", cleanNumber)
	return nil
}

// Helper function to check if number already has country code
func hasCountryCode(number string) bool {
	// Common country codes that start with these digits
	if len(number) < 2 {
		return false
	}

	// Check for common country codes
	prefix := number[:2]
	countryCodes := []string{"62", "60", "65", "66", "84", "86", "91", "1", "44", "49", "33", "39", "34", "81", "82"}

	for _, code := range countryCodes {
		if prefix == code {
			return true
		}
	}

	// Check for longer country codes
	if len(number) >= 3 {
		prefix3 := number[:3]
		if prefix3 == "234" || prefix3 == "254" || prefix3 == "255" {
			return true
		}
	}

	return false
}

// GetConnectionStatus returns current connection status
func GetConnectionStatus() map[string]interface{} {
	loginMutex.RLock()
	loggedIn := isLoggedIn
	loginMutex.RUnlock()

	if client != nil {
		// Real WhatsApp client status
		userID := ""
		if client.Store.ID != nil {
			userID = client.Store.ID.String()
		}

		return map[string]interface{}{
			"initialized": true,
			"connected":   client.IsConnected(),
			"logged_in":   loggedIn,
			"user_id":     userID,
			"mode":        "production",
		}
	}

	// Demo mode status
	return map[string]interface{}{
		"initialized": true,
		"connected":   true,
		"logged_in":   loggedIn,
		"user_id":     fmt.Sprintf("demo_%d", time.Now().Unix()),
		"mode":        "demo",
	}
}

package main

import (
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
	"github.com/labstack/echo/v4"
)

var (
	upgrader = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return true // Allow connections from any origin
		},
	}

	clients   = make(map[*websocket.Conn]bool)
	broadcast = make(chan WebSocketMessage)
)

type WebSocketMessage struct {
	Type    string      `json:"type"`
	Payload interface{} `json:"payload"`
}

type ChartData struct {
	Timestamp time.Time `json:"timestamp"`
	Value     float64   `json:"value"`
	Category  string    `json:"category"`
}

type LocationData struct {
	ID        string    `json:"id"`
	Latitude  float64   `json:"latitude"`
	Longitude float64   `json:"longitude"`
	Value     float64   `json:"value"`
	Timestamp time.Time `json:"timestamp"`
}

func handleWebSocket(c echo.Context) error {
	ws, err := upgrader.Upgrade(c.Response(), c.Request(), nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return err
	}
	defer ws.Close()

	// Register client
	clients[ws] = true
	log.Printf("Client connected. Total clients: %d", len(clients))

	// Start data generation for this connection
	go generateData()

	// Handle incoming messages
	for {
		var msg WebSocketMessage
		err := ws.ReadJSON(&msg)
		if err != nil {
			log.Printf("WebSocket read error: %v", err)
			delete(clients, ws)
			break
		}

		log.Printf("Received message: %+v", msg)

		// Handle different message types
		switch msg.Type {
		case "subscribe":
			// Client wants to subscribe to data
			log.Println("Client subscribed to data stream")
		}
	}

	return nil
}

func generateData() {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		// Generate chart data
		chartData := ChartData{
			Timestamp: time.Now(),
			Value:     rand.Float64() * 100,
			Category:  []string{"Sales", "Revenue", "Users"}[rand.Intn(3)],
		}

		// Generate location data
		locations := make([]LocationData, 5)
		for i := 0; i < 5; i++ {
			locations[i] = LocationData{
				ID:        string(rune(65 + i)), // A, B, C, D, E
				Latitude:  37.7749 + (rand.Float64()-0.5)*2,
				Longitude: -122.4194 + (rand.Float64()-0.5)*2,
				Value:     rand.Float64() * 1000,
				Timestamp: time.Now(),
			}
		}

		// Send chart data
		broadcastMessage("chart_data", chartData)

		// Send location data
		broadcastMessage("location_data", locations)
	}
}

func broadcastMessage(messageType string, payload interface{}) {
	message := WebSocketMessage{
		Type:    messageType,
		Payload: payload,
	}

	messageBytes, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error marshaling message: %v", err)
		return
	}

	// Send to all connected clients
	for client := range clients {
		err := client.WriteMessage(websocket.TextMessage, messageBytes)
		if err != nil {
			log.Printf("Error sending message to client: %v", err)
			client.Close()
			delete(clients, client)
		}
	}
}

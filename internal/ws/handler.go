package ws

// Filename: internal/ws/handler.go

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

// Part 4: JSON Command Structures
type CommandRequest struct {
	Command string  `json:"command"`
	A       float64 `json:"a"`
	B       float64 `json:"b"`
}

type CommandResponse struct {
	Result  float64 `json:"result"`
	Command string  `json:"command"`
	Error   string  `json:"error,omitempty"`
}

// Heartbeat and timeout settings
const (
	writeWait  = 5 * time.Second     // max time to complete a write
	pongWait   = 30 * time.Second    // if we don't get a pong in 30s, time out
	pingPeriod = (pongWait * 9) / 10 // send pings at ~90% of pongWait (e.g., 27s)
)

// Part 3: Message counter for broadcast
var messageCounter uint64

// Only allow pages served from this origin to connect
var allowedOrigins = []string{
	"http://localhost:4000",
	"http://127.0.0.1:5500",
}

func originAllowed(o string) bool {
	if o == "" {
		return false
	}
	for _, a := range allowedOrigins {
		if strings.EqualFold(o, a) {
			return true
		}
	}
	return false
}

// reverseString reverses a string, to handle emojis and stuffs
func reverseString(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// processCommand handles JSON commands for the calculator
func processCommand(payload []byte) ([]byte, error) {
	var req CommandRequest
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, err
	}

	var resp CommandResponse
	resp.Command = req.Command

	switch req.Command {
	case "add":
		resp.Result = req.A + req.B
	case "subtract":
		resp.Result = req.A - req.B
	case "multiply":
		resp.Result = req.A * req.B
	case "divide":
		if req.B == 0 {
			resp.Error = "division by zero"
		} else {
			resp.Result = req.A / req.B
		}
	default:
		resp.Error = "unknown command"
	}

	return json.Marshal(resp)
}

// The upgrader object is used when we need to upgrade from HTTP to RFC 6455
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		ok := originAllowed(origin)
		if !ok {
			log.Printf("blocked cross-origin websocket: Origin=%q Path=%s", origin, r.URL.Path)
		}
		return ok
	},
	Error: func(w http.ResponseWriter, r *http.Request, status int, reason error) {
		http.Error(w, "origin not allowed", http.StatusForbidden)
	},
}

// Attempt to upgrade from HTTP to RFC 6455
func HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	// Has to be an HTTP GET request
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Upgrade the connection from HTTP to RFC 6455
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("upgrade error: %v", err)
		return
	}
	defer conn.Close()

	log.Printf("connection opened from %s", r.RemoteAddr)

	// Limit message size
	conn.SetReadLimit(1024 * 4)

	// PING / PONG SETUP

	// Idle timeout window starts now: must receive a pong within pongWait
	_ = conn.SetReadDeadline(time.Now().Add(pongWait))

	// On each pong, extend the read deadline again
	conn.SetPongHandler(func(appData string) error {
		_ = conn.SetReadDeadline(time.Now().Add(pongWait))
		log.Printf("pong from %s (data=%q)", r.RemoteAddr, appData)
		return nil
	})

	// Start a goroutine that sends pings every pingPeriod
	done := make(chan struct{})
	ticker := time.NewTicker(pingPeriod)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				// Send a ping; if this fails, the read loop will notice soon
				_ = conn.SetWriteDeadline(time.Now().Add(writeWait))
				if err := conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(writeWait)); err != nil {
					log.Printf("ping write error: %v", err)
					return
				}
				log.Printf("ping → %s", r.RemoteAddr)
			case <-done:
				return
			}
		}
	}()

	// Read/Echo loop
	for {
		msgType, payload, err := conn.ReadMessage()
		if err != nil {
			// This error will be:
			//  - a timeout (no pong in time), or
			//  - a normal close, or
			//  - some other read error
			log.Printf("read error (timeout/close): %v", err)

			// Try to send a graceful close so the client can see 1000 instead of 1006
			_ = conn.SetWriteDeadline(time.Now().Add(writeWait))
			_ = conn.WriteControl(
				websocket.CloseMessage,
				websocket.FormatCloseMessage(websocket.CloseNormalClosure, "idle timeout"),
				time.Now().Add(writeWait),
			)

			break
		}

		// We successfully read a message; normal traffic also keeps the connection alive.
		// Note: the pong handler also updates the read deadline on pongs.

		// Echo back text messages
		if msgType == websocket.TextMessage {
			_ = conn.SetWriteDeadline(time.Now().Add(writeWait))

			// Part 4: JSON Command Processing
			// Trim whitespace to ensure we detect JSON correctly
			trimmed := bytes.TrimSpace(payload)
			if len(trimmed) > 0 && trimmed[0] == '{' {
				response, err := processCommand(trimmed)
				if err != nil {
					log.Printf("json processing error: %v", err)
					// Optionally send error back to client, but for now just log it
					// or send a generic error response if desired.
					// Let's send the error as a JSON response if possible
					errResp := CommandResponse{Error: err.Error()}
					if jsonBytes, jsonErr := json.Marshal(errResp); jsonErr == nil {
						_ = conn.WriteMessage(websocket.TextMessage, jsonBytes)
					}
					continue
				}
				if err := conn.WriteMessage(websocket.TextMessage, response); err != nil {
					log.Printf("write error: %v", err)
					break
				}
				continue
			}

			// Part 3: Increment message counter atomically
			count := atomic.AddUint64(&messageCounter, 1)

			// Part 1: Uppercase Echo
			if strings.HasPrefix(string(payload), "UPPER:") {
				payload = []byte(strings.ToUpper(strings.TrimPrefix(string(payload), "UPPER:")))
			}

			// Part 2: Reverse Echo
			if strings.HasPrefix(string(payload), "REVERSE:") {
				payload = []byte(reverseString(strings.TrimPrefix(string(payload), "REVERSE:")))
			}

			// Part 3: Format response with message counter
			response := fmt.Sprintf("[Msg #%d] %s", count, string(payload))

			if err := conn.WriteMessage(websocket.TextMessage, []byte(response)); err != nil {
				log.Printf("write error: %v", err)
				break
			}
		}
	}

	// Stop the ping goroutine
	close(done)

	log.Printf("connection closed from %s", r.RemoteAddr)
}

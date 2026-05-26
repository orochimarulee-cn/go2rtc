package ws

import (
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// FrameClient represents an AI Engine frame consumer
type FrameClient struct {
	conn     *websocket.Conn
	cameraID string
	mu       sync.Mutex
}

var (
	frameClients   = make(map[*FrameClient]bool)
	frameClientsMu sync.Mutex
)

// HandleFrameWS handles AI Engine frame subscription WebSocket connections.
// URL: ws://host:1984/api/ws/frames?camera=camera_id
func HandleFrameWS(w http.ResponseWriter, r *http.Request) {
	cameraID := r.URL.Query().Get("camera")
	if cameraID == "" {
		http.Error(w, "camera parameter required", http.StatusBadRequest)
		return
	}

	conn, err := wsUp.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	client := &FrameClient{
		conn:     conn,
		cameraID: cameraID,
	}

	frameClientsMu.Lock()
	frameClients[client] = true
	frameClientsMu.Unlock()

	// Read control messages from the client (switch camera, stop)
	go func() {
		defer func() {
			frameClientsMu.Lock()
			delete(frameClients, client)
			frameClientsMu.Unlock()
			conn.Close()
		}()
		for {
			var msg struct {
				Action string `json:"action"`
				Camera string `json:"camera"`
			}
			if err := conn.ReadJSON(&msg); err != nil {
				return
			}
			if msg.Action == "stop" {
				return
			}
			if msg.Action == "switch" && msg.Camera != "" {
				client.mu.Lock()
				client.cameraID = msg.Camera
				client.mu.Unlock()
			}
		}
	}()
}

// SendFrame pushes a JPEG frame to all clients subscribed to the given camera.
func SendFrame(cameraID string, jpegData []byte) {
	frameClientsMu.Lock()
	defer frameClientsMu.Unlock()

	for client := range frameClients {
		client.mu.Lock()
		cam := client.cameraID
		client.mu.Unlock()
		if cam == cameraID {
			client.mu.Lock()
			client.conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
			err := client.conn.WriteMessage(websocket.BinaryMessage, jpegData)
			client.mu.Unlock()
			if err != nil {
				client.conn.Close()
				delete(frameClients, client)
			}
		}
	}
}

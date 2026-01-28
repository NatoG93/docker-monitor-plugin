package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"reflect"
	"unsafe"

	"github.com/gorilla/websocket"
)

// setImageFixed sends an image without the space bug in the SDK
func (p *plugin) setImageFixed(context string, imgBytes []byte) error {
	b64 := base64.StdEncoding.EncodeToString(imgBytes)

	// FIXED: No space after "base64,"
	event := map[string]interface{}{
		"event":   "setImage",
		"context": context,
		"payload": map[string]interface{}{
			"image":  fmt.Sprintf("data:image/png;base64,%s", b64), // NO SPACE!
			"target": 0,
		},
	}

	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("setImage marshal: %v", err)
	}

	// Access the websocket connection via reflection
	conn := p.getWebSocketConn()
	if conn == nil {
		return fmt.Errorf("could not access websocket connection")
	}

	// CRITICAL FIX: Protect WebSocket writes with dedicated mutex to prevent concurrent writes
	// Multiple tiles updating simultaneously will cause "concurrent write" panic
	p.wsMux.Lock()
	defer p.wsMux.Unlock()

	return conn.WriteMessage(websocket.TextMessage, data)
}

// getWebSocketConn uses reflection to access the private conn field
func (p *plugin) getWebSocketConn() *websocket.Conn {
	sdValue := reflect.ValueOf(p.sd).Elem()
	connField := sdValue.FieldByName("conn")

	if !connField.IsValid() {
		return nil
	}

	// Make the private field accessible
	connField = reflect.NewAt(connField.Type(), unsafe.Pointer(connField.UnsafeAddr())).Elem()
	return connField.Interface().(*websocket.Conn)
}

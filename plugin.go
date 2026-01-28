package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/shayne/go-streamdeck-sdk"
)

type tile struct {
	context     string
	serverAlias string // Server alias from settings (e.g. "homelab")
	refreshRate int    // Refresh interval in seconds
	ticker      *time.Ticker
	stopChan    chan bool
}

type plugin struct {
	sd      *streamdeck.StreamDeck
	tiles   map[string]*tile
	tileMux sync.Mutex        // Protects tiles map
	wsMux   sync.Mutex        // Protects WebSocket writes
}

func newPlugin(port, uuid, event, info string) *plugin {
	sd := streamdeck.NewStreamDeck(port, uuid, event, info)
	p := &plugin{sd: sd, tiles: make(map[string]*tile)}
	sd.SetDelegate(p)
	return p
}

func (p *plugin) Run() {
	err := p.sd.Connect()
	if err != nil {
		log.Fatalf("Connect: %v\n", err)
	}
	p.sd.ListenAndWait()
}

func (p *plugin) startTileUpdateLoop(t *tile) {
	refreshRate := t.refreshRate
	if refreshRate < 5 {
		refreshRate = 60 // Default to 60 seconds
	}

	t.ticker = time.NewTicker(time.Duration(refreshRate) * time.Second)
	t.stopChan = make(chan bool)

	go func() {
		for {
			select {
			case <-t.ticker.C:
				p.updateTile(t)
			case <-t.stopChan:
				t.ticker.Stop()
				return
			}
		}
	}()
}

func (p *plugin) stopTileUpdateLoop(t *tile) {
	if t.stopChan != nil {
		t.stopChan <- true
	}
}

func (p *plugin) updateTile(t *tile) {
	serverAlias := t.serverAlias
	if serverAlias == "" {
		serverAlias = "homelab" // Default
	}

	// Clean string (Stream Deck sometimes sends newlines)
	serverAlias = strings.TrimSpace(serverAlias)

	log.Printf("Updating tile %s for server: %s", t.context, serverAlias)

	// 1. Fetch Data (SSH)
	green, red, err := CheckDockerStatus(serverAlias)
	if err != nil {
		log.Printf("Error checking %s: %v", serverAlias, err)
		// Draw Error Tile
		imgBytes, drawErr := DrawErrorTile(strings.ToUpper(serverAlias))
		if drawErr != nil {
			log.Printf("Error drawing error tile: %v", drawErr)
			return
		}
		// Use fixed version to avoid base64 space bug
		err = p.setImageFixed(t.context, imgBytes)
		if err != nil {
			log.Printf("Error setting error tile image: %v", err)
		}
		return
	}

	// 2. Draw Image
	// We pass the alias as title, or could pass a custom title if we had settings
	log.Printf("Drawing tile for %s with green=%d, red=%d", serverAlias, green, red)
	imgBytes, err := DrawTile(strings.ToUpper(serverAlias), green, red)
	if err != nil {
		log.Printf("Error drawing tile: %v", err)
		return
	}
	log.Printf("Successfully drew tile, image size: %d bytes", len(imgBytes))

	// DEBUG: Save image to file
	debugPath := fmt.Sprintf("/tmp/streamdeck-debug-%s.png", strings.ReplaceAll(serverAlias, " ", "-"))
	err = os.WriteFile(debugPath, imgBytes, 0644)
	if err != nil {
		log.Printf("Failed to save debug image: %v", err)
	} else {
		log.Printf("Saved debug image to: %s", debugPath)
	}

	// 3. Set Image
	defer func() {
		if r := recover(); r != nil {
			log.Printf("PANIC in SetImage: %v", r)
		}
	}()

	log.Printf("About to call SetImage with context=%s, imageSize=%d", t.context, len(imgBytes))

	// Clear any title overlay so our image shows properly
	titleErr := p.sd.SetTitle(t.context, "")
	if titleErr != nil {
		log.Printf("Error clearing title: %v", titleErr)
	}

	// Use our custom SetImage to fix the base64 space bug
	err = p.setImageFixed(t.context, imgBytes)
	if err != nil {
		log.Printf("Error setting image: %v", err)
	} else {
		log.Printf("Successfully set image on Stream Deck")
	}
}

// Events

func (p *plugin) OnConnected(conn *websocket.Conn) {
	log.Println("Plugin Connected!")
}

func (p *plugin) OnWillAppear(ev *streamdeck.EvWillAppear) {
	p.tileMux.Lock()
	defer p.tileMux.Unlock()

	log.Printf("Tile appeared: %s", ev.Context)

	// Read settings
	serverAlias := ""
	refreshRate := 60
	if ev.Payload.Settings != nil {
		var settings map[string]interface{}
		err := json.Unmarshal(*ev.Payload.Settings, &settings)
		if err == nil {
			if alias, ok := settings["serverAlias"].(string); ok {
				serverAlias = alias
				log.Printf("Server alias from settings: %s", serverAlias)
			}
			if rate, ok := settings["refreshRate"].(float64); ok {
				refreshRate = int(rate)
				log.Printf("Refresh rate from settings: %d seconds", refreshRate)
			}
		} else {
			log.Printf("Error unmarshaling settings: %v", err)
		}
	}

	t := &tile{
		context:     ev.Context,
		serverAlias: serverAlias,
		refreshRate: refreshRate,
	}
	p.tiles[ev.Context] = t

	// Trigger immediate update
	go p.updateTile(t)

	// Start periodic updates
	p.startTileUpdateLoop(t)
}

func (p *plugin) OnTitleParametersDidChange(ev *streamdeck.EvTitleParametersDidChange) {}

func (p *plugin) OnApplicationDidLaunch(ev *streamdeck.EvApplication) {}
func (p *plugin) OnApplicationDidTerminate(ev *streamdeck.EvApplication) {}

func (p *plugin) OnPropertyInspectorConnected(ev *streamdeck.EvSendToPlugin) {}

func (p *plugin) OnSendToPlugin(ev *streamdeck.EvSendToPlugin) {
	// This handles manual messages from Property Inspector
	log.Printf("OnSendToPlugin called with context: %s", ev.Context)
}

func (p *plugin) OnWillDisappear(ev *streamdeck.EvWillDisappear) {
	p.tileMux.Lock()
	t, exists := p.tiles[ev.Context]
	if exists {
		p.stopTileUpdateLoop(t)
		delete(p.tiles, ev.Context)
	}
	p.tileMux.Unlock()
}

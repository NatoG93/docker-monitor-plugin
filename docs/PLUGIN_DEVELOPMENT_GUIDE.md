# OpenDeck/Stream Deck Plugin Development Guide

## Overview
This guide documents how to build a dynamic Stream Deck plugin that updates tile images based on external data sources. This was learned while building the Docker Monitor plugin for OpenDeck.

---

## Architecture: Frontend vs Backend

### Frontend (UI/Display)
- **Property Inspector** (`propertyInspector/docker-settings.html`)
  - HTML/JavaScript interface for user settings
  - Connects via WebSocket to the plugin
  - Sends settings via `setSettings` event

- **Dynamic Image Generation** (`drawing.go`)
  - Creates PNG images with text, shapes, colors
  - Uses TrueType fonts for text rendering
  - Generates 72x72px images for Stream Deck tiles

### Backend (Data Collection)
- **SSH Connection** (`ssh.go`)
  - Connects to remote servers
  - Executes Docker commands
  - Parses container status

- **Data Processing** (`plugin.go`)
  - Receives settings from Property Inspector
  - Fetches data from backend sources
  - Triggers image regeneration
  - Sends images to Stream Deck

---

## Critical Lessons Learned

### 1. **The Base64 Space Bug** ⚠️
**Problem**: The `go-streamdeck-sdk` has a bug where it adds a space after `base64,` in data URIs:
```go
// BROKEN (SDK default):
"data:image/png;base64, iVBOR..."
                      ^ SPACE!

// FIXED (what OpenDeck needs):
"data:image/png;base64,iVBOR..."
                     ^ NO SPACE
```

**Solution**: Create a custom `setImageFixed()` function that bypasses the SDK and sends the correct format.

**File**: `fix_setimage.go`
```go
func (p *plugin) setImageFixed(context string, imgBytes []byte) error {
    b64 := base64.StdEncoding.EncodeToString(imgBytes)
    event := map[string]interface{}{
        "event":   "setImage",
        "context": context,
        "payload": map[string]interface{}{
            "image":  fmt.Sprintf("data:image/png;base64,%s", b64), // NO SPACE!
            "target": 0,
        },
    }
    // ... send via websocket
}
```

---

### 2. **Manifest Configuration**
**Problem**: Setting `"Image": "icon"` in the States array forces a static icon.

**Solution**: Remove static image references to allow dynamic updates:
```json
{
  "States": [
    {
      "TitleAlignment": "middle",
      "FontSize": 16,
      "ShowTitle": false
      // NO "Image" field here!
    }
  ]
}
```

---

### 3. **Font Loading in Flatpak**
**Problem**: Fonts aren't in expected paths when running inside Flatpak sandbox.

**Solution**: Try multiple paths:
```go
possiblePaths := []string{
    filepath.Join("fonts", fontName),
    filepath.Join("/home/user/.var/app/me.amankhanna.opendeck/config/opendeck/plugins/com.nato.dockermonitor.sdPlugin/fonts", fontName),
    filepath.Join("com.nato.dockermonitor.sdPlugin", "fonts", fontName),
}
```

---

### 4. **Flatpak Permissions**
**Problem**: Plugins run in Flatpak sandbox with restricted access.

**Solution**: Grant necessary permissions:
```bash
# Access to home directory (for .env files, SSH keys)
flatpak override --user me.amankhanna.opendeck --filesystem=home

# Access to SSH agent
flatpak override --user me.amankhanna.opendeck --filesystem=xdg-run/ssh-agent --socket=ssh-auth
```

---

### 5. **Settings Updates**
**Problem**: The SDK doesn't handle `didReceiveSettings` event.

**Workaround**: Settings are saved by OpenDeck and reloaded on plugin restart. For live updates, you'd need to patch the SDK or use reflection to intercept WebSocket messages.

**Current approach**: Settings are applied on next update cycle.

---

## Plugin Structure

```
com.nato.dockermonitor.sdPlugin/
├── manifest.json                 # Plugin metadata
├── dockermonitor                 # Compiled Go binary
├── icon.png / icon@2x.png       # Plugin icons
├── fonts/                        # TrueType fonts for rendering
│   ├── Muli-ExtraBold.ttf
│   └── Lato-Bold.ttf
└── propertyInspector/           # Settings UI
    ├── docker-settings.html
    └── sdpi.css
```

### Source Code Structure
```
docker-monitor-plugin/
├── main.go                      # Entry point
├── plugin.go                    # Plugin logic, tile management
├── drawing.go                   # Image generation
├── ssh.go                       # Backend data fetching
├── fix_setimage.go             # Base64 space bug workaround
└── com.nato.dockermonitor.sdPlugin/
    └── (packaged files)
```

---

## Development Workflow

### 1. **Build the Binary**
```bash
go build -o com.nato.dockermonitor.sdPlugin/dockermonitor
```

### 2. **Package the Plugin**
```bash
cd com.nato.dockermonitor.sdPlugin
zip -r ../com.nato.dockermonitor.streamDeckPlugin .
cd ..
```

### 3. **Install to OpenDeck**
```bash
# Copy directly to OpenDeck plugins directory
cp -r com.nato.dockermonitor.sdPlugin/* \
  ~/.var/app/me.amankhanna.opendeck/config/opendeck/plugins/com.nato.dockermonitor.sdPlugin/
```

### 4. **Debugging**
```bash
# View plugin logs (inside Flatpak)
flatpak run --command=sh me.amankhanna.opendeck -c "tail -f /tmp/docker-monitor-plugin.log"

# Check OpenDeck system logs
journalctl --user -e | grep -i opendeck

# Test SSH from Flatpak
flatpak run --command=sh me.amankhanna.opendeck -c "ssh user@host 'docker ps'"
```

---

## Key Implementation Details

### Dynamic Image Updates
Each tile runs its own update loop:
```go
func (p *plugin) startTileUpdateLoop(t *tile) {
    refreshRate := t.refreshRate
    if refreshRate < 5 {
        refreshRate = 60 // Default
    }

    t.ticker = time.NewTicker(time.Duration(refreshRate) * time.Second)

    go func() {
        for {
            select {
            case <-t.ticker.C:
                p.updateTile(t)  // Fetch data and regenerate image
            case <-t.stopChan:
                return
            }
        }
    }()
}
```

### Property Inspector Integration
Settings are sent as JSON via WebSocket:
```javascript
websocket.send(JSON.stringify({
    event: "setSettings",
    context: inActionInfo.context,
    payload: {
        serverAlias: serverAlias.value,
        refreshRate: parseInt(refreshRate.value) || 60,
    },
}));
```

Settings are received in `OnWillAppear`:
```go
var settings map[string]interface{}
json.Unmarshal(*ev.Payload.Settings, &settings)

if alias, ok := settings["serverAlias"].(string); ok {
    serverAlias = alias
}
if rate, ok := settings["refreshRate"].(float64); ok {
    refreshRate = int(rate)
}
```

---

## Common Pitfalls

### ❌ **Don't:**
1. Use spaces in base64 data URIs
2. Set static `"Image"` values in manifest States
3. Hardcode file paths (use multiple fallbacks)
4. Forget to grant Flatpak permissions
5. Assume SDK handles all Stream Deck events
6. Use Title overlay when sending custom images

### ✅ **Do:**
1. Use proper base64 format: `data:image/png;base64,DATA`
2. Keep States array minimal in manifest
3. Check multiple font paths
4. Test inside Flatpak environment
5. Implement custom event handlers when needed
6. Clear title with `SetTitle("")` before `SetImage()`

---

## Testing Checklist

- [ ] Plugin loads in OpenDeck
- [ ] Settings UI appears and saves values
- [ ] Images display on physical Stream Deck
- [ ] Text renders correctly
- [ ] Colors show properly
- [ ] Refresh rate updates work
- [ ] Plugin survives OpenDeck restart
- [ ] Settings persist after restart
- [ ] Backend data fetching works
- [ ] Error states handled gracefully

---

## Performance Considerations

- **Minimum refresh rate**: 5 seconds (avoid hammering backend)
- **Image size**: 72x72px PNG, keep under 20KB
- **Font caching**: Load fonts once, reuse Face objects
- **Concurrent updates**: Each tile runs independently
- **Goroutine cleanup**: Stop ticker when tile disappears

---

## Future Improvements

1. **Live settings updates**: Implement `didReceiveSettings` handler
2. **SVG support**: Use SVG instead of PNG for smaller payloads
3. **Caching**: Cache SSH results to reduce server load
4. **Error recovery**: Retry failed SSH connections
5. **Multiple servers**: Support monitoring multiple servers per tile
6. **Alerting**: Visual/audio alerts for container failures

---

## Resources

- **OpenDeck**: https://github.com/streamdeck-linux-gui/opendeck
- **Stream Deck SDK**: https://developer.elgato.com/documentation/stream-deck/sdk/overview/
- **go-streamdeck-sdk**: https://github.com/shayne/go-streamdeck-sdk
- **This plugin**: https://github.com/NatoG93/docker-monitor-plugin

---

## Conclusion

Building a Stream Deck plugin requires understanding:
1. **WebSocket protocol** for Stream Deck communication
2. **Image generation** for dynamic displays
3. **Flatpak sandboxing** for Linux deployment
4. **Event handling** for user interactions
5. **Workarounds** for SDK bugs (base64 space issue!)

The key breakthrough was discovering the base64 space bug - without fixing that, images never displayed despite being generated correctly.

Good luck with your plugin development! 🚀

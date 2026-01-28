# Docker Monitor - OpenDeck Plugin 🐳

> Real-time Docker container monitoring on your Stream Deck via SSH

A dynamic Stream Deck plugin that displays live Docker container status from remote servers, with visual indicators and configurable refresh rates.

## ✨ Features

- 🔄 **Real-time monitoring** of Docker containers via SSH
- 🎨 **Dynamic tile images** that update automatically
- 🟢 **Visual status indicators**: Green dots for running containers
- 🔴 **Error detection**: Red dots for stopped/failed containers
- ⚙️ **Configurable refresh rates** (5-3600 seconds)
- 🖥️ **Multi-server support**: Monitor different servers on different tiles
- 🔒 **Secure**: SSH key-based authentication
- 🐧 **Linux native**: Built for OpenDeck on Fedora/Linux

## 🎯 What Problem Does This Solve?

Managing multiple Docker servers means constantly SSH-ing into each one to check container status. This plugin brings that information directly to your Stream Deck, giving you at-a-glance visibility of all your containers across all your servers.

Perfect for:
- DevOps engineers managing multiple environments
- Homelab enthusiasts with distributed services
- Anyone running Docker across Tailscale/VPN networks

## 🚀 Quick Start

```bash
# 1. Clone and enter directory
git clone https://github.com/YOUR_USERNAME/docker-monitor-plugin
cd docker-monitor-plugin

# 2. Set up SSH keys for passwordless authentication
# Generate SSH key if you don't have one
ssh-keygen -t ed25519

# Copy SSH key to remote servers
ssh-copy-id user@your-server-ip

# IMPORTANT: For localhost monitoring, add your key to localhost
ssh-copy-id localhost_user@127.0.0.1

# Test SSH connections (should not ask for password)
ssh user@your-server-ip 'docker ps'
ssh localhost_user@127.0.0.1 'docker ps'

# 3. Create config directory and .env file
mkdir -p ~/.config/opendeck-docker-monitor
cp .env.example ~/.config/opendeck-docker-monitor/.env
nano ~/.config/opendeck-docker-monitor/.env  # Edit with your servers

# 4. Grant OpenDeck permissions
flatpak override --user me.amankhanna.opendeck --filesystem=home
flatpak override --user me.amankhanna.opendeck --filesystem=xdg-run/ssh-agent --socket=ssh-auth

# 5. Build
go build -o com.nato.dockermonitor.sdPlugin/dockermonitor

# 6. Install
cp -r com.nato.dockermonitor.sdPlugin/* \
  ~/.var/app/me.amankhanna.opendeck/config/opendeck/plugins/com.nato.dockermonitor.sdPlugin/

# 7. Restart OpenDeck
```

## 📚 Documentation

- **[Development Guide](docs/PLUGIN_DEVELOPMENT_GUIDE.md)** - How we built this (architecture, gotchas, lessons learned)
- **[Deployment Guide](docs/DEPLOYMENT.md)** - Installation, configuration, troubleshooting

## 🛠️ Tech Stack

| Component | Technology |
|-----------|-----------|
| **Language** | Go 1.21+ |
| **Image Generation** | golang.org/x/image, freetype |
| **WebSocket** | gorilla/websocket |
| **SDK** | github.com/shayne/go-streamdeck-sdk |
| **Platform** | Linux (Flatpak/OpenDeck) |
| **Auth** | SSH key-based |

## 🏗️ Architecture

```
┌─────────────────┐
│  Stream Deck    │  ◄─── Display
│   (Hardware)    │
└────────▲────────┘
         │ WebSocket
┌────────┴────────┐
│    OpenDeck     │  ◄─── Platform (Flatpak)
│   (Flatpak)     │
└────────▲────────┘
         │
┌────────┴────────┐
│  Docker Monitor │
│     Plugin      │
├─────────────────┤
│  • Property     │  ◄─── Frontend (Settings UI)
│    Inspector    │
│  • Image Gen    │  ◄─── Frontend (Tile Rendering)
│  • SSH Client   │  ◄─── Backend (Data Fetching)
│  • Update Loop  │  ◄─── Backend (Refresh Logic)
└────────▲────────┘
         │ SSH
┌────────┴────────┐
│  Docker Servers │  ◄─── Data Source
│   (via .env)    │
└─────────────────┘
```

## 🎨 How It Works

### Frontend (Display)
1. **Property Inspector**: HTML/JS interface where users configure server alias and refresh rate
2. **Image Generator**: Creates 72x72px PNG images with:
   - Server name (top)
   - Green dot + count of running containers
   - Red dot + count of stopped/failed containers
3. **Dynamic Updates**: Images regenerate on every refresh cycle

### Backend (Data)
1. **SSH Connection**: Connects to remote servers using credentials from `.env`
2. **Docker Query**: Runs `docker ps -a --format '{{.Status}}'`
3. **Status Parsing**: Counts containers by status (Up = green, others = red)
4. **Configurable Refresh**: Each tile can have its own update interval

## 🔑 Configuration

### .env File Format
```bash
# Place at: ~/.config/opendeck-docker-monitor/.env

# Server format: alias="IP" and alias_user="username"
homelab="192.x.x.x"
homelab_user="homelab_user"

oracle="168.x.x.x"
oracle_user="oracle_user"

google="31.x.x.x"
google_user="google_user"

# For localhost monitoring (must use 127.0.0.1, not "localhost")
# IMPORTANT: Run ssh-copy-id local_user@127.0.0.1 first!
localhost="127.0.0.1"
localhost_user="local_user"
```

**⚠️ Important Notes:**
- Use **127.0.0.1** for localhost, NOT "localhost"
- SSH keys MUST be set up for passwordless login (use `ssh-copy-id`)
- For localhost: `ssh-copy-id your-username@127.0.0.1`

### Stream Deck Settings
- **Server Alias**: Which server to monitor (must match .env key)
- **Refresh Rate**: How often to check (5-3600 seconds, default 60)

## 🐛 The Big Discovery: Base64 Space Bug

The most critical issue we solved was a bug in the go-streamdeck-sdk that prevented images from displaying:

**Problem**: SDK sends `data:image/png;base64, iVBOR...` (note the space after comma)
**Solution**: OpenDeck needs `data:image/png;base64,iVBOR...` (no space!)

We created a custom `setImageFixed()` function to work around this. See [Development Guide](docs/PLUGIN_DEVELOPMENT_GUIDE.md) for details.

## 📸 Screenshot

```
┌──────────────┐
│   ORACLE     │  ← Server name
│   🟢  3      │  ← 3 running containers
│   🔴  0      │  ← 0 stopped containers
└──────────────┘
```

## 🔒 Security

- ✅ `.env` files are read at runtime, NOT compiled into binary
- ✅ `.env` is in `.gitignore` (never committed)
- ✅ SSH key-based authentication (no passwords in .env)
- ✅ Configurable .env location (`~/.config/opendeck-docker-monitor/.env`)
- ✅ Flatpak sandboxing with explicit permission grants

## 🤝 Contributing

Contributions welcome! Please:
1. Fork the repository
2. Create a feature branch
3. Test with your OpenDeck setup
4. Submit a pull request

## 📝 License

This project is licensed under the **MIT License** - see the [LICENSE](LICENSE) file for details.

**TL;DR:** You can use, modify, and distribute this code freely, even for commercial purposes. Just keep the copyright notice.

## 🙏 Acknowledgments

- Built for [OpenDeck](https://github.com/streamdeck-linux-gui/opendeck)
- Uses [go-streamdeck-sdk](https://github.com/shayne/go-streamdeck-sdk)
- Inspired by the need for better homelab monitoring

## 📧 Support

- 🐛 **Issues**: [GitHub Issues](https://github.com/NatoG93/docker-monitor-plugin/issues)
- 💬 **Discussions**: [GitHub Discussions](https://github.com/NatoG93/docker-monitor-plugin/discussions)

---

**Made with ❤️ for the homelab community**

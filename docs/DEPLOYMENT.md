# Deployment Guide

## Security Considerations

### ✅ What's Safe
- **The compiled binary does NOT contain your .env secrets**
- The .env file is read at runtime, not compiled in
- You can safely commit the source code to GitHub

### ⚠️ What to Protect
- **Never commit `.env` files** (already in .gitignore)
- Your SSH private keys
- Server IP addresses (if sensitive)

---

## .env File Location

When you deploy this plugin, the `.env` file is searched in this order:

1. **`~/.config/opendeck-docker-monitor/.env`** ✅ **Recommended for production**
2. `~/.env` (fallback)
3. Current directory (development only)
4. Parent directories (development only)

### Recommended Setup for Deployment

```bash
# Create config directory
mkdir -p ~/.config/opendeck-docker-monitor

# Create your .env file there
nano ~/.config/opendeck-docker-monitor/.env
```

**Example `.env` file:**
```bash
# Server configurations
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

**⚠️ CRITICAL: Use 127.0.0.1 for localhost, NOT "localhost"**

---

## Installation for Others

### Prerequisites
1. **OpenDeck** installed via Flatpak
2. **Go 1.21+** for building from source
3. **SSH access** to your Docker servers
4. **Tailscale** (optional, for the IP addresses in .env.example)

### Step 1: Clone Repository
```bash
git clone https://github.com/YOUR_USERNAME/docker-monitor-plugin
cd docker-monitor-plugin
```

### Step 2: Configure Environment
```bash
# Create config directory
mkdir -p ~/.config/opendeck-docker-monitor

# Copy example and edit
cp .env.example ~/.config/opendeck-docker-monitor/.env
nano ~/.config/opendeck-docker-monitor/.env
```

Edit the file with YOUR server details:
- Replace IP addresses with your servers
- Update usernames
- Add/remove servers as needed

### Step 3: Set Up SSH Keys
```bash
# Generate SSH key if you don't have one
ssh-keygen -t ed25519

# Copy to your remote servers
ssh-copy-id user@your-server-ip

# ⚠️ CRITICAL: For localhost monitoring, add SSH key to localhost
# This prevents SSH from asking for passwords
ssh-copy-id your-username@127.0.0.1

# Test connections (should NOT ask for password)
ssh user@your-server-ip 'docker ps'
ssh your-username@127.0.0.1 'docker ps'
```

**⚠️ IMPORTANT:**
- SSH MUST work without password prompts
- For localhost: Use **127.0.0.1**, NOT "localhost"
- Test connections BEFORE proceeding to ensure passwordless login works

### Step 4: Grant Flatpak Permissions
```bash
# Allow OpenDeck to access home directory
flatpak override --user me.amankhanna.opendeck --filesystem=home

# Allow SSH access
flatpak override --user me.amankhanna.opendeck --filesystem=xdg-run/ssh-agent --socket=ssh-auth
```

### Step 5: Build Plugin
```bash
cd docker-monitor-plugin
go build -o com.nato.dockermonitor.sdPlugin/dockermonitor
```

### Step 6: Package (Optional)
```bash
cd com.nato.dockermonitor.sdPlugin
zip -r ../com.nato.dockermonitor.streamDeckPlugin .
cd ..
```

### Step 7: Install to OpenDeck
```bash
# Manual installation
cp -r com.nato.dockermonitor.sdPlugin/* \
  ~/.var/app/me.amankhanna.opendeck/config/opendeck/plugins/com.nato.dockermonitor.sdPlugin/

# Or install via package (if you created the .streamDeckPlugin file)
# Open OpenDeck → Install Plugin → Select .streamDeckPlugin file
```

### Step 8: Restart OpenDeck
Close and reopen OpenDeck to load the plugin.

---

## Updating the Plugin

### Quick Update (Binary Only)
```bash
# Build new binary
go build -o com.nato.dockermonitor.sdPlugin/dockermonitor

# Close OpenDeck, then:
cp com.nato.dockermonitor.sdPlugin/dockermonitor \
  ~/.var/app/me.amankhanna.opendeck/config/opendeck/plugins/com.nato.dockermonitor.sdPlugin/

# Restart OpenDeck
```

### Full Update (All Files)
```bash
# Close OpenDeck first!
cp -r com.nato.dockermonitor.sdPlugin/* \
  ~/.var/app/me.amankhanna.opendeck/config/opendeck/plugins/com.nato.dockermonitor.sdPlugin/

# Restart OpenDeck
```

---

## Configuration After Installation

1. **Add Docker Status action** to your Stream Deck
2. **Click the tile** to open settings
3. **Enter server alias** (e.g., "homelab", "oracle")
4. **Set refresh rate** (default: 60 seconds, minimum: 5)
5. Watch your Stream Deck update!

---

## Troubleshooting

### Plugin doesn't load
```bash
# Check OpenDeck logs
journalctl --user -e | grep -i opendeck

# Check if binary exists and is executable
ls -la ~/.var/app/me.amankhanna.opendeck/config/opendeck/plugins/com.nato.dockermonitor.sdPlugin/dockermonitor
```

### .env not found
```bash
# Check which path the plugin is trying
flatpak run --command=sh me.amankhanna.opendeck -c "cat /tmp/docker-monitor-plugin.log" | grep "Loaded .env"

# Verify your .env file location
ls -la ~/.config/opendeck-docker-monitor/.env
```

### SSH not working
```bash
# Test SSH from Flatpak
flatpak run --command=sh me.amankhanna.opendeck -c "ssh user@server-ip 'docker ps'"

# Check Flatpak permissions
flatpak override --user me.amankhanna.opendeck --show
```

### No image on Stream Deck
```bash
# Check plugin logs
flatpak run --command=sh me.amankhanna.opendeck -c "tail -50 /tmp/docker-monitor-plugin.log"

# Look for:
# - "Loaded .env from ..." (env file found)
# - "SSH output for ..." (SSH working)
# - "Successfully drew tile" (image generated)
# - "Successfully set image" (image sent)
```

---

## Uninstallation

```bash
# Remove plugin
rm -rf ~/.var/app/me.amankhanna.opendeck/config/opendeck/plugins/com.nato.dockermonitor.sdPlugin

# Remove config (optional)
rm -rf ~/.config/opendeck-docker-monitor

# Restart OpenDeck
```

---

## For Plugin Developers

If you're forking this plugin:

1. **Update the UUID** in `manifest.json` to avoid conflicts:
   ```json
   "UUID": "com.YOURNAME.dockermonitor.sdPlugin"
   ```

2. **Update action UUID** as well:
   ```json
   "UUID": "com.YOURNAME.dockermonitor.action"
   ```

3. **Update plugin folder name**:
   ```bash
   mv com.nato.dockermonitor.sdPlugin com.YOURNAME.dockermonitor.sdPlugin
   ```

4. **Update references** in code/manifest

---

## Security Best Practices

1. ✅ Use SSH keys (not passwords)
2. ✅ Limit SSH key permissions (read-only if possible)
3. ✅ Store .env in `~/.config/` (not in home root)
4. ✅ Never commit `.env` to git
5. ✅ Review Flatpak permissions before granting
6. ✅ Use Tailscale or VPN for secure connections

---

## What Gets Shared on GitHub

When you push to GitHub, the repository will contain:
- ✅ Source code (.go files)
- ✅ Fonts and assets
- ✅ Manifest and HTML files
- ✅ Documentation
- ✅ `.env.example` (template only, no secrets)
- ❌ `.env` (blocked by .gitignore)
- ❌ Compiled binary (can be rebuilt)
- ❌ Your server IPs/credentials

---

## License

This project is licensed under the **MIT License** - see the [LICENSE](../LICENSE) file for details.

## Contributing

Contributions are welcome! Please:
1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Test thoroughly with your OpenDeck setup
4. Commit your changes (`git commit -m 'Add amazing feature'`)
5. Push to the branch (`git push origin feature/amazing-feature`)
6. Open a Pull Request

## Support

- 🐛 **Issues**: [GitHub Issues](https://github.com/NatoG93/docker-monitor-plugin/issues)
- 💬 **Discussions**: [GitHub Discussions](https://github.com/NatoG93/docker-monitor-plugin/discussions)
- 📖 **Documentation**: See [README.md](../README.md) and [PLUGIN_DEVELOPMENT_GUIDE.md](PLUGIN_DEVELOPMENT_GUIDE.md)

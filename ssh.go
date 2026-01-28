package main

import (

    "fmt"
    "log"
    "os"
    "os/exec"
    "path/filepath"
    "strings"
)

var envLoaded bool
var envMap map[string]string

func loadEnv() {
    if envLoaded {
        return
    }
    envMap = make(map[string]string)

    // Look for .env in standard locations for deployment
    // Priority order:
    // 1. $HOME/.config/opendeck-docker-monitor/.env (recommended for production)
    // 2. $HOME/.env (fallback)
    // 3. Current directory (for development)
    // 4. Parent directories (for development in plugin folder)

    homeDir, _ := os.UserHomeDir()
    paths := []string{
        filepath.Join(homeDir, ".config", "opendeck-docker-monitor", ".env"),
        filepath.Join(homeDir, ".env"),
        ".env",
        "../.env",
        "../../.env",
    }
    
    for _, p := range paths {
        absPath, _ := filepath.Abs(p)
        content, err := os.ReadFile(absPath)
        if err == nil {
            log.Printf("Loaded .env from %s", absPath)
            lines := strings.Split(string(content), "\n")
            for _, line := range lines {
                line = strings.TrimSpace(line)
                if line == "" || strings.HasPrefix(line, "#") {
                    continue
                }
                parts := strings.SplitN(line, "=", 2)
                if len(parts) == 2 {
                    key := strings.TrimSpace(parts[0])
                    val := strings.TrimSpace(parts[1])
                    // Remove quotes if present
                    val = strings.Trim(val, "\"")
                    envMap[key] = val
                }
            }
            envLoaded = true
            break
        }
    }
}

func getEnv(key string) string {
    loadEnv()
    return envMap[key]
}

func CheckDockerStatus(alias string) (int, int, error) {
    userVar := alias + "_user"
    ipVar := alias
    
    // Special mapping check if variable names differ
    // (In .env: google="IP", google_user="root")
    // (In .env: walien="IP", walien_user="user")
    
    targetUser := getEnv(userVar)
    targetIP := getEnv(ipVar)

    if targetUser == "" {
        // Fallback for names that might not match strictly
        // e.g. "homelab" might be "lenovo" in .env?
        // Based on script: 
        // lenovo -> lenovo_user, lenovo
        // homelab -> lenovo_user, lenovo (Wait, script mapped homelab -> lenovo?)
        // Let's implement the mapping from the script
        switch alias {
        case "homelab":
             targetUser = getEnv("lenovo_user")
             targetIP = getEnv("lenovo")
        case "alien":
             targetUser = getEnv("walien_user")
             targetIP = getEnv("walien")
        case "gcp":
             targetUser = getEnv("google_user")
             targetIP = getEnv("google")
        }
    }

    if targetUser == "" || targetIP == "" {
        // Try direct lookup again in case alias matches env key exactly
        if targetUser == "" { targetUser = getEnv(alias + "_user") }
        if targetIP == "" { targetIP = getEnv(alias) }
        
        if targetUser == "" || targetIP == "" {
             return 0, 0, fmt.Errorf("unknown server alias: %s", alias)
        }
    }

    target := fmt.Sprintf("%s@%s", targetUser, targetIP)
    log.Printf("SSH Connection to %s (%s)", alias, target)

    cmd := exec.Command("ssh", "-o", "ConnectTimeout=5", "-o", "StrictHostKeyChecking=no", target, "docker ps -a --format '{{.Status}}'")
    output, err := cmd.CombinedOutput()
    if err != nil {
        log.Printf("SSH error for %s: %v, output: %s", alias, err, string(output))
        return 0, 0, fmt.Errorf("ssh failed: %v", err)
    }

    log.Printf("SSH output for %s: %s", alias, string(output))

    greenCount := 0
    redCount := 0
    lines := strings.Split(string(output), "\n")
    for _, line := range lines {
        trimmed := strings.TrimSpace(line)
        if trimmed == "" {
            continue
        }
        log.Printf("Processing line: '%s'", trimmed)
        if strings.HasPrefix(trimmed, "Up") {
            greenCount++
        } else {
            redCount++
        }
    }

    log.Printf("Server %s: green=%d, red=%d", alias, greenCount, redCount)
    return greenCount, redCount, nil
}

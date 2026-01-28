package main

import (
	"flag"
	"log"
	"os"
)

func main() {
	// Stream Deck passes these arguments
	port := flag.String("port", "", "The port number")
	pluginUUID := flag.String("pluginUUID", "", "The unique identifier of the plugin")
	registerEvent := flag.String("registerEvent", "", "The event type that should be used to register the plugin")
	info := flag.String("info", "", "A JSON object containing information about the application")
	
	// Create log file since stdout is swallowed by Stream Deck
	f, err := os.OpenFile("/tmp/docker-monitor-plugin.log", os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
	if err == nil {
		log.SetOutput(f)
	}

	flag.Parse()

	if *port == "" {
		log.Println("Missing required flags")
		return
	}

	p := newPlugin(*port, *pluginUUID, *registerEvent, *info)
	p.Run()
}
